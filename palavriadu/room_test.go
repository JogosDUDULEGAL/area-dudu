package palavriadu

import (
	"strings"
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

func TestPoolHasAtLeast700VerifiedWords(t *testing.T) {
	if len(wordPool) < 700 {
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
		if r.Phase == PhaseAuthorIntro {
			r.AdvanceExpired(r.Deadline)
		}
		for r.Phase == PhaseRevealAuthors {
			if !r.RevealAnswer(r.RevealOrder[r.RevealIndex]) {
				t.Fatal("revelação rejeitada")
			}
		}
		if !r.ExactVote(a, "none") {
			t.Fatal("cravou rejeitado")
		}
		if _, ok := r.ViewForPlayer(a)["score"]; ok {
			t.Fatal("pontuação vazou antes do final")
		}
		if !r.ExactVote(b, "none") {
			t.Fatal("cravou rejeitado")
		}
	}
	if r.Phase != PhaseFinal {
		t.Fatalf("fase=%s", r.Phase)
	}
	if r.ViewForPlayer(a)["ranking"] == nil {
		t.Fatal("ranking ausente")
	}
}

func TestAnswerCanBeEditedBeforeVoting(t *testing.T) {
	r, a, b := roomWithPlayers(t)
	r.Start(a)
	r.Ready(a)
	r.Ready(b)
	if !r.SubmitAnswer(a, "Primeira resposta") || !r.EditAnswer(a) || !r.SubmitAnswer(a, "Resposta revisada") {
		t.Fatal("edição da resposta falhou")
	}
	if r.Players[a].Answer != "Resposta revisada" {
		t.Fatalf("resposta=%q", r.Players[a].Answer)
	}
}

func TestRevealOrderRotatesEveryRound(t *testing.T) {
	r, a, b := roomWithPlayers(t)
	r.Start(a)
	r.Ready(a)
	r.Ready(b)
	for round, first := range []string{a, b} {
		r.SubmitAnswer(a, "Resposta de Ana")
		r.SubmitAnswer(b, "Resposta de Beto")
		r.Vote(a, "player-b")
		r.Vote(b, "official")
		if r.Phase == PhaseAuthorIntro {
			r.AdvanceExpired(r.Deadline)
		}
		if r.Phase != PhaseRevealAuthors || r.RevealOrder[0] != first {
			t.Fatalf("rodada %d: ordem=%v", round+1, r.RevealOrder)
		}
		if r.Phase == PhaseAuthorIntro {
			r.AdvanceExpired(r.Deadline)
		}
		for r.Phase == PhaseRevealAuthors {
			r.RevealAnswer(r.RevealOrder[r.RevealIndex])
		}
		r.ExactVote(a, "none")
		r.ExactVote(b, "none")
	}
}

func TestAuthorsAndExactVotesAppearProgressively(t *testing.T) {
	r, a, b := roomWithPlayers(t)
	r.Start(a)
	r.Ready(a)
	r.Ready(b)
	r.SubmitAnswer(a, "Resposta de Ana")
	r.SubmitAnswer(b, "Resposta de Beto")
	r.Vote(a, "player-b")
	r.Vote(b, "official")
	if r.Phase == PhaseAuthorIntro {
		r.AdvanceExpired(r.Deadline)
	}
	before := r.ViewForPlayer(b)["options"].([]map[string]any)
	for _, option := range before {
		if option["ownerName"] != nil {
			t.Fatal("autor apareceu antes da sua vez")
		}
	}
	r.RevealAnswer(a)
	after := r.ViewForPlayer(b)["options"].([]map[string]any)
	foundAna := false
	for _, option := range after {
		if option["ownerName"] == "Ana" {
			foundAna = true
		}
	}
	if !foundAna {
		t.Fatal("autora não apareceu depois da revelação")
	}
	r.RevealAnswer(b)
	r.ExactVote(a, b)
	reveal := r.ViewForPlayer(a)["options"].([]map[string]any)
	foundVote := false
	for _, option := range reveal {
		if option["ownerName"] == "Beto" {
			for _, voter := range option["exactVoters"].([]string) {
				if voter == "Ana" {
					foundVote = true
				}
			}
		}
	}
	if !foundVote {
		t.Fatal("voto de cravada não apareceu em tempo real")
	}
}

func TestWordsFollowDisplayFormat(t *testing.T) {
	required := map[string]bool{"Abantesma": false, "Alcatruz": false, "Barafustar": false, "Bestunto": false, "Cambito": false, "Capilé": false, "Dacriocisto": false, "Pusilânime": false, "Samburá": false, "Sericaia": false, "Sovela": false, "Zurrapa": false}
	for _, w := range wordPool {
		if strings.ContainsAny(w.Word, "/\\") || strings.Contains(w.Word, "formaDeEscrever") {
			t.Fatalf("grafia inválida: %s", w.Word)
		}
		if strings.HasSuffix(w.Definition, ".") || strings.HasSuffix(w.Definition, "?") {
			t.Fatalf("pontuação final inválida em %s", w.Word)
		}
		if w.Definition != normalize(w.Definition) {
			t.Fatalf("definição fora do padrão: %s", w.Word)
		}
		for _, class := range w.Classes {
			if class != "Substantivo" && class != "Adjetivo" && class != "Verbo" {
				t.Fatalf("classe inválida em %s", w.Word)
			}
		}
		if _, ok := required[w.Word]; ok {
			required[w.Word] = true
		}
	}
	for word, found := range required {
		if !found {
			t.Fatalf("palavra obrigatória ausente: %s", word)
		}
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

func TestWritingTimeoutKeepsUnsubmittedDraft(t *testing.T) {
	r, a, b := roomWithPlayers(t)
	r.Start(a)
	r.Ready(a)
	r.Ready(b)
	if !r.SaveDraft(a, "Uma definição ainda incompleta") {
		t.Fatal("rascunho rejeitado")
	}
	r.AdvanceExpired(time.Now().Add(WritingDuration + time.Second))
	found := false
	for _, option := range r.Options {
		if option.OwnerID == a {
			found = true
			if option.Text != "Uma definição ainda incompleta" {
				t.Fatalf("rascunho=%q", option.Text)
			}
		}
	}
	if !found {
		t.Fatal("resposta do jogador ausente")
	}
}

func TestExactAnswerWinsWithOneToOneTie(t *testing.T) {
	r := NewRoom("ABCD")
	for i, id := range []string{"a", "b", "c"} {
		if _, reason := r.AddPlayer(id, id, i == 0); reason != "" {
			t.Fatal(reason)
		}
	}
	r.Players["a"].ExactVote = "c"
	r.Players["b"].ExactVote = "c"
	r.Players["c"].ExactVote = "a"
	r.scoreRound()
	if r.Players["c"].Score != 5 {
		t.Fatalf("pontuação=%d", r.Players["c"].Score)
	}
}
