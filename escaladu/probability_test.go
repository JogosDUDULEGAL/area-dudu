package escaladu

import (
	"testing"
	"time"
)

func TestConfiguredPenaltyDrawAndUpsetRates(t *testing.T) {
	r := testRoom(t, 2)
	r.finishAuction()
	penalties, draws, upsets := 0, 0, 0
	const games = 2000
	for i := 0; i < games; i++ {
		f := &Fixture{ID: "sample", HomeID: r.Order[0], AwayID: r.Order[1], Final: true}
		r.simulate(f, time.Now())
		if f.PenaltyTick > 0 {
			penalties++
		}
		if f.ForceDraw {
			draws++
		}
		if f.UpsetWinnerID != "" {
			upsets++
		}
		if f.ForceDraw && f.UpsetWinnerID != "" {
			t.Fatal("zebra e empate agendados ao mesmo tempo")
		}
	}
	t.Logf("%d sorteios de copa: pênalti=%d (%.1f%%), empate=%d (%.1f%%), zebra=%d (%.1f%%)", games, penalties, float64(penalties)*100/games, draws, float64(draws)*100/games, upsets, float64(upsets)*100/games)
	if penalties < 340 || penalties > 660 || draws < 340 || draws > 660 || upsets < 100 || upsets > 300 {
		t.Fatal("taxas fora do intervalo esperado")
	}
}
