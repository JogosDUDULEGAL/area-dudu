package escaladu

import (
	"math"
	"math/rand"
	"sort"
)

// Rating quotas are global. Scarce bands spill into the nearest available band.
// The starter matching may override quotas when formation coverage requires it.
func preferredCatalog(total int) []Footballer {
	return preferredFrom(footballers, total)
}
func preferredFrom(source []Footballer, total int) []Footballer {
	groups := [5][]Footballer{}
	for _, c := range source {
		b := 4
		if c.Overall >= 89 {
			b = 0
		} else if c.Overall >= 86 {
			b = 1
		} else if c.Overall >= 84 {
			b = 2
		} else if c.Overall >= 82 {
			b = 3
		}
		groups[b] = append(groups[b], c)
	}
	proportions := [5]float64{.10, .20, .30, .25, .15}
	quota := [5]int{}
	remainder := []int{0, 1, 2, 3, 4}
	sum := 0
	for i, p := range proportions {
		quota[i] = int(math.Floor(p * float64(total)))
		sum += quota[i]
	}
	sort.SliceStable(remainder, func(i, j int) bool {
		a, b := remainder[i], remainder[j]
		return proportions[a]*float64(total)-float64(quota[a]) > proportions[b]*float64(total)-float64(quota[b])
	})
	for i := 0; i < total-sum; i++ {
		quota[remainder[i%5]]++
	}
	if total >= 14 && rand.Intn(5) == 0 {
		from, to := rand.Intn(5), rand.Intn(5)
		if quota[from] > 0 {
			quota[from]--
			quota[to]++
		}
	}
	for b := range groups {
		rand.Shuffle(len(groups[b]), func(i, j int) { groups[b][i], groups[b][j] = groups[b][j], groups[b][i] })
	}
	selected := []Footballer{}
	for b, wanted := range quota {
		for n := 0; n < wanted; n++ {
			found := -1
			for distance := 0; distance < 5 && found < 0; distance++ {
				for _, k := range []int{b - distance, b + distance} {
					if k >= 0 && k < 5 && len(groups[k]) > 0 {
						found = k
						break
					}
				}
			}
			if found >= 0 {
				selected = append(selected, groups[found][0])
				groups[found] = groups[found][1:]
			}
		}
	}
	rand.Shuffle(len(selected), func(i, j int) { selected[i], selected[j] = selected[j], selected[i] })
	for _, rest := range groups {
		selected = append(selected, rest...)
	}
	return selected
}
