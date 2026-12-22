package perfil

import (
	"crypto/rand"
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"math/big"
	mathrand "math/rand"
	"regexp"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

type Phase string

const (
	MaxPlayers                       = 10
	BoardSize                        = 64
	OrderRollAnimationDuration       = 2500 * time.Millisecond
	OrderRollResultDuration          = time.Second
	PhaseLobby                 Phase = "lobby"
	PhaseRules                 Phase = "rules"
	PhaseOrder                 Phase = "order"
	PhasePlay                  Phase = "play"
	PhaseChooseCard            Phase = "chooseCard"
	PhaseBonus                 Phase = "bonus"
	PhaseRoundEnd              Phase = "roundEnd"
	PhaseFinal                 Phase = "final"
)

var PawnColors = []string{
	"#ef4444", "#f97316", "#eab308", "#22c55e", "#14b8a6",
	"#3b82f6", "#6366f1", "#a855f7", "#ec4899", "#7c5a3c",
}

var PawnAnimals = []string{
	"raposa", "panda", "leao", "sapo", "tartaruga",
	"golfinho", "coruja", "coelho", "gato", "urso",
}

var QuestionSquares = []int{8, 16, 24, 32, 40, 48, 56}

type Card struct {
	Category     string   `json:"categoria"`
	Answer       string   `json:"resposta"`
	Alternatives []string `json:"respostas_alternativas"`
	Hints        []string `json:"dicas"`
}

type Player struct {
	ID           string
	SessionToken string
	Name         string
	Color        string
	Animal       string
	Host         bool
	Connected    bool
	Ready        bool
	Roll         int
	Position     int
	Acknowledged bool
}

type RevealedHint struct {
	Number int    `json:"number"`
	Text   string `json:"text"`
}

type RoundSummary struct {
	Round             int    `json:"round"`
	Category          string `json:"category"`
	Answer            string `json:"answer"`
	CorrectPlayerID   string `json:"correctPlayerId,omitempty"`
	CorrectPlayerName string `json:"correctPlayerName,omitempty"`
	GuesserPoints     int    `json:"guesserPoints"`
	MediatorID        string `json:"mediatorId,omitempty"`
	MediatorName      string `json:"mediatorName,omitempty"`
	MediatorPoints    int    `json:"mediatorPoints"`
	RevealedCount     int    `json:"revealedCount"`
	BonusPlayerName   string `json:"bonusPlayerName,omitempty"`
	BonusPoints       int    `json:"bonusPoints,omitempty"`
	BonusUsed         int    `json:"bonusUsed,omitempty"`
	NoCorrectAnswer   bool   `json:"noCorrectAnswer"`
}

type Room struct {
	mu sync.RWMutex

	Code    string
	Players map[string]*Player
	Order   []string
	Phase   Phase

	Deck               []Card
	source             []Card
	DeckIndex          int
	Round              int
	Current            Card
	CardChoices        []Card
	CardChoiceDeadline time.Time
	Guesses            map[string]bool
	Mediator           string
	Turn               string

	UsedHints map[int]bool
	Revealed  []RevealedHint
	CanGuess  bool
	LastEvent string
	Summary   RoundSummary
	GameOver  bool
	WinnerIDs []string
	Revision  int

	RollQueue         []string
	RollIndex         int
	RollAnimating     bool
	RollShowingResult bool
	RollAvailableAt   time.Time

	BonusCard     Card
	BonusPlayer   string
	BonusUsed     map[int]bool
	BonusRevealed []RevealedHint
	BonusCanGuess bool
}

//go:embed original_cards.json
var originalCardsJSON []byte

//go:embed new_cards.json
var newCardsJSON []byte

//go:embed brazil_cards.json
var brazilCardsJSON []byte

var cardPool = loadCards()

func loadCards() []Card {
	var original, additions, brazilian []Card
	if err := json.Unmarshal(originalCardsJSON, &original); err != nil {
		panic("perfil: cartas originais inválidas: " + err.Error())
	}
	if err := json.Unmarshal(newCardsJSON, &additions); err != nil {
		panic("perfil: cartas novas inválidas: " + err.Error())
	}
	if err := json.Unmarshal(brazilCardsJSON, &brazilian); err != nil {
		panic("perfil: cartas brasileiras inválidas: " + err.Error())
	}
	cards := append(original, additions...)
	cards = append(cards, brazilian...)
	counts := map[string]int{}
	for _, card := range cards {
		if len(card.Hints) != 20 || strings.TrimSpace(card.Answer) == "" {
			panic("perfil: toda carta precisa de resposta e 20 dicas")
		}
		counts[card.Category]++
	}
	for _, category := range []string{"Pessoa", "Lugar", "Coisa", "Ano"} {
		if counts[category] != 37 {
			panic("perfil: cada categoria precisa ter exatamente 37 cartas")
		}
	}
	return cards
}

func shuffledDeck(cards []Card) []Card {
	deck := append([]Card(nil), cards...)
	mathrand.Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	return deck
}

func NewRoom(code string) *Room {
	return NewRoomWithCards(code, cardPool)
}

func NewRoomWithCards(code string, cards []Card) *Room {
	return &Room{
		Code:      code,
		Players:   map[string]*Player{},
		Phase:     PhaseLobby,
		Deck:      shuffledDeck(cards),
		source:    append([]Card(nil), cards...),
		UsedHints: map[int]bool{},
		BonusUsed: map[int]bool{},
	}
}

func (r *Room) AddPlayer(id, name string, host bool) (*Player, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseLobby {
		return nil, "partida_em_andamento"
	}
	if len(r.Order) >= MaxPlayers {
		return nil, "sala_cheia"
	}
	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 20 {
		return nil, "nome_invalido"
	}
	for _, other := range r.Players {
		if strings.EqualFold(other.Name, name) {
			return nil, "nome_duplicado"
		}
	}
	p := &Player{ID: id, Name: name, Host: host || len(r.Order) == 0, Connected: true}
	r.Players[id] = p
	r.Order = append(r.Order, id)
	return p, ""
}

func (r *Room) SetSession(playerID, token string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p := r.Players[playerID]; p != nil {
		p.SessionToken = token
	}
}

func (r *Room) Resume(token string) (string, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if token == "" {
		return "", ""
	}
	for _, id := range r.Order {
		p := r.Players[id]
		if p == nil || p.SessionToken == "" || subtle.ConstantTimeCompare([]byte(p.SessionToken), []byte(token)) != 1 {
			continue
		}
		p.Connected = true
		if !r.hasConnectedHostLocked() {
			p.Host = true
		}
		return p.ID, p.Name
	}
	return "", ""
}

func (r *Room) SetProfile(playerID, color, animal string) string {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseLobby {
		return "perfil_bloqueado"
	}
	p := r.Players[playerID]
	if p == nil {
		return "jogador_nao_encontrado"
	}
	if !contains(PawnColors, color) {
		return "cor_invalida"
	}
	if !contains(PawnAnimals, animal) {
		return "animal_invalido"
	}
	for id, other := range r.Players {
		if id == playerID {
			continue
		}
		if other.Color == color {
			return "cor_em_uso"
		}
		if other.Animal == animal {
			return "animal_em_uso"
		}
	}
	p.Color, p.Animal = color, animal
	return ""
}

func contains(values []string, target string) bool {
	for _, value := range values {
		if value == target {
			return true
		}
	}
	return false
}

func (r *Room) IsHost(playerID string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.Players[playerID] != nil && r.Players[playerID].Host
}

func (r *Room) canStartLocked(playerID string) bool {
	p := r.Players[playerID]
	if p == nil || !p.Host || r.Phase != PhaseLobby || len(r.Order) < 2 {
		return false
	}
	colors, animals := map[string]bool{}, map[string]bool{}
	for _, id := range r.Order {
		q := r.Players[id]
		if q == nil || !contains(PawnColors, q.Color) || !contains(PawnAnimals, q.Animal) || colors[q.Color] || animals[q.Animal] {
			return false
		}
		colors[q.Color], animals[q.Animal] = true, true
	}
	return true
}

func (r *Room) Start(playerID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.canStartLocked(playerID) {
		return false
	}
	r.Phase = PhaseRules
	r.Round, r.DeckIndex, r.Revision = 0, 0, r.Revision+1
	r.Deck = shuffledDeck(r.source)
	r.resetGameLocked()
	return true
}

func (r *Room) resetGameLocked() {
	r.GameOver, r.WinnerIDs = false, nil
	r.Summary = RoundSummary{}
	r.LastEvent = ""
	for _, p := range r.Players {
		p.Ready, p.Acknowledged = false, false
		p.Roll, p.Position = 0, 0
	}
}

func (r *Room) Ready(playerID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[playerID]
	if p == nil || r.Phase != PhaseRules {
		return false
	}
	p.Ready = true
	if r.allPlayersLocked(func(q *Player) bool { return q.Ready }) {
		r.Phase = PhaseOrder
		r.RollQueue = append([]string(nil), r.Order...)
		r.RollIndex = 0
		r.RollAnimating = false
		r.RollShowingResult = false
		r.LastEvent = "Cada pessoa joga uma vez. O maior resultado começa."
	}
	return true
}

func secureDie() int {
	n, err := rand.Int(rand.Reader, big.NewInt(6))
	if err != nil {
		return mathrand.Intn(6) + 1
	}
	return int(n.Int64()) + 1
}

func (r *Room) RollDie(playerID string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseOrder || r.RollAnimating || r.RollShowingResult || r.RollIndex >= len(r.RollQueue) || r.RollQueue[r.RollIndex] != playerID {
		return false
	}
	p := r.Players[playerID]
	if p == nil || p.Roll != 0 {
		return false
	}
	p.Roll = secureDie()
	r.RollAnimating = true
	r.RollShowingResult = false
	r.RollAvailableAt = now.Add(OrderRollAnimationDuration)
	r.LastEvent = p.Name + " lançou o dado!"
	return true
}

func (r *Room) AdvanceExpired(now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase == PhaseChooseCard {
		if !now.Before(r.CardChoiceDeadline) && len(r.CardChoices) > 0 {
			r.chooseCardLocked(0)
			return true
		}
		return false
	}
	if r.Phase != PhaseOrder || (!r.RollAnimating && !r.RollShowingResult) || now.Before(r.RollAvailableAt) {
		return false
	}
	if r.RollAnimating {
		r.RollAnimating = false
		r.RollShowingResult = true
		r.RollAvailableAt = r.RollAvailableAt.Add(OrderRollResultDuration)
		if r.RollIndex < len(r.RollQueue) {
			p := r.Players[r.RollQueue[r.RollIndex]]
			r.LastEvent = p.Name + " tirou " + numberText(p.Roll) + "!"
		}
		return true
	}
	r.RollShowingResult = false
	r.RollIndex++
	if r.RollIndex < len(r.RollQueue) {
		r.LastEvent = "Agora é a vez de " + r.Players[r.RollQueue[r.RollIndex]].Name + "."
		return true
	}
	rolled := append([]string(nil), r.RollQueue...)
	sort.SliceStable(rolled, func(i, j int) bool { return r.Players[rolled[i]].Roll > r.Players[rolled[j]].Roll })
	ordered := append([]string(nil), rolled...)
	for _, id := range r.Order {
		if !contains(rolled, id) {
			ordered = append(ordered, id)
		}
	}
	r.Order = ordered
	leaders := []string{}
	for _, id := range rolled {
		if r.Players[id].Roll == r.Players[rolled[0]].Roll {
			leaders = append(leaders, id)
		}
	}
	if len(leaders) > 1 {
		r.RollQueue = leaders
		r.RollIndex = 0
		for _, id := range leaders {
			r.Players[id].Roll = 0
		}
		r.LastEvent = "Empate no maior resultado! Os empatados lançam novamente."
		return true
	}
	r.beginRoundLocked()
	return true
}

func (r *Room) nextCardLocked() Card {
	if len(r.Deck) == 0 {
		return Card{}
	}
	if r.DeckIndex >= len(r.Deck) {
		r.Deck = shuffledDeck(r.source)
		r.DeckIndex = 0
	}
	card := r.Deck[r.DeckIndex]
	r.DeckIndex++
	return card
}

func (r *Room) beginRoundLocked() {
	if len(r.Order) < 2 {
		r.Phase = PhaseLobby
		return
	}
	r.Round++
	r.CardChoices = []Card{r.nextCardLocked(), r.nextCardLocked()}
	r.CardChoiceDeadline = time.Now().Add(20 * time.Second)
	r.Current = Card{}
	r.Guesses = map[string]bool{}
	mediatorIndex := (r.Round - 1) % len(r.Order)
	r.Mediator = r.Order[mediatorIndex]
	r.Turn = r.Order[(mediatorIndex+1)%len(r.Order)]
	r.UsedHints = map[int]bool{}
	r.Revealed = nil
	r.CanGuess = false
	r.Summary = RoundSummary{}
	r.Phase = PhaseChooseCard
	r.LastEvent = "O mediador está escolhendo entre duas cartas."
	for _, p := range r.Players {
		p.Acknowledged = false
	}
}

var advancePattern = regexp.MustCompile(`AVANCE\s+(\d+)`)
var backPattern = regexp.MustCompile(`(?:VOLTE|RETORNE)\s+(\d+)`)

func instruction(text string) (string, int) {
	upper := strings.ToUpper(text)
	if strings.Contains(upper, "PERCA A VEZ") {
		return "lose", 0
	}
	if match := advancePattern.FindStringSubmatch(upper); len(match) == 2 {
		n := 0
		for _, r := range match[1] {
			n = n*10 + int(r-'0')
		}
		return "advance", n
	}
	if match := backPattern.FindStringSubmatch(upper); len(match) == 2 {
		n := 0
		for _, r := range match[1] {
			n = n*10 + int(r-'0')
		}
		return "back", n
	}
	return "", 0
}

func (r *Room) SelectHint(playerID string, number int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhasePlay || r.Turn != playerID || r.CanGuess || number < 1 || number > len(r.Current.Hints) || r.UsedHints[number] {
		return false
	}
	text := r.Current.Hints[number-1]
	r.UsedHints[number] = true
	r.Revealed = append(r.Revealed, RevealedHint{Number: number, Text: text})
	kind, amount := instruction(text)
	p := r.Players[playerID]
	switch kind {
	case "lose":
		r.LastEvent = p.Name + " perdeu a vez."
		r.advanceTurnLocked()
	case "advance":
		r.moveLocked(p, amount)
		r.updateWinnersLocked()
		if r.GameOver {
			r.Summary = RoundSummary{Round: r.Round, Category: r.Current.Category, Answer: r.Current.Answer, RevealedCount: len(r.UsedHints), NoCorrectAnswer: true}
			r.LastEvent = p.Name + " alcançou a casa 64 com a instrução da carta!"
			r.Phase = PhaseRoundEnd
			return true
		}
		r.CanGuess = true
		r.LastEvent = p.Name + " avançou " + pluralHouses(amount) + " e ainda pode palpitar."
	case "back":
		r.moveLocked(p, -amount)
		r.CanGuess = true
		r.LastEvent = p.Name + " voltou " + pluralHouses(amount) + " e ainda pode palpitar."
	default:
		r.CanGuess = true
		r.LastEvent = "Dica " + numberText(number) + " revelada para todos."
	}
	return true
}

func numberText(number int) string {
	if number < 10 {
		return string(rune('0' + number))
	}
	return string([]byte{byte('0' + number/10), byte('0' + number%10)})
}

func pluralHouses(amount int) string {
	if amount == 1 {
		return "1 casa"
	}
	return numberText(amount) + " casas"
}

func (r *Room) SubmitGuess(playerID, guess string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhasePlay || r.Turn != playerID || !r.CanGuess || strings.TrimSpace(guess) == "" {
		return false
	}
	key := normalize(guess)
	if r.Guesses[key] {
		return false
	}
	if r.Guesses == nil {
		r.Guesses = map[string]bool{}
	}
	r.Guesses[key] = true
	if cardMatches(r.Current, guess) {
		r.finishCorrectLocked(playerID)
		return true
	}
	r.LastEvent = r.Players[playerID].Name + " tentou “" + strings.TrimSpace(guess) + "”, mas não era essa resposta."
	r.advanceTurnLocked()
	return true
}

func (r *Room) Pass(playerID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhasePlay || r.Turn != playerID || !r.CanGuess {
		return false
	}
	r.LastEvent = r.Players[playerID].Name + " preferiu passar."
	r.advanceTurnLocked()
	return true
}

func (r *Room) advanceTurnLocked() {
	r.CanGuess = false
	if len(r.UsedHints) >= 20 {
		r.finishWithoutCorrectLocked()
		return
	}
	current := indexOf(r.Order, r.Turn)
	for step := 1; step <= len(r.Order); step++ {
		candidate := r.Order[(current+step)%len(r.Order)]
		if candidate != r.Mediator {
			r.Turn = candidate
			r.LastEvent += " Agora " + r.Players[candidate].Name + " escolhe uma dica."
			return
		}
	}
}

func (r *Room) finishCorrectLocked(playerID string) {
	revealed := len(r.UsedHints)
	guesserPoints := 20 - revealed
	guesser, mediator := r.Players[playerID], r.Players[r.Mediator]
	oldPosition := guesser.Position
	r.moveLocked(guesser, guesserPoints)
	if mediator != nil {
		r.moveLocked(mediator, revealed)
	}
	r.Summary = RoundSummary{
		Round: r.Round, Category: r.Current.Category, Answer: r.Current.Answer,
		CorrectPlayerID: playerID, CorrectPlayerName: guesser.Name, GuesserPoints: guesserPoints,
		MediatorID: r.Mediator, MediatorPoints: revealed, RevealedCount: revealed,
	}
	if mediator != nil {
		r.Summary.MediatorName = mediator.Name
	}
	r.LastEvent = guesser.Name + " acertou: " + r.Current.Answer + "!"
	r.updateWinnersLocked()
	landedOnQuestion := guesser.Position > oldPosition && isQuestionSquare(guesser.Position) && guesser.Position < BoardSize
	if !r.GameOver && landedOnQuestion {
		r.beginBonusLocked(playerID)
		return
	}
	r.Phase = PhaseRoundEnd
}

func (r *Room) finishWithoutCorrectLocked() {
	mediator := r.Players[r.Mediator]
	if mediator != nil {
		r.moveLocked(mediator, 20)
	}
	r.Summary = RoundSummary{
		Round: r.Round, Category: r.Current.Category, Answer: r.Current.Answer,
		MediatorID: r.Mediator, MediatorPoints: 20, RevealedCount: len(r.UsedHints), NoCorrectAnswer: true,
	}
	if mediator != nil {
		r.Summary.MediatorName = mediator.Name
	}
	r.LastEvent = "As 20 dicas acabaram. A resposta era " + r.Current.Answer + "."
	r.updateWinnersLocked()
	r.Phase = PhaseRoundEnd
}

func (r *Room) beginBonusLocked(playerID string) {
	r.BonusCard = r.nextCardLocked()
	r.BonusPlayer = playerID
	r.BonusUsed = map[int]bool{}
	r.BonusRevealed = nil
	r.BonusCanGuess = false
	r.Phase = PhaseBonus
	r.LastEvent = r.Players[playerID].Name + " caiu em uma casa surpresa!"
}

func (r *Room) SelectBonusHint(playerID string, number int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseBonus || r.BonusPlayer != playerID || r.BonusCanGuess || len(r.BonusUsed) >= 5 || number < 1 || number > len(r.BonusCard.Hints) || r.BonusUsed[number] {
		return false
	}
	text := r.BonusCard.Hints[number-1]
	r.BonusUsed[number] = true
	r.BonusRevealed = append(r.BonusRevealed, RevealedHint{Number: number, Text: text})
	kind, amount := instruction(text)
	p := r.Players[playerID]
	switch kind {
	case "lose":
		r.LastEvent = p.Name + " encontrou “Perca a vez” e perdeu o bônus."
		r.finishBonusLocked(0)
	case "advance":
		r.moveLocked(p, amount)
		r.BonusCanGuess = true
		r.LastEvent = p.Name + " avançou " + pluralHouses(amount) + " no bônus."
		r.updateWinnersLocked()
		if r.GameOver {
			r.finishBonusLocked(0)
		}
	case "back":
		r.moveLocked(p, -amount)
		r.BonusCanGuess = true
	default:
		r.BonusCanGuess = true
		r.LastEvent = "Dica-bônus " + numberText(number) + " revelada."
	}
	return true
}

func (r *Room) SubmitBonusGuess(playerID, guess string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseBonus || r.BonusPlayer != playerID || !r.BonusCanGuess || strings.TrimSpace(guess) == "" {
		return false
	}
	if cardMatches(r.BonusCard, guess) {
		awards := []int{10, 8, 6, 4, 2}
		points := awards[len(r.BonusUsed)-1]
		r.moveLocked(r.Players[playerID], points)
		r.LastEvent = r.Players[playerID].Name + " acertou a surpresa: " + r.BonusCard.Answer + "!"
		r.finishBonusLocked(points)
		return true
	}
	r.LastEvent = "Não foi dessa vez. A resposta-bônus era " + r.BonusCard.Answer + "."
	r.finishBonusLocked(0)
	return true
}

func (r *Room) PassBonus(playerID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseBonus || r.BonusPlayer != playerID || !r.BonusCanGuess {
		return false
	}
	r.BonusCanGuess = false
	if len(r.BonusUsed) >= 5 {
		r.LastEvent = "As cinco dicas-bônus acabaram. A resposta era " + r.BonusCard.Answer + "."
		r.finishBonusLocked(0)
	} else {
		r.LastEvent = r.Players[playerID].Name + " pediu mais uma dica-bônus."
	}
	return true
}

func (r *Room) finishBonusLocked(points int) {
	if p := r.Players[r.BonusPlayer]; p != nil {
		r.Summary.BonusPlayerName = p.Name
	}
	r.Summary.BonusPoints = points
	r.Summary.BonusUsed = len(r.BonusUsed)
	r.updateWinnersLocked()
	r.Phase = PhaseRoundEnd
	r.BonusCanGuess = false
}

func (r *Room) Continue(playerID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[playerID]
	if p == nil || r.Phase != PhaseRoundEnd {
		return false
	}
	p.Acknowledged = true
	if !r.allPlayersLocked(func(q *Player) bool { return q.Acknowledged }) {
		return true
	}
	if r.GameOver {
		r.Phase = PhaseFinal
		return true
	}
	r.beginRoundLocked()
	return true
}

func (r *Room) ReturnToLobby(playerID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[playerID]
	if p == nil || !p.Host || r.Phase != PhaseFinal {
		return false
	}
	r.Phase, r.Round, r.DeckIndex = PhaseLobby, 0, 0
	r.Deck = shuffledDeck(r.source)
	r.resetGameLocked()
	return true
}

func (r *Room) moveLocked(p *Player, amount int) {
	if p == nil {
		return
	}
	p.Position += amount
	if p.Position < 0 {
		p.Position = 0
	}
	if p.Position > BoardSize {
		p.Position = BoardSize
	}
}

func (r *Room) updateWinnersLocked() {
	r.WinnerIDs = nil
	best := -1
	for _, id := range r.Order {
		if p := r.Players[id]; p != nil && p.Position >= BoardSize {
			if p.Position > best {
				best = p.Position
				r.WinnerIDs = []string{id}
			} else if p.Position == best {
				r.WinnerIDs = append(r.WinnerIDs, id)
			}
		}
	}
	r.GameOver = len(r.WinnerIDs) > 0
}

func isQuestionSquare(position int) bool {
	for _, square := range QuestionSquares {
		if position == square {
			return true
		}
	}
	return false
}

func cardMatches(card Card, guess string) bool {
	want := normalize(guess)
	if want == normalize(card.Answer) {
		return true
	}
	for _, alternative := range card.Alternatives {
		if want == normalize(alternative) {
			return true
		}
	}
	return false
}

func normalize(value string) string {
	var b strings.Builder
	for _, r := range strings.ToLower(strings.TrimSpace(value)) {
		if replacement, ok := accentFold[r]; ok {
			r = replacement
		}
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

var accentFold = map[rune]rune{
	'á': 'a', 'à': 'a', 'â': 'a', 'ã': 'a', 'ä': 'a',
	'é': 'e', 'è': 'e', 'ê': 'e', 'ë': 'e',
	'í': 'i', 'ì': 'i', 'î': 'i', 'ï': 'i',
	'ó': 'o', 'ò': 'o', 'ô': 'o', 'õ': 'o', 'ö': 'o',
	'ú': 'u', 'ù': 'u', 'û': 'u', 'ü': 'u', 'ç': 'c',
}

func indexOf(values []string, target string) int {
	for i, value := range values {
		if value == target {
			return i
		}
	}
	return 0
}

func (r *Room) allPlayersLocked(test func(*Player) bool) bool {
	if len(r.Order) == 0 {
		return false
	}
	for _, id := range r.Order {
		if p := r.Players[id]; p == nil || !test(p) {
			return false
		}
	}
	return true
}

func (r *Room) PlayerIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]string(nil), r.Order...)
}

