package escaladu

import (
	"fmt"
	"math"
	"math/rand"
	"reflect"
	"testing"
	"time"
)

func testRoom(t *testing.T, n int) *Room {
	t.Helper()
	r := NewRoom("TEST")
	for i := 0; i < n; i++ {
		id := fmt.Sprint(i)
		r.AddPlayer(id, id, i == 0)
		r.Choose(id, Formations[i%len(Formations)].ID, Representatives[i%len(Representatives)].ID)
	}
	if !r.Start("0", time.Now()) {
		t.Fatal(r.PhaseMessage)
	}
	return r
}
func TestAuctionPlacementAndCompletion(t *testing.T) {
	for _, n := range []int{2, 7, 30} {
		r := testRoom(t, n)
		if len(r.AuctionPool) != 7*n {
			t.Fatal("tamanho do lote")
		}
		unique := map[string]bool{}
		for r.Phase == PhaseAuction {
			if r.NoBuyer {
				r.AdvanceExpired(r.AuctionDeadline)
				continue
			}
			buyer := ""
			for _, id := range r.Order {
				p := r.Players[id]
				if r.canFit(p, r.CurrentAuction) && r.purchaseSafe(p, r.CurrentAuction) {
					buyer = id
					break
				}
			}
			if buyer != "" {
				if !r.Bid(buyer, 1) {
					t.Fatal("lance recusado")
				}
			}
			if !r.pendingPlacement() {
				rev := r.AuctionIndex
				for _, id := range r.Order {
					if r.AuctionIndex != rev || r.pendingPlacement() {
						break
					}
					r.Pass(id, time.Now())
				}
			}
			if r.pendingPlacement() {
				p := r.Players[buyer]
				c := card(p, p.PendingID)
				target := 5
				for i, pos := range formationByID(p.FormationID).Slots {
					if p.Lineup[i] == "" && contains(c.Slots, pos) {
						target = i
						break
					}
				}
				if !r.Place(buyer, c.ID, target) {
					t.Fatalf("posicionamento recusado %s %s", buyer, c.Name)
				}
			}
		}
		for _, p := range r.Players {
			if len(p.Squad) != 5 || !validLineup(p) {
				t.Fatal("elenco incompleto")
			}
			for _, c := range p.Squad {
				if unique[c.ID] {
					t.Fatal("carta duplicada")
				}
				unique[c.ID] = true
			}
		}
	}
}
func TestPassNoBidAndFallback(t *testing.T) {
	r := testRoom(t, 4)
	for r.Phase == PhaseAuction {
		if r.NoBuyer {
			r.AdvanceExpired(r.AuctionDeadline)
			continue
		}
		for _, id := range r.Order {
			r.Pass(id, time.Now())
		}
	}
	if !r.allTeamsComplete() {
		t.Fatal("fallback não completou")
	}
	for _, id := range r.Order {
		if !r.SetTactics(id, DefaultTactics(), true) {
			t.Fatal("táticas")
		}
	}
	if r.Phase != PhaseLeague {
		t.Fatal("não iniciou liga")
	}
	now := time.Now()
	for _, id := range r.Order {
		r.ReadyMatch(id, now)
	}
	for _, f := range r.activeFixtures() {
		if !f.Started {
			t.Fatal("partida não iniciou")
		}
		f.PenaltyTick = 0
	}
	if r.NextRound("0") {
		t.Fatal("avançou antes do fim")
	}
	r.AdvanceExpired(now.Add(40 * time.Second))
	if !r.NextRound("0") {
		t.Fatal("não avançou")
	}
}
func TestAttributeOverallExact(t *testing.T) {
	weights := map[string][6]float64{"DEF": {15, 5, 15, 10, 35, 20}, "MC": {12, 10, 30, 25, 13, 10}, "ATA": {25, 35, 10, 20, 3, 7}, "DEF/MC": {14, 5, 23, 15, 25, 18}, "MC/ATA": {20, 24, 24, 23, 3, 6}, "GOL": {23, 25, 18, 10, 19, 5}}
	for profile, w := range weights {
		for o := 78; o <= 91; o++ {
			a := Attributes(Footballer{Position: profile, Overall: o})
			for _, v := range a {
				if v < 1 || v > 99 {
					t.Fatal(a)
				}
			}
			if math.Floor(weighted(a, w)+.5) != float64(o) {
				t.Fatal(profile, o, a)
			}
		}
	}
}
func sideFor(formation string, ov int, profiles []string) *MatchSide {
	s := &MatchSide{Formation: formation, Tactics: DefaultTactics()}
	f := formationByID(formation)
	for i, p := range profiles {
		s.Actors = append(s.Actors, MatchActor{Card: Footballer{ID: fmt.Sprint(i), Name: fmt.Sprint(i), Overall: ov, Position: p}, Slot: f.Slots[i], Energy: 100})
	}
	return s
}
func TestSpecificationNumericalExample(t *testing.T) {
	a := sideFor("1-3", 89, []string{"GOL", "DEF", "ATA", "MC/ATA", "ATA"})
	b := sideFor("2-1-1", 85, []string{"GOL", "DEF", "DEF/MC", "MC", "ATA"})
	a.Tactics = Tactics{Plan: 2, Style: 4, Conduct: 3, Pressure: 85, Tempo: 75, Marking: 1, Offside: true}
	b.Tactics = Tactics{Plan: 3, Style: 1, Conduct: 1, Pressure: 35, Tempo: 75}
	m := clamp(matrixJ[a.Tactics.Plan][b.Tactics.Plan]+a.counter(b)-b.counter(a), -2, 2)
	if math.Abs(m+1.75) > .001 || math.Abs(a.score(b, m)-6.6686) > .001 || b.score(a, -m) != 15 {
		t.Fatalf("M=%f T_A=%f T_B=%f fit=%f", m, a.score(b, m), b.score(a, -m), a.fit(b))
	}
}
func TestDeterministicTicksAndLiveTactics(t *testing.T) {
	r := testRoom(t, 2)
	r.finishAuction()
	for _, id := range r.Order {
		r.SetTactics(id, DefaultTactics(), true)
	}
	f := r.activeFixtures()[0]
	r.ReadyMatch(f.HomeID, time.Now())
	r.ReadyMatch(f.AwayID, time.Now())
	if !r.LiveTactic(f.HomeID, "plan", 3) || !r.LiveTactic(f.HomeID, "plan", 1) {
		t.Fatal("táticas em tempo real")
	}
	if r.SetTactics(f.HomeID, DefaultTactics(), false) {
		t.Fatal("alterou parâmetros bloqueados")
	}
	f.RNG = rand.New(rand.NewSource(42))
	f.PenaltyTick = 0
	f.UpsetWinnerID = ""
	f.ForceDraw = false
	f2 := &Fixture{HomeID: f.HomeID, AwayID: f.AwayID, RNG: rand.New(rand.NewSource(42))}
	for i, s := range f.Sides {
		copySide := *s
		copySide.Actors = append([]MatchActor(nil), s.Actors...)
		f2.Sides[i] = &copySide
	}
	f.Events = nil
	for !f.Done {
		r.matchTick(f)
	}
	for !f2.Done {
		r.matchTick(f2)
	}
	if f.HomeGoals != f2.HomeGoals || !reflect.DeepEqual(f.Events, f2.Events) {
		t.Fatal("não reprodutível")
	}
}
func TestCalibrationTenThousandPerScenario(t *testing.T) {
	if testing.Short() {
		t.Skip("calibração offline")
	}
	for _, gap := range []int{0, 5} {
		winsA, winsB := 0, 0
		for i := 0; i < 10000; i++ {
			a := sideFor("1-2-1", 85+gap, []string{"GOL", "DEF", "MC", "MC", "ATA"})
			b := sideFor("1-2-1", 85, []string{"GOL", "DEF", "MC", "MC", "ATA"})
			r := NewRoom("SIM")
			f := &Fixture{HomeID: "a", AwayID: "b", RNG: rand.New(rand.NewSource(int64(i))), Sides: [2]*MatchSide{a, b}}
			for !f.Done {
				r.matchTick(f)
			}
			if f.HomeGoals > f.AwayGoals {
				winsA++
			} else if f.AwayGoals > f.HomeGoals {
				winsB++
			}
		}
		t.Logf("10.000 partidas, diferença %d OVR: A=%d B=%d empates=%d", gap, winsA, winsB, 10000-winsA-winsB)
		if gap == 0 && math.Abs(float64(winsA-winsB)) > 400 {
			t.Fatal("assimetria")
		}
		if gap == 5 && winsA <= winsB {
			t.Fatal("qualidade não favoreceu")
		}
	}
}

