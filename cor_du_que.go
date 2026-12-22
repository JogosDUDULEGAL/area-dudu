package main

import (
	"encoding/json"
	"fmt"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"math/rand"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type corPlayer struct {
	Color  string    `json:"color"`
	Number int       `json:"number"`
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Score  int       `json:"score"`
	Ready  bool      `json:"ready"`
	Online bool      `json:"online"`
	Token  string    `json:"-"`
	Gone   time.Time `json:"-"`
	Last   int       `json:"-"`
}
type corGuess struct {
	Pass   int    `json:"pass"`
	Player string `json:"player"`
	Cell   int    `json:"cell"`
	Points int    `json:"points"`
}
type corRoom struct {
	MatchID                          string
	Code, Host, Phase                string
	Players                          []*corPlayer
	Conns                            map[string]*websocket.Conn
	Round, Total, Target, Pass, Turn int
	Options                          []int
	Clues                            []string
	Guesses                          []corGuess
	Order                            []string
	Used                             map[string]bool
	Delta                            map[string]int
	Updated                          time.Time
}

var corMu sync.Mutex
var corRooms = map[string]*corRoom{}

var corPastels = []string{"#f0aaa6", "#f5d978", "#a6cfba", "#a5cbe1", "#bbb0df", "#e5b8d3", "#c5dca4", "#e8b68b", "#a8d8d3", "#c9bdac", "#f1b9a5", "#b6c9ef", "#dcc6ef", "#d9df9f", "#e3acc0"}

func (r *corRoom) assignProfile(p *corPlayer) {
	available := []string{}
	usedNumbers := map[int]bool{}
	for _, c := range corPastels {
		used := false
		for _, q := range r.Players {
			if q.Color == c {
				used = true
			}
			usedNumbers[q.Number] = true
		}
		if !used {
			available = append(available, c)
		}
	}
	if len(available) == 0 {
		available = corPastels
	}
	p.Color = available[rand.Intn(len(available))]
	for n := 1; n <= 99; n++ {
		if !usedNumbers[n] {
			p.Number = n
			return
		}
	}
	p.Number = 0
}
func (r *corRoom) hasGuessed(id string) bool {
	for _, g := range r.Guesses {
		if g.Player == id && g.Pass == r.Pass {
			return true
		}
	}
	return false
}
func (r *corRoom) confirmedCount() int {
	n := 0
	for _, p := range r.Players {
		if p.ID != r.giver() && r.hasGuessed(p.ID) {
			n++
		}
	}
	return n
}

func (r *corRoom) player(id string) *corPlayer {
	for _, p := range r.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}
func (r *corRoom) giver() string {
	if len(r.Players) == 0 || r.Round < 1 {
		return ""
	}
	return r.Players[(r.Round-1)%len(r.Players)].ID
}
func (r *corRoom) next() {
	r.Round++
	if r.Round > r.Total {
		r.Phase = "finished"
		return
	}
	r.Phase = "choose"
	r.Target = -1
	r.Options = rand.Perm(480)[:4]
	r.Clues = nil
	r.Guesses = nil
	r.Delta = map[string]int{}
	r.Order = nil
	r.Pass = 0
	r.Turn = 0
	r.player(r.giver()).Last = r.Round
}
func (r *corRoom) queue() {
	r.Order = nil
	g := 0
	for i, p := range r.Players {
		if p.ID == r.giver() {
			g = i
		}
	}
	for n := 1; n < len(r.Players); n++ {
		i := (g + n) % len(r.Players)
		if r.Pass == 2 {
			i = (g + len(r.Players) - n) % len(r.Players)
		}
		r.Order = append(r.Order, r.Players[i].ID)
	}
	r.Turn = 0
	r.Phase = "guess"
}
func corPoints(target, cell int) int {
	dx := target%30 - cell%30
	if dx < 0 {
		dx = -dx
	}
	dy := target/30 - cell/30
	if dy < 0 {
		dy = -dy
	}
	if dy > dx {
		dx = dy
	}
	if dx > 2 {
		return 0
	}
	return 3 - dx
}
func (r *corRoom) score() {
	r.Phase = "result"
	r.Delta = map[string]int{}
	for i, g := range r.Guesses {
		n := corPoints(r.Target, g.Cell)
		r.Guesses[i].Points = n
		r.Delta[g.Player] += n
		if n >= 2 {
			bonus := 1
			if len(r.Players) == 3 {
				bonus = 2
			}
			r.Delta[r.giver()] += bonus
		}
	}
	for _, p := range r.Players {
		p.Score += r.Delta[p.ID]
	}
}
func (r *corRoom) view(id string) map[string]any {
	v := map[string]any{"type": "state", "code": r.Code, "you": id, "host": r.Host, "phase": r.Phase, "players": r.Players, "round": r.Round, "total": r.Total, "clues": r.Clues, "guesses": r.Guesses, "pass": r.Pass, "giver": "", "turn": "", "target": -1, "delta": r.Delta}
	v["matchId"] = r.MatchID
	v["confirmedCount"] = r.confirmedCount()
	v["guessTotal"] = max(0, len(r.Players)-1)
	v["hasGuessed"] = r.hasGuessed(id)
	if r.Phase == "guess" && id != r.giver() {
		visible := []corGuess{}
		for _, g := range r.Guesses {
			if g.Pass != r.Pass || g.Player == id {
				visible = append(visible, g)
			}
		}
		v["guesses"] = visible
	}
	if r.Round > 0 {
		v["giver"] = r.giver()
	}
	if r.Phase == "guess" && r.Turn < len(r.Order) {
		v["turn"] = r.Order[r.Turn]
	}
	if id == r.giver() && r.Round > 0 {
		v["options"] = r.Options
		v["target"] = r.Target
	}
	if r.Phase == "result" || r.Phase == "finished" {
		v["target"] = r.Target
	}
	if r.Phase == "finished" {
		rank := append([]*corPlayer(nil), r.Players...)
		sort.SliceStable(rank, func(i, j int) bool {
			if rank[i].Score == rank[j].Score {
				return rank[i].Last > rank[j].Last
			}
			return rank[i].Score > rank[j].Score
		})
		v["ranking"] = rank
	}
	return v
}
func (r *corRoom) broadcast() {
	r.Updated = time.Now()
	for id, c := range r.Conns {
		_ = writeJSON(c, r.view(id))
	}
}
func (r *corRoom) remove(id string) {
	for i, p := range r.Players {
		if p.ID == id {
			r.Players = append(r.Players[:i], r.Players[i+1:]...)
			break
		}
	}
	delete(r.Conns, id)
	if len(r.Players) == 0 {
		return
	}
	if r.Host == id {
		r.Host = r.Players[0].ID
	}
	if r.Phase != "lobby" {
		r.Phase = "lobby"
		r.Round = 0
		for _, p := range r.Players {
			p.Ready = false
			p.Score = 0
		}
	}
}

var corCoords = regexp.MustCompile(`(?i)^[A-P]\d+$`)

func (r *corRoom) action(id, action string, data json.RawMessage) error {
	var d struct {
		Cell   int
		Text   string
		Target string
		Number string
	}
	_ = json.Unmarshal(data, &d)
	p := r.player(id)
	if p == nil {
		return fmt.Errorf("Entre novamente na sala")
	}
	switch action {
	case "number":
		if r.Phase != "lobby" {
			return fmt.Errorf("Escolha seu número antes da partida começar")
		}
		if !regexp.MustCompile(`^\d{1,2}$`).MatchString(d.Number) {
			return fmt.Errorf("Escolha um número de 0 a 99, sem letras ou vírgulas")
		}
		n, _ := strconv.Atoi(d.Number)
		for _, other := range r.Players {
			if other.ID != id && other.Number == n {
				return fmt.Errorf("Esse número já foi escolhido. Que tal outro?")
			}
		}
		p.Number = n
	case "start":
		if id != r.Host || r.Phase != "lobby" {
			return fmt.Errorf("Aguarde o anfitrião")
		}
		if len(r.Players) < 3 {
			return fmt.Errorf("São necessários pelo menos 3 jogadores")
		}
		if len(r.Players) > 15 {
			return fmt.Errorf("Para começar, a sala pode ter até 15 jogadores")
		}
		r.Phase = "rules"
		r.MatchID = uuid.NewString()
		seenColors := map[string]bool{}
		duplicate := false
		for _, p := range r.Players {
			if seenColors[p.Color] || p.Color == "" {
				duplicate = true
			}
			seenColors[p.Color] = true
		}
		if duplicate {
			order := rand.Perm(len(corPastels))
			for i, p := range r.Players {
				p.Color = corPastels[order[i]]
			}
		}
		r.Used = map[string]bool{}
		r.Round = 0
		r.Total = len(r.Players)
		if len(r.Players) <= 6 {
			r.Total *= 2
		}
		for _, q := range r.Players {
			q.Ready = false
			q.Score = 0
			q.Last = 0
		}
	case "ready":
		if r.Phase != "rules" {
			return nil
		}
		p.Ready = !p.Ready
		all := true
		for _, q := range r.Players {
			all = all && q.Ready
		}
		if all {
			r.next()
		}
	case "choose":
		if r.Phase != "choose" || id != r.giver() {
			return fmt.Errorf("Aguarde sua vez")
		}
		ok := false
		for _, c := range r.Options {
			ok = ok || d.Cell == c
		}
		if !ok {
			return fmt.Errorf("Escolha uma das quatro cores")
		}
		r.Target = d.Cell
		r.Pass = 1
		r.Phase = "clue"
	case "clue":
		if r.Phase != "clue" || id != r.giver() {
			return fmt.Errorf("Aguarde a dica")
		}
		text := strings.TrimSpace(d.Text)
		words := strings.Fields(text)
		if len(words) < 1 || len(words) > r.Pass || len([]rune(text)) > 60 {
			return fmt.Errorf("Use de 1 a %d palavra(s)", r.Pass)
		}
		common := map[string]bool{"azul": true, "verde": true, "vermelho": true, "amarelo": true, "rosa": true, "roxo": true, "laranja": true, "preto": true, "branco": true, "cinza": true, "marrom": true}
		for _, w := range words {
			if common[strings.ToLower(w)] || corCoords.MatchString(w) || strings.ContainsAny(w, "0123456789") {
				return fmt.Errorf("Não use cores básicas, números ou coordenadas")
			}
		}
		key := strings.ToLower(strings.Join(words, " "))
		if r.Used[key] {
			return fmt.Errorf("Essa dica já foi usada nesta partida")
		}
		r.Used[key] = true
		r.Clues = append(r.Clues, text)
		r.queue()
	case "pass":
		if r.Phase != "clue" || r.Pass != 2 || id != r.giver() {
			return fmt.Errorf("Não é hora de passar")
		}
		r.score()
	case "guess":
		if r.Phase != "guess" || id == r.giver() || r.hasGuessed(id) {
			return fmt.Errorf("Seu palpite desta etapa já foi confirmado ou você é o guia")
		}
		if d.Cell < 0 || d.Cell >= 480 {
			return fmt.Errorf("Cor inválida")
		}
		for _, g := range r.Guesses {
			if g.Player == id && g.Cell == d.Cell {
				return fmt.Errorf("Tente uma nova cor no segundo palpite")
			}
		}
		r.Guesses = append(r.Guesses, corGuess{Player: id, Cell: d.Cell, Pass: r.Pass})
		r.Turn++
		if r.confirmedCount() >= len(r.Players)-1 {
			if r.Pass == 1 {
				r.Pass = 2
				r.Phase = "clue"
			} else {
				r.score()
			}
		}
	case "next":
		if r.Phase != "result" || id != r.Host {
			return fmt.Errorf("Aguarde o anfitrião")
		}
		r.next()
	case "again":
		if r.Phase == "finished" && id == r.Host {
			r.Phase = "lobby"
			r.Round = 0
			for _, q := range r.Players {
				q.Score = 0
				q.Ready = false
			}
		}
	case "kick":
		if id == r.Host && d.Target != id {
			c := r.Conns[d.Target]
			r.remove(d.Target)
			if c != nil {
				_ = writeJSON(c, map[string]string{"type": "left"})
				_ = c.Close()
			}
		}
	}
	return nil
}
func handleCorWS(w http.ResponseWriter, req *http.Request) {
	c, e := upgrader.Upgrade(w, req, nil)
	if e != nil {
		return
	}
	c.SetReadLimit(4096)
	var r *corRoom
	id := ""
	defer func() {
		c.Close()
		corMu.Lock()
		defer corMu.Unlock()
		if r != nil && id != "" && r.Conns[id] == c {
			delete(r.Conns, id)
			if p := r.player(id); p != nil {
				p.Online = false
				p.Gone = time.Now()
			}
			r.broadcast()
		}
	}()
	for {
		var m WSMessage
		if c.ReadJSON(&m) != nil {
			return
		}
		corMu.Lock()
		if m.Type == "ping" {
			_ = writeJSON(c, map[string]string{"type": "pong"})
			corMu.Unlock()
			continue
		}
		if m.Type == "join" && id == "" {
			var d struct {
				Name, Code, Token string
				Create            bool
			}
			_ = json.Unmarshal(m.Data, &d)
			d.Code = strings.ToUpper(strings.TrimSpace(d.Code))
			if d.Create && d.Token == "" {
				code := generateCode()
				for corRooms[code] != nil {
					code = generateCode()
				}
				r = &corRoom{Code: code, Phase: "lobby", Conns: map[string]*websocket.Conn{}, Target: -1}
				corRooms[code] = r
			} else {
				r = corRooms[d.Code]
			}
			err := ""
			if r == nil {
				err = "Sala não encontrada"
			} else if d.Token != "" {
				for _, p := range r.Players {
					if p.Token == d.Token {
						id = p.ID
						p.Online = true
						break
					}
				}
				if id == "" {
					err = "Sessão expirada"
				}
			} else if r.Phase != "lobby" {
				err = "A partida já começou"
			} else if strings.TrimSpace(d.Name) == "" || len([]rune(d.Name)) > 20 {
				err = "Use um nome de 1 a 20 caracteres"
			} else {
				id = uuid.NewString()
				d.Token = uuid.NewString()
				p := &corPlayer{ID: id, Name: strings.TrimSpace(d.Name), Token: d.Token, Online: true}
				r.assignProfile(p)
				r.Players = append(r.Players, p)
				if r.Host == "" {
					r.Host = id
				}
			}
			if err != "" {
				_ = writeJSON(c, map[string]string{"error": err})
				corMu.Unlock()
				continue
			}
			if old := r.Conns[id]; old != nil && old != c {
				old.Close()
			}
			r.Conns[id] = c
			_ = writeJSON(c, map[string]string{"type": "joined", "code": r.Code, "token": d.Token})
			r.broadcast()
			corMu.Unlock()
			continue
		}
		if r == nil || id == "" || r.Conns[id] != c {
			corMu.Unlock()
			continue
		}
		if m.Type == "leave" {
			r.remove(id)
			_ = writeJSON(c, map[string]string{"type": "left"})
			r.broadcast()
			corMu.Unlock()
			return
		}
		if e := r.action(id, m.Type, m.Data); e != nil {
			_ = writeJSON(c, map[string]string{"error": e.Error()})
		}
		r.broadcast()
		corMu.Unlock()
	}
}
func runCorTicker() {
	t := time.NewTicker(5 * time.Second)
	for now := range t.C {
		corMu.Lock()
		for code, r := range corRooms {
			for _, p := range append([]*corPlayer(nil), r.Players...) {
				if !p.Online && now.Sub(p.Gone) > 90*time.Second {
					r.remove(p.ID)
					r.broadcast()
				}
			}
			if len(r.Players) == 0 || now.Sub(r.Updated) > 6*time.Hour {
				delete(corRooms, code)
			}
		}
		corMu.Unlock()
	}
}
