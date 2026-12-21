package escaladu

import (
	"fmt"
	"testing"
	"time"
)

func TestReservedAllInAndAutoPass(t *testing.T) {
	r := testRoom(t, 4)
	p := r.Players["0"]
	for _, c := range r.AuctionPool {
		if r.canFit(p, c) && r.purchaseSafe(p, c) {
			r.CurrentAuction = c
			break
		}
	}
	p.Budget = 90
	if r.bidLimit(p) != 86 {
		t.Fatal("não reservou moedas para 4 vagas")
	}
	p.Squad = make([]SquadPlayer, 2)
	if r.bidLimit(p) != 88 {
		t.Fatal("exemplo de 90 moedas com 3 vagas")
	}
	p.Squad = nil
	for _, id := range []string{"1", "2", "3"} {
		r.Players[id].Budget = 0
	}
	r.NoBuyer = false
	r.AuctionDeadline = time.Now().Add(time.Second * 10)
	if !r.Bid("0", -1) {
		t.Fatal("all-in recusado")
	}
	if p.Budget != 4 || p.PendingID != "" || len(p.Squad) != 1 {
		t.Fatalf("não resolveu automaticamente ou gastou reserva: %d", p.Budget)
	}
	if r.AuctionIndex < 1 {
		t.Fatal("a compra automática não avançou para a próxima oferta")
	}
}
func TestNoBuyerWaitsOneAndHalfSeconds(t *testing.T) {
	r := testRoom(t, 2)
	for _, p := range r.Players {
		p.Budget = 0
	}
	now := time.Now()
	r.beginAuction(now)
	if !r.NoBuyer || r.AuctionDeadline.Sub(now) != 1500*time.Millisecond {
		t.Fatal("aviso sem comprador")
	}
	index := r.AuctionIndex
	r.AdvanceExpired(now.Add(1499 * time.Millisecond))
	if r.AuctionIndex != index {
		t.Fatal("pulou antes de 1,5 segundo")
	}
	r.AdvanceExpired(now.Add(1500 * time.Millisecond))
	if r.AuctionIndex != index+1 {
		t.Fatal("não avançou")
	}
}
func TestClubExclusiveAndCompetition(t *testing.T) {
	r := NewRoom("CLUB")
	for i := 0; i < 16; i++ {
		id := fmt.Sprint(i)
		r.AddPlayer(id, id, i == 0)
		if !r.Choose(id, Formations[i%6].ID, Representatives[i].ID) {
			t.Fatal("clube distinto recusado")
		}
	}
	if r.Choose("1", "1-2-1", Representatives[0].ID) {
		t.Fatal("clube duplicado")
	}
	if !r.Competition("0", 3, 16) || r.Competition("1", 5, 4) {
		t.Fatal("autoridade ou formato")
	}
	if !r.Start("0", time.Now()) {
		t.Fatal("início")
	}
	r.finishAuction()
	if len(r.Rounds) != 3 {
		t.Fatal("limite de rodadas")
	}
	for _, p := range r.Players {
		if len(p.Squad) != 5 {
			t.Fatal("reservas")
		}
	}
}
func penaltyFixture(t *testing.T) (*Room, *Fixture) {
	r := testRoom(t, 2)
	r.finishAuction()
	for _, id := range r.Order {
		r.SetTactics(id, DefaultTactics(), true)
	}
	f := r.activeFixtures()[0]
	r.ReadyMatch(f.HomeID, time.Now())
	r.ReadyMatch(f.AwayID, time.Now())
	return r, f
}
func resolveTestPenalty(r *Room, f *Fixture, goal bool) {
	p := f.Penalty
	p.OpenAt = time.Now().Add(-time.Second)
	ids := [2]string{f.HomeID, f.AwayID}
	attack := 0
	defense := 0
	if goal {
		defense = 1
	}
	r.PenaltyChoice(ids[p.Side], f.ID, p.ID, attack)
	r.PenaltyChoice(ids[1-p.Side], f.ID, p.ID, defense)
	r.advancePenalty(f, time.Now().Add(3*time.Second))
}
func TestInteractivePenaltyAndPrivacy(t *testing.T) {
	r, f := penaltyFixture(t)
	f.Tick = 20
	r.openPenalty(f, 0, false)
	p := f.Penalty
	if r.PenaltyChoice(f.HomeID, f.ID, p.ID, 0) {
		t.Fatal("aceitou antes de 1.5s")
	}
	p.OpenAt = time.Now().Add(-time.Second)
	if !r.PenaltyChoice(f.HomeID, f.ID, p.ID, 0) {
		t.Fatal("não aceitou canto")
	}
	v := r.penaltyView(f, f.AwayID).(map[string]any)
	if _, visible := v["choices"]; visible {
		t.Fatal("revelou canto adversário")
	}
	if f.HomeGoals != 0 {
		t.Fatal("gol antes da defesa")
	}
	if !r.PenaltyChoice(f.AwayID, f.ID, p.ID, 1) {
		t.Fatal("defesa")
	}
	r.advancePenalty(f, time.Now())
	if f.HomeGoals != 0 {
		t.Fatal("não aguardou animação de 2s")
	}
	r.advancePenalty(f, time.Now().Add(3*time.Second))
	if f.HomeGoals != 1 || f.Penalty != nil {
		t.Fatal("gol não aplicado")
	}
}
func TestShootoutUntilWinner(t *testing.T) {
	r, f := penaltyFixture(t)
	f.Tick = 90
	f.Final = true
	r.openPenalty(f, 0, true)
	for i := 0; i < 30 && !f.Done; i++ {
		resolveTestPenalty(r, f, f.Penalty.Side == 0)
	}
	if !f.Done || f.WinnerID != f.HomeID {
		t.Fatal("disputa não definiu vencedor")
	}
	if f.HomeGoals != 0 || f.AwayGoals != 0 {
		t.Fatal("misturou disputa com placar")
	}
}
func TestCupBracketsAndRematch(t *testing.T) {
	r := testRoom(t, 8)
	r.finishAuction()
	r.CupSize = 8
	r.Phase = PhaseLeague
	for _, round := range r.Rounds {
		for _, f := range round {
			f.Done = true
		}
	}
	r.CurrentRound = len(r.Rounds) - 1
	if !r.NextRound("0") || len(r.activeFixtures()) != 4 {
		t.Fatal("quartas")
	}
	for len(r.activeFixtures()) > 1 {
		for _, f := range r.activeFixtures() {
			f.Done = true
			f.WinnerID = f.HomeID
		}
		if !r.NextRound("0") {
			t.Fatal("próxima fase")
		}
	}
	f := r.activeFixtures()[0]
	f.Done = true
	f.WinnerID = f.HomeID
	r.AdvanceExpired(time.Now())
	if r.Phase != PhaseFinal {
		t.Fatal("campeão")
	}
	if r.Restart("1") || !r.Restart("0") {
		t.Fatal("host rematch")
	}
	if r.Phase != PhaseLobby || len(r.Order) != 8 || r.Players["0"].Budget != 100 || len(r.Players["0"].Squad) != 0 {
		t.Fatal("não reiniciou a sala")
	}
}
