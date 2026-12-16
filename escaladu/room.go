package escaladu

import (
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	MaxPlayers      = 10
	StartingBudget  = 100
	AuctionDuration = 12 * time.Second
	MatchDuration   = 60 * time.Second
)

type Phase string

const (
	PhaseLobby   Phase = "lobby"
	PhaseAuction Phase = "auction"
	PhaseLeague  Phase = "league"
	PhaseFinal   Phase = "final"
)

type Formation struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Slots []string `json:"slots"`
}

var Formations = []Formation{
	{ID: "3-1", Name: "Clássica 3–1", Slots: []string{"GOL", "ZAG", "ME", "MD", "ATA"}},
	{ID: "2-1-1", Name: "Muralha 2–1–1", Slots: []string{"GOL", "ZAG", "ZAG", "MC", "ATA"}},
	{ID: "1-2-1", Name: "Losango 1–2–1", Slots: []string{"GOL", "ZAG", "MC", "MC", "ATA"}},
	{ID: "2-2", Name: "Quadrado 2–2", Slots: []string{"GOL", "ZAG", "ZAG", "ATA", "ATA"}},
	{ID: "4-0", Name: "Rotação 4–0", Slots: []string{"GOL", "MC", "MC", "ATA", "ATA"}},
	{ID: "ala-e", Name: "Ala esquerda", Slots: []string{"GOL", "ZAG", "ME", "MC", "ATA"}},
	{ID: "ala-d", Name: "Ala direita", Slots: []string{"GOL", "ZAG", "MD", "MC", "ATA"}},
	{ID: "controle", Name: "Controle", Slots: []string{"GOL", "ZAG", "ME", "MD", "MC"}},
	{ID: "tranca", Name: "Tranca", Slots: []string{"GOL", "ZAG", "ZAG", "ME", "MD"}},
	{ID: "pressao", Name: "Pressão", Slots: []string{"GOL", "ME", "MD", "ATA", "ATA"}},
}

type Representative struct {
	ID, Name, Kind, Emoji string
}

var Representatives = []Representative{
	{ID: "brasil", Name: "Brasil", Kind: "Seleção", Emoji: "🇧🇷"},
	{ID: "argentina", Name: "Argentina", Kind: "Seleção", Emoji: "🇦🇷"},
	{ID: "franca", Name: "França", Kind: "Seleção", Emoji: "🇫🇷"},
	{ID: "espanha", Name: "Espanha", Kind: "Seleção", Emoji: "🇪🇸"},
	{ID: "inglaterra", Name: "Inglaterra", Kind: "Seleção", Emoji: "🏴"},
	{ID: "portugal", Name: "Portugal", Kind: "Seleção", Emoji: "🇵🇹"},
	{ID: "alemanha", Name: "Alemanha", Kind: "Seleção", Emoji: "🇩🇪"},
	{ID: "italia", Name: "Itália", Kind: "Seleção", Emoji: "🇮🇹"},
	{ID: "holanda", Name: "Holanda", Kind: "Seleção", Emoji: "🇳🇱"},
	{ID: "uruguai", Name: "Uruguai", Kind: "Seleção", Emoji: "🇺🇾"},
	{ID: "real-madrid", Name: "Real Madrid", Kind: "Clube", Emoji: "⚪"},
	{ID: "barcelona", Name: "Barcelona", Kind: "Clube", Emoji: "🔵"},
	{ID: "man-city", Name: "Manchester City", Kind: "Clube", Emoji: "☁️"},
	{ID: "liverpool", Name: "Liverpool", Kind: "Clube", Emoji: "🔴"},
	{ID: "bayern", Name: "Bayern de Munique", Kind: "Clube", Emoji: "🔺"},
	{ID: "psg", Name: "Paris Saint-Germain", Kind: "Clube", Emoji: "🗼"},
	{ID: "flamengo", Name: "Flamengo", Kind: "Clube", Emoji: "🟥"},
	{ID: "palmeiras", Name: "Palmeiras", Kind: "Clube", Emoji: "🟢"},
	{ID: "corinthians", Name: "Corinthians", Kind: "Clube", Emoji: "🦅"},
	{ID: "santos", Name: "Santos", Kind: "Clube", Emoji: "🐳"},
}

