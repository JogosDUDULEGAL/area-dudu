package escaladu

import (
	"fmt"
	"math"
	"math/rand"
	"time"
)

const BalanceVersion = "tactics-v2-interactive"

type Tactics struct {
	Plan     int  `json:"plan"`
	Style    int  `json:"style"`
	Conduct  int  `json:"conduct"`
	Pressure int  `json:"pressure"`
	Tempo    int  `json:"tempo"`
	Marking  int  `json:"marking"`
	Offside  bool `json:"offside"`
}

func DefaultTactics() Tactics { return Tactics{Plan: 1, Style: 2, Conduct: 1, Pressure: 50, Tempo: 50} }
func (t Tactics) valid() bool {
	return t.Plan >= 0 && t.Plan < 5 && t.Style >= 0 && t.Style < 5 && t.Conduct >= 0 && t.Conduct < 4 && t.Pressure >= 0 && t.Pressure <= 100 && t.Tempo >= 0 && t.Tempo <= 100 && t.Marking >= 0 && t.Marking < 2
}

var offsets = map[string][6]int{"DEF": {-4, -22, -4, -6, 5, 6}, "MC": {-2, -6, 5, 3, -8, -3}, "ATA": {3, 4, -8, 2, -32, -8}, "DEF/MC": {-3, -15, 3, -1, 2, 1}, "MC/ATA": {2, 1, 2, 2, -28, -9}, "GOL": {1, 4, -1, -5, 1, -15}}

func Attributes(c Footballer) [6]int {
	a := offsets[c.Position]
	for i := range a {
		a[i] = min(99, max(1, a[i]+c.Overall))
	}
	return a
}
func clamp(x, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, x)) }
func band(n int) int                  { return min(n/20, 4) }

var matrixA = [6][5]float64{{1, 1, 2, 1, 1}, {-1, 2, 1, 0, 2}, {2, -2, 1, 2, -1}, {1, -1, 2, 1, 1}, {1, 1, 0, 2, 1}, {1, -1, -1, 2, -1}}
var matrixB = [6][5]float64{{-1, 0, 1, 2, 1}, {0, 1, 2, 1, 0}, {1, 1, 1, 1, 0}, {-2, -2, 0, 1, 2}, {1, 2, 1, 0, -1}, {2, 2, 1, -1, -2}}
var matrixC = [6][5]float64{{-1, 0, 1, 2, 1}, {-1, 0, 2, 2, 1}, {0, 1, 1, 0, -1}, {-2, -1, 0, 1, 2}, {1, 2, 1, 0, -1}, {2, 2, 0, -1, -2}}
var matrixD = [6][5]float64{{-1, 0, 1, 2, 1}, {0, 1, 2, 2, 1}, {0, -1, -2, 2, 1}, {-2, -1, 0, 2, 1}, {1, 2, 1, 1, 0}, {2, 1, 0, 1, -1}}
var matrixE = [6][3]float64{{1, 0, -1}, {2, 1, -1}, {1, 0, 1}, {0, -1, -2}, {2, 1, 2}, {2, 0, 0}}
var matrixF = [5][5]float64{{1, 1, 1, 1, 0}, {-1, 0, 2, 2, 0}, {-2, -1, 1, 2, 2}, {2, 2, 1, 0, -2}, {-1, 0, 1, 1, 1}}
var matrixG = [5][5]float64{{-1, -1, 0, 2, 1}, {0, 1, 2, 2, 0}, {-1, 0, 1, 2, 1}, {-2, -2, 0, 2, 2}, {-1, 0, 1, 1, 1}}
var matrixH = [5][4]float64{{1, 0, -1, -2}, {1, 1, 0, -1}, {0, 1, 1, 0}, {-1, 0, 2, 1}, {-2, 0, 1, 0}}
var matrixI = [5][5]float64{{2, 1, 0, -1, -2}, {1, 2, 1, 0, -1}, {0, 1, 2, 1, 0}, {-1, 0, 1, 2, 1}, {-2, -1, 0, 1, 2}}
var matrixJ = [5][5]float64{{0, 0, 0, -1, 1}, {0, 0, 1, 0, -1}, {0, -1, 0, 1, 0}, {1, 0, -1, 0, 0}, {-1, 1, 0, 0, 0}}
var matrixK = map[string][5]float64{"DEF": {1, 0, -1, 2, -2}, "DEF/MC": {2, 1, 0, 2, -1}, "MC": {0, 2, 1, 1, 1}, "MC/ATA": {1, 2, 2, 2, 2}, "ATA": {2, -1, 2, 2, 2}}
var matrixL = map[string][5]float64{"DEF": {2, 2, 1, 0, -1}, "DEF/MC": {2, 2, 2, 1, 0}, "MC": {0, 1, 2, 2, 1}, "MC/ATA": {-1, 0, 2, 2, 2}, "ATA": {-2, -1, 1, 2, 2}}
var weightsO = [5][3][6]float64{{{15, 0, 40, 10, 20, 15}, {15, 10, 35, 20, 5, 15}, {25, 30, 10, 10, 0, 25}}, {{10, 0, 40, 20, 25, 5}, {10, 10, 40, 35, 0, 5}, {15, 25, 25, 30, 0, 5}}, {{25, 0, 30, 15, 20, 10}, {25, 10, 30, 30, 0, 5}, {30, 25, 15, 25, 0, 5}}, {{20, 0, 20, 5, 35, 20}, {20, 10, 35, 20, 5, 10}, {35, 35, 10, 15, 0, 5}}, {{10, 0, 30, 10, 35, 15}, {10, 35, 25, 20, 0, 10}, {15, 50, 10, 20, 0, 5}}}
var weightsP = [6][6]float64{{15, 20, 20, 5, 25, 15}, {20, 30, 15, 0, 30, 5}, {20, 20, 25, 5, 25, 5}, {20, 30, 10, 0, 25, 15}, {30, 25, 25, 0, 15, 5}, {10, 15, 10, 45, 15, 5}}
var posWeights = [5][3]float64{{1, 1, 2}, {1, 2, 1}, {1, 2, 2}, {2, 1, 2}, {1, 2, 2}}

