package escaladu

import (
	"fmt"
	"math/rand"
	"sort"
	"time"
)

func card(p *Player, id string) *SquadPlayer {
	for i := range p.Squad {
		if p.Squad[i].ID == id {
			return &p.Squad[i]
		}
	}
	return nil
}
func validLineup(p *Player) bool {
	f := formationByID(p.FormationID)
	if f == nil {
		return false
	}
	seen := map[string]bool{}
	for i, id := range p.Lineup {
		c := card(p, id)
		if c == nil || seen[id] || !contains(c.Slots, f.Slots[i]) {
			return false
		}
		seen[id] = true
	}
	return true
}
func (r *Room) pendingPlacement() bool {
	for _, p := range r.Players {
		if p.PendingID != "" {
			return true
		}
	}
	return false
}
func (r *Room) openSlot(p *Player, c Footballer) string {
	f := formationByID(p.FormationID)
	if f == nil {
		return ""
	}
	for i, pos := range f.Slots {
		if p.Lineup[i] == "" && contains(c.Slots, pos) {
			return pos
		}
	}
	if validLineup(p) && len(p.Squad) < 7 {
		for _, pos := range f.Slots {
			if contains(c.Slots, pos) {
				return "BENCH"
			}
		}
	}
	return ""
}
func (r *Room) canFit(p *Player, c Footballer) bool {
	return p != nil && len(p.Squad) < 7 && p.PendingID == "" && r.openSlot(p, c) != ""
}
func (r *Room) allTeamsComplete() bool {
	for _, id := range r.Order {
		if len(r.Players[id].Squad) != 7 || !validLineup(r.Players[id]) || r.Players[id].PendingID != "" {
			return false
		}
	}
	return true
}

// Match every unoccupied starter slot to a distinct unsold card. Already placed
// players stay in their slots; hybrids are never counted twice.
type vacancy struct {
	owner string
	index int
	pos   string
}

func (r *Room) completion(candidates []Footballer) (map[vacancy]Footballer, bool) {
	slots := []vacancy{}
	for _, id := range r.Order {
		p := r.Players[id]
		f := formationByID(p.FormationID)
		if f == nil {
			return nil, false
		}
		for i, pos := range f.Slots {
			if p.Lineup[i] == "" {
				slots = append(slots, vacancy{id, i, pos})
			}
		}
	}
	assigned := map[string]int{}
	chosen := map[int]Footballer{}
	var visit func(int, map[string]bool) bool
	visit = func(s int, seen map[string]bool) bool {
		for _, c := range candidates {
			if r.Sold[c.ID] || seen[c.ID] || !contains(c.Slots, slots[s].pos) {
				continue
			}
			seen[c.ID] = true
			other, used := assigned[c.ID]
			if !used || visit(other, seen) {
				assigned[c.ID] = s
				chosen[s] = c
				return true
			}
		}
		return false
	}
	for s := range slots {
		if !visit(s, map[string]bool{}) {
			return nil, false
		}
	}
	result := map[vacancy]Footballer{}
	for i, c := range chosen {
		result[slots[i]] = c
	}
	return result, true
}
func (r *Room) purchaseSafe(p *Player, c Footballer) bool {
	pos := r.openSlot(p, c)
	if pos == "" {
		return false
	}
	f := formationByID(p.FormationID)
	idx := -1
	for i, s := range f.Slots {
		if s == pos && p.Lineup[i] == "" {
			idx = i
			p.Lineup[i] = c.ID
			break
		}
	}
	old := r.Sold[c.ID]
	r.Sold[c.ID] = true
	_, ok := r.completion(r.AuctionPool)
	r.Sold[c.ID] = old
	if idx >= 0 {
		p.Lineup[idx] = ""
	}
	return ok
}

