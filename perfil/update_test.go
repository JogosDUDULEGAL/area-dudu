package perfil

import (
	"strings"
	"testing"
	"time"
	"unicode"
)

func TestTiedLeadersRerollAndPrivateChoices(t *testing.T) {
	r := configuredRoom(t)
	r.Phase = PhaseOrder
	r.RollQueue = []string{"p1", "p2"}
	r.RollIndex = 1
	r.RollShowingResult = true
	r.Players["p1"].Roll = 6
	r.Players["p2"].Roll = 6
	r.RollAvailableAt = time.Now()
	r.AdvanceExpired(time.Now().Add(time.Second))
	if r.Phase != PhaseOrder || len(r.RollQueue) != 2 || r.Players["p1"].Roll != 0 {
		t.Fatal("não houve desempate")
	}
	r.Players["p1"].Roll = 2
	r.Players["p2"].Roll = 4
	r.RollIndex = 1
	r.RollShowingResult = true
	r.AdvanceExpired(time.Now().Add(time.Hour))
	if r.Phase != PhaseChooseCard || r.Order[0] != "p2" {
		t.Fatal("desempate não ordenou")
	}
	if r.ViewForPlayer(r.Turn)["cardChoices"] != nil {
		t.Fatal("cartas vazaram")
	}
	if r.ChooseCard(r.Turn, 0) {
		t.Fatal("não mediador escolheu")
	}
	if !r.ChooseCard(r.Mediator, 1) || r.Phase != PhasePlay {
		t.Fatal("escolha não iniciou jogo")
	}
}
func TestDuplicateGuessKeepsTurn(t *testing.T) {
	r := configuredRoom(t)
	putInPlay(r, testCard("Resposta"))
	r.CanGuess = true
	if !r.SubmitGuess("p2", "2000") {
		t.Fatal("primeiro chute recusado")
	}
	r.Turn = "p2"
	r.CanGuess = true
	if r.SubmitGuess("p2", " 2000 ") || r.Turn != "p2" || !r.CanGuess {
		t.Fatal("repetição consumiu jogada")
	}
}

func TestCardChoiceExpiresIntoPlay(t *testing.T) {
	r := configuredRoom(t)
	r.beginRoundLocked()
	if !r.AdvanceExpired(r.CardChoiceDeadline) || r.Phase != PhasePlay || r.Current.Answer == "" {
		t.Fatal("a escolha de carta bloqueou a partida")
	}
}
func TestHintsNeverContainAnswers(t *testing.T) {
	words := func(s string) string {
		var b strings.Builder
		for _, r := range strings.ToLower(s) {
			if c, ok := accentFold[r]; ok {
				r = c
			}
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				b.WriteRune(r)
			} else {
				b.WriteByte(' ')
			}
		}
		return " " + strings.Join(strings.Fields(b.String()), " ") + " "
	}
	for _, c := range cardPool {
		for _, h := range c.Hints {
			for _, answer := range append([]string{c.Answer}, c.Alternatives...) {
				if strings.Contains(words(h), words(answer)) {
					t.Fatalf("%s: %s", c.Answer, h)
				}
			}
		}
	}
}
