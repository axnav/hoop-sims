package engine

import "math"

// Tunable constants for the possession model.
const (
	baseTov       = 0.1155
	foulChance    = 0.24
	ftBase        = 0.757
	assistChance  = 0.80
	orebBase      = 0.253
	homeEdge      = 0.0155
	baseInside    = 0.603
	baseMid       = 0.435
	baseThree     = 0.351
	midShotWeight = 0.45
	threeShotWt   = 0.93
	possMean      = 98.0
	possSD        = 3.0
	overtimePoss  = 10
	skillCoef     = 0.0020 // FG% per rating point of shooter skill
	defCoef       = 0.0016 // FG% per rating point of team defense
	shootExp      = 1.3    // shot-share concentration (higher = stars shoot more)
)

// GameTuning holds the phase-3 coefficients: how the detailed attributes and
// tendencies (attributes.go) steer the possession model. Attributes are read
// 25..99 around 60, tendencies 0..100 around 50.
var GameTuning = GameTuningT{
	// Shot choice: weight multiplier 1 + coef*(tendency-50)/50.
	TendInside: 0.35, // mean of Drive and PostUp, on inside shots
	TendMid:    0.35,
	TendThree:  0.45,
	// Inside skill mix: weights of Close, Layup, Dunk, Post; Drive raises Layup
	// and Dunk, PostUp raises Post and Close (by coef*(tendency-50)/50).
	InClose: 0.25, InLayup: 0.25, InDunk: 0.20, InPost: 0.15, InDriveMix: 0.3, InPostMix: 0.3,
	// Fouls and free throws.
	DrawFoulCoef: 0.0025, // inside foul chance per Draw Foul point over 60
	FoulTendCoef: 0.0020, // per point of the defence's Foul tendency over FoulTendMid
	FoulTendMid:  46,
	FTCoef:       0.004, // FT% per Free Throw point over 60
	// Turnovers.
	TovDef:    0.0010, // per point of team Defense over 60
	TovSteal:  0.0004, // per point of team Steal over 60
	TovGamble: 0.0002, // per point of team Steal Gamble over GambleMid
	GambleMid: 46,
	TovHandle: 0.0008, // per point of Ball Handle over 60 (lowers)
	// Steals: share of turnovers that are steals = StealShare + StealShareCoef*(team Steal-60).
	StealShare: 0.47, StealShareCoef: 0.004,
	GambleOpen: 0.0002, // a gambling defence gives up this much make chance per point over GambleMid
	// Blocks: share of missed inside shots = BlockShare + BlockShareCoef*(team Block-60);
	// the same team Block lowers inside make chance by BlockMake per point.
	BlockShare: 0.36, BlockShareCoef: 0.007, BlockMake: 0.0006,
	// Defence faced: coefficients per point of team InteriorD (inside) or PerimeterD (mid, three).
	// Rebounds: Strength over 60 adds this share of a point to a rebound rating.
	StrengthReb: 0.03,
	// Assists: weight multiplier 1 + PassTend*(Pass tendency-50)/50; PassVision share of the passing rating.
	PassTend: 0.35, PassVisionShare: 0.6,
	// Stamina: minutes he can play before tiring = StaminaBase + StaminaPerPt*(Stamina-60);
	// each minute over costs FatiguePerMin of make chance.
	StaminaBase: 33, StaminaPerPt: 0.25, FatiguePerMin: 0.0015,
	// Speed: possessions per game added per point of team Speed over SpeedMid.
	SpeedPace: 0.05, SpeedMid: 60,
	// Matchups (HANDOFF 26): defence on a shot = MatchupShare x the matchup defender's
	// PerimeterD/InteriorD + the rest from the team's help defence; steals and blocks
	// weight the matchup defender MatchupCredit times.
	MatchupShare: 0.5, MatchupCredit: 2.0,
	// Deflections: chance per shot attempt from the matchup defender =
	// DeflBase + DeflSteal*(Steal-60) + DeflGamble*(Gamble-GambleMid) + DeflPer*(PerimeterD-60).
	// A deflection is a steal with probability DeflStealShare; otherwise the shot
	// loses DeflectionPenalty of make chance.
	DeflBase: 0.060, DeflSteal: 0.0005, DeflGamble: 0.0002, DeflPer: 0.0003,
	DeflStealShare: 0.15, DeflectionPenalty: 0.03,
}