type Footballer struct {
	ID       string   `json:"id"`
	Name     string   `json:"name"`
	Club     string   `json:"club"`
	Position string   `json:"position"`
	Slots    []string `json:"slots"`
	Value    float64  `json:"value"`
}

type SquadPlayer struct {
	Footballer
	Slot  string `json:"slot"`
	Price int    `json:"price"`
}

type Player struct {
	ID, SessionToken, Name, FormationID, RepresentativeID string
	Host, Connected, Ready                                bool
	Budget                                                int
	Squad                                                 []SquadPlayer
}

type MatchEvent struct {
	Second int    `json:"second"`
	Minute int    `json:"minute"`
	Kind   string `json:"kind"`
	Text   string `json:"text"`
}

type Fixture struct {
	ID, HomeID, AwayID   string
	Round                int
	Final, Started, Done bool
	HomeGoals, AwayGoals int
	StartedAt, EndsAt    time.Time
	Events               []MatchEvent
}

type Standing struct {
	PlayerID, Team                           string
	Played, Won, Drawn, Lost, GF, GA, Points int
}

type Room struct {
	mu sync.RWMutex

	Code, PhaseMessage string
	Phase              Phase
	Players            map[string]*Player
	Order              []string
	Revision           int

	AuctionPool     []Footballer
	AuctionIndex    int
	CurrentAuction  Footballer
	HighBidder      string
	HighBid         int
	AuctionDeadline time.Time
	Sold            map[string]bool

	Rounds       [][]*Fixture
	CurrentRound int
	FixtureReady map[string]map[string]bool
	FinalFixture *Fixture
	ChampionID   string
}

//go:embed players.json
var playersJSON []byte
var footballers = loadFootballers()

func loadFootballers() []Footballer {
	var players []Footballer
	if json.Unmarshal(playersJSON, &players) != nil || len(players) != 200 {
		panic("escaladu: players.json precisa conter 200 jogadores")
	}
	return players
}

func NewRoom(code string) *Room {
	return &Room{Code: code, Phase: PhaseLobby, Players: map[string]*Player{}, Sold: map[string]bool{}, FixtureReady: map[string]map[string]bool{}}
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
	for _, p := range r.Players {
		if strings.EqualFold(p.Name, name) {
			return nil, "nome_duplicado"
		}
	}
	p := &Player{ID: id, Name: name, Host: host || len(r.Order) == 0, Connected: true, Budget: StartingBudget}
	r.Players[id] = p
	r.Order = append(r.Order, id)
	r.touch()
	return p, ""
}

func (r *Room) SetSession(id, token string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p := r.Players[id]; p != nil {
		p.SessionToken = token
	}
}
func (r *Room) Resume(token string) (string, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range r.Order {
		p := r.Players[id]
		if p != nil && p.SessionToken != "" && subtle.ConstantTimeCompare([]byte(p.SessionToken), []byte(token)) == 1 {
			p.Connected = true
			return id, p.Name
		}
	}
	return "", ""
}

func (r *Room) IsHost(id string) bool {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.Players[id] != nil && r.Players[id].Host
}

func (r *Room) Choose(id, formationID, representativeID string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if r.Phase != PhaseLobby || p == nil || formationByID(formationID) == nil || representativeByID(representativeID) == nil {
		return false
	}
	p.FormationID, p.RepresentativeID = formationID, representativeID
	r.touch()
	return true
}

