package palavriadu

import "testing"

func TestMultipleCravadasAndFinalRankingSurvivesLeave(t *testing.T) {
	r, a, b := roomWithPlayers(t)
	r.AddPlayer("c", "Caio", false)
	r.Round = Rounds
	r.Phase = PhaseReveal
	r.Players[a].Vote = "official"
	r.Players[b].Vote = "official"
	r.Players["c"].Vote = "official"
	if r.ExactVotes(a, []string{a, b}) || r.ExactVotes(a, []string{"unknown"}) {
		t.Fatal("invalid cravada accepted")
	}
	if !r.ExactVotes(a, []string{b, "c", b}) {
		t.Fatal("multiple cravadas rejected")
	}
	if len(r.Players[a].ExactTargets) != 2 || r.ExactVotes(a, []string{b}) {
		t.Fatal("duplicate votes counted or repeated submission accepted")
	}
	if !r.ExactVotes(b, []string{"c"}) || !r.ExactVotes("c", []string{b}) {
		t.Fatal("other votes rejected")
	}
	if r.Phase != PhaseFinal || r.Players[b].Score != 5 || r.Players["c"].Score != 5 || r.Players[a].Score != 2 {
		t.Fatal("multiple cravadas scored incorrectly")
	}
	r.Leave(b)
	r.Leave("c")
	ranking := r.ViewForPlayer(a)["ranking"].([]map[string]any)
	if len(ranking) != 3 || ranking[0]["name"] != "Beto" || ranking[1]["name"] != "Caio" || ranking[0]["score"] != 5 {
		t.Fatalf("ranking changed after departures: %v", ranking)
	}
}
