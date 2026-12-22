package escaladu

import (
	"math/rand"
	"strings"
	"testing"
	"time"
)

func TestNaturalFinalDoesNotInjectGoals(t *testing.T) {
	r := testRoom(t, 2)
	r.finishAuction()
	f := &Fixture{ID: "natural", HomeID: r.Order[0], AwayID: r.Order[1], Final: true}
	r.simulate(f, time.Now())
	if f.ForceDraw || f.UpsetWinnerID != "" {
		t.Fatal("resultado pré-agendado")
	}
	f.Tick = 89
	f.PenaltyTick = 0
	f.HomeGoals = 0
	f.AwayGoals = 8
	f.RNG = rand.New(rand.NewSource(1))
	r.matchTick(f)
	if f.HomeGoals >= 8 {
		t.Fatal("gols injetados para forçar resultado")
	}
	for _, e := range f.Events {
		if strings.Contains(e.Text, "Gol nos acréscimos") {
			t.Fatal("correção artificial do placar")
		}
	}
	if !f.Done || f.WinnerID != f.AwayID {
		t.Fatal("resultado natural não preservado")
	}
}