func (r *Room) Start(id string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if r.Phase != PhaseLobby || p == nil || !p.Host || len(r.Order) < 2 {
		return false
	}
	for _, pid := range r.Order {
		player := r.Players[pid]
		if player.FormationID == "" || player.RepresentativeID == "" {
			return false
		}
	}
	r.AuctionPool = buildAuctionPool(len(r.Order))
	r.AuctionIndex = 0
	r.Phase = PhaseAuction
	r.beginAuction(now)
	r.touch()
	return true
}

func (r *Room) Bid(id string, increment int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if r.Phase != PhaseAuction || p == nil || time.Now().After(r.AuctionDeadline) || !r.canFit(p, r.CurrentAuction) {
		return false
	}
	var bid int
	if increment < 0 {
		bid = p.Budget
	} else {
		bid = r.HighBid + increment
	}
	if bid <= r.HighBid || bid > p.Budget || bid < 1 {
		return false
	}
	r.HighBid, r.HighBidder = bid, id
	if time.Until(r.AuctionDeadline) < 3*time.Second {
		r.AuctionDeadline = time.Now().Add(3 * time.Second)
	}
	r.touch()
	return true
}

func (r *Room) AdvanceExpired(now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	changed := false
	if r.Phase == PhaseAuction && !r.AuctionDeadline.IsZero() && !now.Before(r.AuctionDeadline) {
		r.resolveAuction(now)
		changed = true
	}
	if r.Phase == PhaseLeague {
		for _, fixture := range r.activeFixtures() {
			if fixture.Started && !fixture.Done && !now.Before(fixture.EndsAt) {
				fixture.Done = true
				changed = true
			}
		}
		if r.FinalFixture != nil && r.FinalFixture.Done {
			r.Phase = PhaseFinal
			if r.FinalFixture.HomeGoals >= r.FinalFixture.AwayGoals {
				r.ChampionID = r.FinalFixture.HomeID
			} else {
				r.ChampionID = r.FinalFixture.AwayID
			}
			changed = true
		}
	}
	if changed {
		r.touch()
	}
	return changed
}

func (r *Room) ReadyMatch(id string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseLeague || r.Players[id] == nil {
		return false
	}
	for _, fixture := range r.activeFixtures() {
		if fixture.Done || fixture.Started || (fixture.HomeID != id && fixture.AwayID != id) {
			continue
		}
		if r.FixtureReady[fixture.ID] == nil {
			r.FixtureReady[fixture.ID] = map[string]bool{}
		}
		r.FixtureReady[fixture.ID][id] = true
		if r.FixtureReady[fixture.ID][fixture.HomeID] && r.FixtureReady[fixture.ID][fixture.AwayID] {
			r.simulate(fixture, now)
		}
		r.touch()
		return true
	}
	return false
}

func (r *Room) NextRound(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if r.Phase != PhaseLeague || p == nil || !p.Host || !r.roundComplete() {
		return false
	}
	if r.FinalFixture != nil {
		return false
	}
	if r.CurrentRound+1 < len(r.Rounds) {
		r.CurrentRound++
		r.touch()
		return true
	}
	table := r.standings()
	if len(table) < 2 {
		return false
	}
	r.FinalFixture = &Fixture{ID: "final", Round: len(r.Rounds) + 1, HomeID: table[0].PlayerID, AwayID: table[1].PlayerID, Final: true}
	r.FixtureReady["final"] = map[string]bool{}
	r.touch()
	return true
}

func (r *Room) resolveAuction(now time.Time) {
	if r.HighBidder != "" {
		winner := r.Players[r.HighBidder]
		if winner != nil && winner.Budget >= r.HighBid && r.canFit(winner, r.CurrentAuction) {
			slot := r.openSlot(winner, r.CurrentAuction)
			winner.Budget -= r.HighBid
			winner.Squad = append(winner.Squad, SquadPlayer{Footballer: r.CurrentAuction, Slot: slot, Price: r.HighBid})
			r.Sold[r.CurrentAuction.ID] = true
			r.PhaseMessage = fmt.Sprintf("%s fechou com %s por %d créditos", r.CurrentAuction.Name, winner.Name, r.HighBid)
		}
	} else {
		r.PhaseMessage = r.CurrentAuction.Name + " saiu sem proposta"
	}
	r.AuctionIndex++
	if r.allTeamsComplete() || r.AuctionIndex >= len(r.AuctionPool) {
		r.finishAuction()
		return
	}
	r.beginAuction(now)
}

