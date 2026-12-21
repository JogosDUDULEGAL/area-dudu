package escaladu

import (
	"fmt"
	"time"
)

type Penalty struct {
	ID          string
	Side        int
	Kicker      string
	OpenAt      time.Time
	RevealUntil time.Time
	Choices     [2]int
	Resolved    bool
	Goal        bool
	Shootout    bool
}

func (r *Room) openPenalty(f *Fixture, side int, shootout bool) {
	i := pickActor(f.Sides[side], f.RNG, true)
	if i < 0 {
		return
	}
	f.Penalty = &Penalty{ID: fmt.Sprintf("%s-%d-%d", f.ID, f.Tick, len(f.ShootoutHistory[0])+len(f.ShootoutHistory[1])), Side: side, Kicker: f.Sides[side].Actors[i].Card.Name, OpenAt: time.Now().Add(1500 * time.Millisecond), Choices: [2]int{-1, -1}, Shootout: shootout}
}
func (r *Room) PenaltyChoice(id, fixtureID, penaltyID string, corner int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if corner < 0 || corner > 4 || r.Phase != PhaseLeague {
		return false
	}
	for _, f := range r.activeFixtures() {
		p := f.Penalty
		if f.ID != fixtureID || f.Done || p == nil || p.ID != penaltyID || p.Resolved || time.Now().Before(p.OpenAt) {
			continue
		}
		side := -1
		if id == f.HomeID {
			side = 0
		} else if id == f.AwayID {
			side = 1
		}
		if side < 0 || p.Choices[side] >= 0 {
			return false
		}
		p.Choices[side] = corner
		if p.Choices[0] >= 0 && p.Choices[1] >= 0 {
			p.Resolved = true
			p.Goal = p.Choices[0] != p.Choices[1]
			p.RevealUntil = time.Now().Add(2500 * time.Millisecond)
		}
		r.touch()
		return true
	}
	return false
}
func (r *Room) advancePenalty(f *Fixture, now time.Time) {
	p := f.Penalty
	if p == nil || !p.Resolved || now.Before(p.RevealUntil) {
		return
	}
	ids := [2]string{f.HomeID, f.AwayID}
	text := "Pênalti desperdiçado por " + p.Kicker
	kind := "penaltyMiss"
	if p.Goal {
		text = "⚽ Gol de pênalti! " + p.Kicker
		kind = "goal"
	}
	if p.Shootout {
		f.ShootoutHistory[p.Side] = append(f.ShootoutHistory[p.Side], p.Goal)
		kind = "shootout"
		if p.Goal {
			text = "✅ " + p.Kicker + " converteu"
		} else {
			text = "❌ " + p.Kicker + " desperdiçou"
		}
	} else if p.Goal {
		if p.Side == 0 {
			f.HomeGoals++
		} else {
			f.AwayGoals++
		}
	}
	f.Events = append(f.Events, MatchEvent{Kind: kind, Text: text, TeamID: ids[p.Side], Minute: f.Tick, Second: f.Tick * 40 / 90})
	f.Penalty = nil
	if p.Shootout {
		score := [2]int{}
		for s, history := range f.ShootoutHistory {
			for _, goal := range history {
				if goal {
					score[s]++
				}
			}
		}
		a, b := len(f.ShootoutHistory[0]), len(f.ShootoutHistory[1])
		win := -1
		if a <= 5 && b <= 5 {
			if score[0] > score[1]+5-b {
				win = 0
			}
			if score[1] > score[0]+5-a {
				win = 1
			}
		}
		if a == b && a >= 5 && score[0] != score[1] {
			if score[0] > score[1] {
				win = 0
			} else {
				win = 1
			}
		}
		if win >= 0 {
			f.Done = true
			f.WinnerID = ids[win]
			f.Events = append(f.Events, MatchEvent{Kind: "end", Text: "Vitória nos pênaltis: " + r.teamName(f.WinnerID), Minute: 90, Second: 40})
			return
		}
		r.openPenalty(f, 1-p.Side, true)
	}
}
func (r *Room) penaltyView(f *Fixture, id string) any {
	p := f.Penalty
	if p == nil {
		return nil
	}
	side := -1
	if f.HomeID == id {
		side = 0
	} else if f.AwayID == id {
		side = 1
	}
	v := map[string]any{"id": p.ID, "side": p.Side, "kicker": p.Kicker, "openAt": p.OpenAt.UnixMilli(), "revealUntil": p.RevealUntil.UnixMilli(), "resolved": p.Resolved, "shootout": p.Shootout, "history": f.ShootoutHistory}
	if side >= 0 {
		v["mySide"], v["attacking"], v["chosen"] = side, side == p.Side, p.Choices[side] >= 0
	}
	if p.Resolved {
		v["choices"], v["goal"] = p.Choices, p.Goal
	}
	return v
}