func (r *Room) Disconnect(playerID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[playerID]
	if p == nil {
		return
	}
	p.Connected = false
	if p.Host {
		for _, id := range r.Order {
			if q := r.Players[id]; q != nil && q.Connected {
				p.Host = false
				q.Host = true
				break
			}
		}
	}
}

func (r *Room) Leave(playerID string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.removePlayerLocked(playerID)
}

func (r *Room) Kick(hostID, targetID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	host, target := r.Players[hostID], r.Players[targetID]
	if r.Phase != PhaseLobby || host == nil || !host.Host || target == nil || hostID == targetID {
		return false
	}
	r.removePlayerLocked(targetID)
	return true
}

func (r *Room) removePlayerLocked(playerID string) {
	p := r.Players[playerID]
	if p == nil {
		return
	}
	wasHost := p.Host
	delete(r.Players, playerID)
	for i, id := range r.Order {
		if id == playerID {
			r.Order = append(r.Order[:i], r.Order[i+1:]...)
			break
		}
	}
	if wasHost && len(r.Order) > 0 {
		r.Players[r.Order[0]].Host = true
	}
	if len(r.Order) < 2 && r.Phase != PhaseLobby && r.Phase != PhaseFinal {
		r.Phase = PhaseLobby
		for _, q := range r.Players {
			q.Position, q.Roll, q.Ready = 0, 0, false
		}
		return
	}
	if r.Phase == PhasePlay && (playerID == r.Mediator || playerID == r.Turn) {
		r.Summary = RoundSummary{Round: r.Round, Category: r.Current.Category, Answer: r.Current.Answer, NoCorrectAnswer: true}
		r.LastEvent = "A rodada foi encerrada porque uma pessoa saiu da partida."
		r.Phase = PhaseRoundEnd
	}
	if r.Phase == PhaseChooseCard && (playerID == r.Mediator || playerID == r.Turn) {
		r.Round--
		r.beginRoundLocked()
	}
	if r.Phase == PhaseBonus && playerID == r.BonusPlayer {
		r.LastEvent = "O desafio surpresa foi encerrado porque a pessoa saiu."
		r.finishBonusLocked(0)
	}
}

