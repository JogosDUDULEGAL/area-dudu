package dusenhe

import (
	"bytes"
	_ "embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"image"
	_ "image/png"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"
)

//go:embed characters.json
var catalogJSON []byte

type Character struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Categories  []string `json:"categories"`
	Image       string   `json:"image"`
	Source      string   `json:"source"`
	ImageSource string   `json:"imageSource"`
}

var Catalog []Character

func init() {
	if err := json.Unmarshal(catalogJSON, &Catalog); err != nil {
		panic(err)
	}
}

var Categories = []string{"Todos", "Disney", "Pixar", "Animes", "Desenhos", "Filmes"}

const DrawingTime = 180 * time.Second

type Player struct {
	ID             string    `json:"id"`
	Name           string    `json:"name"`
	Connected      bool      `json:"connected"`
	Ready          bool      `json:"ready"`
	Swap           bool      `json:"swap"`
	Token          string    `json:"-"`
	Draft          string    `json:"-"`
	Revision       int       `json:"-"`
	DisconnectedAt time.Time `json:"-"`
}
type Artwork struct {
	Author    string         `json:"author"`
	Image     string         `json:"image"`
	Ratings   map[string]int `json:"-"`
	Character string         `json:"-"`
}
type Score struct {
	ID         string    `json:"id"`
	Name       string    `json:"name"`
	Average    float64   `json:"average"`
	Rounds     []float64 `json:"rounds"`
	Drawings   []string  `json:"drawings"`
	Characters []string  `json:"characters"`
}
type View struct {
	Type          string     `json:"type"`
	Code          string     `json:"code"`
	You           string     `json:"you"`
	Host          string     `json:"host"`
	Phase         string     `json:"phase"`
	Players       []Player   `json:"players"`
	Categories    []string   `json:"categories"`
	Round         int        `json:"round"`
	Deadline      int64      `json:"deadline"`
	Now           int64      `json:"now"`
	CharacterName string     `json:"characterName"`
	Version       int        `json:"version"`
	Reference     *Character `json:"reference,omitempty"`
	Draft         string     `json:"draft,omitempty"`
	DraftRevision int        `json:"draftRevision,omitempty"`
	Artwork       *Artwork   `json:"artwork,omitempty"`
	ArtIndex      int        `json:"artIndex"`
	ArtCount      int        `json:"artCount"`
	Voted         bool       `json:"voted"`
	VoteCount     int        `json:"voteCount"`
	VoteTotal     int        `json:"voteTotal"`
	Scores        []Score    `json:"scores,omitempty"`
}
type Room struct {
	Mu                sync.Mutex
	Code, Host, Phase string
	Players           []*Player
	Categories        []string
	Round, Version    int
	Deadline          time.Time
	Character         Character
	Used              map[string]bool
	Artworks          [][]*Artwork
	ArtIndex          int
	LastActivity      time.Time
}

