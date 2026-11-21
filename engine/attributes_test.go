package engine

import (
	"encoding/json"
	"fmt"
	"hash/fnv"
	"os"
	"path/filepath"
	"testing"
)

// gamesDigest plays a full season, the playoffs and the offseason on
// GenerateLeague(7) and fingerprints the results.
func gamesDigest() (pts, wins, ovr string) {
	lg := GenerateLeague(7)
	lg.UserTeamID = 0
	lg.StartSeason()
	lg.SimRegularSeason()
	_ = lg.SimPlayoffs()
	h := fnv.New64a()
	hw := fnv.New64a()
	total := 0
	for _, ps := range lg.Season.Stats {
		total += ps.Pts
	}
	for _, ps := range lg.Season.PlayoffStats {
		total += ps.Pts
	}
	for _, d := range lg.Season.PointDiff {
		fmt.Fprintf(hw, "d%d,", d)
	}
	fmt.Fprintf(h, "%d", total)
	for _, w := range lg.Season.Wins {
		fmt.Fprintf(hw, "%d,", w)
	}
	lg.Offseason()
	ho := fnv.New64a()
	for _, t := range lg.Teams {
		for _, p := range t.Roster {
			fmt.Fprintf(ho, "%d:%d:%d,", p.ID, p.Overall(), p.Potential)
		}
	}
	return fmt.Sprintf("%d/%x", total, h.Sum64()), fmt.Sprintf("%x", hw.Sum64()), fmt.Sprintf("%x", ho.Sum64())
}

// TestGamesDeterministic replaces the phase-2 digest proof (attributes changed
// nothing); phase 3 changes games on purpose, so the proof now is that the same
// seed gives the same season twice.
func TestGamesDeterministic(t *testing.T) {
	t.Parallel()
	p1, w1, o1 := gamesDigest()
	p2, w2, o2 := gamesDigest()
	if p1 != p2 || w1 != w2 || o1 != o2 {
		t.Fatalf("same seed, different results: %s/%s/%s vs %s/%s/%s", p1, w1, o1, p2, w2, o2)
	}
}

// mechanismTotals plays n games between two fixed teams after mut changes team
// A's players, and sums the stat lines of A (own) and B (opponent).
func mechanismTotals(n int, mut func(*Player)) (a, b StatLine) {
	lg := GenerateLeague(11)
	ta, tb := lg.Teams[0], lg.Teams[1]
	for _, p := range ta.Roster {
		mut(p)
	}
	r := NewRNG(99)
	for i := 0; i < n; i++ {
		res := lg.SimGame(r, ta, tb)
		for _, l := range res.Home.Lines {
			addLine(&a, l)
		}
		for _, l := range res.Away.Lines {
			addLine(&b, l)
		}
	}
	return
}

func addLine(t, l *StatLine) {
	t.FGM, t.FGA, t.TPA, t.FTM, t.FTA = t.FGM+l.FGM, t.FGA+l.FGA, t.TPA+l.TPA, t.FTM+l.FTM, t.FTA+l.FTA
	t.Stl, t.Blk, t.OReb, t.Reb, t.Ast, t.Tov = t.Stl+l.Stl, t.Blk+l.Blk, t.OReb+l.OReb, t.Reb+l.Reb, t.Ast+l.Ast, t.Tov+l.Tov
}

func setAttr(i, v int) func(*Player) { return func(p *Player) { p.AttrOffsets[i] = v } }
func setTend(i, v int) func(*Player) { return func(p *Player) { p.Tendencies[i] = v } }

