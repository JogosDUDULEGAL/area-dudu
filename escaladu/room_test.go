package escaladu

import (
	"fmt"
	"testing"
	"time"
)

func TestCatalogAndFormations(t *testing.T) {
	if len(footballers) != 240 {
		t.Fatalf("catálogo = %d; esperado 240", len(footballers))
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
	if len(Formations) != 6 || len(Representatives) != 30 {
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
	if len(r.AuctionPool) != 28 {
		t.Fatalf("lote = %d; esperado 28", len(r.AuctionPool))
	}
	r.finishAuction()
	if r.Phase != PhaseTactics || len(r.Rounds) != 3 {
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

func TestAuctionAlwaysOffersSevenPerPlayer(t *testing.T) {
	for count := 2; count <= MaxPlayers; count++ {
		pool := testRoom(t, count).AuctionPool
		if got := len(pool); got != OffersPerPlayer*count {
			t.Fatalf("%d participantes receberam %d ofertas; esperado %d", count, got, OffersPerPlayer*count)
		}
		seen := map[string]bool{}
		for _, player := range pool {
			if seen[player.ID] {
				t.Fatalf("jogador repetido: %s", player.ID)
			}
			seen[player.ID] = true
		}
	}
}

func TestRoomAcceptsThirtyParticipants(t *testing.T) {
	r := NewRoom("FULL")
	for i := 0; i < 30; i++ {
		id := fmt.Sprintf("p%d", i)
		if _, reason := r.AddPlayer(id, id, i == 0); reason != "" {
			t.Fatal(reason)
		}
	}
	if _, reason := r.AddPlayer("extra", "extra", false); reason != "sala_cheia" {
		t.Fatalf("31º participante: %s", reason)
	}
	if got := len(testRoom(t, 30).AuctionPool); got != 210 {
		t.Fatalf("ofertas para sala cheia: %d", got)
	}
}