func (r *Room) hasConnectedHostLocked() bool {
	for _, p := range r.Players {
		if p.Host && p.Connected {
			return true
		}
	}
	return false
}

func (r *Room) playerViewsLocked() []map[string]any {
	players := make([]map[string]any, 0, len(r.Order))
	for order, id := range r.Order {
		p := r.Players[id]
		if p == nil {
			continue
		}
		players = append(players, map[string]any{
			"id": p.ID, "name": p.Name, "color": p.Color, "animal": p.Animal,
			"host": p.Host, "connected": p.Connected, "ready": p.Ready,
			"roll": p.Roll, "position": p.Position, "acknowledged": p.Acknowledged, "order": order + 1,
		})
	}
	return players
}

func (r *Room) ViewForPlayer(playerID string) map[string]any {
	r.mu.RLock()
	defer r.mu.RUnlock()
	p := r.Players[playerID]
	if p == nil {
		return nil
	}
	view := map[string]any{
		"phase": string(r.Phase), "code": r.Code, "myID": playerID, "host": p.Host,
		"players": r.playerViewsLocked(), "maxPlayers": MaxPlayers, "boardSize": BoardSize,
		"pawnColors": PawnColors, "pawnAnimals": PawnAnimals, "questionSquares": QuestionSquares,
		"canStart": r.canStartLocked(playerID), "myReady": p.Ready, "round": r.Round,
		"mediatorId": r.Mediator, "turnId": r.Turn, "lastEvent": r.LastEvent,
		"revision": r.Revision, "summary": r.Summary,
	}
	if r.Phase == PhaseOrder {
		currentRoller := ""
		if r.RollIndex < len(r.RollQueue) {
			currentRoller = r.RollQueue[r.RollIndex]
		}
		view["currentRollerId"] = currentRoller
		view["rollAnimating"] = r.RollAnimating
		view["rollShowingResult"] = r.RollShowingResult
		view["rollEndsAt"] = r.RollAvailableAt.UnixMilli()
	}
	if r.Phase == PhaseChooseCard && playerID == r.Mediator {
		choices := []map[string]string{}
		for _, c := range r.CardChoices {
			choices = append(choices, map[string]string{"answer": c.Answer, "category": c.Category})
		}
		view["cardChoices"] = choices
	}
	if r.Phase == PhaseChooseCard {
		view["choiceEndsAt"] = r.CardChoiceDeadline.UnixMilli()
	}
	if r.Phase == PhasePlay {
		view["awaitingGuess"] = r.CanGuess
		view["category"] = r.Current.Category
		view["revealed"] = r.Revealed
		view["usedHints"] = sortedHintNumbers(r.UsedHints)
		view["canGuess"] = r.Turn == playerID && r.CanGuess
		view["canChooseHint"] = r.Turn == playerID && !r.CanGuess
		if r.Mediator == playerID {
			view["secretAnswer"] = r.Current.Answer
			view["secretAlternatives"] = r.Current.Alternatives
		}
	}
	if r.Phase == PhaseBonus {
		view["bonusCategory"] = r.BonusCard.Category
		view["bonusPlayerId"] = r.BonusPlayer
		view["bonusRevealed"] = r.BonusRevealed
		view["bonusUsedHints"] = sortedHintNumbers(r.BonusUsed)
		view["bonusCanGuess"] = r.BonusPlayer == playerID && r.BonusCanGuess
		view["bonusCanChooseHint"] = r.BonusPlayer == playerID && !r.BonusCanGuess && len(r.BonusUsed) < 5
		if r.Mediator == playerID {
			view["secretAnswer"] = r.BonusCard.Answer
			view["secretAlternatives"] = r.BonusCard.Alternatives
		}
	}
	if r.Phase == PhaseFinal {
		view["winnerIds"] = r.WinnerIDs
		ranking := r.playerViewsLocked()
		sort.SliceStable(ranking, func(i, j int) bool {
			return ranking[i]["position"].(int) > ranking[j]["position"].(int)
		})
		view["ranking"] = ranking
	}
	return view
}

func sortedHintNumbers(values map[int]bool) []int {
	numbers := make([]int, 0, len(values))
	for number := range values {
		numbers = append(numbers, number)
	}
	sort.Ints(numbers)
	return numbers
}

func (r *Room) ChooseCard(id string, index int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseChooseCard || id != r.Mediator || index < 0 || index >= len(r.CardChoices) {
		return false
	}
	r.chooseCardLocked(index)
	return true
}
func (r *Room) chooseCardLocked(index int) {
	r.Current = r.CardChoices[index]
	r.CardChoices = nil
	r.Phase = PhasePlay
	r.LastEvent = r.Players[r.Turn].Name + " escolhe a primeira dica."
	r.Revision++
}
func (r *Room) GuessWasUsed(guess string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.Guesses[normalize(guess)]
}
