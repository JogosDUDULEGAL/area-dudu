package escaladu

import (
	"crypto/subtle"
	_ "embed"
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"sync"
	"time"
)

const (
	MaxPlayers      = 30
	OffersPerPlayer = 7
	StartingBudget  = 100
	AuctionDuration = 10 * time.Second
	MatchDuration   = 40 * time.Second
)

type Phase string

const (
	PhaseLobby   Phase = "lobby"
	PhaseAuction Phase = "auction"
	PhaseTactics Phase = "tactics"
	PhaseLeague  Phase = "league"
	PhaseFinal   Phase = "final"
)

type Formation struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Slots []string `json:"slots"`
}

var Formations = []Formation{
	{ID: "1-1-2", Name: "1-1-2", Slots: []string{"GOL", "DEF", "MC", "ATA", "ATA"}},
	{ID: "1-2-1", Name: "1-2-1", Slots: []string{"GOL", "DEF", "MC", "MC", "ATA"}},
	{ID: "2-0-2", Name: "2-0-2", Slots: []string{"GOL", "DEF", "DEF", "ATA", "ATA"}},
	{ID: "1-3", Name: "1-3", Slots: []string{"GOL", "DEF", "ATA", "ATA", "ATA"}},
	{ID: "2-1-1", Name: "2-1-1", Slots: []string{"GOL", "DEF", "DEF", "MC", "ATA"}},
	{ID: "3-1", Name: "3-1", Slots: []string{"GOL", "DEF", "DEF", "DEF", "ATA"}},
}

type Representative struct {
	ID, Name, Kind, Emoji string
	Fill, Stroke          string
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
	Overall  int      `json:"overall"`
	Photo    string   `json:"photo,omitempty"`
}

type SquadPlayer struct {
	Footballer
	Slot  string `json:"slot"`
	Price int    `json:"price"`
}

type Player struct {
	Tactics                                               Tactics
	PendingID                                             string
	Departed                                              bool
	Lineup                                                [5]string
	ID, SessionToken, Name, FormationID, RepresentativeID string
	Host, Connected, Ready                                bool
	Budget                                                int
	Squad                                                 []SquadPlayer
}

type MatchEvent struct {
	TeamID string `json:"teamId,omitempty"`
	Second int    `json:"second"`
	Minute int    `json:"minute"`
	Kind   string `json:"kind"`
	Text   string `json:"text"`
}

type Fixture struct {
	Penalty              *Penalty
	PenaltyTick          int
	PenaltySide          int
	LastUpdate           time.Time
	ForceDraw            bool
	UpsetWinnerID        string
	ShootoutHistory      [2][]bool
	Tick                 int
	RNG                  *rand.Rand
	Sides                [2]*MatchSide
	LastChange           [2][2]int
	WinnerID             string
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
	HideOveralls bool
	mu           sync.RWMutex

	Code, PhaseMessage string
	Phase              Phase
	Players            map[string]*Player
	Order              []string
	Revision           int

	AuctionPool       []Footballer
	AuctionIndex      int
	CurrentAuction    Footballer
	HighBidder        string
	HighBid           int
	AuctionDeadline   time.Time
	Sold              map[string]bool
	Passed            map[string]bool
	PlacementDeadline time.Time

	Rounds         [][]*Fixture
	CurrentRound   int
	FixtureReady   map[string]map[string]bool
	FinalFixture   *Fixture
	ChampionID     string
	LeagueLimit    int
	CupSize        int
	CupRounds      [][]*Fixture
	CupRound       int
	BracketVersion int
	NoBuyer        bool
	Catalog        []Footballer
	TemplateID     string
	BracketReadyAt time.Time
}

//go:embed players.json
var playersJSON []byte
var footballers = loadFootballers()

func loadFootballers() []Footballer {
	var players []Footballer
	if json.Unmarshal([]byte(strings.TrimPrefix(string(playersJSON), "\ufeff")), &players) != nil || len(players) != 240 {
		panic("escaladu: players.json precisa conter 240 jogadores")
	}
	return players
}

func NewRoom(code string) *Room {
	return &Room{Code: code, Phase: PhaseLobby, Players: map[string]*Player{}, Sold: map[string]bool{}, FixtureReady: map[string]map[string]bool{}, CupSize: 2}
}

