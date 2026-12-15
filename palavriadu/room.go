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
	PhaseLobby   Phase = "lobby"
	PhaseRules   Phase = "rules"
	PhaseWriting Phase = "writing"
	PhaseVoting  Phase = "voting"
	PhaseReveal  Phase = "reveal"
	PhaseFinal   Phase = "final"
)

var Themes = []string{"rosa", "vermelho", "verde", "roxo", "amarelo", "azul"}

type Word struct {
	Word       string   `json:"word"`
	Classes    []string `json:"classes"`
	Definition string   `json:"definition"`
}
type Player struct {
	ID, SessionToken, Name, Theme, Answer, Vote, ExactVote string
	Host, Connected, Ready, Submitted, Continued           bool
	Score                                                  int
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
}

//go:embed words.json
var wordsJSON []byte
var wordPool = loadWords()

func loadWords() []Word {
	var w []Word
	if json.Unmarshal(wordsJSON, &w) != nil || len(w) != 500 {
		panic("palavriadu: words.json precisa ter 500 palavras")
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
		r.Phase = PhaseReveal
	}
	r.touch()
	return true
}
func (r *Room) ExactVote(id, target string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if r.Phase != PhaseReveal || p == nil || p.ExactVote != "" || target == id {
		return false
	}
	if target != "none" && r.Players[target] == nil {
		return false
	}
	p.ExactVote = target
	if r.all(func(p *Player) bool { return p.ExactVote != "" }) {
		r.scoreRound()
	}
	r.touch()
	return true
}
func (r *Room) Continue(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if r.Phase != PhaseReveal || p == nil || p.ExactVote == "" || p.Continued {
		return false
	}
	p.Continued = true
	if r.all(func(p *Player) bool { return p.Continued }) {
		if r.Round >= Rounds {
			r.Phase = PhaseFinal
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
	if r.Phase != PhaseWriting || now.Before(r.Deadline) {
		return false
	}
	for _, p := range r.Players {
		if !p.Submitted {
			p.Answer = "Não consegui definir a palavra"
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
	r.Phase = PhaseWriting
	r.Deadline = now.Add(WritingDuration)
	for _, p := range r.Players {
		p.Answer = ""
		p.Vote = ""
		p.ExactVote = ""
		p.Submitted = false
		p.Continued = false
	}
}
func (r *Room) buildOptions() {
	wrong := r.Deck[(r.DeckIndex+137)%len(r.Deck)]
	correct := style(r.Current.Definition, r.Current.Word, r.Round)
	falseText := style(wrong.Definition, r.Current.Word, r.Round+3)
	opts := []Option{{ID: "official", Text: correct, Kind: "correct"}, {ID: "decoy", Text: falseText, Kind: "wrong"}}
	for _, id := range r.Order {
		p := r.Players[id]
		opts = append(opts, Option{ID: "player-" + id, Text: normalize(p.Answer), OwnerID: id, OwnerName: p.Name, Kind: "player"})
	}
	rand.Shuffle(len(opts), func(i, j int) { opts[i], opts[j] = opts[j], opts[i] })
	r.Options = opts
	r.Phase = PhaseVoting
}
func style(base, word string, n int) string {
	base = normalize(base)
	switch n % 6 {
	case 0:
		return base
	case 1:
		return normalize("É " + lowerFirst(base))
	case 2:
		return normalize("A palavra " + word + " significa " + lowerFirst(base))
	case 3:
		return normalize("Em poucas palavras, " + lowerFirst(base))
	case 4:
		return normalize("Nome dado a " + lowerFirst(base))
	default:
		return normalize("Diz respeito a " + lowerFirst(base))
	}
}
func normalize(s string) string {
	s = strings.TrimSpace(strings.TrimRight(strings.TrimSpace(s), ".!;:"))
	rr := []rune(s)
	if len(rr) > 0 {
		rr[0] = unicode.ToUpper(rr[0])
	}
	return string(rr)
}
func lowerFirst(s string) string {
	rr := []rune(s)
	if len(rr) > 0 {
		rr[0] = unicode.ToLower(rr[0])
	}
	return string(rr)
}
func (r *Room) scoreRound() {
	counts := map[string]int{}
	for _, p := range r.Players {
		if p.ExactVote != "none" {
			counts[p.ExactVote]++
		}
	}
	threshold := (len(r.Order)-1)/2 + 1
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
		row := map[string]any{"id": p.ID, "name": p.Name, "theme": p.Theme, "host": p.Host, "connected": p.Connected, "ready": p.Ready, "submitted": p.Submitted, "voted": p.Vote != "", "exactVoted": p.ExactVote != "", "continued": p.Continued}
		if r.Phase == PhaseFinal {
			row["score"] = p.Score
		}
		players = append(players, row)
	}
	view := map[string]any{"type": "state", "code": r.Code, "phase": r.Phase, "round": r.Round, "rounds": Rounds, "players": players, "me": map[string]any{"id": id, "host": me.Host, "theme": me.Theme, "submitted": me.Submitted, "voted": me.Vote != "", "exactVoted": me.ExactVote != "", "continued": me.Continued}, "revision": r.Revision}
	if r.Phase == PhaseWriting || r.Phase == PhaseVoting || r.Phase == PhaseReveal {
		view["word"] = r.Current.Word
		view["classes"] = r.Current.Classes
	}
	if r.Phase == PhaseWriting {
		view["deadline"] = r.Deadline.UnixMilli()
	}
	if r.Phase == PhaseVoting || r.Phase == PhaseReveal {
		opts := []map[string]any{}
		for _, o := range r.Options {
			x := map[string]any{"id": o.ID, "text": o.Text, "isOwn": o.OwnerID == id}
			if r.Phase == PhaseReveal {
				x["ownerName"] = o.OwnerName
				x["kind"] = o.Kind
				voters := []string{}
				for _, p := range r.Players {
					if p.Vote == o.ID {
						voters = append(voters, p.Name)
					}
				}
				x["voters"] = voters
			}
			opts = append(opts, x)
		}
		view["options"] = opts
	}
	if r.Phase == PhaseFinal {
		ranking := append([]map[string]any(nil), players...)
		sort.SliceStable(ranking, func(i, j int) bool { return ranking[i]["score"].(int) > ranking[j]["score"].(int) })
		view["ranking"] = ranking
	}
	return view
}
