package palavriadu

import (
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	MaxPlayers      = 10
	Rounds          = 7
	WritingDuration = 90 * time.Second
)

type Phase string

const (
	PhaseLobby         Phase = "lobby"
	PhaseRules         Phase = "rules"
	PhaseWriting       Phase = "writing"
	PhaseVoting        Phase = "voting"
	PhaseRevealAuthors Phase = "revealAuthors"
	PhaseAuthorIntro   Phase = "authorIntro"
	PhaseReveal        Phase = "reveal"
	PhaseFinal         Phase = "final"
)

var Themes = []string{"rosa", "vermelho", "verde", "roxo", "amarelo", "azul"}

type Word struct {
	Word       string   `json:"word"`
	Classes    []string `json:"classes"`
	Definition string   `json:"definition"`
}
type Player struct {
	ID, SessionToken, Name, Theme, Answer, Vote, ExactVote string
	Host, Connected, Ready, Submitted                      bool
	Score                                                  int
	ExactTargets                                           []string
}
type Option struct{ ID, Text, OwnerID, OwnerName, Kind string }
type Room struct {
	mu               sync.RWMutex
	Code             string
	Players          map[string]*Player
	Order            []string
	Phase            Phase
	Revision         int
	Deck             []Word
	Round, DeckIndex int
	Current          Word
	Deadline         time.Time
	Options          []Option
	LastOptionOrder  string
	RevealOrder      []string
	RevealIndex      int
	FinalRanking     []map[string]any
}

//go:embed words.json
var wordsJSON []byte
var wordPool = loadWords()

