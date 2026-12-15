package palavriadu

import (
	"testing"
	"time"
)

func roomWithPlayers(t *testing.T) (*Room, string, string) {
	t.Helper()
	r := NewRoom("ABCD")
	if _, reason := r.AddPlayer("a", "Ana", true); reason != "" {
		t.Fatal(reason)
	}
	if _, reason := r.AddPlayer("b", "Beto", false); reason != "" {
		t.Fatal(reason)
	}
	return r, "a", "b"
}

func TestPoolHasExactly500VerifiedWords(t *testing.T) {
	if len(wordPool) != 500 {
		t.Fatalf("pool=%d", len(wordPool))
	}
	seen := map[string]bool{}
	for _, w := range wordPool {
		if w.Word == "" || w.Definition == "" || len(w.Classes) == 0 {
			t.Fatalf("entrada incompleta: %#v", w)
		}
		if seen[w.Word] {
			t.Fatalf("palavra repetida: %s", w.Word)
		}
		seen[w.Word] = true
	}
}

func TestSevenUniqueRoundsAndHiddenScores(t *testing.T) {
	r, a, b := roomWithPlayers(t)
	if !r.Start(a) || !r.Ready(a) || !r.Ready(b) {
		t.Fatal("não iniciou")
	}
	seen := map[string]bool{}
	for round := 1; round <= Rounds; round++ {
		if seen[r.Current.Word] {
			t.Fatal("palavra repetida")
		}
		seen[r.Current.Word] = true
		if !r.SubmitAnswer(a, "Uma definição de teste") || !r.SubmitAnswer(b, "Outro significado possível") {
			t.Fatal("resposta rejeitada")
		}
		if !r.Vote(a, "player-b") || !r.Vote(b, "official") {
			t.Fatal("voto rejeitado")
		}
		if !r.ExactVote(a, "none") || !r.ExactVote(b, "none") {
			t.Fatal("cravou rejeitado")
		}
		if _, ok := r.ViewForPlayer(a)["score"]; ok {
			t.Fatal("pontuação vazou antes do final")
		}
		if !r.Continue(a) || !r.Continue(b) {
			t.Fatal("continuação rejeitada")
		}
	}
	if r.Phase != PhaseFinal {
		t.Fatalf("fase=%s", r.Phase)
	}
	if r.ViewForPlayer(a)["ranking"] == nil {
		t.Fatal("ranking ausente")
	}
}

func TestWritingTimeoutBuildsVote(t *testing.T) {
	r, a, b := roomWithPlayers(t)
	r.Start(a)
	r.Ready(a)
	r.Ready(b)
	if !r.AdvanceExpired(time.Now().Add(WritingDuration + time.Second)) {
		t.Fatal("timer não avançou")
	}
	if r.Phase != PhaseVoting || len(r.Options) != 4 {
		t.Fatalf("fase=%s opções=%d", r.Phase, len(r.Options))
	}
}
