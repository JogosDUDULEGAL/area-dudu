package escaladu

import (
	"fmt"
	"time"
)

func (r *Room) sourceCards() []Footballer {
	if r.Catalog != nil {
		return r.Catalog
	}
	return footballers
}
func (r *Room) maxPlayers() int { return min(MaxPlayers, len(r.sourceCards())/OffersPerPlayer) }
func (r *Room) bidLimit(p *Player) int {
	if p == nil {
		return 0
	}
	return max(0, p.Budget-max(0, 5-len(p.Squad)-1))
}
func (r *Room) eligible(id string) bool {
	p := r.Players[id]
	return p != nil && !p.Departed && r.HighBidder != id && r.canFit(p, r.CurrentAuction) && r.bidLimit(p) > r.HighBid && r.purchaseSafe(p, r.CurrentAuction)
}
func (r *Room) anyEligible() bool {
	for _, id := range r.Order {
		if r.eligible(id) {
			return true
		}
	}
	return false
}
func (r *Room) autoResolveAuction(now time.Time) {
	if r.Phase != PhaseAuction || r.pendingPlacement() {
		return
	}
	if r.allTeamsComplete() {
		r.finishAuction()
		return
	}
	if r.NoBuyer {
		return
	}
	for _, id := range r.Order {
		if r.eligible(id) && !r.Passed[id] {
			return
		}
	}
	r.resolveAuction(now)
}
func (r *Room) validCompetition(limit, cup int) bool {
	n := len(r.Order)
	if cup != 2 && cup != 4 && cup != 8 && cup != 16 {
		return false
	}
	if cup > n {
		return false
	}
	return limit == 0 || ((limit == 3 || limit == 5 || limit == 10) && limit <= n-1)
}
func (r *Room) competitionEditable() bool {
	if r.Phase == PhaseLobby || r.Phase == PhaseTactics {
		return true
	}
	if r.Phase != PhaseLeague || r.CurrentRound != 0 || len(r.CupRounds) > 0 {
		return false
	}
	for _, round := range r.Rounds {
		for _, f := range round {
			if f.Started || f.Done {
				return false
			}
		}
	}
	return true
}
func (r *Room) Competition(id string, limit, cup int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if p == nil || !p.Host || !r.competitionEditable() || !r.validCompetition(limit, cup) {
		return false
	}
	r.LeagueLimit, r.CupSize = limit, cup
	if r.Phase == PhaseTactics || r.Phase == PhaseLeague {
		r.Rounds = makeSchedule(r.Order)
		if limit > 0 {
			r.Rounds = r.Rounds[:limit]
		}
		for _, p := range r.Players {
			p.Ready = p.Departed
		}
		r.FixtureReady = map[string]map[string]bool{}
	}
	r.touch()
	return true
}
func (r *Room) NextRound(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if p == nil || !p.Host || r.Phase != PhaseLeague || !r.roundComplete() {
		return false
	}
	if len(r.CupRounds) > 0 {
		previous := r.activeFixtures()
		if len(previous) == 1 {
			return false
		}
		winners := []string{}
		for _, f := range previous {
			if f.WinnerID == "" {
				return false
			}
			winners = append(winners, f.WinnerID)
		}
		next := []*Fixture{}
		for i := 0; i < len(winners); i += 2 {
			next = append(next, &Fixture{ID: fmt.Sprintf("cup-%d-%d", r.CupRound+1, i), HomeID: winners[i], AwayID: winners[i+1], Final: true})
		}
		r.CupRounds = append(r.CupRounds, next)
		r.CupRound++
		r.BracketVersion++
		r.BracketReadyAt = time.Now().Add(3 * time.Second)
	} else if r.CurrentRound+1 < len(r.Rounds) {
		r.CurrentRound++
	} else {
		table := r.standings()
		seeds := []string{}
		for i := 0; i < r.CupSize; i++ {
			seeds = append(seeds, table[i].PlayerID)
		}
		first := []*Fixture{}
		for i := 0; i < len(seeds)/2; i++ {
			first = append(first, &Fixture{ID: fmt.Sprintf("cup-0-%d", i), HomeID: seeds[i], AwayID: seeds[len(seeds)-1-i], Final: true})
		}
		r.CupRounds = [][]*Fixture{first}
		r.CupRound = 0
	}
	r.touch()
	return true
}
func (r *Room) bracketView() [][]map[string]any {
	result := [][]map[string]any{}
	for _, round := range r.CupRounds {
		rows := []map[string]any{}
		for _, f := range round {
			rows = append(rows, map[string]any{"id": f.ID, "home": r.teamName(f.HomeID), "away": r.teamName(f.AwayID), "homeId": f.HomeID, "awayId": f.AwayID, "homeGoals": f.HomeGoals, "awayGoals": f.AwayGoals, "done": f.Done, "winnerId": f.WinnerID})
		}
		result = append(result, rows)
	}
	return result
}
func (r *Room) Restart(id string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if p == nil || !p.Host || r.Phase != PhaseFinal {
		return false
	}
	r.Phase = PhaseLobby
	r.AuctionPool = nil
	r.Sold = map[string]bool{}
	r.Passed = map[string]bool{}
	r.Rounds = nil
	r.CupRounds = nil
	r.CupRound = 0
	r.CurrentRound = 0
	r.FinalFixture = nil
	r.FixtureReady = map[string]map[string]bool{}
	r.ChampionID = ""
	r.HighBidder = ""
	r.HighBid = 0
	r.PhaseMessage = "Novo campeonato: confirme as escolhas e comece o leilão"
	r.BracketVersion = 0
	r.BracketReadyAt = time.Time{}
	r.AuctionIndex = 0
	r.NoBuyer = false
	remaining := []string{}
	for _, pid := range r.Order {
		q := r.Players[pid]
		if q.Departed {
			delete(r.Players, pid)
			continue
		}
		q.Squad = nil
		q.Lineup = [5]string{}
		q.Budget = StartingBudget
		q.Ready = false
		q.PendingID = ""
		q.Tactics = DefaultTactics()
		remaining = append(remaining, pid)
	}
	r.Order = remaining
	if !r.validCompetition(r.LeagueLimit, r.CupSize) {
		r.LeagueLimit = 0
		r.CupSize = 2
	}
	r.touch()
	return true
}
