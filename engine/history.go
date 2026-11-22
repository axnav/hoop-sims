package engine

// CareerRow is one player's line for one finished season.
type CareerRow struct {
	Year, TeamID, Age, Overall, Potential, GP int
	PPG, RPG, APG                             float64
	SPG, BPG                                  float64 `json:",omitempty"` // phase 3; zero in an old save
	// HANDOFF 26: deflections per game, defended shots (totals); zero in an old save.
	DPG        float64 `json:",omitempty"`
	DFGA, DFGM int     `json:",omitempty"`
}

// SeasonRecord summarises a finished season for the history page.
type SeasonRecord struct {
	Year          int
	Champion      int
	MVP           Award
	ScoringLeader Award
	FinalsMVP     Award
	Series        []Series
	// Added with the full award set (awards.go); zero in an old save.
	ROY, DPOY, SixthMan, MIP Award
	Coach                    CoachAward
	AllLeague                [][]Award
	AllRookie                []Award
	DPOYVotes                []DefVote `json:",omitempty"`
	AllDefensive             [][]Award `json:",omitempty"`
	// Wins is each team's regular-season win total (for Coach of the Year); nil in an old save.
	Wins []int `json:",omitempty"`
}

// BoxLine is one player's line in a stored box score.
type BoxLine struct {
	PlayerID                     int
	Name, Pos                    string
	Min, Pts, Reb, Ast, Tov      int
	FGM, FGA, TPM, TPA, FTM, FTA int
	Stl, Blk, OReb               int `json:",omitempty"` // phase 3; zero in an old save
	Defl, DFGA, DFGM             int `json:",omitempty"` // HANDOFF 26
}

// BoxTeam is one side of a stored box score.
type BoxTeam struct {
	TeamID, Score int
	Lines         []BoxLine
}

// Box is a plain-data box score (safe to save as JSON). Teams[0] is home.
type Box struct {
	Year, Day int // Day is -1 for playoff games
	ID        int // playoff game ID (key in Season.PlayoffBoxes); meaningless for regular season
	Label     string
	Overtimes int
	Teams     [2]BoxTeam
	Events    []Event `json:",omitempty"`
}

func newBox(year, day int, res *GameResult) *Box {
	b := &Box{Year: year, Day: day, Overtimes: res.Overtimes, Events: res.Events}
	for i, tb := range []*TeamBox{res.Home, res.Away} {
		bt := BoxTeam{TeamID: tb.Team.ID, Score: tb.Score}
		for _, l := range tb.Lines {
			if l.Min == 0 {
				continue
			}
			bt.Lines = append(bt.Lines, BoxLine{l.Player.ID, l.Player.Name, l.Player.PosLabel(),
				l.Min, l.Pts, l.Reb, l.Ast, l.Tov, l.FGM, l.FGA, l.TPM, l.TPA, l.FTM, l.FTA, l.Stl, l.Blk, l.OReb, l.Defl, l.DFGA, l.DFGM})
		}
		b.Teams[i] = bt
	}
	return b
}

// recordBox keeps the box score if the user's team played.
func (lg *League) recordBox(day int, res *GameResult) {
	if res.Home.Team.ID == lg.UserTeamID || res.Away.Team.ID == lg.UserTeamID {
		lg.LastBox = newBox(lg.Year, day, res)
	}
}

// FindPlayer looks a player up on rosters, in free agency, or among the retired.
func (lg *League) FindPlayer(id int) *Player {
	for _, t := range lg.Teams {
		for _, p := range t.Roster {
			if p.ID == id {
				return p
			}
		}
	}
	for _, p := range lg.FreeAgents {
		if p.ID == id {
			return p
		}
	}
	for _, p := range lg.Retired {
		if p.ID == id {
			return p
		}
	}
	return nil
}

// recordSeason stores career rows and the season record. Called once per
// offseason, before players age.
func (lg *League) recordSeason() {
	s := lg.Season
	if s == nil {
		return
	}
	if lg.Careers == nil {
		lg.Careers = map[int][]CareerRow{}
	}
	for _, t := range lg.Teams {
		for _, p := range t.Roster {
			row := CareerRow{Year: s.Year, TeamID: t.ID, Age: p.Age, Overall: p.Overall(), Potential: p.Potential}
			if ps := s.Stats[p.ID]; ps != nil {
				row.GP, row.PPG, row.RPG, row.APG = ps.GP, ps.PPG(), ps.RPG(), ps.APG()
				row.SPG, row.BPG, row.DPG = ps.SPG(), ps.BPG(), ps.DPG()
				row.DFGA, row.DFGM = ps.DFGA, ps.DFGM
				row.TeamID = ps.TeamID
			}
			lg.Careers[p.ID] = append(lg.Careers[p.ID], row)
		}
	}
	lg.Records = append(lg.Records, &SeasonRecord{Year: s.Year, Champion: s.Champion,
		MVP: s.Awards.MVP, ScoringLeader: s.Awards.ScoringLeader, FinalsMVP: s.Awards.FinalsMVP, Series: s.Series,
		ROY: s.Awards.ROY, DPOY: s.Awards.DPOY, SixthMan: s.Awards.SixthMan, MIP: s.Awards.MIP, Coach: s.Awards.Coach,
		AllLeague: s.Awards.AllLeague, AllRookie: s.Awards.AllRookie, DPOYVotes: s.Awards.DPOYVotes, AllDefensive: s.Awards.AllDefensive, Wins: append([]int(nil), s.Wins...)})
}
