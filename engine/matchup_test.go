package engine

import "testing"

// matchupFG plays n games between teams 0 and 1 of a fresh league (seed 3) where
// team 0's starter in `slot` has the Defense rating def, and returns the field-goal
// percentage of team 1's starter in that same slot.
func matchupFG(t *testing.T, slot, def, n int) float64 {
	t.Helper()
	lg := GenerateLeague(3)
	a, b := lg.Teams[0], lg.Teams[1]
	// Pick the player now, edit him, then find where he sits afterwards.
	d := a.StarterSlots()[slot]
	d.Ratings.Defense = def
	seat := -1
	for k, p := range a.StarterSlots() {
		if p == d {
			seat = k
		}
	}
	if seat < 0 {
		t.Skip("the edited defender no longer starts")
	}
	opp := b.StarterSlots()[seat]
	r := NewRNG(99)
	var m, att int
	for i := 0; i < n; i++ {
		res := lg.SimGame(r, a, b)
		for _, l := range res.Away.Lines {
			if l.Player == opp {
				m += l.FGM
				att += l.FGA
			}
		}
	}
	return float64(m) / float64(att)
}

func TestMatchupStrongDefenderLowersHisMansFG(t *testing.T) {
	t.Parallel()
	n := 3000
	if testing.Short() {
		n = 1200
	}
	strong := matchupFG(t, 1, 99, n)
	weak := matchupFG(t, 1, 25, n)
	t.Logf("opposing SG FG%%: vs strong %.3f, vs weak %.3f", strong, weak)
	if strong >= weak-0.01 {
		t.Fatalf("a much better defender did not hold his man down: %.3f vs %.3f", strong, weak)
	}
}

func TestMatchupStatsAddUp(t *testing.T) {
	t.Parallel()
	lg := GenerateLeague(5)
	r := NewRNG(11)
	for i := 0; i < 300; i++ {
		res := lg.SimGame(r, lg.Teams[i%10], lg.Teams[10+i%10])
		for _, pair := range [][2]*TeamBox{{res.Home, res.Away}, {res.Away, res.Home}} {
			off, def := pair[0], pair[1]
			var fga, fgm, dfga, dfgm, stl, defl int
			for _, l := range off.Lines {
				fga += l.FGA
				fgm += l.FGM
			}
			for _, l := range def.Lines {
				dfga += l.DFGA
				dfgm += l.DFGM
				stl += l.Stl
				defl += l.Defl
				if l.Stl > l.Defl {
					t.Fatalf("%s has %d steals but %d deflections", l.Player.Name, l.Stl, l.Defl)
				}
			}
			if dfga != fga || dfgm != fgm {
				t.Fatalf("defended %d-%d but opponents shot %d-%d", dfgm, dfga, fgm, fga)
			}
			if defl < stl {
				t.Fatalf("deflections %d < steals %d", defl, stl)
			}
		}
	}
}

func TestMatchupDeterministic(t *testing.T) {
	t.Parallel()
	run := func() []StatLine {
		lg := GenerateLeague(8)
		r := NewRNG(21)
		var out []StatLine
		for i := 0; i < 20; i++ {
			res := lg.SimGame(r, lg.Teams[i%10], lg.Teams[10+i%10])
			for _, l := range append(append([]*StatLine{}, res.Home.Lines...), res.Away.Lines...) {
				c := *l
				c.Player = nil
				out = append(out, c)
			}
		}
		return out
	}
	x, y := run(), run()
	for i := range x {
		if x[i] != y[i] {
			t.Fatalf("line %d differs between runs", i)
		}
	}
}