// TestAttributesSteerTheGame: each detailed attribute or tendency moves the
// stat it is meant to move, the right way (HANDOFF 24, phase 3).
func TestAttributesSteerTheGame(t *testing.T) {
	t.Parallel()
	const n = 400
	ftPct := func(l StatLine) float64 { return float64(l.FTM) / float64(l.FTA) }
	cases := []struct {
		name    string
		lo, hi  func(*Player)
		measure func(own, opp StatLine) float64
	}{
		{"FreeThrow raises FT%", setAttr(AttrFreeThrow, -25), setAttr(AttrFreeThrow, 25),
			func(a, b StatLine) float64 { return ftPct(a) }},
		{"DrawFoul raises own FTA", setAttr(AttrDrawFoul, -25), setAttr(AttrDrawFoul, 25),
			func(a, b StatLine) float64 { return float64(a.FTA) }},
		{"Foul tendency raises opponent FTA", setTend(TendFoul, 5), setTend(TendFoul, 95),
			func(a, b StatLine) float64 { return float64(b.FTA) }},
		{"Three tendency raises 3PA", setTend(TendThree, 5), setTend(TendThree, 95),
			func(a, b StatLine) float64 { return float64(a.TPA) / float64(a.FGA) }},
		{"Steal raises steals", setAttr(AttrSteal, -25), setAttr(AttrSteal, 25),
			func(a, b StatLine) float64 { return float64(a.Stl) }},
		{"StealGamble raises steals", setTend(TendStealGamble, 5), setTend(TendStealGamble, 95),
			func(a, b StatLine) float64 { return float64(a.Stl) }},
		{"Block raises blocks", setAttr(AttrBlock, -25), setAttr(AttrBlock, 25),
			func(a, b StatLine) float64 { return float64(a.Blk) }},
		{"OffRebound raises offensive boards", setAttr(AttrOffRebound, -25), setAttr(AttrOffRebound, 25),
			func(a, b StatLine) float64 { return float64(a.OReb) }},
		{"BallHandle lowers turnovers", setAttr(AttrBallHandle, 25), setAttr(AttrBallHandle, -25),
			func(a, b StatLine) float64 { return float64(a.Tov) }},
	}
	for _, c := range cases {
		loA, loB := mechanismTotals(n, c.lo)
		hiA, hiB := mechanismTotals(n, c.hi)
		lo, hi := c.measure(loA, loB), c.measure(hiA, hiB)
		if !(hi > lo) {
			t.Errorf("%s: low %.4f, high %.4f", c.name, lo, hi)
		}
	}
}

// Stamina: a tired player is a fraction worse (the effect per game is too small
// to see in a few hundred games, so the side's own numbers are checked), and
// speed adds pace.
func TestStaminaAndSpeedInSide(t *testing.T) {
	t.Parallel()
	lg := GenerateLeague(11)
	tm := lg.Teams[0]
	sum := func(xs []float64) (v float64) {
		for _, x := range xs {
			v += x
		}
		return
	}
	for _, p := range tm.Roster {
		p.AttrOffsets[AttrStamina], p.AttrOffsets[AttrSpeed] = -25, -25
	}
	lo := newSide(lg, tm, true)
	for _, p := range tm.Roster {
		p.AttrOffsets[AttrStamina], p.AttrOffsets[AttrSpeed] = 25, 25
	}
	hi := newSide(lg, tm, true)
	if !(sum(lo.fatigue) > sum(hi.fatigue)) || sum(hi.fatigue) != 0 {
		t.Fatalf("fatigue low-stamina %v high-stamina %v", sum(lo.fatigue), sum(hi.fatigue))
	}
	if !(hi.pace > lo.pace) {
		t.Fatalf("pace fast %v slow %v", hi.pace, lo.pace)
	}
}

func TestDurabilityScalesInjuryChance(t *testing.T) {
	t.Parallel()
	c := &InjuryTuning
	f := func(d float64) float64 { return max(c.DurabilityMin, min(c.DurabilityMax, 1-c.DurabilityPerPt*(d-60))) }
	if !(f(90) < 1 && f(30) > 1 && f(60) == 1) {
		t.Fatalf("durability factors %v %v %v", f(90), f(60), f(30))
	}
}

func TestStealsAndBlocksInSeasonTotals(t *testing.T) {
	t.Parallel()
	lg := GenerateLeague(3)
	lg.UserTeamID = 0
	lg.StartSeason()
	for i := 0; i < 20; i++ {
		lg.SimDay()
	}
	stl, blk := 0, 0
	for _, ps := range lg.Season.Stats {
		stl += ps.Stl
		blk += ps.Blk
		if ps.GP > 0 && ps.SPG() != float64(ps.Stl)/float64(ps.GP) {
			t.Fatal("SPG wrong")
		}
	}
	if stl == 0 || blk == 0 {
		t.Fatalf("season totals stl %d blk %d", stl, blk)
	}
}

func checkAttrSet(t *testing.T, p *Player) {
	t.Helper()
	if !p.hasAttributes() {
		t.Fatalf("%s has no tendencies", p.Name)
	}
	for _, a := range p.Attributes() {
		if a.Value < 25 || a.Value > 99 {
			t.Fatalf("%s %s = %d", p.Name, a.Key, a.Value)
		}
	}
	for _, v := range p.TendencyValues() {
		if v.Value < 0 || v.Value > 100 {
			t.Fatalf("%s tendency %s = %d", p.Name, v.Key, v.Value)
		}
	}
}