func loadWords() []Word {
	var w []Word
	if json.Unmarshal(wordsJSON, &w) != nil || len(w) < 700 {
		panic("palavriadu: words.json precisa ter ao menos 700 palavras verificadas")
	}
	return w
}
func NewRoom(code string) *Room {
	d := append([]Word(nil), wordPool...)
	rand.Shuffle(len(d), func(i, j int) { d[i], d[j] = d[j], d[i] })
	return &Room{Code: code, Players: map[string]*Player{}, Phase: PhaseLobby, Deck: d}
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
	p := &Player{ID: id, Name: name, Theme: "rosa", Host: host || len(r.Order) == 0, Connected: true}
	r.Players[id] = p
	r.Order = append(r.Order, id)
	r.touch()
	return p, ""
}
func (r *Room) SetSession(id, t string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if p := r.Players[id]; p != nil {
		p.SessionToken = t
	}
}
func (r *Room) Resume(t string) (string, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, id := range r.Order {
		p := r.Players[id]
		if p != nil && p.SessionToken != "" && subtle.ConstantTimeCompare([]byte(p.SessionToken), []byte(t)) == 1 {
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
func (r *Room) SetTheme(id, theme string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if p == nil || r.Phase != PhaseLobby || !contains(Themes, theme) {
		return false
	}
	p.Theme = theme
	r.touch()
	return true
}
func (r *Room) Start(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if p == nil || !p.Host || r.Phase != PhaseLobby || len(r.Order) < 2 {
		return false
	}
	r.Phase = PhaseRules
	for _, p := range r.Players {
		p.Ready = false
		p.Score = 0
	}
	r.touch()
	return true
}
func (r *Room) Ready(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseRules {
		return false
	}
	if p := r.Players[id]; p != nil {
		p.Ready = true
	} else {
		return false
	}
	if r.all(func(p *Player) bool { return p.Ready }) {
		r.beginRound(time.Now())
	}
	r.touch()
	return true
}
func (r *Room) SubmitAnswer(id, text string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	text = strings.TrimSpace(text)
	if r.Phase != PhaseWriting || p == nil || p.Submitted || text == "" || len([]rune(text)) > 360 {
		return false
	}
	p.Answer = text
	p.Submitted = true
	if r.all(func(p *Player) bool { return p.Submitted }) {
		r.buildOptions()
	}
	r.touch()
	return true
}
func (r *Room) SaveDraft(id, text string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	text = strings.TrimSpace(text)
	if r.Phase != PhaseWriting || p == nil || p.Submitted || len([]rune(text)) > 360 {
		return false
	}
	p.Answer = text
	return true
}
func (r *Room) EditAnswer(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if r.Phase != PhaseWriting || p == nil || !p.Submitted || time.Now().After(r.Deadline) {
		return false
	}
	p.Submitted = false
	r.touch()
	return true
}
func (r *Room) Vote(id, opt string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if r.Phase != PhaseVoting || p == nil || p.Vote != "" {
		return false
	}
	valid := false
	for _, o := range r.Options {
		if o.ID == opt && o.OwnerID != id {
			valid = true
		}
	}
	if !valid {
		return false
	}
	p.Vote = opt
	if r.all(func(p *Player) bool { return p.Vote != "" }) {
		r.beginAuthorReveal()
	}
	r.touch()
	return true
}
func (r *Room) RevealAnswer(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseRevealAuthors || r.RevealIndex >= len(r.RevealOrder) || r.RevealOrder[r.RevealIndex] != id {
		return false
	}
	r.RevealIndex++
	if r.RevealIndex >= len(r.RevealOrder) {
		r.Phase = PhaseReveal
	}
	r.touch()
	return true
}
func (r *Room) ExactVote(id, target string) bool {
	if target == "none" {
		return r.ExactVotes(id, nil)
	}
	return r.ExactVotes(id, []string{target})
}
func (r *Room) ExactVotes(id string, targets []string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if r.Phase != PhaseReveal || p == nil || p.ExactVote != "" {
		return false
	}
	unique := []string{}
	for _, target := range targets {
		if target == id || r.Players[target] == nil {
			return false
		}
		if !contains(unique, target) {
			unique = append(unique, target)
		}
	}
	p.ExactTargets = unique
	p.ExactVote = "none"
	if len(unique) > 0 {
		p.ExactVote = unique[0]
	}
	if r.all(func(p *Player) bool { return p.ExactVote != "" }) {
		r.scoreRound()
		if r.Round >= Rounds {
			r.Phase = PhaseFinal
			r.FinalRanking = nil
			for _, pid := range r.Order {
				p := r.Players[pid]
				r.FinalRanking = append(r.FinalRanking, map[string]any{"id": p.ID, "name": p.Name, "score": p.Score})
			}
			sort.SliceStable(r.FinalRanking, func(i, j int) bool { return r.FinalRanking[i]["score"].(int) > r.FinalRanking[j]["score"].(int) })
		} else {
			r.beginRound(time.Now())
		}
	}
	r.touch()
	return true
}
func (r *Room) AdvanceExpired(now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase == PhaseAuthorIntro && !now.Before(r.Deadline) {
		r.Phase = PhaseRevealAuthors
		r.touch()
		return true
	}
	if r.Phase != PhaseWriting || now.Before(r.Deadline) {
		return false
	}
	for _, p := range r.Players {
		if !p.Submitted {
			if strings.TrimSpace(p.Answer) == "" {
				p.Answer = "Não consegui definir a palavra"
			}
			p.Submitted = true
		}
	}
	r.buildOptions()
	r.touch()
	return true
}
func (r *Room) beginRound(now time.Time) {
	r.Round++
	r.Current = r.Deck[r.DeckIndex]
	r.DeckIndex++
	r.Options = nil
	r.RevealOrder = nil
	r.RevealIndex = 0
	r.Phase = PhaseWriting
	r.Deadline = now.Add(WritingDuration)
	for _, p := range r.Players {
		p.Answer = ""
		p.Vote = ""
		p.ExactVote = ""
		p.ExactTargets = nil
		p.Submitted = false
	}
}
func (r *Room) beginAuthorReveal() {
	rotated := append([]string(nil), r.Order...)
	if len(rotated) > 0 {
		shift := (r.Round - 1) % len(rotated)
		rotated = append(rotated[shift:], rotated[:shift]...)
	}
	r.RevealOrder = r.RevealOrder[:0]
	for _, id := range rotated {
		if p := r.Players[id]; p != nil && p.Connected {
			r.RevealOrder = append(r.RevealOrder, id)
		}
	}
	r.RevealIndex = 0
	r.Phase = PhaseRevealAuthors
	if r.Round == 1 {
		r.Phase = PhaseAuthorIntro
		r.Deadline = time.Now().Add(5 * time.Second)
	}
}
func (r *Room) buildOptions() {
	wrong := r.Deck[(r.DeckIndex+137)%len(r.Deck)]
	correct := normalize(r.Current.Definition)
	falseText := normalize(wrong.Definition)
	opts := []Option{{ID: "official", Text: correct, Kind: "correct"}, {ID: "decoy", Text: falseText, Kind: "wrong"}}
	for _, id := range r.Order {
		p := r.Players[id]
		opts = append(opts, Option{ID: "player-" + id, Text: strings.TrimSpace(p.Answer), OwnerID: id, OwnerName: p.Name, Kind: "player"})
	}
	rand.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
	orderKey := optionOrderKey(opts)
	if orderKey == r.LastOptionOrder && len(opts) > 1 {
		opts[0], opts[1] = opts[1], opts[0]
		orderKey = optionOrderKey(opts)
	}
	r.LastOptionOrder = orderKey
	r.Options = opts
	r.Phase = PhaseVoting
}
func optionOrderKey(options []Option) string {
	ids := make([]string, len(options))
	for i, option := range options {
		ids[i] = option.ID
	}
	return strings.Join(ids, "|")
}
func normalize(s string) string {
	s = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(s), ".!;:"))
	rr := []rune(s)
	if len(rr) > 0 {
		rr[0] = unicode.ToUpper(rr[0])
	}
	return string(rr)
}
func (r *Room) scoreRound() {
	counts := map[string]int{}
	for _, p := range r.Players {
		targets := p.ExactTargets
		if len(targets) == 0 && p.ExactVote != "" && p.ExactVote != "none" {
			targets = []string{p.ExactVote}
		}
		for _, target := range targets {
			counts[target]++
		}
	}
	// Metade dos votos elegíveis já vale a cravada: num empate de 1 a 1,
	// por exemplo, a resposta indicada recebe os cinco pontos.
	eligible := len(r.Order) - 1
	threshold := (eligible + 1) / 2
	exact := map[string]bool{}
	for id, n := range counts {
		exact[id] = n >= threshold
	}
	for _, p := range r.Players {
		if exact[p.ID] {
			p.Score += 5
		} else if p.Vote == "official" {
			p.Score += 2
		}
		for _, v := range r.Players {
			if v.Vote == "player-"+p.ID {
				p.Score++
			}
		}
	}
}
func (r *Room) all(test func(*Player) bool) bool {
	for _, id := range r.Order {
		p := r.Players[id]
		if p != nil && p.Connected && !test(p) {
			return false
		}
	}
	return true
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
func (r *Room) PlayerIDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return append([]string(nil), r.Order...)
}
func (r *Room) touch() { r.Revision++ }
func contains(a []string, s string) bool {
	for _, x := range a {
		if x == s {
			return true
		}
	}
	return false
}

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
		row := map[string]any{"id": p.ID, "name": p.Name, "theme": p.Theme, "host": p.Host, "connected": p.Connected, "ready": p.Ready, "submitted": p.Submitted, "voted": p.Vote != "", "exactVoted": p.ExactVote != ""}
		if r.Phase == PhaseFinal {
			row["score"] = p.Score
		}
		players = append(players, row)
	}
	view := map[string]any{"type": "state", "code": r.Code, "phase": r.Phase, "round": r.Round, "rounds": Rounds, "players": players, "me": map[string]any{"id": id, "host": me.Host, "theme": me.Theme, "submitted": me.Submitted, "voted": me.Vote != "", "exactVoted": me.ExactVote != ""}, "revision": r.Revision}
	if r.Phase == PhaseWriting || r.Phase == PhaseVoting || r.Phase == PhaseRevealAuthors || r.Phase == PhaseReveal {
		view["word"] = r.Current.Word
		view["classes"] = r.Current.Classes
	}
	if r.Phase == PhaseWriting {
		view["deadline"] = r.Deadline.UnixMilli()
		view["answer"] = me.Answer
	}
	if r.Phase == PhaseVoting || r.Phase == PhaseRevealAuthors || r.Phase == PhaseReveal {
		opts := []map[string]any{}
		for _, o := range r.Options {
			x := map[string]any{"id": o.ID, "text": o.Text, "isOwn": o.OwnerID == id}
			if r.Phase == PhaseRevealAuthors && o.OwnerID != "" {
				n := indexOf(r.RevealOrder, o.OwnerID)
				if n >= 0 && n < r.RevealIndex {
					x["revealRank"] = n + 1
					x["latestReveal"] = n == r.RevealIndex-1
				}
			}
			ownerRevealed := r.Phase == PhaseReveal || (r.Phase == PhaseRevealAuthors && o.OwnerID != "" && indexOf(r.RevealOrder, o.OwnerID) < r.RevealIndex)
			if ownerRevealed {
				x["ownerName"] = o.OwnerName
				if r.Phase == PhaseReveal {
					x["kind"] = o.Kind
				}
			}
			if r.Phase == PhaseRevealAuthors || r.Phase == PhaseReveal {
				voters := []string{}
				for _, p := range r.Players {
					if p.Vote == o.ID {
						voters = append(voters, p.Name)
					}
				}
				x["voters"] = voters
				exactVoters := []string{}
				for _, p := range r.Players {
					if o.OwnerID != "" && contains(p.ExactTargets, o.OwnerID) {
						exactVoters = append(exactVoters, p.Name)
					}
				}
				x["exactVoters"] = exactVoters
			}
			opts = append(opts, x)
		}
		view["options"] = opts
	}
	if r.Phase == PhaseRevealAuthors && r.RevealIndex < len(r.RevealOrder) {
		view["revealPlayerId"] = r.RevealOrder[r.RevealIndex]
		view["revealPlayerName"] = r.Players[r.RevealOrder[r.RevealIndex]].Name
		view["revealedCount"] = r.RevealIndex
	}
	if r.Phase == PhaseFinal {
		ranking := append([]map[string]any(nil), players...)
		sort.SliceStable(ranking, func(i, j int) bool { return ranking[i]["score"].(int) > ranking[j]["score"].(int) })
		view["ranking"] = ranking
		if r.FinalRanking != nil {
			view["ranking"] = r.FinalRanking
		}
	}
	return view
}

func indexOf(items []string, wanted string) int {
	for i, item := range items {
		if item == wanted {
			return i
		}
	}
	return len(items)
}