func TestHybridMoveAndFullPositionBlocked(t *testing.T) {
	r := NewRoom("MOVE")
	p, _ := r.AddPlayer("p", "p", true)
	r.Choose("p", "1-1-2", Representatives[0].ID)
	r.Phase = PhaseAuction
	r.AuctionPool = append([]Footballer(nil), footballers...)
	hybrid := Footballer{ID: "hybrid", Position: "MC/ATA", Slots: []string{"MC", "ATA"}, Overall: 85}
	def := Footballer{ID: "def", Position: "DEF", Slots: []string{"DEF"}, Overall: 85}
	p.Squad = []SquadPlayer{{Footballer: hybrid}, {Footballer: def}}
	p.Lineup[1] = "def"
	p.Lineup[3] = "hybrid"
	r.Sold["hybrid"] = true
	r.Sold["def"] = true
	if r.canFit(p, def) {
		t.Fatal("comprou defensor com única vaga preenchida")
	}
	if !r.Place("p", "hybrid", 2) {
		t.Fatal("híbrido não mudou de ATA para MC")
	}
	if p.Lineup[3] != "" || p.Lineup[2] != "hybrid" {
		t.Fatal("vaga não liberada")
	}
	if r.Place("p", "hybrid", 1) {
		t.Fatal("híbrido atuou em DEF")
	}
}
func TestLeagueToChampionAndDepartures(t *testing.T) {
	r := testRoom(t, 7)
	r.finishAuction()
	for _, id := range r.Order {
		r.SetTactics(id, DefaultTactics(), true)
	}
	now := time.Now()
	for r.Phase == PhaseLeague {
		for _, id := range r.Order {
			r.ReadyMatch(id, now)
		}
		for _, f := range r.activeFixtures() {
			f.PenaltyTick = 0
			f.ForceDraw = false
			f.UpsetWinnerID = ""
		}
		r.AdvanceExpired(now.Add(40 * time.Second))
		for _, f := range r.activeFixtures() {
			for n := 0; f.Penalty != nil && n < 30; n++ {
				resolveTestPenalty(r, f, f.Penalty.Side == 0)
			}
		}
		r.AdvanceExpired(now.Add(41 * time.Second))
		if r.Phase == PhaseFinal {
			break
		}
		if !r.NextRound("0") {
			t.Fatal("rodada bloqueada")
		}
		now = now.Add(time.Minute)
	}
	if r.ChampionID == "" {
		t.Fatal("sem campeão")
	}
	r2 := testRoom(t, 2)
	r2.finishAuction()
	for _, id := range r2.Order {
		r2.SetTactics(id, DefaultTactics(), true)
	}
	r2.Leave("1")
	r2.AdvanceExpired(time.Now())
	if !r2.roundComplete() {
		t.Fatal("desistência bloqueou o campeonato")
	}
}