// GameTuningT is the shape of GameTuning.
type GameTuningT struct {
	TendInside, TendMid, TendThree                                float64
	InClose, InLayup, InDunk, InPost, InDriveMix, InPostMix       float64
	DrawFoulCoef, FoulTendCoef, FoulTendMid, FTCoef               float64
	TovDef, TovSteal, TovGamble, GambleMid, TovHandle             float64
	StealShare, StealShareCoef, GambleOpen                        float64
	BlockShare, BlockShareCoef, BlockMake                         float64
	StrengthReb                                                   float64
	PassTend, PassVisionShare                                     float64
	StaminaBase, StaminaPerPt, FatiguePerMin, SpeedPace, SpeedMid float64
	MatchupShare, MatchupCredit                                   float64
	DeflBase, DeflSteal, DeflGamble, DeflPer                      float64
	DeflStealShare, DeflectionPenalty                             float64
}

var minutesByRank = [RosterSize]int{35, 34, 32, 30, 28, 22, 18, 14, 10, 8, 5, 4, 0}

type StatLine struct {
	Player                       *Player
	Min                          int
	Pts, Reb, Ast, Tov           int
	FGM, FGA, TPM, TPA, FTM, FTA int
	Stl, Blk, OReb               int // phase 3 (HANDOFF section 24); OReb is the offensive part of Reb
	Defl, DFGA, DFGM             int // HANDOFF 26: deflections; shots taken (and made) by the man he guarded
}

type TeamBox struct {
	Team  *Team
	Score int
	Lines []*StatLine
}

type GameResult struct {
	Home, Away *TeamBox
	Overtimes  int
	Events     []Event // only filled by SimGameRec with record=true
}

// Event types in the play-by-play log.
const (
	EvMade2 = "2"    // made two
	EvMade3 = "3"    // made three
	EvMiss2 = "m2"   // missed two
	EvMiss3 = "m3"   // missed three
	EvFT    = "ft"   // two free throws, N made
	EvTov   = "tov"  // turnover
	EvOReb  = "oreb" // offensive rebound
	EvDReb  = "dreb" // defensive rebound
)

// Event is one play. HS/AS are the running home/away scores after the play,
// Per is the period (5+ = overtime), Clk the seconds left in that period.
type Event struct {
	Per    int    `json:"p"`
	Clk    int    `json:"c"`
	Team   int    `json:"t"`
	Player int    `json:"pl"`
	Ast    int    `json:"a"` // assisting player ID or -1
	Type   string `json:"y"`
	N      int    `json:"n,omitempty"`
	HS     int    `json:"hs"`
	AS     int    `json:"as"`
}

type recorder struct {
	events   []Event
	h, a     *side
	per, clk int
}

func (rc *recorder) add(s *side, pi int, typ string, n, ast int) {
	rc.events = append(rc.events, Event{Per: rc.per, Clk: rc.clk, Team: s.box.Team.ID,
		Player: s.box.Lines[pi].Player.ID, Ast: ast, Type: typ, N: n,
		HS: rc.h.box.Score, AS: rc.a.box.Score})
}

func (rc *recorder) at(idx, total, length, period int) {
	el := idx * length / total
	rc.per, rc.clk = period, length-el
}

// side holds per-team precomputed weights for one game.
type side struct {
	box                                                          *TeamBox
	shootW, astW                                                 []float64
	orebW, drebW                                                 []float64 // rebound weights by player
	stlW, blkW                                                   []float64 // steal and block credit weights
	kindW                                                        [][3]float64
	inSkill, midSkill, thrSkill, handle, drawF, ftSkill, fatigue []float64
	eff                                                          []Ratings
	defense, rebound                                             float64
	drebound                                                     float64 // team defensive-rebound rating (rebound is the offensive one)
	intD, perD                                                   float64 // team interior and perimeter defence
	steal, block                                                 float64 // team Steal and Block ratings
	gamble, foulT                                                float64 // team Steal Gamble and Foul tendencies
	home                                                         bool
	// Matchups: slot (0..4 = PG..C) of each player, minutes weights of the
	// players who cover each slot, per-player defender values, deflection chance.
	slotOf         []int
	slotW          [5][]float64
	intA, perA     []float64
	deflP          []float64
	intRaw, perRaw float64 // team averages before badges and coach (matchup values are raw)
	credBuf        []float64
	rec            *recorder
	bd             *sideBadges
	// From the coach and the system (coach.go, system.go); all zero or the
	// plain constants without a league.
	teamAdd float64 // make-chance nudge: coach Offense and team fit, against the league mean
	pace    float64 // possessions added by the system
	threeWt float64 // weight of three-point shots in the shot-kind choice
	// moraleAdd is each player's make-chance nudge from his mood, against the
	// league mean (morale.go); zeros without a league.
	moraleAdd []float64
}