func weighted(a [6]int, w [6]float64) float64 {
	v := 0.
	for i, n := range a {
		v += float64(n) * w[i] / 100
	}
	return v
}

type MatchActor struct {
	Card   Footballer
	Slot   string
	Energy float64
	Yellow int
	Out    bool
}
type MatchSide struct {
	Tactics   Tactics
	Formation string
	Actors    []MatchActor
}

func (s *MatchSide) counts() map[string]int {
	v := map[string]int{}
	for _, a := range s.Actors {
		if !a.Out {
			v[a.Slot]++
		}
	}
	return v
}
func (s *MatchSide) quality() float64 {
	q, n := 0., 0
	for _, a := range s.Actors {
		if !a.Out {
			q += float64(a.Card.Overall) - .06*(100-a.Energy)
			n++
		}
	}
	if n == 0 {
		return 0
	}
	return q/float64(n) - 3.5*float64(5-n)
}
func (s *MatchSide) fit(o *MatchSide) float64 {
	t := s.Tactics
	pm, vm, al, den, n, ag := 0., 0., 0., 0., 0., 0.
	for _, a := range s.Actors {
		if a.Out {
			continue
		}
		attrs := Attributes(a.Card)
		ov := float64(a.Card.Overall)
		if a.Slot == "GOL" {
			ag = clamp((weighted(attrs, weightsP[o.Tactics.Plan])-ov)/5, -2, 2)
			if t.Plan == 0 {
				ag = .7*ag + .3*clamp((weighted(attrs, weightsP[5])-ov)/5, -2, 2)
			}
			continue
		}
		idx := map[string]int{"DEF": 0, "MC": 1, "ATA": 2}[a.Slot]
		w := posWeights[t.Plan][idx]
		pm += w * matrixK[a.Card.Position][t.Plan]
		vm += matrixL[a.Card.Position][t.Style]
		al += w * clamp((weighted(attrs, weightsO[t.Plan][idx])-ov)/5, -2, 2)
		den += w
		n++
	}
	if den == 0 {
		return 0
	}
	return clamp(.45*pm/den+.25*vm/n+.2*al/den+.1*ag, -2, 2)
}
func (s *MatchSide) counter(o *MatchSide) float64 {
	t, b := s.Tactics, o.Tactics
	a, c := s.counts(), o.counts()
	u := 0.
	switch t.Plan {
	case 0:
		if len(o.active()) >= 3 {
			if b.Pressure >= 80 {
				u += 1.5
			} else if b.Pressure >= 60 {
				u++
			}
		}
	case 3:
		if b.Style == 4 {
			u += 1.5
		} else if b.Style == 3 {
			u++
		}
		if b.Offside && b.Pressure >= 60 {
			u += .5
		}
	case 2:
		if b.Style == 0 && (a["ATA"] >= 2 || a["MC"] >= 2) {
			u++
		}
		if c["DEF"] >= 3 && b.Marking == 0 {
			u -= .5
		}
	case 4:
		n := 0
		for _, p := range s.Actors {
			if !p.Out && p.Slot != "GOL" && Attributes(p.Card)[1] >= 84 {
				n++
			}
		}
		if b.Style == 0 && n >= 2 {
			u++
		}
		if b.Pressure >= 80 {
			u -= .75
		}
	case 1:
		if b.Pressure < 40 {
			u++
		}
		if b.Pressure >= 60 {
			if t.Tempo < 40 {
				u -= .75
			} else if t.Tempo >= 60 {
				u += .5
			}
		}
		if c["MC"] == 0 {
			u += .5
		}
	}
	if b.Offside && (t.Plan == 0 || t.Plan == 3) && a["ATA"] > 0 {
		speed := 0.
		for _, p := range s.Actors {
			if !p.Out && p.Slot == "ATA" {
				speed += float64(Attributes(p.Card)[0] - p.Card.Overall)
			}
		}
		if speed/float64(a["ATA"]) >= 2 && t.Tempo >= 60 {
			u += .75
		} else {
			u -= .5
		}
	}
	if t.Marking == 1 {
		if c["ATA"] == 1 && a["DEF"] >= 2 {
			u += .5
		}
		if c["ATA"] >= 2 && (b.Plan == 1 || b.Plan == 2) {
			u -= .5
		}
	}
	if t.Pressure >= 60 && b.Tempo < 40 && len(s.active())-a["GOL"] >= 3 {
		u += .75
	}
	if t.Style == 0 && a["DEF"] >= 2 && b.Style == 4 {
		u += .5
	}
	return clamp(u, -3, 3)
}
func (s *MatchSide) score(o *MatchSide, m float64) float64 {
	t := s.Tactics
	f := 0
	for i, x := range Formations {
		if x.ID == s.Formation {
			f = i
		}
	}
	p, v := band(t.Pressure), band(t.Tempo)
	c := s.counts()
	sy := (matrixF[t.Plan][t.Style] + matrixG[t.Plan][v] + matrixI[t.Style][p]) / 3
	line := 0.
	if t.Offside {
		line = matrixE[f][2]
		if c["DEF"] == 0 {
			line = -2
		} else if c["DEF"] == 1 {
			line = math.Min(line, -1)
		}
		if t.Style == 0 {
			sy -= 2
		} else if t.Style == 1 {
			sy--
		}
		if t.Pressure < 40 {
			sy--
		}
		if t.Pressure >= 60 && c["DEF"] >= 2 && t.Style >= 2 {
			sy++
		}
	}
	if t.Marking == 1 && t.Pressure >= 80 {
		sy -= .5
	}
	if t.Conduct == 3 && t.Pressure >= 80 {
		sy -= .5
	}
	return clamp(1.5*matrixA[f][t.Plan]+matrixB[f][t.Style]+.75*matrixC[f][p]+.75*matrixD[f][v]+.5*matrixE[f][t.Marking]+.5*line+.5*matrixH[p][t.Conduct]+1.25*clamp(sy, -2, 2)+1.5*s.fit(o)+1.5*m, -15, 15)
}
func (s *MatchSide) active() []int {
	a := []int{}
	for i, p := range s.Actors {
		if !p.Out {
			a = append(a, i)
		}
	}
	return a
}
func (r *Room) SetTactics(id string, t Tactics, confirm bool) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	p := r.Players[id]
	if p == nil || !t.valid() || (r.Phase != PhaseTactics && r.Phase != PhaseLeague) {
		return false
	}
	if r.Phase == PhaseLeague && (t.Conduct != p.Tactics.Conduct || t.Pressure != p.Tactics.Pressure || t.Tempo != p.Tactics.Tempo || t.Marking != p.Tactics.Marking || t.Offside != p.Tactics.Offside) {
		return false
	}
	for _, f := range r.activeFixtures() {
		if f.Started && !f.Done && (f.HomeID == id || f.AwayID == id) {
			return false
		}
	}
	if confirm {
		if len(p.Squad) != 5 || !validLineup(p) {
			return false
		}
		p.Ready = true
	}
	p.Tactics = t
	if r.Phase == PhaseTactics {
		all := true
		for _, pid := range r.Order {
			all = all && r.Players[pid].Ready
		}
		if all {
			r.Phase = PhaseLeague
		}
	}
	r.touch()
	return true
}
func (r *Room) LiveTactic(id, kind string, value int) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	if value < 0 || value > 4 {
		return false
	}
	for _, f := range r.activeFixtures() {
		side := -1
		if f.HomeID == id {
			side = 0
		} else if f.AwayID == id {
			side = 1
		}
		if side < 0 || !f.Started || f.Done {
			continue
		}
		k := 0
		if kind == "style" {
			k = 1
		} else if kind != "plan" {
			return false
		}
		f.LastChange[side][k] = f.Tick
		if k == 0 {
			f.Sides[side].Tactics.Plan = value
			r.Players[id].Tactics.Plan = value
		} else {
			f.Sides[side].Tactics.Style = value
			r.Players[id].Tactics.Style = value
		}
		r.touch()
		return true
	}
	return false
}
func (r *Room) simulate(f *Fixture, now time.Time) {
	f.Started = true
	f.StartedAt = now
	f.LastUpdate = now
	f.EndsAt = now.Add(MatchDuration)
	f.RNG = rand.New(rand.NewSource(rand.Int63()))
	f.Events = []MatchEvent{{Kind: "start", Text: "Bola rolando!", Minute: 0}}
	for k, id := range []string{f.HomeID, f.AwayID} {
		p := r.Players[id]
		s := &MatchSide{Tactics: p.Tactics, Formation: p.FormationID}
		for i, cid := range p.Lineup {
			c := card(p, cid)
			s.Actors = append(s.Actors, MatchActor{Card: c.Footballer, Slot: formationByID(p.FormationID).Slots[i], Energy: 100})
		}
		f.Sides[k] = s
		f.LastChange[k] = [2]int{-5, -5}
	}
	if f.RNG.Float64() < .25 {
		f.PenaltyTick = 5 + f.RNG.Intn(80)
		f.PenaltySide = f.RNG.Intn(2)
	}
	if f.Final {
		f.ForceDraw = f.RNG.Float64() < .25
	}
	probability := .10
	if f.Final {
		probability = .10 / .75
	}
	if !f.ForceDraw && f.RNG.Float64() < probability {
		a, b := f.Sides[0], f.Sides[1]
		m := clamp(matrixJ[a.Tactics.Plan][b.Tactics.Plan]+a.counter(b)-b.counter(a), -2, 2)
		advantage := .65*clamp((a.quality()-b.quality())/10, -1.3, 1.3) + .35*(a.score(b, m)-b.score(a, -m))/30
		if advantage == 0 {
			f.UpsetWinnerID = []string{f.HomeID, f.AwayID}[f.RNG.Intn(2)]
		} else if advantage > 0 {
			f.UpsetWinnerID = f.AwayID
		} else {
			f.UpsetWinnerID = f.HomeID
		}
	}
}
func rngPoisson(rng *rand.Rand, l float64) int {
	k, prod := 0, 1.
	for prod > math.Exp(-l) {
		prod *= rng.Float64()
		k++
	}
	return max(0, k-1)
}
func pickActor(s *MatchSide, rng *rand.Rand, shoot bool) int {
	weights := make([]float64, len(s.Actors))
	total := 0.
	for i, a := range s.Actors {
		if a.Out || a.Slot == "GOL" {
			continue
		}
		attrs := Attributes(a.Card)
		w := float64(attrs[4]) * map[string]float64{"DEF": 1.4, "MC": 1, "ATA": .4}[a.Slot] * (.75 + .25*a.Energy/100)
		if !shoot && a.Slot == "ATA" && s.Tactics.Pressure >= 60 {
			w *= .7 / .4
		}
		if shoot {
			w = float64(attrs[1]) * map[string]float64{"DEF": .25, "MC": .7, "ATA": 1.4}[a.Slot] * (.7 + .3*a.Energy/100)
			if s.Tactics.Plan == 4 {
				w = float64(attrs[1]) * map[string]float64{"DEF": .3, "MC": 1, "ATA": 1.2}[a.Slot] * (.7 + .3*a.Energy/100)
			}
		}
		weights[i] = w
		total += w
	}
	x := rng.Float64() * total
	for i, w := range weights {
		if w > 0 {
			x -= w
			if x <= 0 {
				return i
			}
		}
	}
	return -1
}
func (r *Room) matchTick(f *Fixture) {
	if f.Penalty != nil || f.Done {
		return
	}
	f.Tick++
	if f.PenaltyTick > 0 && f.Tick == f.PenaltyTick {
		r.openPenalty(f, f.PenaltySide, false)
		f.Events = append(f.Events, MatchEvent{TeamID: []string{f.HomeID, f.AwayID}[f.PenaltySide], Minute: f.Tick, Second: f.Tick * 40 / 90, Kind: "penalty", Text: "🥅 Pênalti! Preparando a cobrança"})
		return
	}
	a, b := f.Sides[0], f.Sides[1]
	m := clamp(matrixJ[a.Tactics.Plan][b.Tactics.Plan]+a.counter(b)-b.counter(a), -2, 2)
	z := .65*clamp((a.quality()-b.quality())/10, -1.3, 1.3) + .35*(a.score(b, m)-b.score(a, -m))/30
	pace := clamp(1+.05*float64(a.Tactics.Style+b.Tactics.Style-4)+.03*float64(band(a.Tactics.Tempo)+band(b.Tactics.Tempo)-4)+.02*float64(band(a.Tactics.Pressure)+band(b.Tactics.Pressure)-4), .72, 1.3)
	ids := [2]string{f.HomeID, f.AwayID}
	lambdas := [2]float64{2 * pace * math.Exp(1.2*z), 2 * pace * math.Exp(-1.2*z)}
	add := func(side int, kind, text string) {
		f.Events = append(f.Events, MatchEvent{TeamID: ids[side], Minute: f.Tick, Second: int(float64(f.Tick) * 40 / 90), Kind: kind, Text: text})
	}
	for side, s := range f.Sides {
		t := s.Tactics
		shots := math.Max(10*pace*(1+.1*float64(t.Style-2)+.05*float64(band(t.Tempo)-2)), lambdas[side]/.45)
		for n := rngPoisson(f.RNG, shots/90); n > 0; n-- {
			i := pickActor(s, f.RNG, true)
			if i < 0 {
				continue
			}
			who := s.Actors[i].Card.Name
			actionWeights := [5][5]int{{55, 15, 10, 15, 5}, {10, 55, 15, 10, 10}, {10, 15, 55, 10, 10}, {15, 10, 10, 60, 5}, {10, 20, 10, 10, 50}}
			roll := f.RNG.Intn(100)
			action := 0
			for j, w := range actionWeights[t.Plan] {
				roll -= w
				if roll < 0 {
					action = j
					break
				}
			}
			actionText := [5]string{"Após um lançamento direto, ", "Na troca de passes, ", "Pela jogada no corredor, ", "Em contra-ataque, ", "De longe, "}[action]
			if f.RNG.Float64() < lambdas[side]/shots {
				if side == 0 {
					f.HomeGoals++
				} else {
					f.AwayGoals++
				}
				add(side, "goal", "⚽ GOL! "+actionText+who+" marca para "+r.teamName(ids[side]))
			} else {
				outcomes := []string{"O goleiro defende o chute de ", "A defesa bloqueia a tentativa de ", "Passou para fora! Finalização de "}
				opponent := f.Sides[1-side]
				keeper, defense, count := 85., 0., 0.
				for _, actor := range opponent.Actors {
					if actor.Out {
						continue
					}
					attrs := Attributes(actor.Card)
					if actor.Slot == "GOL" {
						keeper = float64(attrs[0]+attrs[1]+attrs[2]+attrs[4]) / 4
					}
					if actor.Slot == "DEF" {
						defense += float64(attrs[4])
						count++
					}
				}
				if count > 0 {
					defense /= count
				}
				save, block, wide := 45*keeper/85, 25*defense/85, 30*math.Max(.5, float64(100-Attributes(s.Actors[i].Card)[1])/15)
				roll := f.RNG.Float64() * (save + block + wide)
				outcome := 2
				if roll < save {
					outcome = 0
				} else if roll < save+block {
					outcome = 1
				}
				add(side, "shot", outcomes[outcome]+who)
			}
		}
		abortRate := .6 / 90
		opponent := f.Sides[1-side]
		if opponent.Tactics.Offside {
			if opponent.counts()["DEF"] >= 2 {
				abortRate *= 2
			} else {
				abortRate *= 1.2
			}
		}
		if t.Plan == 0 || t.Plan == 3 {
			abortRate *= 1.5
		}
		if f.RNG.Float64() < abortRate {
			add(side, "offside", "Bandeira levantada: ataque interrompido por impedimento")
		}
		factors := [4]float64{.65, 1, 1.45, 1.9}
		for n := rngPoisson(f.RNG, 4*factors[t.Conduct]*(.75+.5*float64(t.Pressure)/100)/90); n > 0; n-- {
			i := pickActor(s, f.RNG, false)
			if i < 0 {
				break
			}
			p := &s.Actors[i]
			add(side, "foul", "Falta de "+p.Card.Name)
			red := f.RNG.Float64() < [4]float64{.001, .003, .01, .025}[t.Conduct]
			if !red && f.RNG.Float64() < [4]float64{.04, .09, .15, .22}[t.Conduct] {
				p.Yellow++
				add(side, "yellow", "🟨 Amarelo para "+p.Card.Name)
				red = p.Yellow >= 2
			}
			if red {
				p.Out = true
				add(side, "red", "🟥 Expulso: "+p.Card.Name)
			}
		}
		for i := range s.Actors {
			p := &s.Actors[i]
			if p.Out {
				continue
			}
			d := 5 + 4*float64(t.Pressure)/100
			if p.Slot != "GOL" {
				d = 9 + 16*math.Pow(float64(t.Pressure)/100, 2) + 7*math.Pow(float64(t.Tempo)/100, 2) + [4]float64{0, .5, 2, 4}[t.Conduct] + 2*math.Max(0, float64(t.Style-2))
				if t.Marking == 1 {
					d += 3
				}
				if t.Style == 4 && p.Slot == "ATA" {
					d += 2
				}
				d *= clamp(1+float64(85-Attributes(p.Card)[5])/100, .8, 1.35)
			}
			p.Energy = math.Max(0, p.Energy-d/90)
		}
		if len(s.active()) < 3 {
			f.Done = true
			f.WinnerID = ids[1-side]
			add(side, "end", "Partida encerrada por inferioridade numérica")
		}
	}
	if f.Tick == 45 {
		add(0, "halftime", "Intervalo — começa o segundo tempo")
	}
	if f.Tick >= 90 {
		addGoal := func(side int) {
			i := pickActor(f.Sides[side], f.RNG, true)
			name := "O ataque"
			if i >= 0 {
				name = f.Sides[side].Actors[i].Card.Name
			}
			if side == 0 {
				f.HomeGoals++
			} else {
				f.AwayGoals++
			}
			add(side, "goal", "⚽ Gol nos acréscimos! "+name)
		}
		if f.ForceDraw {
			for f.HomeGoals < f.AwayGoals {
				addGoal(0)
			}
			for f.AwayGoals < f.HomeGoals {
				addGoal(1)
			}
		} else if f.UpsetWinnerID != "" {
			side := 0
			if f.UpsetWinnerID == f.AwayID {
				side = 1
			}
			if side == 0 {
				for f.HomeGoals <= f.AwayGoals {
					addGoal(0)
				}
			} else {
				for f.AwayGoals <= f.HomeGoals {
					addGoal(1)
				}
			}
		} else if f.Final && f.HomeGoals == f.AwayGoals {
			addGoal(f.RNG.Intn(2))
		}
		f.Done = true
		if f.HomeGoals > f.AwayGoals {
			f.WinnerID = f.HomeID
		} else if f.AwayGoals > f.HomeGoals {
			f.WinnerID = f.AwayID
		} else if f.Final {
			f.Done = false
			r.openPenalty(f, 0, true)
		}
		if f.Penalty != nil && f.Penalty.Shootout {
			add(0, "shootoutStart", fmt.Sprintf("Tempo normal: %d × %d. Vamos para a disputa de pênaltis!", f.HomeGoals, f.AwayGoals))
		} else {
			add(0, "end", fmt.Sprintf("Fim de jogo: %d × %d", f.HomeGoals, f.AwayGoals))
		}
	}
}
