package perfil

import (
	"strings"
	"testing"
	"time"
)

func testCard(answer string) Card {
	hints := make([]string, 20)
	for i := range hints {
		hints[i] = numberText(i+1) + ". Dica de teste"
	}
	return Card{Category: "Coisa", Answer: answer, Alternatives: []string{"Resposta alternativa"}, Hints: hints}
}

func configuredRoom(t *testing.T) *Room {
	t.Helper()
	r := NewRoomWithCards("TEST", []Card{testCard("Resposta"), testCard("Bônus"), testCard("Outra")})
	if _, reason := r.AddPlayer("p1", "Ana", true); reason != "" {
		t.Fatal(reason)
	}
	if _, reason := r.AddPlayer("p2", "Bia", false); reason != "" {
		t.Fatal(reason)
	}
	if reason := r.SetProfile("p1", PawnColors[0], PawnAnimals[0]); reason != "" {
		t.Fatal(reason)
	}
	if reason := r.SetProfile("p2", PawnColors[1], PawnAnimals[1]); reason != "" {
		t.Fatal(reason)
	}
	return r
}

func putInPlay(r *Room, current Card) {
	r.Phase = PhasePlay
	r.Round = 1
	r.Current = current
	r.Mediator = "p1"
	r.Turn = "p2"
	r.UsedHints = map[int]bool{}
	r.Revealed = nil
	r.CanGuess = false
}

func TestCardPoolHasThirtySevenCardsPerCategory(t *testing.T) {
	counts := map[string]int{}
	for _, card := range cardPool {
		counts[card.Category]++
		if len(card.Hints) != 20 {
			t.Fatalf("%s tem %d dicas", card.Answer, len(card.Hints))
		}
	}
	if len(cardPool) != 148 {
		t.Fatalf("baralho tem %d cartas, esperado 148", len(cardPool))
	}
	for _, category := range []string{"Pessoa", "Lugar", "Coisa", "Ano"} {
		if counts[category] != 37 {
			t.Fatalf("%s tem %d cartas", category, counts[category])
		}
	}
}

func TestQuestionSquaresAppearEveryEightSpacesBeforeFinish(t *testing.T) {
	want := []int{8, 16, 24, 32, 40, 48, 56}
	if len(QuestionSquares) != len(want) {
		t.Fatalf("casas surpresa = %v", QuestionSquares)
	}
	for i := range want {
		if QuestionSquares[i] != want[i] {
			t.Fatalf("casas surpresa = %v", QuestionSquares)
		}
	}
}

func TestYearHintsNeverRevealTheExactYear(t *testing.T) {
	for _, card := range cardPool {
		if card.Category != "Ano" {
			continue
		}
		for _, hint := range card.Hints {
			if strings.Contains(hint, card.Answer) {
				t.Fatalf("carta %s revela o próprio ano na dica %q", card.Answer, hint)
			}
		}
	}
}

func TestLobbyRequiresUniqueColorAndAnimal(t *testing.T) {
	r := NewRoomWithCards("TEST", []Card{testCard("Resposta")})
	_, _ = r.AddPlayer("p1", "Ana", true)
	_, _ = r.AddPlayer("p2", "Bia", false)
	if reason := r.SetProfile("p1", PawnColors[0], PawnAnimals[0]); reason != "" {
		t.Fatal(reason)
	}
	if reason := r.SetProfile("p2", PawnColors[0], PawnAnimals[1]); reason != "cor_em_uso" {
		t.Fatalf("cor repetida = %q", reason)
	}
	if reason := r.SetProfile("p2", PawnColors[1], PawnAnimals[0]); reason != "animal_em_uso" {
		t.Fatalf("animal repetido = %q", reason)
	}
	if reason := r.SetProfile("p2", PawnColors[1], PawnAnimals[1]); reason != "" {
		t.Fatal(reason)
	}
	if !r.canStartLocked("p1") {
		t.Fatal("deveria permitir início com perfis completos")
	}
}