// newSide precomputes a team's weights and badge effects for one game. lg may
// be nil (no personality badges).
func newSide(lg *League, t *Team, home bool) *side {
	s := &side{box: &TeamBox{Team: t}, home: home, threeWt: threeShotWt}
	pms := t.EffectiveMinutes()
	exp := shootExp
	var sys *System
	var sets []BadgeSet
	if lg != nil {
		sys = t.systemOf()
		exp += sys.StarExp
		s.threeWt = threeShotWt * sys.ThreeMult
		sets = make([]BadgeSet, 0, len(pms))
	}
	s.bd = newSideBadges(len(pms))
	var totMin, def, reb, dreb, intD, perD, stl, blk, gam, foulT, speed float64
	var means *badgeMeans
	var mm float64
	if lg != nil {
		mm = lg.moraleMeansNow().mean
		means = lg.badgeMeansNow()
		for _, pm := range pms {
			totMin += float64(pm.Min)
		}
	}
	teamMin := totMin
	totMin = 0
	for i, pm := range pms {
		p, m := pm.Player, pm.Min
		if lg != nil {
			bs := lg.badgeSet(p)
			sets = append(sets, bs)
			s.bd.add(bs, means, i, float64(m), teamMin)
		}
		s.box.Lines = append(s.box.Lines, &StatLine{Player: p, Min: m})
		s.moraleAdd = append(s.moraleAdd, moraleEffect(p, mm))
		rt := p.Effective()
		s.eff = append(s.eff, rt)
		top := max(rt.Inside, rt.Mid, rt.Three)
		second := rt.Inside + rt.Mid + rt.Three - top - min(rt.Inside, rt.Mid, rt.Three)
		// Shooting ability determines how good a player is at scoring; UsageTendency
		// determines how often he looks for his own shot. Playmaking is used for
		// creation and assists, not as an automatic boost to shot volume.
		scoring := (float64(top) + float64(second)) / 2
		fm := float64(m)
		usageWeight := 0.8 + float64(p.ShotUsage())/250
		s.shootW = append(s.shootW, fm*math.Pow(scoring, exp)*usageWeight*s.bd.usage[i])
		g := &GameTuning
		a := p.simAttr
		tn := p.simTend
		// Shot kind weights (HANDOFF 24, phase 3): tendencies steer the choice.
		in, mid, three := float64(rt.Inside), float64(rt.Mid), float64(rt.Three)
		drive, post := tn(TendDrive), tn(TendPostUp)
		insM := 1 + g.TendInside*((drive+post)/2-50)/50
		midM := 1 + g.TendMid*(tn(TendMidRange)-50)/50
		thrM := 1 + g.TendThree*(tn(TendThree)-50)/50
		s.kindW = append(s.kindW, [3]float64{in * in * insM, mid * mid * midShotWeight * midM, three * three * s.threeWt * thrM})
		// Skills by shot kind from the detailed attributes.
		dv, pu := 1+g.InDriveMix*(drive-50)/50, 1+g.InPostMix*(post-50)/50
		wc, wl, wd, wp := g.InClose*pu, g.InLayup*dv, g.InDunk*dv, g.InPost*pu
		s.inSkill = append(s.inSkill, (wc*a(AttrCloseShot)+wl*a(AttrLayup)+wd*a(AttrDunk)+wp*a(AttrPostScoring))/(wc+wl+wd+wp))
		s.midSkill = append(s.midSkill, a(AttrMidRange))
		s.thrSkill = append(s.thrSkill, a(AttrThreePoint))
		s.handle = append(s.handle, a(AttrBallHandle))
		s.drawF = append(s.drawF, a(AttrDrawFoul))
		s.ftSkill = append(s.ftSkill, a(AttrFreeThrow))
		// Tiring: minutes beyond what his Stamina allows cost make chance.
		over := fm - (g.StaminaBase + g.StaminaPerPt*(a(AttrStamina)-60))
		s.fatigue = append(s.fatigue, math.Max(0, over)*g.FatiguePerMin)
		pass := g.PassVisionShare*a(AttrPassVision) + (1-g.PassVisionShare)*a(AttrPassAccuracy)
		s.astW = append(s.astW, fm*math.Pow(pass, 2.5)*s.bd.astMult[i]*(1+g.PassTend*(tn(TendPass)-50)/50))
		str := g.StrengthReb * (a(AttrStrength) - 60)
		ob, db := a(AttrOffRebound)+str, a(AttrDefRebound)+str
		s.orebW = append(s.orebW, fm*ob*ob)
		s.drebW = append(s.drebW, fm*db*db)
		sg := tn(TendStealGamble)
		sv, bv := a(AttrSteal), a(AttrBlock)
		s.stlW = append(s.stlW, fm*sv*sv*(0.5+sg/100))
		s.blkW = append(s.blkW, fm*bv*bv)
		totMin += fm
		def += fm * float64(rt.Defense)
		reb += fm * ob
		dreb += fm * db
		intD += fm * a(AttrInteriorD)
		perD += fm * a(AttrPerimeterD)
		s.intA = append(s.intA, a(AttrInteriorD))
		s.perA = append(s.perA, a(AttrPerimeterD))
		stl += fm * sv
		blk += fm * bv
		gam += fm * sg
		foulT += fm * tn(TendFoul)
		speed += fm * a(AttrSpeed)
	}
	s.defense = def/totMin + s.bd.defT
	s.intRaw, s.perRaw = intD/totMin, perD/totMin
	s.seatMatchups(t, pms)
	for i := range pms {
		a := pms[i].Player.simAttr
		g := &GameTuning
		d := g.DeflBase + g.DeflSteal*(a(AttrSteal)-60) + g.DeflGamble*(pms[i].Player.simTend(TendStealGamble)-g.GambleMid) + g.DeflPer*(s.perA[i]-60)
		s.deflP = append(s.deflP, math.Min(0.4, math.Max(0, d)))
	}
	s.credBuf = make([]float64, len(pms))
	s.rebound = reb / totMin
	s.drebound = dreb / totMin
	s.intD = intD/totMin + s.bd.defT
	s.perD = perD/totMin + s.bd.defT
	s.steal, s.block = stl/totMin, blk/totMin
	s.gamble, s.foulT = gam/totMin, foulT/totMin
	s.pace = GameTuning.SpeedPace * (speed/totMin - GameTuning.SpeedMid)
	if lg != nil {
		s.bd.finish(means)
		pre := s.defense
		pace := s.pace
		s.applyCoach(lg, t, sys, pms, sets)
		// The coach and system move the defence number; carry that on to both parts.
		s.intD += s.defense - pre
		s.perD += s.defense - pre
		s.pace += pace // applyCoach sets pace to the system's; keep the speed part too
	}
	return s
}

