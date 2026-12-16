package escaladu

import (
	"testing"
	"time"
)

func TestCatalogAndFormations(t *testing.T) {
	if len(footballers) != 200 {
		t.Fatalf("catálogo = %d; esperado 200", len(footballers))
	}
	goalkeepers := 0
	for _, p := range footballers {
		if contains(p.Slots, "GOL") {
			goalkeepers++
		}
	}
	if goalkeepers < 15 {
		t.Fatalf("goleiros = %d; esperado ao menos 15", goalkeepers)
	}
	if len(Formations) != 10 || len(Representatives) != 20 {
		t.Fatalf("configuração incompleta: %d formações, %d representantes", len(Formations), len(Representatives))
	}
	for _, f := range Formations {
		counts := map[string]int{}
		for _, slot := range f.Slots {
			counts[slot]++
		}
		if len(f.Slots) != 5 || counts["GOL"] != 1 || counts["ME"] > 1 || counts["MD"] > 1 {
			t.Fatalf("formação inválida: %+v", f)
		}
	}
}

func TestLobbyAuctionAndSchedule(t *testing.T) {
	r := NewRoom("TEST")
	for i, id := range []string{"a", "b", "c", "d"} {
		if _, reason := r.AddPlayer(id, "Técnico "+id, i == 0); reason != "" {
			t.Fatal(reason)
		}
		if !r.Choose(id, Formations[i].ID, Representatives[i].ID) {
			t.Fatal("escolha recusada")
		}
	}
	if !r.Start("a", time.Now()) || r.Phase != PhaseAuction {
		t.Fatal("anfitrião não iniciou o leilão")
	}
	if len(r.AuctionPool) != 48 {
		t.Fatalf("lote = %d; esperado 48", len(r.AuctionPool))
	}
	r.finishAuction()
	if r.Phase != PhaseLeague || len(r.Rounds) != 3 {
		t.Fatalf("campeonato inválido: fase %s, rodadas %d", r.Phase, len(r.Rounds))
	}
	matches := 0
	for _, round := range r.Rounds {
		matches += len(round)
	}
	if matches != 6 {
		t.Fatalf("partidas = %d; esperado 6", matches)
	}
}

func TestAuctionAlwaysOffersTwelvePerPlayer(t *testing.T) {
	for count := 2; count <= MaxPlayers; count++ {
		if got := len(buildAuctionPool(count)); got != 12*count {
			t.Fatalf("%d jogadores receberam lote de %d; esperado %d", count, got, 12*count)
		}
	}
}
