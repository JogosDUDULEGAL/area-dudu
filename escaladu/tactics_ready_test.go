package escaladu

import (
	"testing"
)

func TestConfirmedTacticsCanBeUnlocked(t *testing.T) {
	r := testRoom(t, 2)
	r.finishAuction()
	original := DefaultTactics()
	if !r.SetTactics("0", original, true) || !r.Players["0"].Ready {
		t.Fatal("não confirmou")
	}
	changed := original
	changed.Plan = 3
	if r.SetTactics("0", changed, true) {
		t.Fatal("mudou táticas confirmadas")
	}
	if !r.SetTactics("0", original, false) || r.Players["0"].Ready {
		t.Fatal("não desbloqueou")
	}
	if !r.SetTactics("0", changed, false) {
		t.Fatal("não editou após desbloquear")
	}
	if r.Phase != PhaseTactics {
		t.Fatal("avançou sem todos confirmarem")
	}
	r.SetTactics("0", changed, true)
	r.SetTactics("1", original, true)
	if r.Phase != PhaseLeague {
		t.Fatal("todos confirmados não avançaram")
	}
}