func (r *Room) beginAuction(now time.Time) {
	r.CurrentAuction = r.AuctionPool[r.AuctionIndex]
	r.HighBid, r.HighBidder = 0, ""
	r.AuctionDeadline = now.Add(AuctionDuration)
}

func (r *Room) finishAuction() {
	for _, id := range r.Order {
		p := r.Players[id]
		formation := formationByID(p.FormationID)
		for _, slot := range formation.Slots {
			if hasSlot(p, slot) {
				continue
			}
			for _, footballer := range footballers {
				if r.Sold[footballer.ID] || !contains(footballer.Slots, slot) {
					continue
				}
				p.Squad = append(p.Squad, SquadPlayer{Footballer: footballer, Slot: slot, Price: 0})
				r.Sold[footballer.ID] = true
				break
			}
		}
	}
	r.Rounds = makeSchedule(r.Order)
	r.CurrentRound = 0
	r.Phase = PhaseLeague
	r.AuctionDeadline = time.Time{}
	r.PhaseMessage = "Leilão encerrado — os times estão completos"
}

func (r *Room) simulate(f *Fixture, now time.Time) {
	homeStrength, awayStrength := r.strength(f.HomeID), r.strength(f.AwayID)
	base := 1.35
	homeLambda := base * (0.72 + homeStrength/(homeStrength+awayStrength))
	awayLambda := base * (0.66 + awayStrength/(homeStrength+awayStrength))
	f.HomeGoals, f.AwayGoals = poisson(homeLambda), poisson(awayLambda)
	if f.Final && f.HomeGoals == f.AwayGoals {
		if rand.Intn(2) == 0 {
			f.HomeGoals++
		} else {
			f.AwayGoals++
		}
	}
	events := []MatchEvent{{Second: 1, Minute: 0, Kind: "start", Text: "Bola rolando! Começa a partida"}}
	addTeamEvents := func(teamID string, goals int) {
		p := r.Players[teamID]
		for i := 0; i < goals; i++ {
			minute := 3 + rand.Intn(86)
			scorer := p.Squad[rand.Intn(len(p.Squad))].Name
			events = append(events, event(minute, "goal", fmt.Sprintf("⚽ GOL de %s! %s balança a rede", p.Name, scorer)))
		}
	}
	addTeamEvents(f.HomeID, f.HomeGoals)
	addTeamEvents(f.AwayID, f.AwayGoals)
	for i := 0; i < 6+rand.Intn(5); i++ {
		minute := 2 + rand.Intn(87)
		team := r.Players[f.HomeID]
		if rand.Intn(2) == 0 {
			team = r.Players[f.AwayID]
		}
		texts := []struct{ kind, text string }{
			{"attack", "chega trocando passes e pressiona a defesa"},
			{"save", "finaliza forte, mas o goleiro salva"},
			{"corner", "ganha escanteio depois do desvio"},
			{"offside", "tem o ataque parado por impedimento"},
			{"foul", "sofre falta no meio da quadra"},
			{"shot", "arrisca de longe e a bola passa perto"},
		}
		x := texts[rand.Intn(len(texts))]
		events = append(events, event(minute, x.kind, team.Name+" "+x.text))
	}
	for i := 0; i < poisson(4.3); i++ {
		minute := 4 + rand.Intn(85)
		team := r.Players[f.HomeID]
		if rand.Intn(2) == 0 {
			team = r.Players[f.AwayID]
		}
		events = append(events, event(minute, "yellow", "🟨 Cartão amarelo para "+team.Name))
	}
	if rand.Float64() < .10 {
		minute := 20 + rand.Intn(68)
		events = append(events, event(minute, "red", "🟥 Expulsão! O jogo muda completamente"))
	}
	if rand.Float64() < .24 {
		minute := 8 + rand.Intn(80)
		team := r.Players[f.HomeID]
		if rand.Intn(2) == 0 {
			team = r.Players[f.AwayID]
		}
		events = append(events, event(minute, "penalty", "🥅 Pênalti marcado para "+team.Name))
	}
	events = append(events, MatchEvent{Second: 59, Minute: 90, Kind: "end", Text: fmt.Sprintf("Fim de jogo: %s %d × %d %s", r.teamName(f.HomeID), f.HomeGoals, f.AwayGoals, r.teamName(f.AwayID))})
	sort.SliceStable(events, func(i, j int) bool { return events[i].Second < events[j].Second })
	f.Events, f.Started, f.StartedAt, f.EndsAt = events, true, now, now.Add(MatchDuration)
}