func SimGame(r *RNG, home, away *Team) *GameResult { return SimGameRec(r, home, away, false) }

// SimGameRec is SimGame with an optional play-by-play log. Recording never
// touches the random stream, so results are identical either way. It knows
// no league, so personality badges (Leader, Star) have no effect.
func SimGameRec(r *RNG, home, away *Team, record bool) *GameResult {
	return (*League)(nil).SimGameRec(r, home, away, record)
}

// SimGame plays one game with this league's badges, personality included.
func (lg *League) SimGame(r *RNG, home, away *Team) *GameResult {
	return lg.SimGameRec(r, home, away, false)
}

// SimGameRec is SimGame with an optional play-by-play log (see the plain
// SimGameRec). The league may be nil.
func (lg *League) SimGameRec(r *RNG, home, away *Team, record bool) *GameResult {
	h, a := newSide(lg, home, true), newSide(lg, away, false)
	var rc *recorder
	if record {
		rc = &recorder{h: h, a: a}
		h.rec, a.rec = rc, rc
	}
	n := int(r.Normal(possMean+h.bd.paceT+a.bd.paceT+h.pace+a.pace, possSD))
	for i := 0; i < n; i++ {
		if rc != nil {
			rc.per, rc.clk = rc.clk0(2*i, 2*n)
		}
		possession(r, h, a, lateAndClose(h, a, i, n))
		if rc != nil {
			rc.per, rc.clk = rc.clk0(2*i+1, 2*n)
		}
		possession(r, a, h, lateAndClose(h, a, i, n))
	}
	res := &GameResult{Home: h.box, Away: a.box}
	for h.box.Score == a.box.Score {
		res.Overtimes++
		for i := 0; i < overtimePoss; i++ {
			if rc != nil {
				rc.at(2*i, 2*overtimePoss, 300, 4+res.Overtimes)
			}
			possession(r, h, a, lateAndClose(h, a, n, n))
			if rc != nil {
				rc.at(2*i+1, 2*overtimePoss, 300, 4+res.Overtimes)
			}
			possession(r, a, h, lateAndClose(h, a, n, n))
		}
	}
	if rc != nil {
		res.Events = rc.events
	}
	return res
}