func TestOrderRollAnimatesForTwoAndHalfSecondsThenShowsResult(t *testing.T) {
	r := configuredRoom(t)
	if !r.Start("p1") || !r.Ready("p1") || !r.Ready("p2") {
		t.Fatal("não iniciou o fluxo")
	}
	start := time.Now()
	first := r.RollQueue[0]
	if !r.RollDie(first, start) {
		t.Fatal("primeiro dado não foi aceito")
	}
	if r.AdvanceExpired(start.Add(2499 * time.Millisecond)) {
		t.Fatal("animação terminou antes de 2,5 segundos")
	}
	if !r.AdvanceExpired(start.Add(2500 * time.Millisecond)) {
		t.Fatal("animação não terminou em 2,5 segundos")
	}
	if r.RollAnimating || !r.RollShowingResult || r.RollIndex != 0 {
		t.Fatal("resultado deveria permanecer visível antes de avançar")
	}
	if r.AdvanceExpired(start.Add(3499 * time.Millisecond)) {
		t.Fatal("resultado ficou visível por menos de um segundo")
	}
	if !r.AdvanceExpired(start.Add(3500 * time.Millisecond)) {
		t.Fatal("resultado não avançou após um segundo")
	}
	second := r.RollQueue[1]
	if !r.RollDie(second, start.Add(3500*time.Millisecond)) || !r.AdvanceExpired(start.Add(6*time.Second)) || !r.AdvanceExpired(start.Add(7*time.Second)) {
		t.Fatal("segundo dado não concluiu")
	}
	for r.Phase == PhaseOrder {
		now := time.Now().Add(time.Hour)
		if !r.RollAnimating && !r.RollShowingResult {
			r.RollDie(r.RollQueue[r.RollIndex], now)
		}
		r.AdvanceExpired(now.Add(3 * time.Second))
		if r.Phase == PhaseOrder {
			r.AdvanceExpired(now.Add(4 * time.Second))
		}
	}
	if r.Phase != PhaseChooseCard || r.Round != 1 {
		t.Fatalf("fase após os dados = %s, rodada %d", r.Phase, r.Round)
	}
}

func TestCorrectGuessSplitsTwentyPoints(t *testing.T) {
	r := configuredRoom(t)
	card := testCard("São Paulo")
	putInPlay(r, card)
	if !r.SelectHint("p2", 1) || !r.SubmitGuess("p2", "sao-paulo") {
		t.Fatal("palpite correto não foi aceito")
	}
	if r.Players["p2"].Position != 19 || r.Players["p1"].Position != 1 {
		t.Fatalf("pontuação incorreta: p2=%d p1=%d", r.Players["p2"].Position, r.Players["p1"].Position)
	}
	if r.Phase != PhaseRoundEnd {
		t.Fatalf("fase = %s", r.Phase)
	}
}

func TestQuestionSquareStartsBonus(t *testing.T) {
	r := configuredRoom(t)
	card := testCard("Resposta")
	putInPlay(r, card)
	r.Deck = []Card{testCard("Bônus")}
	r.source = append([]Card(nil), r.Deck...)
	r.DeckIndex = 0
	for i := 1; i <= 11; i++ {
		r.UsedHints[i] = true
	}
	if !r.SelectHint("p2", 12) || !r.SubmitGuess("p2", "Resposta") {
		t.Fatal("não concluiu a rodada normal")
	}
	if r.Players["p2"].Position != 8 || r.Phase != PhaseBonus {
		t.Fatalf("posição=%d fase=%s", r.Players["p2"].Position, r.Phase)
	}
	if !r.SelectBonusHint("p2", 1) || !r.SubmitBonusGuess("p2", "Bônus") {
		t.Fatal("bônus não foi concluído")
	}
	if r.Players["p2"].Position != 18 || r.Summary.BonusPoints != 10 || r.Phase != PhaseRoundEnd {
		t.Fatalf("bônus incorreto: posição=%d pontos=%d fase=%s", r.Players["p2"].Position, r.Summary.BonusPoints, r.Phase)
	}
}

func TestLoseTurnInstructionSkipsGuess(t *testing.T) {
	r := configuredRoom(t)
	card := testCard("Resposta")
	card.Hints[0] = "1. PERCA A VEZ"
	putInPlay(r, card)
	if !r.SelectHint("p2", 1) {
		t.Fatal("instrução recusada")
	}
	if r.Turn != "p2" {
		t.Fatalf("com dois jogadores a vez deveria voltar para p2, recebeu %s", r.Turn)
	}
	if r.CanGuess {
		t.Fatal("perca a vez não pode permitir palpite")
	}
}