func NewRoom(code string) *Room {
	return &Room{Code: code, Phase: "lobby", Categories: []string{"Todos"}, Used: map[string]bool{}, LastActivity: time.Now()}
}
func (r *Room) Player(id string) *Player {
	for _, p := range r.Players {
		if p.ID == id {
			return p
		}
	}
	return nil
}
func (r *Room) Join(id, name, token string) error {
	if r.Phase != "lobby" {
		return errors.New("A partida já começou")
	}

	name = strings.TrimSpace(name)
	if name == "" || len([]rune(name)) > 20 {
		return errors.New("Use um nome de 1 a 20 caracteres")
	}
	r.Players = append(r.Players, &Player{ID: id, Name: name, Token: token, Connected: true})
	if r.Host == "" {
		r.Host = id
	}
	r.LastActivity = time.Now()
	return nil
}
func (r *Room) SetCategories(id string, cats []string) error {
	if id != r.Host || r.Phase != "lobby" {
		return errors.New("Só o anfitrião escolhe as categorias na sala")
	}
	valid := []string{}
	seen := map[string]bool{}
	for _, c := range cats {
		for _, allowed := range Categories {
			if c == allowed && !seen[c] {
				valid = append(valid, c)
				seen[c] = true
			}
		}
	}
	if len(valid) == 0 {
		return errors.New("Escolha pelo menos uma categoria")
	}
	if seen["Todos"] {
		valid = []string{"Todos"}
	}
	r.Categories = valid
	return nil
}
func (r *Room) Start(id string) error {
	if id != r.Host || r.Phase != "lobby" {
		return errors.New("Aguarde o anfitrião iniciar")
	}
	if len(r.Players) < 2 {
		return errors.New("Chame pelo menos mais um artista")
	}
	r.Phase = "rules"
	for _, p := range r.Players {
		p.Ready = false
	}
	return nil
}
func (r *Room) availableCharacters() []Character {
	pool := []Character{}
	for _, c := range Catalog {
		if r.Used[c.ID] {
			continue
		}
		match := false
		for _, selected := range r.Categories {
			if selected == "Todos" {
				match = true
			}
			for _, cat := range c.Categories {
				if selected == cat {
					match = true
				}
			}
		}
		if match {
			pool = append(pool, c)
		}
	}
	return pool
}
func (r *Room) choose() bool {
	pool := r.availableCharacters()
	if len(pool) == 0 {
		return false
	}
	r.Character = pool[rand.Intn(len(pool))]
	r.Used[r.Character.ID] = true
	r.Version++
	for _, p := range r.Players {
		p.Ready = false
		p.Swap = false
		p.Draft = ""
		p.Revision = 0
	}
	r.Deadline = time.Now().Add(DrawingTime)
	return true
}
func (r *Room) newRound() {
	r.Round++
	r.Phase = "drawing"
	if !r.choose() {
		r.Phase = "finished"
	}
}
func (r *Room) Ready(id string, ready bool) error {
	p := r.Player(id)
	if p == nil {
		return errors.New("Artista não encontrado")
	}
	if r.Phase != "rules" && r.Phase != "drawing" {
		return errors.New("Não é hora de dar pronto")
	}
	p.Ready = ready
	all := true
	for _, q := range r.Players {
		if !q.Ready {
			all = false
		}
	}
	if all {
		if r.Phase == "rules" {
			r.newRound()
		} else {
			r.reveal()
		}
	}
	return nil
}
func (r *Room) Swap(id string) error {
	p := r.Player(id)
	if p == nil || r.Phase != "drawing" {
		return errors.New("Não é hora de trocar")
	}
	p.Swap = !p.Swap
	n := 0
	for _, q := range r.Players {
		if q.Swap {
			n++
		}
	}
	if n > len(r.Players)/2 {
		// Keep one unseen character for each remaining round, even after many exchanges.
		if len(r.availableCharacters()) <= 3-r.Round || !r.choose() {
			for _, q := range r.Players {
				q.Swap = false
			}
			return errors.New("As trocas desta categoria acabaram. Continue este desenho; os próximos personagens estão reservados para as outras rodadas")
		}
	}
	return nil
}
func (r *Room) Draft(id string, version, revision int, data string) error {
	p := r.Player(id)
	if p == nil || r.Phase != "drawing" || version != r.Version {
		return nil
	}
	if revision <= p.Revision {
		return nil
	}
	if len(data) > 900000 || !strings.HasPrefix(data, "data:image/png;base64,") {
		return errors.New("O desenho excedeu o limite. Desfaça o último traço e tente novamente")
	}
	b, e := base64.StdEncoding.DecodeString(strings.TrimPrefix(data, "data:image/png;base64,"))
	if e != nil {
		return errors.New("Desenho inválido")
	}
	cfg, format, e := image.DecodeConfig(bytes.NewReader(b))
	if e != nil || format != "png" || cfg.Width != 1000 || (cfg.Height != 700 && cfg.Height != 1100) {
		return errors.New("Formato de desenho inválido")
	}
	p.Draft = data
	p.Revision = revision
	return nil
}
func (r *Room) reveal() {
	r.Phase = "reveal"
	r.Deadline = time.Now().Add(5 * time.Second)
	arts := []*Artwork{}
	for _, p := range r.Players {
		arts = append(arts, &Artwork{Author: p.ID, Image: p.Draft, Ratings: map[string]int{}, Character: r.Character.Name})
	}
	rand.Shuffle(len(arts), func(i, j int) { arts[i], arts[j] = arts[j], arts[i] })
	r.Artworks = append(r.Artworks, arts)
	r.ArtIndex = 0
}
func (r *Room) current() *Artwork {
	if r.Round < 1 || r.Round > len(r.Artworks) || r.ArtIndex >= len(r.Artworks[r.Round-1]) {
		return nil
	}
	return r.Artworks[r.Round-1][r.ArtIndex]
}
func (r *Room) votesComplete() bool {
	a := r.current()
	if a == nil {
		return true
	}
	for _, p := range r.Players {
		if p.ID != a.Author {
			if _, ok := a.Ratings[p.ID]; !ok {
				return false
			}
		}
	}
	return true
}
func (r *Room) nextArtwork() {
	r.ArtIndex++
	if r.ArtIndex >= len(r.Artworks[r.Round-1]) {
		if r.Round == 3 {
			r.Phase = "finished"
			r.Deadline = time.Time{}
		} else {
			r.newRound()
		}
	}
}
func (r *Room) Rate(id string, version, index, stars int) error {
	if r.Phase != "rating" || version != r.Version || index != r.ArtIndex {
		return errors.New("Essa avaliação já terminou")
	}
	a := r.current()
	if r.Player(id) == nil || a == nil || a.Author == id {
		return errors.New("Você não pode avaliar a própria arte")
	}
	if stars < 1 || stars > 5 {
		return errors.New("A nota deve ser de 1 a 5")
	}
	if _, ok := a.Ratings[id]; ok {
		return errors.New("Sua avaliação já foi enviada")
	}
	a.Ratings[id] = stars
	if r.votesComplete() {
		r.nextArtwork()
	}
	return nil
}
func (r *Room) Tick(now time.Time) bool {
	if (r.Phase == "drawing" || r.Phase == "reveal") && !now.Before(r.Deadline) {
		if r.Phase == "drawing" {
			r.reveal()
		} else {
			r.Phase = "rating"
			r.Deadline = time.Time{}
			if r.votesComplete() {
				r.nextArtwork()
			}
		}
		return true
	}
	return false
}
func (r *Room) Remove(id string) {
	idx := -1
	for i, p := range r.Players {
		if p.ID == id {
			idx = i
		}
	}
	if idx < 0 {
		return
	}
	r.Players = append(r.Players[:idx], r.Players[idx+1:]...)
	if r.Host == id {
		r.Host = ""
		if len(r.Players) > 0 {
			r.Host = r.Players[0].ID
		}
	}
	if len(r.Players) < 2 && r.Phase != "lobby" && r.Phase != "finished" {
		r.Phase = "lobby"
		r.Round = 0
		r.Artworks = nil
		r.Used = map[string]bool{}
		for _, p := range r.Players {
			p.Ready = false
			p.Swap = false
		}
		return
	}
	if r.Phase == "rating" && r.votesComplete() {
		r.nextArtwork()
	}
	if r.Phase == "rules" || r.Phase == "drawing" {
		all := true
		for _, p := range r.Players {
			if !p.Ready {
				all = false
			}
		}
		if all && len(r.Players) > 1 {
			if r.Phase == "rules" {
				r.newRound()
			} else {
				r.reveal()
			}
		}
	}
}
func (r *Room) View(id string) View {
	v := View{Type: "state", Code: r.Code, You: id, Host: r.Host, Phase: r.Phase, Categories: r.Categories, Round: r.Round, Version: r.Version, Now: time.Now().UnixMilli(), ArtIndex: r.ArtIndex}
	if !r.Deadline.IsZero() {
		v.Deadline = r.Deadline.UnixMilli()
	}
	for _, p := range r.Players {
		v.Players = append(v.Players, *p)
	}
	if r.Phase == "drawing" {
		v.CharacterName = r.Character.Name
		if p := r.Player(id); p != nil {
			v.Draft = p.Draft
			v.DraftRevision = p.Revision
		}
	}
	if r.Phase == "reveal" || r.Phase == "rating" {
		c := r.Character
		v.Reference = &c
		v.CharacterName = c.Name
	}
	if r.Phase == "rating" {
		if a := r.current(); a != nil {
			copy := *a
			v.Artwork = &copy
			_, v.Voted = a.Ratings[id]
			for _, p := range r.Players {
				if p.ID != a.Author {
					v.VoteTotal++
					if _, ok := a.Ratings[p.ID]; ok {
						v.VoteCount++
					}
				}
			}
		}
		v.ArtCount = len(r.Artworks[r.Round-1])
	}
	if r.Phase == "finished" {
		for _, p := range r.Players {
			s := Score{ID: p.ID, Name: p.Name}
			for _, arts := range r.Artworks {
				for _, a := range arts {
					if a.Author == p.ID {
						sum := 0
						for _, rating := range a.Ratings {
							sum += rating
						}
						avg := 0.0
						if len(a.Ratings) > 0 {
							avg = float64(sum) / float64(len(a.Ratings))
						}
						s.Rounds = append(s.Rounds, avg)
						s.Drawings = append(s.Drawings, a.Image)
						s.Characters = append(s.Characters, a.Character)
						s.Average += avg
					}
				}
			}
			if len(s.Rounds) > 0 {
				s.Average /= float64(len(s.Rounds))
			}
			v.Scores = append(v.Scores, s)
		}
		sort.SliceStable(v.Scores, func(i, j int) bool { return v.Scores[i].Average > v.Scores[j].Average })
	}
	return v
}