// clk0 maps a regulation possession index to (period, seconds left).
func (rc *recorder) clk0(idx, total int) (int, int) {
	el := idx * 2880 / total
	return el/720 + 1, 720 - el%720
}

// lateAndClose says whether this possession (number i of n per team) is in the
// last ClutchShare of regulation, or overtime (i >= n), with the score close.
func lateAndClose(h, a *side, i, n int) bool {
	t := &BadgeTuning
	if i < n && float64(i) < float64(n)*(1-t.ClutchShare) {
		return false
	}
	d := h.box.Score - a.box.Score
	return d <= t.ClutchMargin && d >= -t.ClutchMargin
}

func possession(r *RNG, off, def *side, clutch bool) {
	g := &GameTuning
	for attempt := 0; attempt < 3; attempt++ {
		si := r.PickWeighted(off.shootW)
		sl := off.box.Lines[si]
		// Matchup: the defender who guards him (by slot), and whether he got a hand on the ball.
		di := r.PickWeighted(def.slotW[off.slotOf[si]])
		dl := def.box.Lines[di]
		deflected := false
		if r.Chance(def.deflP[di]) {
			dl.Defl++
			if r.Chance(g.DeflStealShare) {
				dl.Stl++
				sl.Tov++
				if off.rec != nil {
					off.rec.add(off, si, EvTov, 0, -1)
				}
				return
			}
			deflected = true
		}

		tov := baseTov + (def.defense-60)*g.TovDef + (def.steal-60)*g.TovSteal + (def.gamble-g.GambleMid)*g.TovGamble -
			(off.handle[si]-60)*g.TovHandle - off.bd.tovCut[si] + def.bd.stealT
		if r.Chance(tov) {
			sl.Tov++
			if r.Chance(g.StealShare + g.StealShareCoef*(def.steal-60)) {
				c := def.pickCredit(r, def.stlW, di)
				def.box.Lines[c].Stl++
				def.box.Lines[c].Defl++ // a steal is a deflection that was caught
			}
			if off.rec != nil {
				off.rec.add(off, si, EvTov, 0, -1)
			}
			return
		}

		kind := r.PickWeighted(off.kindW[si][:])

		if kind == 0 && r.Chance(foulChance+(off.drawF[si]-60)*g.DrawFoulCoef+(def.foulT-g.FoulTendMid)*g.FoulTendCoef+off.bd.foulAdd[si]-def.bd.foulT) {
			p := ftBase + (off.ftSkill[si]-60)*g.FTCoef + off.bd.ftAdd[si]
			ftm0 := sl.FTM
			for i := 0; i < 2; i++ {
				sl.FTA++
				if r.Chance(p) {
					sl.FTM++
					sl.Pts++
					off.box.Score++
				}
			}
			if off.rec != nil {
				off.rec.add(off, si, EvFT, sl.FTM-ftm0, -1)
			}
			return
		}

		var base, skill, defN float64
		pts := 2
		switch kind {
		case 0:
			base, skill, defN = baseInside, off.inSkill[si], def.intD+g.MatchupShare*(def.intA[di]-def.intRaw)
		case 1:
			base, skill, defN = baseMid, off.midSkill[si], def.perD+g.MatchupShare*(def.perA[di]-def.perRaw)
		default:
			base, skill, defN, pts = baseThree, off.thrSkill[si], def.perD+g.MatchupShare*(def.perA[di]-def.perRaw), 3
		}
		p := base + (skill-60)*skillCoef - (defN-60)*defCoef - off.fatigue[si] - (def.gamble-g.GambleMid)*g.GambleOpen
		if off.home {
			p += homeEdge
		}
		p += off.bd.kind[si][kind] + off.bd.leader + off.teamAdd + off.moraleAdd[si]
		if clutch {
			p += off.bd.clutch[si]
		}
		if kind == 0 {
			p -= def.bd.rimT + (def.block-60)*g.BlockMake
		}
		if deflected {
			p -= g.DeflectionPenalty
		}
		sl.FGA++
		dl.DFGA++
		if pts == 3 {
			sl.TPA++
		}
		if r.Chance(p) {
			sl.FGM++
			dl.DFGM++
			if pts == 3 {
				sl.TPM++
			}
			sl.Pts += pts
			off.box.Score += pts
			ast := -1
			if r.Chance(min(assistChance+off.bd.astT, 0.97)) {
				if ai := r.PickWeighted(off.astW); ai != si {
					off.box.Lines[ai].Ast++
					ast = off.box.Lines[ai].Player.ID
				}
			}
			if off.rec != nil {
				typ := EvMade2
				if pts == 3 {
					typ = EvMade3
				}
				off.rec.add(off, si, typ, 0, ast)
			}
			return
		}

		if kind == 0 && r.Chance(g.BlockShare+g.BlockShareCoef*(def.block-60)) {
			def.box.Lines[def.pickCredit(r, def.blkW, di)].Blk++
		}
		if off.rec != nil {
			typ := EvMiss2
			if pts == 3 {
				typ = EvMiss3
			}
			off.rec.add(off, si, typ, 0, -1)
		}
		oreb := orebBase + (off.rebound+off.bd.orebT-def.drebound-def.bd.drebT)*0.0032
		if r.Chance(oreb) {
			ri := r.PickWeighted(off.orebW)
			off.box.Lines[ri].Reb++
			off.box.Lines[ri].OReb++
			if off.rec != nil {
				off.rec.add(off, ri, EvOReb, 0, -1)
			}
			continue
		}
		ri := r.PickWeighted(def.drebW)
		def.box.Lines[ri].Reb++
		if off.rec != nil {
			off.rec.add(def, ri, EvDReb, 0, -1)
		}
		return
	}
}