func (r *Room) AddPlayer(id, name string, host bool) (*Player, string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseLobby {
		return nil, "partida_em_andamento"
	}
	if len(r.Order) >= r.maxPlayers() {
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
	p := &Player{ID: id, Name: name, Host: host || len(r.Order) == 0, Connected: true, Budget: StartingBudget, Tactics: DefaultTactics()}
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
	for _, other := range r.Players {
		if other.ID != id && other.RepresentativeID == representativeID {
			return false
		}
	}
	p.FormationID, p.RepresentativeID = formationID, representativeID
	r.touch()
	return true
}

func (r *Room) Bid(id string, increment int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if increment != 1 && increment != 5 && increment != 10 && increment != -1 {
		return false
	}
	if r.Phase != PhaseAuction || p == nil || p.Departed || r.HighBidder == id || r.pendingPlacement() || time.Now().After(r.AuctionDeadline) || !r.canFit(p, r.CurrentAuction) || !r.purchaseSafe(p, r.CurrentAuction) {
		return false
	}
	var bid int
	if increment < 0 {
		bid = r.bidLimit(p)
	} else {
		bid = r.HighBid + increment
	}
	if bid <= r.HighBid || bid > r.bidLimit(p) || bid < 1 {
		return false
	}
	r.HighBid, r.HighBidder = bid, id
	delete(r.Passed, id)
	if time.Until(r.AuctionDeadline) <= 5*time.Second {
		r.AuctionDeadline = r.AuctionDeadline.Add(time.Second)
	}
	r.autoResolveAuction(time.Now())
	r.touch()
	return true
}

func (r *Room) ReadyMatch(id string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseLeague || r.Players[id] == nil || !validLineup(r.Players[id]) || now.Before(r.BracketReadyAt) {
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

func (r *Room) beginAuction(now time.Time) {
	r.Passed = map[string]bool{}
	r.CurrentAuction = r.AuctionPool[r.AuctionIndex]
	r.HighBid, r.HighBidder = 0, ""
	r.AuctionDeadline = now.Add(AuctionDuration)
	r.NoBuyer = false
	if !r.anyEligible() {
		r.NoBuyer = true
		r.AuctionDeadline = now.Add(1500 * time.Millisecond)
		r.PhaseMessage = "Ninguém pode comprá-lo"
	} else if r.PhaseMessage == "Ninguém pode comprá-lo" {
		r.PhaseMessage = "Lances abertos"
	}
}

// Passar antecipa a resolução sem apagar uma proposta já registrada.
func (r *Room) Pass(id string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.Phase != PhaseAuction || r.Players[id] == nil || r.pendingPlacement() {
		return false
	}
	r.Passed[id] = true
	r.autoResolveAuction(now)
	r.touch()
	return true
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
			if h == nil || a == nil {
				continue
			}
			h.Played++
			a.Played++
			h.GF += f.HomeGoals
			h.GA += f.AwayGoals
			a.GF += f.AwayGoals
			a.GA += f.HomeGoals
			if f.WinnerID == f.HomeID || (f.WinnerID == "" && f.HomeGoals > f.AwayGoals) {
				h.Won++
				a.Lost++
				h.Points += 3
			} else if f.WinnerID == f.AwayID || (f.WinnerID == "" && f.HomeGoals < f.AwayGoals) {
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
	for _, id := range r.Order {
		result = append(result, *rows[id])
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

func (r *Room) activeFixtures() []*Fixture {
	if len(r.CupRounds) > 0 {
		return r.CupRounds[r.CupRound]
	}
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
	if r.Phase != PhaseLobby {
		p := r.Players[id]
		if p == nil {
			return
		}
		p.Departed = true
		p.Connected = false
		p.Host = false
		p.SessionToken = ""
		p.Ready = true
		if was {
			for _, pid := range r.Order {
				if !r.Players[pid].Departed {
					r.Players[pid].Host = true
					break
				}
			}
		}
		return
	}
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
	if r.CupSize > len(r.Order) {
		r.CupSize = 2
	}
	if r.LeagueLimit > len(r.Order)-1 {
		r.LeagueLimit = 0
	}
}
func (r *Room) touch() { r.Revision++ }

func (r *Room) ViewForPlayer(id string) map[string]any {
	r.mu.Lock()
	defer r.mu.Unlock()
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
		row["lineup"], row["pendingId"], row["tactics"], row["ready"] = p.Lineup, p.PendingID, p.Tactics, p.Ready
		if rep != nil {
			row["representativeName"], row["representativeEmoji"] = rep.Name, rep.Emoji
			row["fill"], row["stroke"] = rep.Fill, rep.Stroke
		}
		if formation != nil {
			row["formationName"], row["formationSlots"] = formation.Name, formation.Slots
		}
		players = append(players, row)
	}
	view := map[string]any{"type": "state", "code": r.Code, "phase": r.Phase, "players": players, "me": map[string]any{"id": id, "host": me.Host, "budget": me.Budget}, "revision": r.Revision, "maxPlayers": MaxPlayers, "formations": Formations, "representatives": Representatives, "message": r.PhaseMessage}
	view["maxPlayers"], view["leagueLimit"], view["cupSize"], view["bracketVersion"], view["templateId"] = r.maxPlayers(), r.LeagueLimit, r.CupSize, r.BracketVersion, r.TemplateID
	view["bracketReadyAt"] = r.BracketReadyAt.UnixMilli()
	view["competitionEditable"] = r.competitionEditable()
	if r.Phase == PhaseAuction {
		view["auction"] = map[string]any{"player": r.CurrentAuction, "index": r.AuctionIndex + 1, "total": len(r.AuctionPool), "highBid": r.HighBid, "highBidder": r.HighBidder, "highBidderName": func() string {
			if p := r.Players[r.HighBidder]; p != nil {
				return p.Name
			}
			return ""
		}(), "deadline": r.AuctionDeadline.UnixMilli(), "canBid": r.canFit(me, r.CurrentAuction)}
		a := view["auction"].(map[string]any)
		a["paused"], a["passed"], a["canBid"] = r.pendingPlacement(), r.Passed[id] || !r.eligible(id), !r.pendingPlacement() && r.eligible(id)
		a["noBuyer"], a["bidLimit"] = r.NoBuyer, r.bidLimit(me)
	}
	if r.Phase == PhaseLeague || r.Phase == PhaseFinal {
		view["round"] = r.CurrentRound + 1
		view["rounds"] = len(r.Rounds)
		view["fixtures"] = r.fixtureViews(id)
		view["standings"] = r.standings()
		view["roundComplete"] = r.roundComplete()
		view["finalStage"] = len(r.CupRounds) > 0 && len(r.activeFixtures()) == 1
		view["cupStage"], view["cupRound"], view["bracket"] = len(r.CupRounds) > 0, r.CupRound, r.bracketView()
	}
	if r.Phase == PhaseFinal {
		view["championId"] = r.ChampionID
		view["championName"] = r.teamName(r.ChampionID)
	}
	view["serverNow"] = time.Now().UnixMilli()
	view["hideOveralls"] = r.HideOveralls
	if r.HideOveralls {
		data, _ := json.Marshal(view)
		var clean map[string]any
		_ = json.Unmarshal(data, &clean)
		hideOverallValues(clean)
		return clean
	}
	return view
}

func hideOverallValues(v any) {
	switch x := v.(type) {
	case map[string]any:
		for k, val := range x {
			if k == "overall" {
				x[k] = "?"
			} else {
				hideOverallValues(val)
			}
		}
	case []any:
		for _, val := range x {
			hideOverallValues(val)
		}
	}
}

func (r *Room) SetOverallVisibility(id string, hidden bool) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if r.Phase != PhaseLobby || p == nil || !p.Host {
		return false
	}
	r.HideOveralls = hidden
	r.touch()
	return true
}

func (r *Room) fixtureViews(id string) []map[string]any {
	result := []map[string]any{}
	for _, f := range r.activeFixtures() {
		ready := r.FixtureReady[f.ID]
		result = append(result, map[string]any{"id": f.ID, "round": f.Round, "final": f.Final, "homeId": f.HomeID, "awayId": f.AwayID, "home": r.teamName(f.HomeID), "away": r.teamName(f.AwayID), "homeGoals": f.HomeGoals, "awayGoals": f.AwayGoals, "started": f.Started, "done": f.Done, "startedAt": f.StartedAt.UnixMilli(), "endsAt": f.EndsAt.UnixMilli(), "events": f.Events, "homeReady": ready != nil && ready[f.HomeID], "awayReady": ready != nil && ready[f.AwayID], "isMine": f.HomeID == id || f.AwayID == id})
		row := result[len(result)-1]
		row["tick"], row["penalty"], row["winnerId"] = f.Tick, r.penaltyView(f, id), f.WinnerID
	}
	return result
}