func TestAttributeWeightsAndOffsets(t *testing.T) {
	t.Parallel()
	var gs [7]float64
	for i, w := range AttrTuning.Weights {
		gs[attrKeys[i].GroupIdx] += w
	}
	for g, s := range gs {
		if s < 0.999 || s > 1.001 {
			t.Errorf("group %d weights sum to %v", g, s)
		}
	}
	lg := GenerateLeague(5)
	n, big := 0, 0
	for _, p := range lg.allPlayers() {
		checkAttrSet(t, p)
		for _, gb := range groupBounds {
			m := 0.0
			for i := gb[0]; i < gb[1]; i++ {
				m += AttrTuning.Weights[i] * float64(p.AttrOffsets[i])
			}
			if m < -0.5 || m > 0.5 {
				t.Fatalf("%s group %v weighted mean %v", p.Name, gb, m)
			}
		}
		for _, o := range p.AttrOffsets {
			n++
			if o < -25 || o > 25 { // the cap plus the rounding fix
				big++
			}
		}
	}
	if big != 0 {
		t.Errorf("%d of %d offsets beyond the cap plus rounding", big, n)
	}
}

func TestAttributeShapeByPosition(t *testing.T) {
	t.Parallel()
	lg := GenerateLeague(5)
	var dunk, speed [5]float64
	var cnt [5]float64
	for _, p := range lg.allPlayers() {
		dunk[p.Pos] += float64(p.AttrOf(AttrDunk))
		speed[p.Pos] += float64(p.AttrOf(AttrSpeed))
		cnt[p.Pos]++
	}
	for i := range cnt {
		dunk[i] /= cnt[i]
		speed[i] /= cnt[i]
	}
	if dunk[C] <= dunk[PG] || speed[PG] <= speed[C] {
		t.Errorf("shape wrong: dunk PG %.1f C %.1f, speed PG %.1f C %.1f", dunk[PG], dunk[C], speed[PG], speed[C])
	}
}

func TestAttributesDeterministic(t *testing.T) {
	t.Parallel()
	a, b := GenerateLeague(9), GenerateLeague(9)
	for i, p := range a.allPlayers() {
		q := b.allPlayers()[i]
		if p.AttrOffsets != q.AttrOffsets || p.Tendencies != q.Tendencies {
			t.Fatal("not deterministic")
		}
	}
}

// A version 4 save has no attribute fields: load must give everyone a set,
// the same as the fictional rule, and a round trip keeps them.
func TestLoadVersion4SaveGetsAttributes(t *testing.T) {
	t.Parallel()
	lg := GenerateLeague(7)
	want := map[int]Player{}
	for _, p := range lg.allPlayers() {
		want[p.ID] = *p
	}
	path := filepath.Join(t.TempDir(), "league.json")
	if err := lg.Save(path); err != nil {
		t.Fatal(err)
	}
	data, _ := os.ReadFile(path)
	var m map[string]any
	_ = json.Unmarshal(data, &m)
	var strip func(v any)
	strip = func(v any) {
		switch x := v.(type) {
		case map[string]any:
			delete(x, "AttrOffsets")
			delete(x, "Tendencies")
			for _, c := range x {
				strip(c)
			}
		case []any:
			for _, c := range x {
				strip(c)
			}
		}
	}
	strip(m)
	m["version"] = 4
	out, _ := json.Marshal(m)
	if err := os.WriteFile(path, out, 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != SaveVersion || SaveVersion != 5 {
		t.Fatalf("version %d", got.Version)
	}
	for _, p := range got.allPlayers() {
		checkAttrSet(t, p)
		// The rule is deterministic: rebuilding from the same player matches.
		q := want[p.ID]
		q.AttrOffsets, q.Tendencies = [NumAttrs]int{}, [NumTendency]int{}
		fictionalAttributes(&q)
		if p.AttrOffsets != q.AttrOffsets || p.Tendencies != q.Tendencies {
			t.Fatalf("%s: upgrade differs from the rule", p.Name)
		}
	}
	if err := got.Save(path); err != nil {
		t.Fatal(err)
	}
	again, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	for i, p := range again.allPlayers() {
		if p.AttrOffsets != got.allPlayers()[i].AttrOffsets || p.Tendencies != got.allPlayers()[i].Tendencies {
			t.Fatal("round trip lost attributes")
		}
	}
}
