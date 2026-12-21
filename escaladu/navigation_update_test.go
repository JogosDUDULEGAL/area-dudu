package escaladu

import (
	"bytes"
	"encoding/json"
	"testing"
	"time"
)

func TestHiddenRatingsAndFixedSetup(t *testing.T) {
	r := testRoom(t, 2)
	r.HideOveralls = true
	b, _ := json.Marshal(r.ViewForPlayer("0"))
	if !bytes.Contains(b, []byte(`"overall":"?"`)) {
		t.Fatal("overall visível no estado oculto")
	}
	if r.CurrentAuction.Overall <= 0 {
		t.Fatal("modo oculto alterou força real")
	}
	if AuctionDuration != 10*time.Second {
		t.Fatal("tempo inicial do leilão")
	}
	r.finishAuction()
	for _, id := range r.Order {
		r.SetTactics(id, DefaultTactics(), true)
	}
	if r.Phase != PhaseLeague {
		t.Fatal(r.Phase)
	}
	if r.Competition("0", 0, 2) {
		t.Fatal("formato mudou fora do lobby")
	}
	other := DefaultTactics()
	other.Conduct = 2
	if r.SetTactics("0", other, false) {
		t.Fatal("configuração restrita mudou durante campeonato")
	}
	other = DefaultTactics()
	other.Plan = 2
	if !r.SetTactics("0", other, false) {
		t.Fatal("plano de jogo bloqueado antes da partida")
	}
}