func event(minute int, kind, text string) MatchEvent {
	return MatchEvent{Second: 2 + int(math.Round(float64(minute)/90*55)), Minute: minute, Kind: kind, Text: text}
}
func poisson(lambda float64) int {
	limit, k, product := math.Exp(-lambda), 0, 1.0
	for product > limit {
		k++
		product *= rand.Float64()
	}
	return k - 1
}

func (r *Room) standings() []Standing {
	rows := map[string]*Standing{}
	for _, id := range r.Order {
		rows[id] = &Standing{PlayerID: id, Team: r.teamName(id)}
	}
	for _, round := range r.Rounds {
		for _, f := range round {
			if !f.Done {
				continue
			}
			h, a := rows[f.HomeID], rows[f.AwayID]
			h.Played++
			a.Played++
			h.GF += f.HomeGoals
			h.GA += f.AwayGoals
			a.GF += f.AwayGoals
			a.GA += f.HomeGoals
			if f.HomeGoals > f.AwayGoals {
				h.Won++
				a.Lost++
				h.Points += 3
			} else if f.HomeGoals < f.AwayGoals {
				a.Won++
				h.Lost++
				a.Points += 3
			} else {
				h.Drawn++
				a.Drawn++
				h.Points++
				a.Points++
			}
		}
	}
	result := make([]Standing, 0, len(rows))
	for _, row := range rows {
		result = append(result, *row)
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Points != result[j].Points {
			return result[i].Points > result[j].Points
		}
		di, dj := result[i].GF-result[i].GA, result[j].GF-result[j].GA
		if di != dj {
			return di > dj
		}
		return result[i].GF > result[j].GF
	})
	return result
}

func makeSchedule(ids []string) [][]*Fixture {
	teams := append([]string(nil), ids...)
	if len(teams)%2 == 1 {
		teams = append(teams, "")
	}
	n := len(teams)
	rounds := make([][]*Fixture, n-1)
	for round := 0; round < n-1; round++ {
		for i := 0; i < n/2; i++ {
			a, b := teams[i], teams[n-1-i]
			if a != "" && b != "" {
				rounds[round] = append(rounds[round], &Fixture{ID: fmt.Sprintf("r%d-%s-%s", round+1, a, b), Round: round + 1, HomeID: a, AwayID: b})
			}
		}
		teams = append([]string{teams[0], teams[n-1]}, teams[1:n-1]...)
	}
	return rounds
}