// pickCredit picks the player credited with a steal or block: by weights w,
// with the matchup defender di counting MatchupCredit times.
func (s *side) pickCredit(r *RNG, w []float64, di int) int {
	copy(s.credBuf, w)
	s.credBuf[di] *= GameTuning.MatchupCredit
	return r.PickWeighted(s.credBuf)
}

// seatMatchups gives every player on this side a defensive slot (0..4 =
// PG..C), used to match each opposing player with a defender.
//   - The five starters hold the slots: a custom lineup lists them in slot
//     order; the automatic five are seated by StarterSlots' rule (best total
//     OverallAt over the five).
//   - A bench player takes the slot of the starter whose minutes he covers: each
//     slot has 48 - starter minutes to fill, and each bench player (most
//     minutes first) goes to the slot with the most minutes still open.
//
// slotW[slot][i] is player i's minutes in that slot; a defender is drawn from
// it by minutes. A side with fewer than five players spreads them round robin.
func (s *side) seatMatchups(t *Team, pms []PlayerMinutes) {
	n := len(pms)
	s.slotOf = make([]int, n)
	var open [5]float64
	if n < 5 {
		for i := range pms {
			s.slotOf[i] = i % 5
		}
	} else {
		custom := t.Lineup != nil
		if custom {
			for i := 0; i < 5; i++ {
				if pms[i].Player.ID != t.Lineup.Starters[i] {
					custom = false
				}
			}
		}
		if custom {
			for i := 0; i < 5; i++ {
				s.slotOf[i] = i
			}
		} else {
			five := make([]*Player, 5)
			for i := range five {
				five[i] = pms[i].Player
			}
			seated := seatFive(five)
			for slot, p := range seated {
				for i := 0; i < 5; i++ {
					if pms[i].Player == p {
						s.slotOf[i] = slot
					}
				}
			}
		}
		for i := 0; i < 5; i++ {
			open[s.slotOf[i]] = float64(TeamMinutes/5 - pms[i].Min)
		}
		for i := 5; i < n; i++ {
			best := 0
			for k := 1; k < 5; k++ {
				if open[k] > open[best] {
					best = k
				}
			}
			s.slotOf[i] = best
			open[best] -= float64(pms[i].Min)
		}
	}
	for k := range s.slotW {
		s.slotW[k] = make([]float64, n)
		sum := 0.0
		for i, pm := range pms {
			if s.slotOf[i] == k {
				s.slotW[k][i] = float64(pm.Min)
				sum += float64(pm.Min)
			}
		}
		if sum == 0 { // an empty slot: anyone may cover it, by minutes
			for i, pm := range pms {
				s.slotW[k][i] = float64(pm.Min) + 1e-9
			}
		}
	}
}