func (r *Room) Start(id string, now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if r.Phase != PhaseLobby || p == nil || !p.Host || len(r.Order) < 2 {
		return false
	}
	for _, pid := range r.Order {
		q := r.Players[pid]
		if formationByID(q.FormationID) == nil || representativeByID(q.RepresentativeID) == nil {
			return false
		}
	}
	candidates := preferredCatalog(OffersPerPlayer * len(r.Order))
	allocation, ok := r.completion(candidates)
	if !ok {
		r.PhaseMessage = "Estas formações exigem mais atletas de uma posição do que existem na lista. Redistribuam as formações."
		r.touch()
		return false
	}
	used := map[string]bool{}
	r.AuctionPool = nil
	for _, c := range allocation {
		if !used[c.ID] {
			used[c.ID] = true
			r.AuctionPool = append(r.AuctionPool, c)
		}
	}
	minimum := map[string]int{"GOL": len(r.Order), "DEF": 2 * len(r.Order), "MC": len(r.Order), "ATA": 2 * len(r.Order)}
	for len(r.AuctionPool) < OffersPerPlayer*len(r.Order) {
		counts := map[string]int{}
		for _, c := range r.AuctionPool {
			for _, pos := range c.Slots {
				counts[pos]++
			}
		}
		best := -1
		bestScore := 0
		for i, c := range candidates {
			if used[c.ID] {
				continue
			}
			score := 0
			for _, pos := range c.Slots {
				if counts[pos] < minimum[pos] {
					score++
				}
			}
			if score > bestScore {
				best, bestScore = i, score
			}
		}
		if best < 0 {
			break
		}
		c := candidates[best]
		used[c.ID] = true
		r.AuctionPool = append(r.AuctionPool, c)
	}
	for _, c := range candidates {
		if len(r.AuctionPool) >= 7*len(r.Order) {
			break
		}
		if !used[c.ID] {
			used[c.ID] = true
			r.AuctionPool = append(r.AuctionPool, c)
		}
	}
	rand.Shuffle(len(r.AuctionPool), func(i, j int) { r.AuctionPool[i], r.AuctionPool[j] = r.AuctionPool[j], r.AuctionPool[i] })
	r.AuctionIndex = 0
	r.Phase = PhaseAuction
	r.beginAuction(now)
	r.touch()
	return true
}
func (r *Room) resolveAuction(now time.Time) {
	if p := r.Players[r.HighBidder]; p != nil && r.canFit(p, r.CurrentAuction) {
		p.Budget -= r.HighBid
		p.Squad = append(p.Squad, SquadPlayer{Footballer: r.CurrentAuction, Price: r.HighBid})
		p.PendingID = r.CurrentAuction.ID
		r.HighBidder = ""
		r.Sold[r.CurrentAuction.ID] = true
		r.PhaseMessage = fmt.Sprintf("%s contratou %s por %d", p.Name, r.CurrentAuction.Name, r.HighBid)
		r.PlacementDeadline = now.Add(30 * time.Second)
		r.AuctionDeadline = time.Time{}
		return
	}
	r.nextOffer(now)
}
func (r *Room) nextOffer(now time.Time) {
	r.AuctionIndex++
	if r.allTeamsComplete() || r.AuctionIndex >= len(r.AuctionPool) {
		r.finishAuction()
		return
	}
	r.beginAuction(now)
}
func (r *Room) finishAuction() {
	candidates := append([]Footballer(nil), r.AuctionPool...)
	sort.SliceStable(candidates, func(i, j int) bool { return candidates[i].Overall < candidates[j].Overall })
	// Processing constrained slots first preserves a complete matching while giving
	// each missing slot the lowest available compatible rating that stays feasible.
	for _, id := range r.Order {
		p := r.Players[id]
		f := formationByID(p.FormationID)
		for i, pos := range f.Slots {
			if p.Lineup[i] != "" {
				continue
			}
			for _, c := range candidates {
				if r.Sold[c.ID] || !contains(c.Slots, pos) {
					continue
				}
				p.Lineup[i] = c.ID
				r.Sold[c.ID] = true
				if _, ok := r.completion(candidates); ok {
					p.Squad = append(p.Squad, SquadPlayer{Footballer: c, Slot: pos})
					break
				}
				p.Lineup[i] = ""
				r.Sold[c.ID] = false
			}
		}
	}
	for _, id := range r.Order {
		p := r.Players[id]
		for _, c := range candidates {
			if len(p.Squad) == 7 {
				break
			}
			if !r.Sold[c.ID] {
				p.Squad = append(p.Squad, SquadPlayer{Footballer: c, Slot: "BENCH"})
				r.Sold[c.ID] = true
			}
		}
		p.Ready = p.Departed
	}
	r.Rounds = makeSchedule(r.Order)
	r.CurrentRound = 0
	r.Phase = PhaseTactics
	r.AuctionDeadline = time.Time{}
	r.PhaseMessage = "Elencos completos: cinco titulares e dois reservas. Defina suas táticas."
}
func (r *Room) Place(id, cardID string, target int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if p == nil || r.Phase != PhaseAuction || target < 0 || target > 6 {
		return false
	}
	c := card(p, cardID)
	if c == nil {
		return false
	}
	if p.PendingID != "" && p.PendingID != cardID {
		return false
	}
	if r.HighBidder == id && p.PendingID == "" {
		return false
	}
	old := p.Lineup
	source := -1
	for i, x := range old {
		if x == cardID {
			source = i
		}
	}
	if target < 5 {
		f := formationByID(p.FormationID)
		if !contains(c.Slots, f.Slots[target]) {
			return false
		}
		other := card(p, old[target])
		if other != nil {
			if source < 0 || !contains(other.Slots, f.Slots[source]) {
				return false
			}
			p.Lineup[source] = other.ID
		} else if source >= 0 {
			p.Lineup[source] = ""
		}
		p.Lineup[target] = cardID
	} else {
		if !validLineup(p) {
			return false
		}
		if source >= 0 {
			return false
		}
	}
	if _, ok := r.completion(r.AuctionPool); !ok {
		p.Lineup = old
		return false
	}
	if p.PendingID == cardID {
		p.PendingID = ""
		r.nextOffer(time.Now())
	}
	r.touch()
	return true
}
func (r *Room) AdvanceExpired(now time.Time) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	changed := false
	if r.Phase == PhaseAuction {
		if r.pendingPlacement() {
			if !now.Before(r.PlacementDeadline) {
				for _, id := range r.Order {
					p := r.Players[id]
					if p.PendingID == "" {
						continue
					}
					c := card(p, p.PendingID)
					if c != nil {
						for i, pos := range formationByID(p.FormationID).Slots {
							if p.Lineup[i] == "" && contains(c.Slots, pos) {
								p.Lineup[i] = c.ID
								break
							}
						}
					}
					p.PendingID = ""
				}
				r.nextOffer(now)
				changed = true
			}
		} else if !now.Before(r.AuctionDeadline) {
			r.resolveAuction(now)
			changed = true
		}
	}
	if r.Phase == PhaseLeague {
		for _, f := range r.activeFixtures() {
			if !f.Done && (r.Players[f.HomeID].Departed || r.Players[f.AwayID].Departed) {
				f.Done = true
				if !r.Players[f.HomeID].Departed {
					f.WinnerID = f.HomeID
				} else if !r.Players[f.AwayID].Departed {
					f.WinnerID = f.AwayID
				}
				f.Events = append(f.Events, MatchEvent{Kind: "end", Text: "Partida encerrada por desistência"})
				changed = true
			}
			if f.Started && !f.Done {
				target := min(90, int(now.Sub(f.StartedAt)*90/MatchDuration))
				before := f.Tick
				for f.Tick < target && !f.Done {
					r.matchTick(f)
				}
				changed = changed || f.Tick != before
			}
		}
		if r.FinalFixture != nil && r.FinalFixture.Done {
			r.Phase = PhaseFinal
			r.ChampionID = r.FinalFixture.WinnerID
		}
	}
	if changed {
		r.touch()
	}
	return changed
}
