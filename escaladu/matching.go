package escaladu

import "strings"

// Cards have six capability profiles. Flow over profile counts is equivalent to
// individual-card matching, but keeps eligibility checks cheap for 30 bidders.
func (r *Room) completion(candidates []Footballer) (map[vacancy]Footballer, bool) {
	positions := []string{"GOL", "DEF", "MC", "ATA"}
	slots := map[string][]vacancy{}
	needed := 0
	for _, id := range r.Order {
		p := r.Players[id]
		f := formationByID(p.FormationID)
		if f == nil {
			return nil, false
		}
		for i, pos := range f.Slots {
			if p.Lineup[i] == "" {
				slots[pos] = append(slots[pos], vacancy{id, i, pos})
				needed++
			}
		}
	}
	if needed == 0 {
		return map[vacancy]Footballer{}, true
	}
	keys := []string{}
	groups := map[string][]Footballer{}
	seen := map[string]bool{}
	for _, c := range candidates {
		if r.Sold[c.ID] || seen[c.ID] {
			continue
		}
		seen[c.ID] = true
		k := strings.Join(c.Slots, "/")
		if _, ok := groups[k]; !ok {
			keys = append(keys, k)
		}
		groups[k] = append(groups[k], c)
	}
	n := 2 + len(keys) + 4
	source, sink := n-2, n-1
	capacity := make([][]int, n)
	for i := range capacity {
		capacity[i] = make([]int, n)
	}
	for i, k := range keys {
		capacity[source][i] = len(groups[k])
		for j, pos := range positions {
			if contains(groups[k][0].Slots, pos) {
				capacity[i][len(keys)+j] = len(groups[k])
			}
		}
	}
	for j, pos := range positions {
		capacity[len(keys)+j][sink] = len(slots[pos])
	}
	flow := 0
	for {
		parent := make([]int, n)
		for i := range parent {
			parent[i] = -1
		}
		parent[source] = source
		queue := []int{source}
		for len(queue) > 0 && parent[sink] < 0 {
			u := queue[0]
			queue = queue[1:]
			for v, c := range capacity[u] {
				if c > 0 && parent[v] < 0 {
					parent[v] = u
					queue = append(queue, v)
				}
			}
		}
		if parent[sink] < 0 {
			break
		}
		amount := needed
		for v := sink; v != source; v = parent[v] {
			amount = min(amount, capacity[parent[v]][v])
		}
		for v := sink; v != source; v = parent[v] {
			u := parent[v]
			capacity[u][v] -= amount
			capacity[v][u] += amount
		}
		flow += amount
	}
	if flow < needed {
		return nil, false
	}
	result := map[vacancy]Footballer{}
	for i, k := range keys {
		cards := groups[k]
		for j, pos := range positions {
			amount := capacity[len(keys)+j][i]
			for count := 0; count < amount; count++ {
				slot := slots[pos][0]
				slots[pos] = slots[pos][1:]
				result[slot] = cards[0]
				cards = cards[1:]
			}
		}
	}
	return result, true
}