func buildAuctionPool(count int) []Footballer {
	groups := map[string][]Footballer{"GOL": {}, "ZAG": {}, "MC": {}, "ATA": {}}
	all := append([]Footballer(nil), footballers...)
	rand.Shuffle(len(all), func(i, j int) { all[i], all[j] = all[j], all[i] })
	for _, p := range all {
		key := "ATA"
		if contains(p.Slots, "GOL") {
			key = "GOL"
		} else if contains(p.Slots, "ZAG") {
			key = "ZAG"
		} else if contains(p.Slots, "MC") {
			key = "MC"
		}
		groups[key] = append(groups[key], p)
	}
	total := min(12*count, len(all))
	wiggle := rand.Intn(3) - 1
	goalkeepers := max(1, int(math.Round(1.5*float64(count)))+wiggle)
	defenders := int(math.Round(3.5*float64(count))) - wiggle
	midfielders := int(math.Round(3.5 * float64(count)))
	quotas := map[string]int{"GOL": goalkeepers, "ZAG": defenders, "MC": midfielders, "ATA": max(0, total-goalkeepers-defenders-midfielders)}
	pool := []Footballer{}
	used := map[string]bool{}
	for _, key := range []string{"GOL", "ZAG", "MC", "ATA"} {
		for i := 0; i < min(quotas[key], len(groups[key])); i++ {
			pool = append(pool, groups[key][i])
			used[groups[key][i].ID] = true
		}
	}
	for _, p := range all {
		if len(pool) >= total {
			break
		}
		if !used[p.ID] {
			pool = append(pool, p)
			used[p.ID] = true
		}
	}
	rand.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	return pool
}

func (r *Room) canFit(p *Player, footballer Footballer) bool {
	return len(p.Squad) < 15 && r.openSlot(p, footballer) != ""
}
func (r *Room) openSlot(p *Player, footballer Footballer) string {
	f := formationByID(p.FormationID)
	if f == nil {
		return ""
	}
	for _, slot := range f.Slots {
		needed, filled := 0, 0
		for _, wanted := range f.Slots {
			if wanted == slot {
				needed++
			}
		}
		for _, signed := range p.Squad {
			if signed.Slot == slot {
				filled++
			}
		}
		// Cada vaga do quinteto comporta até dois reservas da mesma função.
		if filled < needed*3 && contains(footballer.Slots, slot) {
			return slot
		}
	}
	return ""
}
func hasSlot(p *Player, slot string) bool {
	count := 0
	for _, x := range p.Squad {
		if x.Slot == slot {
			count++
		}
	}
	needed := 0
	if f := formationByID(p.FormationID); f != nil {
		for _, x := range f.Slots {
			if x == slot {
				needed++
			}
		}
	}
	return count >= needed
}
func (r *Room) allTeamsComplete() bool {
	for _, id := range r.Order {
		if len(r.Players[id].Squad) < 15 {
			return false
		}
	}
	return true
}
func (r *Room) activeFixtures() []*Fixture {
	if r.FinalFixture != nil {
		return []*Fixture{r.FinalFixture}
	}
	if r.CurrentRound >= 0 && r.CurrentRound < len(r.Rounds) {
		return r.Rounds[r.CurrentRound]
	}
	return nil
}
func (r *Room) roundComplete() bool {
	fixtures := r.activeFixtures()
	if len(fixtures) == 0 {
		return false
	}
	for _, f := range fixtures {
		if !f.Done {
			return false
		}
	}
	return true
}
func (r *Room) strength(id string) float64 {
	sum := 0.0
	for _, p := range r.Players[id].Squad {
		sum += math.Sqrt(max(p.Value, 1))
	}
	return max(sum, 1)
}
func (r *Room) teamName(id string) string {
	p := r.Players[id]
	if p == nil {
		return ""
	}
	if rep := representativeByID(p.RepresentativeID); rep != nil {
		return rep.Name + " · " + p.Name
	}
	return p.Name
}
func formationByID(id string) *Formation {
	for i := range Formations {
		if Formations[i].ID == id {
			return &Formations[i]
		}
	}
	return nil
}
func representativeByID(id string) *Representative {
	for i := range Representatives {
		if Representatives[i].ID == id {
			return &Representatives[i]
		}
	}
	return nil
}
func contains(items []string, want string) bool {
	for _, x := range items {
		if x == want {
			return true
		}
	}
	return false
}

func (r *Room) PlayerIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]string(nil), r.Order...)
}
func (r *Room) Disconnect(id string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p := r.Players[id]; p != nil {
		p.Connected = false
	}
	r.touch()
}
func (r *Room) Leave(id string) { r.mu.Lock(); defer r.mu.Unlock(); r.remove(id); r.touch() }
func (r *Room) Kick(host, target string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseLobby || r.Players[host] == nil || !r.Players[host].Host || host == target || r.Players[target] == nil {
		return false
	}
	r.remove(target)
	r.touch()
	return true
}
func (r *Room) remove(id string) {
	was := r.Players[id] != nil && r.Players[id].Host
	delete(r.Players, id)
	for i, x := range r.Order {
		if x == id {
			r.Order = append(r.Order[:i], r.Order[i+1:]...)
			break
		}
	}
	if was && len(r.Order) > 0 {
		r.Players[r.Order[0]].Host = true
	}
}
func (r *Room) touch() { r.Revision++ }

func (r *Room) ViewForPlayer(id string) map[string]any {
	r.mu.RLock()
	defer r.mu.RUnlock()
	me := r.Players[id]
	if me == nil {
		return nil
	}
	players := []map[string]any{}
	for _, pid := range r.Order {
		p := r.Players[pid]
		rep := representativeByID(p.RepresentativeID)
		formation := formationByID(p.FormationID)
		row := map[string]any{"id": p.ID, "name": p.Name, "host": p.Host, "connected": p.Connected, "formationId": p.FormationID, "representativeId": p.RepresentativeID, "budget": p.Budget, "squad": p.Squad}
		if rep != nil {
			row["representativeName"], row["representativeEmoji"] = rep.Name, rep.Emoji
		}
		if formation != nil {
			row["formationName"], row["formationSlots"] = formation.Name, formation.Slots
		}
		players = append(players, row)
	}
	view := map[string]any{"type": "state", "code": r.Code, "phase": r.Phase, "players": players, "me": map[string]any{"id": id, "host": me.Host, "budget": me.Budget}, "revision": r.Revision, "maxPlayers": MaxPlayers, "formations": Formations, "representatives": Representatives, "message": r.PhaseMessage}
	if r.Phase == PhaseAuction {
		view["auction"] = map[string]any{"player": r.CurrentAuction, "index": r.AuctionIndex + 1, "total": len(r.AuctionPool), "highBid": r.HighBid, "highBidder": r.HighBidder, "highBidderName": func() string {
			if p := r.Players[r.HighBidder]; p != nil {
				return p.Name
			}
			return ""
		}(), "deadline": r.AuctionDeadline.UnixMilli(), "canBid": r.canFit(me, r.CurrentAuction)}
	}
	if r.Phase == PhaseLeague || r.Phase == PhaseFinal {
		view["round"] = r.CurrentRound + 1
		view["rounds"] = len(r.Rounds)
		view["fixtures"] = r.fixtureViews(id)
		view["standings"] = r.standings()
		view["roundComplete"] = r.roundComplete()
		view["finalStage"] = r.FinalFixture != nil
	}
	if r.Phase == PhaseFinal {
		view["championId"] = r.ChampionID
		view["championName"] = r.teamName(r.ChampionID)
	}
	return view
}

func (r *Room) fixtureViews(id string) []map[string]any {
	result := []map[string]any{}
	for _, f := range r.activeFixtures() {
		ready := r.FixtureReady[f.ID]
		result = append(result, map[string]any{"id": f.ID, "round": f.Round, "final": f.Final, "homeId": f.HomeID, "awayId": f.AwayID, "home": r.teamName(f.HomeID), "away": r.teamName(f.AwayID), "homeGoals": f.HomeGoals, "awayGoals": f.AwayGoals, "started": f.Started, "done": f.Done, "startedAt": f.StartedAt.UnixMilli(), "endsAt": f.EndsAt.UnixMilli(), "events": f.Events, "homeReady": ready != nil && ready[f.HomeID], "awayReady": ready != nil && ready[f.AwayID], "isMine": f.HomeID == id || f.AwayID == id})
	}
	return result
}
