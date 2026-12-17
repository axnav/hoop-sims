# HoopSim architecture

This file explains how HoopSim is put together and where to change things. Read it once from top to bottom, then use it as a lookup. It describes the code as it is now. For the working rules (what you must never do, how to test, how to use helpers) read `RULES.md`; this file does not repeat them. `HANDOFF.md` records the current state and what is planned next.

Money in the code is an integer number of thousands of dollars. Day and year numbers are explained where they appear.

## 1. What HoopSim is

HoopSim is a basketball general-manager game. You run one team of a 30-team league: you set the lineup and minutes, trade players and draft picks, re-sign or release players, scout and make draft picks, bid for free agents, and then advance the calendar while the computer plays every game. There is no on-court play and no graphics of play beyond an optional replay of a finished game.

There are two league modes. The default is a fictional league made from generated players and team names. The second mode builds the league from private Basketball-Reference CSV files in `data/real/` (any season from 2010-11 to 2025-26 can be the starting year, named by its ending year, 2011 to 2026); it only works if those files are present on the machine, and they are never committed (`.gitignore` excludes `/data/real/` and `/saves/`). It also holds `photos/` (player photos, see section 16) and `phototool/` (the downloader). The CSV files there are `Advanced.csv`, `Draft Pick History.csv`, `Player Career Info.csv`, `Player Totals.csv`, `Team Abbrev.csv` and `Team Summaries.csv`. Everything after the start is simulated by the same engine in both modes.

The game is simulation only: results come from a possession-by-possession model in `engine/game.go`. Every player also has a hidden number, `Player.Impact`, that shifts his real performance away from his visible ratings. It exists by design and is never shown.

## 2. The three layers

```
  web/  (React + TypeScript screens, built to web/dist)
    |   HTTP + JSON  (/api/...)
    v
  cmd/web/  (Go: JSON API and static file server, one league in memory)
    |   function calls
    v
  engine/  (Go: all rules, data model, simulation, saving)

  cmd/sim, cmd/realcheck  (command-line tools; call engine/ directly)
```

Dependencies point downward only. `engine/` imports nothing from the project. `cmd/web/`, `cmd/sim/` and `cmd/realcheck/` import `hoopsim/engine`. The browser code knows the server only through HTTP.

| Layer | Its one rule |
|---|---|
| `engine/` | Holds every game rule and all state, and knows nothing about HTTP or JSON routes. |
| `cmd/web/` | Only translates: read a request, call the engine, build a JSON response (plain maps, so engine structs and the hidden number never leak). |
| `web/src/` | Only shows what the API returns; no game rules in the browser. |
| `cmd/sim/` | Developer tool: runs league-average games, multi-season runs and rating tables, printed to the terminal. |
| `cmd/realcheck/` | Developer tool: compares a simulated real start season (`-season`, default 2011) with its real results. Needs `data/real/`. |

The standard library is the only Go dependency (`go.mod` says `module hoopsim`, `go 1.22`).

**Folder layout and why tests sit beside the code** (checked against the code 2026-11-16).

```
engine/            one Go package: <feature>.go with <feature>_test.go beside it
cmd/web/           the API server: one <feature>.go per group of routes, api_test.go for all of them
cmd/sim/           terminal tool (main.go, develop.go, resign.go, gm.go, realratings.go, realrookies.go, attributes.go)
cmd/realcheck/     terminal tool (main.go)
web/src/           api.ts, flow.tsx, ui.tsx, shared cards; pages/ one file per screen; court3d/
data/real/, saves/ private, git-ignored
```

- In Go a test file must be in the same folder as the code it tests: a folder is a package, `go test` looks for `*_test.go` there, and only a file in the same package can call the unexported functions (the engine tests call many, for example `reweightGrowth`, `aiTradeOnce`). Test files are never compiled into the game. So `engine/trade.go` next to `engine/trade_test.go` is the standard Go layout; a separate `tests/` folder would be the unusual choice and would force the engine to export its internals.
- The engine is one flat package on purpose: the features share `League`, `Player` and `Team` and call each other freely, and Go forbids two packages importing each other. Splitting it into sub-packages is a large refactor with no gain at this size (about 19,000 lines with tests).
- Engine files with no test file of their own (`generate.go`, `player.go`, `offseason.go`, `rng.go`, `system.go`, `names.go`, `realteams.go`, generated `badge_thresholds.go`) are exercised through other tests (`season_test.go`, `phase_test.go`, `coach_test.go`).
- Known untidy spots: `cmd/web/api_test.go` is one very large file (newer features add their own, as `assistant_test.go` does); `web/src/` keeps shared cards at the top level instead of a `components/` folder.

## 3. How to run, build and test

Your shell may need `export PATH="/usr/local/bin:$PATH"`. Run everything from the project root.

| Task | Command |
|---|---|
| Build the front end (once, and after any UI change) | `cd web && npm install && npm run build` (runs `tsc --noEmit && vite build`, output in `web/dist`) |
| Build the browser edition (static files, no server; see section 17) | `cd web && npm run build:browser` (output in `web/dist-browser`), then `npm run serve:browser` and open http://127.0.0.1:8097/hoop-sims/ |
| Run the game | `go run ./cmd/web`, then open http://localhost:8080 |
| Front-end dev server | `cd web && npm run dev` (Vite), and in another terminal `go run ./cmd/web -port 8095` |
| All Go checks | `go vet ./... && go test ./... -count=1` |
| League-average game check | `go run ./cmd/sim -mode sanity` |
| Multi-season run | `go run ./cmd/sim -mode seasons -seasons 10` |
| Rating and rookie tables | `go run ./cmd/sim -mode ratings` |
| Assistant GM measurement (seeds 1 to 3, six seasons, hands-off vs computer autopilot vs GM balanced vs GM rebuild; about 70 s; env `GM_TEAM`, `GM_SEED0`, `GM_SEEDS`, `GM_ONLY`, `GM_VERBOSE=1` for per-season detail) | `go run ./cmd/sim -mode gm` |
| Owner goals and trust measurement (seeds 1 to 5, team 0, eight seasons, three users: hands-off, assistant GM on auto, "bad GM" who re-signs everyone and bids up to the tax line; firing on, the fired user takes the first job; about 80 s; env `OWNER_TEAM`, `OWNER_SEED0`, `OWNER_SEEDS`, `OWNER_SEASONS`, `OWNER_QUIET=1` for totals only) | `go run ./cmd/sim -mode owner` |
| Real-data ratings against real standing (`-season 2018 -team Warriors` prints the roster, the league top 40 and a summary line; `-season all` prints one summary line per season 2011 to 2025 plus averages; `-tune Name=value,...` overrides `RealTuning` fields for a run; `-ref2k` compares with the private 2K-style list `data/real/ref2k.csv` (per-season linear fit, Spearman, mean gap, biggest gaps); needs `data/real/`) | `go run ./cmd/sim -mode realratings -season 2018 -team Warriors` |
| Real prospects against real peaks (`-start 2016 -seasons 9 -seeds 3`: each 2015-2023 draftee's real peak, stored ceiling and simulated peak per seed, summary line; `-start 2026 -seasons 15`: ceilings of the 2025 and 2026 top-5 picks and the count of 90+ and 85+ players per year against the fictional league; needs `data/real/`) | `go run ./cmd/sim -mode realrookies -start 2016` |
| Attributes and tendencies: one team's seven ratings, 22 attributes and 7 tendencies, league mean and SD of each, per-position means (add `-real -season 2018 -team Warriors` for the real league and spot checks) | `go run ./cmd/sim -mode attributes -seed 1` |
| News volume and award winners (stories per kind per season, the headline stories and awards of the last season) | `go run ./cmd/sim -mode news -seed 1 -seasons 3` |
| Real-data comparison | `go run ./cmd/realcheck -runs 30` |

`cmd/web` flags: `-port` (default 8080), `-save` (save file path, default `saves/league.json`), `-web` (built app directory, default `web/dist`). The real-data folder is fixed at `data/real`, relative to the working directory. `cmd/sim` flags: `-seed`, `-games`, `-mode` (`sanity`, `seasons`, `ratings`, `realratings`, `realrookies`, `attributes`, `badges`, `coaches`, `morale`, `develop`, `resign`, `gm` or `owner`), `-seasons`, `-season`, `-team` and `-ref2k` (`realratings` only), `-tune` (`realratings` and `realrookies`), `-start` and `-seeds` (`realrookies` only), `-real` (`attributes` only, with `-season` and `-team`), and a debug flag `-reveal` that only affects that terminal tool. `cmd/realcheck` flags: `-runs`, `-data`, `-season` (real start season, 2011 to 2026, default 2011); it also prints the correlation of simulated with real per-player FT%, 3PA rate, offensive rebounds, assists, steals and blocks (1000+ real minutes). `cmd/sim -mode sanity` prints FGA, 3PA share, FTA/FGA, offensive rebounds, steals and blocks as well.

The Go server serves `web/dist` for any path that is not `/api/...` and falls back to `index.html`, so the browser router can use real URLs. If `web/dist/index.html` is missing it answers 503 with the build command. The Vite dev server (`web/vite.config.ts`) proxies `/api` to `http://localhost:8095`, which is why the dev instance of the Go server must use port 8095.

The league lives in memory in the running server. It is written to disk only when the player presses save (`POST /api/save`) and read back by `POST /api/load`. Unsaved progress is lost when the server stops.

## 4. A season, stage by stage

The league is always in one stage, called a phase (`engine.Phase`, in `engine/phase.go`). The phase is not stored; `League.Phase(reportSeen)` works it out from the data. `reportSeen` is a flag the server keeps (in `server.reportSeen`, never saved) saying whether the player has looked at the offseason report. Until he has, a league with a draft set up reports phase `offseason` instead of `draft`. Starting or loading a game sets it to true.

`League.NextActions(reportSeen)` returns the main "continue" button and a menu of extra actions for the current phase. The server sends them as `nextAction` and `actions` in the `/api/state` response; the front end runs them through `FlowProvider.run(id)` in `web/src/flow.tsx`. The `Can...` guard functions in `phase.go` (`CanSimDay`, `CanStartPlayoffs`, `CanPlayoffAction`, `CanBeginOffseason`, `CanGoToDraft`, `CanFinishOffseason`, `CanAdvanceFreeAgency`, `CanDraft`, `CanUserPick`) decide whether a step is allowed; handlers turn a refusal into a 409.

| Phase string | Meaning | Engine call that moves it on |
|---|---|---|
| `regular` | Regular-season days remain (82 days; every team plays each day, 15 games per day) | `League.SimDay` (and `SimDays`, `SimRegularSeason`) |
| `regular_done` | Season over, playoffs not started | `League.StartPlayoffs` |
| `playoffs` | Playoffs in progress (best-of-seven, 8 seeds per conference, 4 rounds) | `SimPlayoffDay`, `SimUserSeries`, `SimRound`, `SimAllPlayoffs` |
| `playoffs_done` | Champion decided (`Season.Champion >= 0`) | `League.BeginOffseason` |
| `offseason` | Offseason report not yet seen; draft is set up | the server sets `reportSeen` (no engine call) |
| `draft` | Draft in progress (60 picks, two rounds) | `DraftPick`, `DraftAutoUntilUser`, `DraftAutoAll` |
| `draft_done` | Draft finished, free agency not open | `League.BeginFreeAgency` |
| `free_agency` | `League.FA != nil`, 10 days | `AdvanceFreeAgency` per day; `FinishOffseason` ends it |
| (back to `regular`) | New season | `FinishOffseason` then `StartSeason` |

What happens in each stage:

- **Regular season.** `SimDay` plays that day's games with `SimGame`, updates records, point differences and season stats, rolls injuries (`afterGame`), computes awards on the last day, and may create a trade proposal from a computer team (`updateProposals`). The trade window closes after 50 days played (`TradeDeadlineDay`). Multi-day sims run by the server stop for the deadline and for new offers unless the options `NoDeadlineStop` or `NoOfferStop` are on.
- **Playoffs.** `StartPlayoffs` builds the bracket from conference standings. Each playoff day plays the next game of every active series; the home pattern is `HHAAHAH`. The champion, finals MVP and the season record are set in `finishPlayoffs`.
- **Offseason report and draft setup.** `BeginOffseason` records career rows and the season record, records the luxury tax, ages and progresses every player, retires some, uses up one contract year, builds the report (retirements, five biggest risers and fallers), generates the draft pool (or takes a stored real-data class), runs the lottery, and sets up scouting. The player may re-sign expiring players during `offseason`, `draft` and `draft_done`.
- **Draft.** Picks are made one at a time; the owner of each pick selects (picks can be traded). Rookies sign scale contracts automatically.
- **Free agency.** `BeginFreeAgency` lets computer teams re-sign who they want, trims them to 13 players, then releases every still-expiring player (the user's too) into the pool. Each `AdvanceFreeAgency` day lets computer teams bid and lets players choose among offers made before that day.
- **New season.** `FinishOffseason` plays out any remaining free-agency days, trims and fills rosters with minimum deals, rolls the pick window forward, clears most injuries, adds one to `Year`, and makes 0 to 2 trades between computer teams. The handler then calls `StartSeason` to build the new schedule.

Action ids and the route each calls (from `exec` in `web/src/flow.tsx`; the API functions are in `web/src/api.ts`):

| Action id | Phase it appears in | What the front end calls |
|---|---|---|
| `sim_day` | `regular` | `POST /api/sim` with `{days: 1}` |
| `watch_day` | `regular` | opens `SimOverlay` for 1 day with the live game forced on (`SimPlan.watch`) |
| `sim_week` | `regular` | opens `SimOverlay` for 7 days (it calls `POST /api/sim` one day at a time with `auto: true`) |
| `sim_to_end` | `regular` | opens `SimOverlay` with `toEnd` |
| `start_playoffs` | `regular_done` | `POST /api/playoffs/start` |
| `playoff_day` | `playoffs` | `POST /api/playoffs/day` |
| `playoff_series` | `playoffs` | `POST /api/playoffs/series` |
| `playoff_round` | `playoffs` | `POST /api/playoffs/round` |
| `playoff_all` | `playoffs` | `POST /api/playoffs/all` |
| `playoff_watch` | `playoffs` | `POST /api/playoffs/watch`, then goes to `/game/{boxId}` |
| `begin_offseason` | `playoffs_done` | `POST /api/offseason/begin` |
| `go_draft` | `offseason` | `POST /api/offseason/to-draft`, then goes to `/draft` |
| `make_pick`, `draft_run` | `draft` | only navigates to `/draft`; the Draft page itself calls `POST /api/draft/pick` and `POST /api/draft/step` |
| `draft_auto` | `draft` | `POST /api/draft/auto` |
| `begin_free_agency` | `draft_done` | `POST /api/freeagents/begin`, then goes to `/free-agency` (asks for confirmation first if players are still expiring) |
| `fa_day` | `free_agency` | `POST /api/freeagents/day` |
| `start_season` | `free_agency` | `POST /api/offseason/finish` (asks first if roster spots are open) |

After any action the front end stores the returned state under the react-query key `['state']`, refreshes every other query, and navigates to the home route of the new phase (`homeRoute` in `flow.tsx`) if the phase changed.

## 5. Engine map

All files are in `engine/`. "Tunable" names the config block that holds the numbers for that area. Only the main exported names are listed.

### League and players

| File | Owns | Main exports | Tunable |
|---|---|---|---|
| `attributes.go` | Detailed attributes and tendencies (HANDOFF section 24 phase 2). 22 attributes in the seven rating groups (Inside: close shot, layup, dunk, post scoring, draw foul; Mid: mid-range, free throw; Three: three-point; Playmaking: pass accuracy, ball handle, pass vision; Rebounding: offensive, defensive; Defense: interior, perimeter, steal, block; Athleticism: speed, strength, vertical, stamina, durability) and 7 tendencies (three, mid-range, drive, post up, pass, steal gamble, foul; the existing `UsageTendency` stays the shot tendency). Stored on `Player` as `AttrOffsets [22]int` (offsets from the group rating) and `Tendencies [7]int` (0-100); shown attribute = clamp(group rating + offset, 25, 99). `AttrTuning.Weights` are fixed per attribute inside a group (sum 1); offsets of a group have weighted mean 0 within 0.5 (`balanceOffsets`; Three has one member and never moves off its group). The seven `Ratings` stay the stored truth, so `Overall`, progression and editing are untouched; since phase 3 the game sim reads the attributes (`game.go`, `simAttr`/`simTend` apply the hidden Impact shift of the group, a player without tendencies reads as 50) and games changed on purpose (`TestGamesDeterministic` replaced the phase-2 digest test). Fictional players (`fictionalAttributes`, called by `buildPlayer`, so also rookies): offsets from `PosOffset` (bigs up on dunk, post, interior defense, block, strength; guards on speed, ball handle, perimeter defense), a few cross-rating terms and a normal draw on its own stream 160000 `NewRNG(mix64(160000, id, hash of name))` (no existing stream is consumed); tendencies from position, group ratings and shot tendency plus the same stream. Real players (`realData.realAttributes`, called where `mk` and `prospect` build them): offsets `RealScale` x (percentile score - group weighted mean), tendencies from percentiles (FT% against his mid, FTA/FGA, height `ht_in_in` and weight `wt` from `Player Career Info.csv`, AST%, TOV%, ORB%, DRB%, STL%, BLK%, 3PA/FGA, PF per 36, minutes a game, games over his last three seasons); prospects with no real season use the fictional rule (`ensureAttributes`). `ensureAttributes` also upgrades old saves. Web: `attributes` and `tendencies` (read-only) on `GET /api/player/{id}`, absent for draft prospects. Tool: `cmd/sim -mode attributes` | `Player.Attributes`, `Player.AttrOf`, `Player.TendencyValues`, `AttrKeys`, `TendencyKeys`, `Attr*` and `Tend*` indexes, `League.ensureAttributes` | `AttrTuning`, `cmd/sim -mode attributes` |
| `player.go` | The `Player` type, positions, ratings, overall maths; saved `EditedCeiling` (commissioner-set potential, see `commissioner.go`) | `Player`, `Ratings`, `Position` (`PG`..`C`), `Overall`, `OverallAt`, `Effective` (ratings shifted by hidden `Impact`), `TrueOverall`, `ShotUsage`, `ScoringRole`, `CanPlay`, `PosLabel` | `overallWeights` (per-position weights) |
| `position.go` | Changing a player's position (HANDOFF section 25). Positions are created exactly as before (no reorder). Saved fields `NaturalPos *Position` and `NaturalAlt []Position` (omitempty, inside save version 5): set the first time `SetPositions` moves a player, holding the positions he was created with; moving him back to exactly those clears them. `Player.Overall()`/`TrueOverall()`: never moved = best of his listed positions (old rule); moved = overall at `Pos` only. `Player.NatPos()` (natural main, else `Pos`) is what badge caps (`maxTier`), All-League groups, trade fit and upgrade fit read, so a move never changes them or the games. `SetPositions(id, main, second)`: own players, or any with `Options.Commissioner`, never a draft prospect; second must differ, nil clears; `Potential` kept at least the new overall, `EditedCeiling` cleared when reached. `CanSetPositions`, `Player.PositionOveralls` | `SetPositions`, `CanSetPositions`, `PositionOveralls`, `NatPos` | none |
| `generate.go` | Teams, the `League` type, new fictional league | `League`, `Team`, `GenerateLeague`, `GeneratePlayer`, `Team.Rotation` (the five best healthy players by overall start, then the bench best-first), `Team.StarterSlots` (seats those five in PG..C by best total `OverallAt`), `RosterSize` (13) | uses `Progression` |
| `names.go` | Name lists | (unexported lists) | none |
| `rng.go` | The only random source | `RNG`, `NewRNG`, `Between`, `Normal`, `Chance`, `Pick`, `PickWeighted` | none |
| `phase.go` | League stages and guards | `Phase`, `Action`, `League.Phase`, `NextActions`, `Can...` guards, `PlayoffSeeds` (8), `UserPlayoffResult` | none |
| `commissioner.go` | Rating keys and the cheat-style player editor; `PlayerEdit.Overall` sets the overall directly (rating edits first, then all seven ratings move by the same amount until the overall matches, closest if clamped). A potential set above the resulting overall is stored as `Player.EditedCeiling`: while unmet, `Potential` stays at it at any age, progression (`progression.go`) and in-season steps (`inseason.go`, `stepAge`) grow him toward it (age-24 speed from 27, no decline), and it clears when reached or when an edit puts the overall at or above it; tests in `potential_test.go` | `RatingKeys`, `GetRating`, `SetRating`, `EditPlayer`, `PlayerEdit`, `commissionerShiftOverall`, `MinRating`/`MaxRating` (25/99), `MinAge`/`MaxAge` (18/45) | none |
| `history.go` | Career rows (with steals and blocks per game, omitempty), season records, stored box scores (`BoxLine` gains `Stl`, `Blk`, `OReb`, omitempty; zero in old saves, no save version bump) | `CareerRow`, `SeasonRecord`, `Box`, `FindPlayer` | none |

### Games and season

| File | Owns | Main exports | Tunable |
|---|---|---|---|
| `game.go` | The possession model for one game | `SimGame`, `SimGameRec` (adds a play-by-play log without changing the random stream), `GameResult`, `StatLine` (now with `Stl`, `Blk`, `OReb`), `Event` | constants at the top (`baseTov`, `foulChance`, `shootExp`, ...), `GameTuning` (phase 3, see below) and `minutesByRank` |
| `game.go` phase 3 | The possession model reads the detailed attributes (HANDOFF 24): shot kind weights follow the Drive/PostUp, MidRange and Three tendencies; success uses MidRange, Three-Point or a mix of Close/Layup/Dunk/Post (weights shifted by Drive and PostUp) against the team's minutes-weighted InteriorD (inside) or PerimeterD (mid, three), coach/system defence moves both; fatigue (minutes over `StaminaBase + StaminaPerPt*(Stamina-60)`) lowers make chance; inside fouls from Draw Foul and the defence's Foul tendency; FTs from Free Throw; turnovers from Ball Handle, team Defense, Steal, Steal Gamble (a gambling defence also gives up make chance); a share of turnovers are steals credited by Steal weight; a share of missed inside shots are blocks credited by Block weight (team Block also lowers inside make chance); offensive/defensive boards from OffRebound/DefRebound plus Strength, `OReb` counted; assists from PassVision/PassAccuracy and the Pass tendency; team Speed adds pace. No new random stream: the new decisions (steal, block) are draws on the same game stream. `injury.go`: Durability scales injury chance (`DurabilityPerPt`). Stats `Stl`, `Blk`, `OReb` flow into `PlayerSeason`, `BoxLine`, `CareerRow` (`SPG`, `BPG`) and the API (`stl`, `blk`, `spg`, `bpg`). | `GameTuning`, `PlayerSeason.SPG/BPG` | `GameTuning`, `InjuryTuning` |
| `game.go` matchups (HANDOFF 26) | Each side seats its players in slots PG..C (`seatMatchups`): a custom lineup lists its starters in slot order, the automatic five are seated by `seatFive` (the `StarterSlots` rule, in `generate.go`); a bench player takes the slot with the most uncovered minutes (48 minus the starter's), most-minutes bench first. On each attempt the shooter's slot picks the defender among that slot's players by minutes. Shot defence = team value + `MatchupShare` (0.6) x (matchup defender's InteriorD (inside) or PerimeterD (mid, three) minus the team's raw average), so league averages hold. Steals and blocks: the matchup defender counts `MatchupCredit` (2.0) times in the credit pick. Deflections: per attempt chance `DeflBase + DeflSteal*(Steal-60) + DeflGamble*(Gamble-46) + DeflPer*(PerimeterD-60)`; `DeflStealShare` of them are steals (turnover, no shot), the rest cost that shot `DeflectionPenalty` of make chance; a steal from the normal turnover path also counts as a deflection, so `Defl >= Stl`. New stats `Defl`, `DFGA`, `DFGM` (shots taken, and made, by the man he guarded) in `StatLine`, `PlayerSeason` (`DPG()`, `DFGPct()`), `BoxLine`, `CareerRow` (`DPG`, `DFGA`, `DFGM`), all omitempty (no save version change); API `defl`, `dpg`, `dfga`, `dfgm`, `dfgPct` beside `stl`, `blk`. No new random stream. Tests: `engine/matchup_test.go`. | `GameTuning`, `side.seatMatchups` | `GameTuning` |
| `season.go` | Schedule, standings, stats, awards | `Season`, `Game`, `PlayerSeason`, `StartSeason`, `SimDay`, `Standings`, `ConferenceStandings`, `Leaders`, `Conference` (teams 0-14 West, 15-29 East), `NumTeams`, `SeasonGames` | `playoffOffset`, `offseasonOffset`, `scheduleOffset` |
| `playoffs.go` | Bracket and series | `Series`, `PGame`, `StartPlayoffs`, `SimPlayoffDay`, `SimUserSeries`, `SimRound`, `SimAllPlayoffs`, `RoundName` | `homePattern` |
| `injury.go` | Injuries and the injury report | `Injury`, `InjuryLine`, `InjuryReport`, `NewInjuriesLastDay` | `InjuryTuning` |
| `lineup.go` | Custom starting five and minutes | `Lineup`, `SetLineup`, `ClearLineup`, `AutoLineup`, `Team.EffectiveMinutes` | constants `TeamMinutes` (240), `MaxPlayerMinutes` (42), `MinLineupPlayers` (8) |

### Trades

| File | Owns | Main exports | Tunable |
|---|---|---|---|
| `trade.go` | Player valuation, contend factors, the window, the two-team path, trades between computer teams | `TradeWindowOpen`, `TradeValue`, `TradeBlock`, `TradeOffer`, `EvaluateTrade`, `SuggestCounter`, `ExecuteTrade`, `SimAITrades`, `TradeResult`, `TradeDeadlineDay` | constants at the top (`TradeMargin`, `UntouchableMargin`, `MaxTradePlayers`, `tradeOffset`) |
| `deal.go` | Multi-asset deals (players and picks, 2 or 3 teams) | `Asset`, `Move`, `Deal`, `ValidateDeal`, `EvaluateDeal`, `ExecuteDeal`, `PickValueFor`, `PickValue` | pick-value constants at the top (`pickR1Late`, `pickYearDiscount`, ...), `MaxDealTeams`, `MaxDealPicks` |
| `negotiate.go` | Tiers, asks, proposals from computer teams, user options, deadline pause | `PlayerTier`, `PickTier`, `Options`, `Proposal`, `PendingProposals`, `AcceptProposal`, `RejectProposal`, `ShouldPauseForDeadline` | constants (`CloseFraction`, `ProposalChancePerDay`, `MaxPendingProposals`, `ProposalLifeDays`, `proposalOffset`) |
| `drafttrade.go` | Draft night trades: `TradeWindowOpen` is true while picks remain (reason "Draft night: trades are open."); this year's picks are valued by their real slot (`pickValue` in `deal.go` via `draftSlotIndex`), used picks are never listed (`PicksOwnedBy`) or tradable (`pickUsed`, `ValidateDeal`, `TransferPick`), expiring contracts cannot be traded (`draftTradeProblem`, also hidden from `TradeBlock`), and `fixRosters` does nothing during a draft (no trim, no signing, no dead money; `FinishOffseason` trims). `EnsureDraftOffer` (idempotent; saved `Draft.OfferChecked`; also called from `DraftAutoUntilUser` and the API `state`, `draftState`, `offersList`) may create one pick-only `Proposal` (`DraftPick` > 0) from a computer team whose favourite prospect clearly beats what it expects at its own later pick (`likesToMoveUp`, `DraftTradeTuning`: chance 0.6, min gain 2.0, max jump 12); it lasts only while that pick is on the clock | `EnsureDraftOffer`, `DraftSlot`, `DraftTradeTuning` | `DraftTradeTuning` |
| `assistant.go` | The trade assistant, read-only and random-free (no saved fields, no RNG stream, never reads `Impact`). `NeedsOf(team)`: direction (`TeamStatusOf`), what it values (win-now veterans for contenders and buyers; picks and young players for sellers and rebuilders; cap relief above `CapReliefPayroll`) and what it lacks (thin positions from the ten-man rotation, weak positions and six skills ranked against the league on top-3 ratings and badge load, bottom 25%); at most 4 lacks. `WhatWouldItTake(playerId)`: for a player on a computer team, enumerates up to 3 of the user's players plus up to 2 picks, orders them by cost to the user (the user's own `value`/`pickValue`, a discount for what the team values, a small per-piece cost) and returns the first of each style that passes the salary rules (`salaryProblem`), `sideEval` and finally `evaluateDealBase` (the code behind `EvaluateDeal`/`ExecuteDeal`), so a package is always accepted when proposed (the search is `takeSearch`, also used by `FindUpgrades` with one of the user's players required): cheapest, players only, with picks, young players, veterans (contenders/buyers), at most `MaxPackages`. The user's own top two by value are left out unless nothing else works. No package gives a reason (franchise player, not enough to offer, salary cannot be matched, window closed). `AdvisorOf()`: Keep / Shop / Sell for each of the user's players from points (role by rank, age and potential against the team's direction, contract against `MarketSalary`, expiring contract and `StanceOf`, morale and trade request, system fit grade, minutes against rank); top-two-by-value young players are always Keep; 1 to 3 reasons each | `NeedsOf`, `WhatWouldItTake`, `TakePackage.Deal`, `AdvisorOf`, `AssistTuning`, `AdvisorTuning` | `AssistTuning`, `AdvisorTuning` |
| `finder.go` | The trade finder, read-only and random-free (no saved fields, no RNG stream, never reads `Impact`): the mirror of `WhatWouldItTake`. `FindOffers(give, want)`: the user offers up to 3 of his players and 4 picks; for each computer team it enumerates up to `FinderTuning.MaxTheirPlayers` (3) of its players plus `MaxTheirPicks` (2) picks that fit the filter (`any`, `players`, `picks`, `young` = age 24 or under with picks allowed, `relief` = user takes back less salary), orders them by the user's own valuation (`value`/`pickValue`, a small per-piece cost; `relief` by salary saved), skips packages worth under `MinReturn` (60%) of what he gives (not for `relief`), and returns the first that passes `salaryProblem` and `evaluateDealBase`, so loading an offer is always accepted. At most one offer per team, best value first; teams with no offer come back in `Passed` with a plain reason. Window closed, nothing selected, too many assets or an expiring contract on draft night give `Possible=false` with a reason; an unknown want or an asset that is not the user's is an error. `ValidFindWant`, `FindWants` | `FindOffers`, `FindOffer.Deal`, `ValidFindWant`, `FindWants`, `FinderTuning` | `FinderTuning` |
| `upgrade.go` | "Find an upgrade", read-only and random-free (no saved fields, no RNG stream, never reads `Impact`). `FindUpgrades(playerId)` for one of the user's players: candidates are players on computer teams who can play his main position, with visible overall at least `MinGain` (2) above his and not out more than `MaxInjuryDays` (20) games; the best `MaxCandidates` (12) by gain plus `ShopBonus` for a shopped player (cut before any package search, so every listed candidate is searched). Shopped = the Keep / Shop / Sell rule of the other team (`advisorFor(team)`, advice shop or sell), `ShopReason` is its first reason. The package is `takeSearch` (the `WhatWouldItTake` search, refactored out of it) with the user's player required in every package (`takeCombos` with a `must` candidate, even a core player) and only the cheapest style, accepted by `salaryProblem`, `sideEval` and `evaluateDealBase`. Candidates with no package come back with a plain reason (`mustReason`). Order: possible first, then shopped, then bigger gain, then player id. Trades closed or his contract expiring on draft night give `Possible=false` and an empty list; no better player gives `Possible=true`, an empty list and a sentence | `FindUpgrades`, `Upgrade`, `UpgradeResult`, `UpgradeTuning` | `UpgradeTuning` |
| `gm.go` | The assistant GM: rules, no AI, **no randomness** (no stream), never reads `Impact`, `TrueOverall` or a prospect's true ratings. **Auto mode never releases a player and never trades** (owner 2026-11-17): a step that includes a release is marked `manual` on its candidate and `gmAutoRun` skips it, so "offer X and release Y" (shown when the roster is exactly full and the engine's own upgrade rule holds) only happens on the owner's click. `GMSuggestions()` lists suggestions `{ID, Area, Title, Reasons, Action, PlayerID, Link}` per area, each applicable at once: lineup (`AutoLineup` would start a clearly better healthy player or a starter is hurt: `ClearLineup`), training (`autoFocus` differs: `SetFocus`), contracts (`ReSign` and `Extend` when the computer re-sign rule says worth the ask and the stance allows, tilted by plan; `Release` only to open a roster spot for a better free-agent target, cheap player outside the top ten; a player the advisor says Sell gets no re-sign or extension suggestion except under win now; a star (top `StarRank` of the roster, young) may go `StarTaxRoom` over the tax line, others must clear `NearTaxNeedMult` times the usual minimum near the line; extensions of players of `OldYearsAge` or older run at most `OldMaxYears`), free agency (targets from `NeedsOf` lacks and value, terms checked with `offerKind` like `MakeOffer`, offer at the current ask, at most one offer per open roster spot; with a full roster of exactly 13 and no offer out, one step "offer and release" when the target beats the weakest player by `FATuning.UpgradeMargin`, the engine's own cut rule for a full computer team (`gmCutFor`), the weakest cheap, short, outside the top ten), draft (best prospect by `ScoutView` range midpoints, plan weights), trades (only while `TradeWindowOpen`: `AdvisorOf` Sell, and Shop on rebuild, and a valuable last-year player who will test free agency and cannot be extended (not under win now), with the best `FindOffers` package, never a player the contract rules would keep; one upgrade at the first `NeedsOf` lack through `WhatWouldItTake`, only for plan win now or balanced with a contender or buyer team, never for rebuild or a seller or rebuilding team, package without a kept player, with at most `UpgradeMaxCore` of the five best by value and `UpgradeMaxFirsts` first-round picks, target age at most `UpgradeMaxAge`; the id ends in a hash of the package so a changed package is refused). `GMApply(id)` recomputes the area, finds the id, runs the engine call and logs it (`ErrGMBadID` for a malformed id; a plain sentence when it no longer applies; a trade executes only here, on the owner's click). Plan (`""`/balanced, `win_now`, `rebuild`) and per-area auto switches (`GMAuto`: lineup, training, contracts, free agency, draft, trade alerts) in `League.GM`; hooks (each a guarded one-liner): `SimDay` start/end (`gmDayStart`: clear alert and auto lineup; `gmDayEnd`: trade alerts every `AlertEveryDays` days, once per idea per season, never trades), `SimPlayoffDay` (auto lineup), `BeginOffseason` (auto extensions), `BeginFreeAgency` (auto re-sign, never releases), `advanceDay` (auto offers), `finishOffseason` after `autoFocusTeams` (auto training), `DraftAutoUntilUser` and `DraftAutoAll` (auto pick via `GMAutoDraftIfOnClock`). `GMCounts()` (cached by a cheap fingerprint) feeds `/api/state`; `GMAlertLastDay()` feeds the sim pause. Log: newest 200 entries (year, 0-based day, area, text, auto) | `GMSuggestions`, `GMApply`, `SetGMPlan`, `SetGMAuto`, `GMPlans`, `GMAreas`, `ValidGMPlan`, `GMAutoDraftIfOnClock`, `GMAlertLastDay`, `GMCounts`, `GMLogEntries`, `GMTuning` | `GMTuning` |
| `picks.go` | Ownership of draft picks | `DraftPick`, `PicksOwnedBy`, `PickOwner`, `TransferPick`, `PickYearsAhead` (4) | none |
| `teamstatus.go` | A team's direction from the contend factor (visible strength and record) | `TeamStatus`, `TeamStatuses`, `TeamStatusOf`, `TeamTop8` | `StatusBands` |

### Contracts and free agency

| File | Owns | Main exports | Tunable |
|---|---|---|---|
| `contract.go` | Contracts, cap rules, payroll, re-signing, release | `Cap`, `Contract`, `MarketSalary`, `RookieContract`, `Payroll`, `CapRoom`, `TaxBill`, `CanSign`, `Sign`, `SignKind`, `AskingContract`, `ReSign`, `Release`, `Expiring` | `Cap` |
| `motivation.go` | Motivations (Money, Winning, Role, Loyalty; Low/Medium/High), stance on re-signing, extensions | `Motivation`, `Level`, `MotivationOf`, `Stance`, `StanceOf`, `ExtensionAsk`, `ExtensionLimit`, `Extend` | `MotivationTuning`, `Cap.ExtensionMaxRaise`, `Cap.ExtensionOpenMult`, `motivationOffset` |
| `freeagency.go` | The free-agency period | `FreeAgency`, `FAOffer`, `FASigning`, `BeginFreeAgency`, `AdvanceFreeAgency`, `MakeOffer`, `WithdrawOffer`, `OffersBy`, `FreeAgentAsk` | `FATuning`, `freeAgencyOffset` |

### Owner

| File | Owns | Main exports | Tunable |
|---|---|---|---|
| `owner.go` | Owner goals and team finances for the user's team only. The owner only observes: no game random number, never reads `Impact`, `TrueOverall` or `TrueCeiling`, computer teams and game results are untouched (`TestOwnerDoesNotChangeTheGame`). Derived, not saved: `OwnerOf(team)` (fictional name, personality `win_now`/`patient`/`cheap`, market `small`/`medium`/`large` spread 10/12/8 by ranking a hash). Money: `OwnerFinances()` (revenue = market base + per home win + per playoff home game, projected to 41 home games while the season runs; costs = salaries + dead money + luxury tax). Budget set at `StartSeason` from last season's revenue and the personality. Three goals set at `StartSeason` from the top-eight rank and `TeamStatusOf` (results, money, building; nobody gets a title goal, only a top-three roster the conference finals). Trust 0 to 100: judged in `BeginOffseason` (first thing, before the roster changes) from each goal's weight and the personality's speed, plus wins against a pivot and a playoff bonus; weekly (beside the morale week) over-budget and one pace warning. Losing patience, independent of the goals: a season under `LosingWins` is a losing season; each one in a row costs `LosingStep` times the streak (times the personality speed), a losing season never raises trust, and a real rebuild (seller or rebuilding at season start, building goal met) is forgiven once (twice for a patient owner). The wins goal has a floor (`MinWinsGoal`) and after a losing season is at least last season's wins plus `ProgressWins`. The money goal asks for a real payroll (`SpendFloor` of the cap, `spend`) when the payroll starts far below it; a payroll over the tax line gets "Get under the luxury tax". The `rebuild` goal needs the first-round pick and two real prospects (aged 23 or under; overall `ProspectOvr` or potential `ProspectPot`) among the ten best. Goal status in the API is only `met`/`missed` after the season-end judging; during the season it is `on_track` or `at_risk`. Ledger (30 seasons) and messages (60). Firing at season end (trust 0, or three missed results goals in a row with low trust, unless `Options.NoFiring`): `Fired` blocks the offseason guards (`CanGoToDraft`, `CanDraft`, `CanUserPick`, `CanFinishOffseason`, `CanAdvanceFreeAgency`) with `ErrOwnerFired`; `OwnerJobs()` are the three worst records without the old team; `TakeJob` moves `UserTeamID`, clears the old team's lineup and system and all proposals, resets trust. The assistant GM holds re-sign, extension and free-agency payroll to the budget (`ownerCapFor`) | `OwnerOf`, `OwnerFinances`, `OwnerBudget`, `OwnerAlert`, `OwnerGoalStatus`, `OwnerJobs`, `TakeJob`, `OwnerFired`, `OwnerState`, `OwnerGoal`, `OwnerTuning` | `OwnerTuning` |
| `awards.go` | The season awards beyond MVP, scoring leader and Finals MVP: Rookie of the Year, Defensive Player and the two All-Defensive teams (`defensiveAwards`, NBA-style: games rule scaled to 65 of 82 and 20 minutes a game; z-scores of team points allowed 0.30, defended FG% below league (PF/C x1.5, shrunk by attempts) 0.25, steals+blocks+0.5 deflections per 36 minutes 0.20, best-two visible defensive attributes 0.15, minutes 0.10; a 100-voter panel adds normal noise (SD 0.35 z) to a top three, 5/3/1 points; the top five by points are saved as `DPOYVotes`, the top ten as `AllDefensive`, both omitempty; `DefenseTuning`; stream 170000 `mix64(seed, 170000, year)`), Sixth Man (outside his team's top five by minutes), Most Improved (against last season's career row), Coach of the Year, three All-League teams (G, G, F, F, C) and an All-Rookie team. `computeLeagueAwards` runs once at the end of the regular season, right after `computeAwards`. Visible stats and ratings only, never `Impact`; no random number; ties to the lower ID. `PlayerAwards(id)` and `CurrentAwards()` derive lists from `Records` and the current season. Tuning: `AwardTuning`. |
| `news.go` | The league news feed. The engine writes each story as a finished sentence when the thing happens (`addNews`) into `League.News` (newest `NewsTuning.Kept` = 400). Kinds: trade, signing, release, injury, request, game, streak, playoffs, draft, award, retire, coach, league. One-line hooks sit in `trade.go`, `deal.go`, `contract.go`, `freeagency.go`, `motivation.go`, `injury.go`, `morale.go`, `season.go`, `playoffs.go`, `offseason.go`, `coach.go`, `owner.go`. No random number, so results for a seed are unchanged; a prospect appears by name and pick number only. `NewsFor(filter, limit)` reads it (filters all, mine, trades, signings, injuries, games, awards, draft). Tuning: `NewsTuning` (notable overall 70, headline 80; injuries from 10 games; scoring nights from 50 points; win streaks 10/15/20, losing 10/15). |

Hooks outside `owner.go`: `GenerateLeague` creates `League.Owner`; `StartSeason` (budget and goals; creates the state for an old save); `SimDay` (weekly step); `BeginOffseason` (judging, and no auto-extension while fired); the guards in `phase.go`; `gm.go` (`gmResignLimitOwner`, free-agency limit).

### Draft

| File | Owns | Main exports | Tunable |
|---|---|---|---|
| `offseason.go` | Offseason report, draft state, finishing the offseason | `OffseasonReport`, `Draft`, `BeginOffseason`, `DraftPick`, `DraftOnClock`, `DraftDone`, `DraftAutoUntilUser`, `DraftAutoAll`, `FinishOffseason`, `Offseason` (runs the whole offseason with no screens; used by tests and `cmd/sim`) | uses `Progression` (`DraftSize` 60) |
| `lottery.go` | Draft lottery | `LotteryOdds`, `LotteryRow`, `LotteryDrawn` (4) | `LotteryOdds`, `lotteryOffset` |
| `scouting.go` | What the user may see of a prospect | `ScoutView`, `ScoutRatings`, `Scout`, `ScoutPointsLeft`, `MaxScoutLevel` (3) | `ScoutTuning`, `ComputerDraftNoise`, `scoutOffset` |

### Offseason and progression

| File | Owns | Main exports | Tunable |
|---|---|---|---|
| `progression.go` | Yearly development, retirement, rookie generation | `Player.Progress`, `ProgressMinutes`, `RetireChance`, `TrueCeiling`, `MinutesAdjust`, `GenerateRookie` | `Progression` (also roster and draft sizes, `FreeAgentPool`); real players (`RealID` set, so only real-data leagues) use `RealTuning.RealImpactMult`, `RealCeilingOffset` in `TrueCeiling` and `RealMinutesPenaltyShare` on the few-minutes penalty, so real prospects grow to their real peaks; fictional players unchanged |
| `training.go` | Training focus (`Player.Focus`, saved, omitempty) and learning speeds (`Aptitude`, hashed, offset 90001, nothing saved). Every growth step is split over the ratings by weight = focus x speed x age window, then scaled so total positive growth is unchanged (`reweightGrowth`); decline untouched. Computer teams pick a focus at the end of each offseason (`autoFocus`). `ProgressWeighted` is `ProgressMinutes` with weights (nil = equal) | `Focus`, `FocusFromKey`, `AllFocuses`, `Aptitude`, `AptitudeLabel`, `SetFocus`, `TrainingView` | `TrainingTuning`, `Progression.GrowthWindowClose` |
| `badges.go` (+ generated `badge_thresholds.go`) | 40 badges in the style of a console basketball game: 37 skill badges (six groups, five tiers Bronze/Silver/Gold/Hall of Fame/Legend) and three personality badges (Leader, Mentor, Star, no tier, hashed stream 100000). A skill badge has a rating formula (single rating, the lower of two, or a weighted blend of the seven ratings and shot-taking tendency), five thresholds and a highest tier by primary position (`limit`, stand-in for height); nothing is saved for rating tiers. Last season's stats can lift one badge one tier (`perfRules`, 8 rules; `awardPerfBadges` at season end saves `Player.PerfBadges` as key to 1, omitempty, no version bump; never above the position limit). Each badge feeds one hook (`hookDefs`: rim/mid/three make chance, free throws, fouls drawn, turnovers, assister weight, shot share, clutch, team assist chance, defense, rim defense, steals, offensive and defensive rebounds, pace, fouls avoided) with a share. Per player and hook: points = sum of tier x share, raised to `BadgeTuning.Power`; effect = Scale x (points - league mean), clamped by `Cap`. The league mean (`badgeMeansNow`, cached in the unexported `League.bmeans`, cleared at the start of each `SimDay` and playoff day, never saved) is weighted by who actually uses the hook (shot share, shot-kind share, assist share, minutes for team hooks), so an average badge load plays exactly as before. Team hooks are the minutes-weighted average of the players' effects. Clutch Shooter and Iron Will only act in the last 12% of regulation or overtime with the score within 5 (`lateAndClose`). Leader is centred on the league's average Leader minutes share; Star multiplies shot share. Draft prospects have none (`IsProspect`). `League.SimGame`/`SimGameRec` know the league; plain `SimGame` has no badge effects. Mentor: teammates 24 and under grow 5% faster (`growthMult`; `BeginOffseason` via `ProgressMentored`, and `inSeasonDev`; one Mentor is enough). Web: `cmd/web/badges.go` (`badges` with `next` on the player page, `badgeCount` on rows via `addPhoto`, `GET /api/badges`, `?badge=` on Leaders) | `Tier`, `BadgesOf`, `BadgeCount`, `HasBadge`, `BadgeCatalogue`, `ValidBadgeKey`, `IsProspect`, `League.SimGame` | `BadgeTuning`, `badgeSpecs`, `badgeThresholds`, `perfRules`, `cmd/sim -mode badges` |
| `morale.go` | Morale and trade requests. `Player.Morale` (int, -50..+50, 0 = content), `Player.TradeRequest` (year*100+week when he asked, 0 = none) and `Player.MoraleStreak` (weeks in a row below the request line, or above the recovery line while a request stands) are saved, omitempty, no version bump (old saves start everyone content); `League.Events` (saved, omitempty, newest 300) logs `trade_request`, `request_withdrawn`, `request_traded`. Every 7th regular-season day (`SimDay` calls `moraleWeek`) each player moves `Share` (25%) toward a target made of: role (`rolePts`, the one copy of the stance's role logic in `motivation.go`; an injured player gets no minus), team winning (direction plus win%), pay against `MarketSalary` (not for rookie-scale deals), years with the team, and a Leader teammate who plays, each times his motivation weight (`MotivationOf`); plus a growing minus for his own request and a small one per requesting teammate. Reasons for the screens come from the same parts (`MoraleOf`: up to four, biggest first; trend from target against mood). Requests: `RequestWeeks` (3) weeks at or below `RequestBelow` (-28), then chance `RequestChance` (0.3) a week (hashed from seed, player, week); ends after `RecoverWeeks` weeks at or above `RecoverAbove` (-12), or on a trade, release or re-sign (`moraleNewTeam`, `moraleReSigned`: a new team keeps half the mood, a re-sign or extension adds 10; the offseason keeps 75%). A requester's trade value is multiplied by 1 - `RequestDiscount` (in `tradeValue`); `aiTradeOnce` (the body of `SimAITrades`) lets his team give him up for 0.95 of his value and may move him even as a top-two player, and gives the taking team a margin of 1 instead of 1.10; `moveRequesters` tries one such swap per sim week (chance `MoveChance`, while the trade window is open) and `moveRequestersOffseason` up to four after the offseason trades. Effects: a make-chance nudge per player in games (`side.moraleAdd`, `moraleEffect` = EffectScale x (mood - league mean), minutes weighted, scale 0.00008, cap 0.003; the mean is `moraleMeansNow`, cached in the unexported `League.mmeans` beside `bmeans`, never saved); a morale part in `StanceOf` (`moraleStancePts`) and a factor on the extension ask (`moraleAskFactor`, +8% at -50, -4% at +50). Web: `cmd/web/morale.go` (`morale` {score, label, trend, reasons, tradeRequest} on the player page; `morale` {score, label} and `tradeRequest: true` on every row through `addPhoto`; `teamMorale` on the team page; `events` in `/api/transactions`) | `MoraleOf`, `MoraleBrief`, `MoraleLabel`, `MoraleScore`, `TeamMorale`, `LeagueEvent`, `League.Events` | `MoraleTuning`, `moraleOffset`, `cmd/sim -mode morale` |
| `coach.go`, `system.go` | Coaches, systems and roster fit (piece 3). `Coach{ID, Name, Age, Offense, Defense, Development, System}` (generated names, except that a real-data league takes each team's real head coach for its start season from the optional private `data/real/coaches.csv`, see `realcoaches.go`; coaches hired later are generated; no salary) is saved as `Team.Coach` (nil = no coach effects, so hand-built test teams are unchanged); `Team.System` (saved, omitempty, "" = the coach's favourite) is the system the team runs; `League.CoachPool` (saved, omitempty) holds the offseason candidates. Six systems of our own (`Systems`: balanced, pace_space, run_gun, inside_out, star_led, defense_first), each with shifts (pace, three-point weight multiplier, star shot exponent, team defense; trade-offs, tuned so one team on any system stays within about 0.6 points of Balanced per game) and wanted ratings plus badge keys. Fit: per player 0-100 from the wanted ratings (0-60) and wanted badge tiers (0-40, `SystemTuning`), plus a per-system `Bias` that evens out how easy each system is; grades A/B/C/D; up to three reasons (`System.FitFor`). Team fit = minutes-weighted average over players with minutes, minus `CoachTuning.FavouritePenalty` (8) when the team does not run its coach's favourite (`Team.teamFit`). Game effects are computed once per game in `newSide` (`side.applyCoach`) and measured against league means (`coachMeansNow`, cached in the unexported `League.cmeans` beside `bmeans`, never saved): team make chance = FitScale x (team fit - mean) + OffScale x (coach Offense - mean); team defense = DefScale x (coach Defense - mean) + the system's shift; pace, three weight and star exponent come from the system. Plain `SimGame` (no league) ignores coaches and systems. Development: growth steps are multiplied by `devMult` (1 +- 8% at 25 points from the league mean; called beside `growthMult` in `BeginOffseason` and `inSeasonDev`). Offseason: `BeginOffseason` calls `openCoachPool` (12 candidates); `HireCoach` (user only, only while the pool is open; the old coach is gone, the new one runs his favourite); `FinishOffseason` calls `finishCoaches`: computer teams whose coach averages below 60 replace him from the pool (60% chance after a 35-win season or worse, 15% otherwise, only for a clearly better candidate), every computer team then picks its system (`chooseSystem`: the favourite unless another beats it by 5 fit points), and the pool is emptied. Web: `cmd/web/coach.go` | `Coach`, `Systems`, `SystemByKey`, `ValidSystemKey`, `GradeOf`, `League.TeamFit`, `TeamFitUnder`, `PlayerFit`, `PlayerFitUnder`, `BestSystem`, `SetSystem`, `HireCoach`, `CoachPoolOpen`, `Team.CurrentSystem`, `Team.OnFavourite` | `CoachTuning`, `SystemTuning`, `Systems`, `cmd/sim -mode coaches` |
| `inseason.go` | In-season development: after days 16, 32, 48 and 64 `SimDay` calls `inSeasonDev`, which gives every player a small step (half of the expected yearly trend over the four steps). The steps are an advance: `ProgressMinutes` starts from the season-start overall and subtracts the in-season gain, so the yearly total keeps its average. `expectedTrend` is the one copy of the yearly formula | `DevLine`, `DevChangesLastDay` | `Progression.InSeason...`; switch `Options.NoInSeasonDev` |

### Saving

| File | Owns | Main exports | Tunable |
|---|---|---|---|
| `save.go` | JSON save and load with version upgrades | `Save`, `Load`, `Encode`, `Decode` (the same without a file), `SaveVersion`, `SavePath`, `saveUpgrades` | none |

### Real data

| File | Owns | Main exports | Tunable |
|---|---|---|---|
| `realcoaches.go` | Real head coaches for real-data leagues. Optional private `data/real/coaches.csv` (`season,abbreviation,coach,birth_year`, opening-day coach per team 2011 to 2026); absent file or team without a row = generated coach unchanged. `applyRealCoaches` (called after `initCoaches` in `NewRealLeagueSeason`) keeps the generated `Coach` (Development stays generated) and overwrites name, age (season minus birth year, 28 to 85), Offense, Defense and favourite system. Ratings: z-scores of each of his teams' `o_rtg` and (negated) `d_rtg` against that season's 30 teams in `Team Summaries.csv`, averaged over every row he has in the file (hindsight, so the same in any start season), shrunk by n/(n+`RealCoachShrink`), mapped by `CoachTuning.RatingMean/SD x RealCoachSpread`, clamped. System: `coachSystemFor` from shrunk z of offence, defence, `pace`, `x3p_ar` with thresholds in `RealTuning`. No randomness, no saved field | `applyRealCoaches`, `coachSystemFor`, `coachRatingFromZ` | `RealTuning` (`RealCoach*`, `Coach*` thresholds) |
| `realstanding.go` | Real-data standing check. Optional private `data/real/standing.csv` (`season,player_id,player,band,target`; band `top` = that season's 15 All-NBA players, 2011 to 2025). `LoadStanding` (missing file = no rows); a numeric `target` sets that player-season's visible overall inside `rate` (same delta loop, ratings keep their shape, Impact 0; band `fix` rows are corrections for non-All-NBA players; works through `ratedFor`, so also for hindsight peaks). `RealRatingsReport(dir, seed, season)` builds the real league and returns every player with minutes a game, VORP, overall, potential and seven ratings (never Impact), plus: reference players in the game's top 15 and top 30, players under 20 mpg inside the top 40, correlation of overall with VORP, league mean, count of 90+. Used by `cmd/sim -mode realratings` and its test. The game itself never reads the band. No randomness, no saved field | `LoadStanding`, `RealRatingsReport`, `RealReport.Summary` | `RealTuning` (`Vol*` incl. `VolPPG`, `Shrink*`, `BoxGroups`, `Compress*`, `BoxWeight`, `PrevWeight` (mix with the previous qualified season), `InjuryGames`/`InjuryMPG` (a regular under 45 games is blended with his earlier seasons by games), `NoTargets`), `Ref2KReport` (vs private `ref2k.csv`), `cmd/sim -mode realratings` |
| `realprospect.go` | Scouting-style ceilings for real prospects and young real players (HANDOFF section 23 part C). `pedigreeOf` measures, once per loaded dataset, from draft classes `PedigreeFirstDraft` to `PedigreeLastDraft` (2011 to 2019, six or more real seasons after), per pick band (`PedigreeBands` 1, 2-3, 4-5, 6-10, 11-14, 15-30, 31-60; undrafted use the last band) the mean and spread of the real peak overall (qualified seasons, part A ratings) and of the first-season overall, a linear age-at-draft term for each, and their correlation. `ceilingFor` = `ceilingWeight` x blurred hindsight peak + the rest x a pedigree draw (band mean + age term + `PedigreeSpread` x spread x z + `PedigreeBoost` x spread, at most `PedigreeMax`), the pedigree part never below the peak the data shows, the result never below his overall. `prospect` (realdata.go) uses `pedigreeFirst` for a prospect with no real season (shape from the fictional generator, `shiftToOverall`) and the band median for few minutes. Own stream: `(seed, 150000, hash of real id)`, two correlated normal draws, independent of build order. No saved field |  `ceilingFor`, `pedigreeOf`, `fitPedigree`, `pedStream`, `blendCeiling`, `shiftToOverall` | `RealTuning` (`Pedigree*`, `RookieBlendMP`, `PotentialBlurSD`) |
| `realdata.go` | Reads the CSVs, turns stats into ratings, builds the real league and its draft classes, helpers for `cmd/realcheck`. `NewRealLeagueSeason(dir, seed, season)` builds the league at the start of any season 2011 to 2026 (constants `firstRealSeason`, `lastRealSeason`, `lastDataSeason` = 2027, the few games of 2026-27 used only as extra evidence); `NewRealLeague` means 2011 and gives the same league as before. Only draft classes of the start year and later are stored. Ceilings of young players (under `PotentialEqualAge`) come from `ceilingFor`: the blurred hindsight peak, blended by `ceilingWeight` (full seasons of data after the start season / seasons until the player turns 27, capped at 1; always 1 for a 2011 start) with a pedigree draw from his draft band (`realprospect.go`, replaces the old flat projection); a prospect with no real season gets his rookie overall and ceiling from the band; a first season with few minutes is blended toward the band's median by minutes / `RookieBlendMP`. No random stream added | `NewRealLeague`, `NewRealLeagueSeason`, `RatingsFromStats`, `RealPerGameStats`, `RealPlayerRates`, `RealTeamWins`, `RealLeaguePPG` | `RealTuning` |
| `realteams.go` | The 30 real franchises in the fixed 2011 order (index = franchise, West 0-14, East 15-29) plus the renames by season (`realRenames`: NJN to BRK Brooklyn Nets from 2013, NOH to NOP New Orleans Pelicans from 2014, CHA to CHO Charlotte Hornets from 2015); `RealSeasons(dir)` lists 2011 to 2026 with each season's team names without building a league (label from `SeasonLabel` in `realseason.go`) | `RealTeamAbbrevs` (2011), `RealTeamAbbrevsFor(season)`, `RealSeasons`, `RealSeasonInfo`, `RealTeamInfo` | none |
| `realseason.go` | `SeasonLabel(season)`: a season's ending year as the name people use (2011 is "2010-11"); used by `RealSeasons` for the Start page picker | none |

## 6. The data model

The whole game is one `League` value (`engine/generate.go`). Engine structs have no `json:` tags except `League.Version`, so the save file uses the Go field names. `omitempty` fields are left out of the save when empty.

### League

| Field | Meaning |
|---|---|
| `Version` | Save format number (see section 10) |
| `Seed` | The league's random seed |
| `Year` | Current league year. During an offseason it is still the year of the season just played; `FinishOffseason` adds one |
| `NextID` | Next unused player ID (player ID 0 is a real player) |
| `Teams` | 30 teams; the index equals `Team.ID` |
| `FreeAgents` | The free-agent pool |
| `Season` | The current `Season` |
| `UserTeamID` | The team the player runs |
| `Retired` | Retired players, kept so their pages still work |
| `Careers` | `map[playerID][]CareerRow`, one row per finished season |
| `Records` | One `SeasonRecord` per finished season (champion, awards, bracket) |
| `LastBox` | The user's most recent game |
| `Draft` | Non-nil from `BeginOffseason` until `FinishOffseason` (so it is also non-nil during free agency) |
| `Report` | The current offseason report |
| `FA` | Non-nil only during free agency |
| `DraftClasses` | Real-data mode: stored future rookies by year |
| `RealSeason` | Real-data mode: the season the league started from (ending year, 2011 to 2026); `omitempty`, 0 in a fictional league or an old real save (means 2011); no save version bump |
| `Picks` | Every tradable pick in the next four draft years |
| `Transactions` | Log of executed trades, oldest first |
| `Proposals`, `NextProposalID`, `DeadlineStopYear` | Computer-team trade offers waiting for the user, their ID counter, and the season in which the deadline pause already fired |
| `Options` | User switches (see below) |
| `Events` | Morale events (trade requests, withdrawals, requesters traded), newest 300 (omitempty; `morale.go`) |
| `CoachPool` | Coach candidates, only while an offseason is in progress (omitempty; `coach.go`) |

Two unexported fields, `newProposals` and `newInjuries`, hold what the most recent day produced; they are not saved.

### Team

`ID`, `City`, `Name`, `Roster` (up to 13 `*Player`), `DeadMoney` (`[]DeadContract`, omitempty: salary still owed to released players, counted in `Payroll`, counts down each offseason), `TaxPaid` (luxury tax by season year), `Lineup` (nil means the automatic rotation), `ExceptionYear` (the league year in whose offseason the mid-level exception was used; 0 means never), `Coach` (`*Coach`, nil = no coach effects; see `coach.go`) and `System` (key of the system the team runs; empty = the coach's favourite). `League.CoachPool` holds the coach candidates during the offseason only.

### Player

| Field | Meaning |
|---|---|
| `ID`, `Name`, `Age`, `TeamID` | Identity; `TeamID` is -1 for free agents |
| `Pos`, `AltPos` | Primary position and other positions he can play |
| `Ratings` | Seven visible ratings, 25 to 99: `Inside`, `Mid`, `Three`, `Playmaking`, `Rebounding`, `Defense`, `Athleticism` |
| `Potential` | The overall he can grow into (visible to the user, except for prospects) |
| `UsageTendency` | How often he looks for his own shot; zero means "derive it from ratings" (`ShotUsage`) |
| `Experience`, `DraftYear`, `DraftPick` | Career facts; `DraftPick` 0 means undrafted |
| `RealID` | Real-data player id; empty in fictional leagues (the server uses it to tell which mode a league is in) |
| `Impact` | The hidden number, roughly -8 to +8. Used by `Effective` in the game sim and by progression. Never sent to the browser |
| `Contract` | `Contract{Salary, Years, NextSalary, NextYears}`; `Years` counts seasons left including the current one, 0 means none or expiring in the offseason. `NextSalary`/`NextYears` (omitempty) are an extension signed in the last year; `BeginOffseason` makes them the contract when the current one runs out |
| `TeamSince` | League year he joined his team (draft, signing, trade; omitempty, 0 = unknown = neutral); feeds the Loyalty part of `StanceOf` |
| `PerfBadges` | `map[string]int` (omitempty): badges lifted one tier by last season's stats (key to 1), replaced at season end (`badges.go`); nil in old saves |
| `Focus` | Training focus (omitempty; zero = Balanced = the old behaviour; `training.go`) |
| `Morale`, `TradeRequest`, `MoraleStreak` | Mood from -50 to +50 (0 = content), when he asked for a trade (year*100+week, 0 = no request), and the weeks counter behind requests (all omitempty; `morale.go`) |
| `Injury` | `*Injury{Name, GamesLeft, Serious}`; nil means healthy |
| `NaturalPos`, `NaturalAlt` | `*Position`, `[]Position`, omitempty (save version 5, no further bump): the positions he was created with, set when `SetPositions` first moves him; nil = never moved (see `position.go`) |
| `Dev` | `*DevChange{Overall, Potential, Ratings}`: new minus old in the latest yearly progression (set in `ProgressMinutes`); nil for rookies and old saves. It is the whole year (in-season steps plus the offseason) |
| `SeasonDev` | `*DevChange`: change so far this season from in-season steps; nil before the first step, cleared by `ProgressMinutes`. `addDev` in `cmd/web/admin.go` sends `SeasonDev` if present (`changeScope` "season"), else `Dev` ("year"), as `ovrChange`, `potChange`, `ratingChanges` |

### Lineup

`Lineup{Starters [5]int, Minutes map[int]int}`: starter player IDs for slots PG, SG, SF, PF, C, and target minutes per game by player ID. `NoPlayer` (-1) marks an empty starter slot. `Team.pruneLineup` drops departed players when saving and when computing minutes.

### Season (also `Game`, `Series`, `PlayerSeason`, `Box`)

`Season` holds `Year`, `Games` (ordered by day, 15 per day, each `Game{Day, Home, Away, Played, HomeScore, AwayScore}`), `Day` (next day to play, 0-based), `Wins`, `Losses`, `PointDiff` (indexed by team), `Stats` (`map[playerID]*PlayerSeason`), `Champion` (-1 until decided), `Awards`. Playoff-only fields: `PlayoffsStarted`, `PlayoffDay` (days played, also the random stream number), `PlayoffGames`, `Series` (flat list of `Series`), `PlayoffStats`, `PlayoffBoxes` (every playoff game with play-by-play events). Regular-season box scores are kept only for the user's team (`LastBox`).

### Draft, DraftPick, OffseasonReport

`DraftPick{Year, Round, Original, Owner}` is one tradable pick: `Original` decides the slot, `Owner` makes the choice. `Year` is the league year during whose offseason the draft happens.

`Draft` exists only between `BeginOffseason` and `FinishOffseason`: `Pool` (the prospects with their true values), `Order` (round-1 original teams after the lottery), `Order2` (round 2, worst record first), `Made`, `Total`, `Results`, `Lottery` (`[]LotteryRow`), and scouting state `OvrErr`, `PotErr`, `ScoutPoints`, `ScoutLevel`. The scouting state and the true values of prospects are saved but never sent to the browser. `OffseasonReport` (`Retirements`, `Draft` picks as made, `Risers`, `Fallers`) lives in `League.Report`.

### FreeAgency

`FreeAgency{Day, Days, NextOfferID, Offers, Log, Rights, Prev, Sheets}` exists only during free agency. `Rights` maps a restricted player to the team that may match; `Prev` (omitempty) maps each player released into this free agency to his previous team (the Loyalty bonus in `playersDecide`); `Sheets` are offer sheets waiting for the user's answer. `Day` is days already resolved; `Days` is 10. `FAOffer{ID, Team, PlayerID, Salary, Years, Day}` is a standing offer; `FASigning` is a log row.

### Proposal and trade records

`Proposal{ID, Team, Deal, Day, Expires, Message}` is an offer from a computer team, present only while pending. `TradeResult` (kept in `Transactions`) lists moved, released and signed players, and the picks that changed hands (`Picks` and `Teams` are empty for old two-team trades).

### Options

`Options{NoDeadlineStop, NoOfferStop, NoInjuries, NoInSeasonDev, Commissioner, NoFiring}`. Each flag is named so that `false` (the zero value) is the old default behaviour. `Commissioner` allows `EditPlayer` (never for prospects, and never touches `Impact`).

### GM

`League.GM *GMState` (pointer, omitempty; nil = the assistant never used or everything off, so such a league saves exactly the old bytes). `GMState{Plan, Auto GMAuto{Lineup, Training, Contracts, FreeAgency, Draft, TradeAlerts}, Log []GMLogEntry{Year, Day, Area, Text, Auto}, Seen}`; `Seen` holds trade ideas already alerted this season. An all-zero state is dropped again by `SetGMPlan` and `SetGMAuto`. Unsaved: `gmAlert` (the title of the idea found after the last `SimDay`) and `gmCounts` (the cached counts).

### Owner state

`League.Owner *OwnerState` (pointer, omitempty; nil = not started, so an old save loads unchanged, **no `SaveVersion` bump**: it is created by `GenerateLeague` for a new league and lazily at the next `StartSeason` for an old save, with trust at `OwnerTuning.StartTrust`). `OwnerState{Trust, LastChange (trust moved since the season began), Goals []OwnerGoal{Key, Kind, Title, Detail, Weight 1..3, Target, Met, Done}, Budget, Ledger []OwnerSeason (30 kept), Messages []OwnerMessage{Year, Day, Text, Tone} (60 kept, newest last), Fired, FiredText, BadSeasons, OverWeeks, SeasonStartTrust, PaceWarned, OverNoted, StartOvr}`. Owner name, personality and market size are derived from the seed (stream 140000) and never saved. `Options.NoFiring` (false = firing on).

`League.News []NewsItem` (omitempty; nil in an old save, **no `SaveVersion` bump**): `NewsItem{ID (rising, survives trimming), Year, Day (0-based, -1 outside the regular season), Stage, Kind, Text, Big, TeamIDs, PlayerIDs, Names}`. `Awards` (in `Season`) and `SeasonRecord` gained `ROY, DPOY, SixthMan, MIP Award`, `Coach CoachAward{Name, TeamID, W, L}`, `AllLeague [][]Award`, `AllRookie []Award`; `SeasonRecord` also gained `Wins []int` (last season's wins, for Coach of the Year). All zero in an old save. The older `League.Events` (morale events) is unchanged.

### What the browser never receives

`Player.Impact`, `TrueOverall`, `Draft.OvrErr`, `Draft.PotErr`, true overall, potential and ratings of undrafted prospects (the API sends ranges from `ScoutView` and `ScoutRatings` instead), and the raw engine structs themselves. Responses are built by hand from maps in `cmd/web`; the test `TestNoHiddenNumber` and the helper `checkNoImpact` in `cmd/web/api_test.go` guard this.

## 7. Trades in one page

**Assets.** `Asset` is either a player (`Kind: PlayerAsset`, `PlayerID`) or a draft pick (`Kind: PickAsset`, `Year`, `Round`, `Original`); build them with `PlayerOf` and `PickOf`. A `Move` sends one asset from one team to another. A `Deal` is a list of moves among 2 or 3 teams (`MaxDealTeams`).

**Validation** (`ValidateDeal`): the trade window must be open; the deal is not empty; teams and assets exist and the sender really owns each asset; nothing is listed twice; every team both sends and receives something; the user's team is in the deal; each team sends at most 3 players (`MaxTradePlayers`) and 4 picks (`MaxDealPicks`); rosters can be refilled (a team left short signs free agents, a team left over releases players); and the salary rules below hold. The window (`TradeWindowOpen`) is open in the regular season while at most 50 days have been played (`TradeDeadlineDay`); it is closed after that and during the playoffs and the offseason report. It opens again on draft night, while the draft still has picks left (`drafttrade.go`), and closes after the last pick until the offseason ends (which includes free agency). The code also has an "offseason window" state (`Season.Year < League.Year`), but through the web API `offseasonFinish` calls `StartSeason` straight after `FinishOffseason`, so in practice trading reopens on day 0 of the new season.

**Salary rules** (`salaryProblem`, in `contract.go`): after the trade a team must be at or under the hard ceiling. If it ends over the salary cap it may take back at most 125% of the salary it sends out plus $250K (`TradeMatchPct`, `TradeMatchExtra`). Contracts that have run out count as zero.

**How a computer team judges its side.** `contendFactors` gives each team a number from 0 (rebuilding) to 1 (contending), from the rank of its top-eight average overall, blended with its record after 20 games. `tradeValue` turns a player into a number: it rises steeply with overall, adds some of a young player's potential (more for rebuilding teams), falls for age from 30, falls a little for old players on rebuilding teams, gets a small bonus for filling a thin position, and is scaled by `contractAdjust` (a bargain contract up to +30%, an overpay down to -30%). Each team judges only its own side: value coming in must be at least `TradeMargin` (5%) above value going out, and 25% above if it gives up one of its two most valuable players ("untouchables"). Giving up a player that leaves fewer than two at a position adds an 8% penalty. Picks are valued by `PickValueFor`: a first-round value of 8 up to 32 depending on how weak the original team looks (cubed curve), a second-round value of 1 to 2.5, each further year away worth 88% of the one before, and the valuer's contend factor tilts it (rebuilders value picks 1.25 times, contenders 0.75).

**Tiers.** `PlayerTier` labels a player from visible data only: Franchise (overall 90+), Star (77+), Starter (66+), Prospect (age 22 or younger, under 62 now, potential at least 10 higher and 68 or more), Rotation (57+), Bench. `PickTier` labels a pick as Lottery pick, Mid first, Late first or Second-rounder from the original team's expected slot.

**Asks.** When a team refuses, `negotiate` sets a mood (`accept`, `close` at 85% or more of what it needs, `far`, or `no` for a refused core player) and `findAsk` looks for the cheapest single extra asset from the user's side that would make it accept, producing a plain sentence ("Add ... and we have a deal."). If no single piece works it says roughly how much more is needed.

**Proposals from computer teams.** After each regular-season day, if fewer than 2 are pending and the window is open before the deadline, there is a 1-in-8 chance (random stream offset 20000 plus the day) that one computer team, tried in random order, builds an offer: contenders target the user's best players (overall 58 or more), rebuilding teams target young players with potential (age 25 or less, potential 64 or more). `findPackage` looks for at most one player and three picks that the proposer accepts and that land within 90% to 115% of what the user gives, by the user's valuation. A proposal lives 6 days (`ProposalLifeDays`). `AcceptProposal` re-validates and executes it; `RejectProposal` removes it.

**Between computer teams.** `SimAITrades` runs once per offseason at the end of `FinishOffseason`. It makes 0 to 2 one-for-one trades where both teams gain by their own valuation and both pass salary rules, never involving the user's team.

**The older two-team path.** `TradeOffer`, `EvaluateTrade`, `SuggestCounter` and `ExecuteTrade` handle a plain swap of 1 to 3 players each between the user and one computer team, with no picks. The routes `/api/trade/evaluate` and `/api/trade/execute` still exist for it, and the current Trade screen calls only `/api/trade/counter` from this path (for "suggest a counter" on a two-team player swap); evaluating and executing go through `/api/deal/evaluate` and `/api/deal/execute`.

## 8. Money in one page

All numbers are in the `Cap` block in `engine/contract.go`, in thousands of dollars per season.

**Owner budget and finances (`owner.go`, the user's team only).** The luxury tax and dead money now cost profit and trust. Each season the user's profit is revenue (`OwnerTuning.MarketBase` by market size, plus `PerHomeWin` per home win, plus `PerPlayoffHomeGame` per playoff home game) minus costs (salaries, dead money and `TaxBill`); a medium market at the cap with 41 wins roughly breaks even. The owner sets a payroll budget at each `StartSeason` from last season's revenue and his personality (cheap and patient never above the tax line; win-now may go `WinNowTaxRoom` above it for a contender or buyer). Each week over budget costs a little trust, a money goal is judged at season end, and the assistant GM plans re-signs, extensions and free-agency offers inside the budget. Computer teams have no budget and no profit.

| `Cap` field | Value | Meaning |
|---|---|---|
| `SalaryCap` | 140000 | Soft cap: cap-room signings and trades must fit under it |
| `TaxLine` | 170000 | Payroll above this pays luxury tax |
| `HardCeiling` | 190000 | Payroll may never go above this (draft picks excepted) |
| `MinSalary` / `MaxSalary` | 1200 / 49000 | Smallest and largest contract |
| `TaxRate` | 1.5 | Tax dollars per dollar over the tax line (`TaxBill`) |
| `TradeMatchPct`, `TradeMatchExtra` | 125, 250 | Over-the-cap trade matching |
| `RookieTop`, `RookieLastFirst` | 10000, 2200 | First-round scale, sliding by pick; second-round picks get the minimum |
| `RookieYearsRound1/2`, `MaxContractYears` | 4, 2, 4 | Contract lengths |
| `Market...` fields | various | The market salary curve (`MarketSalary`) |
| `ContractSwing`, `ContractFullYears`, `ExpiringRebuildCut` | 0.30, 4, 0.08 | How contracts change trade value |
| `ReSignMinValue` | 4.5 | A computer team re-signs an expiring player only if his value to it is at least this |

`Payroll(team)` is the sum of contracts with years left. `MarketSalary` depends only on visible overall and age (with a bonus for young players whose potential is well above their overall, and a discount from age 31).

**What is allowed over the cap.** `CanSign` checks a signing by kind (`SignKind`): `SignCapRoom` needs payroll plus the salary to fit under the cap; `SignOwn` (re-signing your own expiring player, "Bird rights") ignores the cap; `SignMinimum` must be exactly the minimum salary; `SignDraft` always works. Every kind except `SignDraft` is still stopped by the hard ceiling. Trades follow the matching rule in section 7.

**Mid-level exception.** `SignException`: once per offseason (`Team.ExceptionYear` holds the league year it was used) a team may sign one free agent without cap room: up to `Cap.MidLevel` (12800) for up to 4 years if payroll after the signing is at or under the tax line, otherwise up to `Cap.TaxMidLevel` (5200) for up to 2 years under the hard ceiling. `ExceptionFor(team)` tells the screens which applies. An offer records how it would be signed in `FAOffer.Kind`; an exception offer does not use cap room. Computer teams use the mid-level version only.

**Restricted free agents.** A player whose contract expires with `Experience <= FATuning.RFAMaxExperience` (4) is restricted: `FreeAgency.Rights[playerID]` is the team that may match. Another team's offer must run at least `OfferSheetMinYears` (2). When he picks such an offer it is an offer sheet: a computer rights team matches if it values him and stays at or under the tax line (he then signs with it at the sheet's terms under `SignOwn`); for the user the sheet waits in `FreeAgency.Sheets` and `CanAdvanceFreeAgency` / `CanFinishOffseason` refuse until `AnswerSheet(playerID, match)` is called. A sheet still unanswered when `FinishOffseason` runs counts as declined; only the automatic `Offseason()` path matches for the user with the computer rule.

**Re-signing.** After `BeginOffseason`, a player whose `Contract.Years` has dropped to 0 is "expiring" and stays on his roster. `ReSign` signs him at `AskingContract` (his market salary now; 4 years if 25 or younger, 3 if 28 or younger, 2 if 31 or younger, else 1). It is refused once free agency has begun. Computer teams do this in `reSignComputerTeams` when free agency begins, keeping players worth their ask while staying under the tax line.

**Stance and extensions (`motivation.go`).** `StanceOf` gives a player on a team "resign", "open" or "test" from role (rank by overall and minutes), team direction, years with the team and whether the team can pay his market value, each weighted by his motivation (`MotivationTuning`). A "test" player is refused by `ReSign` and skipped by `reSignTeam` ("He wants to test free agency."). `ExtensionAsk`/`Extend` work for a player on the team with `Contract.Years == 1` and no extension, from the regular season (playoffs included) until free agency begins; the ask is his market salary ("open": times `Cap.ExtensionOpenMult`), refused above `Cap.ExtensionMaxRaise` (140%) of his salary. `Extend` also refuses when next season's payroll (contracts with more than one year left, extensions, plus this one) would pass the hard ceiling; there is no cap-room test. Current-season payroll ignores the extension; it becomes the contract in `BeginOffseason`, so payroll counts it from then on. Computer teams never extend.

**Release and dead money.** `Release` works at any time and sends the player to free agency. If his contract has years left, the team still owes it: a `DeadContract` (salary and years) is added to `Team.DeadMoney`, counts in `Payroll` everywhere and counts down at each season rollover. An expiring contract leaves nothing; an agreed extension is cancelled; nothing is taken off if he signs elsewhere. In season the roster is refilled to 13 with the best free agent who takes the minimum (never the player just released), and the release is refused if that signing would pass the hard ceiling; in the offseason nobody is signed. Computer teams' cuts leave dead money too. `ReleasePreview` tells the screens what would happen (allowed, reason, dead salary and years, the refill).

**Free agency days.** `BeginFreeAgency` opens a 10-day period (`FATuning.Days`). A free agent's asking salary starts at his `AskingContract` and softens linearly to 70% by the last day (`soften`, never below the minimum). The user places standing offers with `MakeOffer` (replaces his earlier offer for that player, needs a roster spot, must respect cap room after his other pending offers, and can only be accepted from the next day). Rival bids are hidden; only a count of offers is shown. Each `AdvanceFreeAgency` day, computer teams with open spots make up to 2 offers (plus a chance of a second) at 92% to 112% of the ask, minimum offers start on day 5, and a full team may bid for a clear upgrade and cut its worst player if it signs him. Then `playersDecide` runs for each free agent with offers made before today: he considers offers at or above 95% of his current ask (late in the period, 50% of his original ask), ranks them by an appeal score (salary, a small bonus per contract year, team quality, and a bonus if he would be among the team's best eight), and signs the best one that passes the cap rules. After the last day, players whose original ask was at least four times the minimum take the best real offer they have. Anyone left unsigned is a free agent when the season starts, and short rosters are filled with minimum deals by `fillRosters`.

**Owner trust, one more rule.** One season can cost at most `OwnerTuning.MaxSeasonDrop` (30) trust from its start to its end, weekly moves included, so a user at 60 gets a "hot seat" season before he can be let go (`ownerSeasonEnd` in `owner.go`).

## 9. Randomness and determinism

All engine randomness goes through `engine.RNG` (`engine/rng.go`, a wrapper over Go's `math/rand/v2` PCG generator). The same seed gives the same league and results.

A league is made from `NewRNG(seed)`. Everything later draws from a stream derived for one purpose: `lg.dayRNG(year, offset)` returns `NewRNG(lg.Seed*1000003 + year*10007 + offset)`. Regular-season day `d` uses offset `d`. A new feature gets its own offset so it cannot change existing results for a seed; recording a play-by-play log and turning injuries off also never change the game stream.

Streams in the code today:

| Offset | Used by | Where |
|---|---|---|
| 0 to 81 | Games of regular-season day `d` | `SimDay` |
| 1000 + playoff day | Playoff games | `SimPlayoffDay` |
| 5000 | Progression, retirement and rookie generation, in that order, in one stream | `BeginOffseason` |
| 5007 | Padding a stored real-data draft class with generated rookies | `takeDraftClass` |
| 7000 | Computer-to-computer trades (built with `NewRNG` and the same formula, using the already advanced `Year`) | `FinishOffseason` |
| 9000 | Schedule | `StartSeason` |
| 20000 + day | Trade proposals from computer teams | `updateProposals` |
| 30000 + day | Injuries in the regular season (playoffs use 30500 + playoff day) | `SimDay`, `SimPlayoffDay` |
| 40000 | Contract lengths at league creation | `assignInitialContracts` |
| 50000 + day | Free-agency bidding | `AdvanceFreeAgency` |
| 60000 | Draft lottery | `BeginOffseason` |
| 70000 | Per-prospect scouting errors, drawn once in pool order | `initScouting` |
| 70001, 70003 | Hashed streams (no draw order): computer team draft noise per team and prospect (70001), per-rating scouting errors (70003) | `computerDraftScore`, `ScoutRatings` |
| 70004 | Hashed stream used only to repair an old save's missing scouting errors | `ensureDraft` |
| 80000 + step | Hashed stream per player for in-season development steps 1 to 4 | `inSeasonDev` |
| 90000 | Hashed stream per player (seed, 90000, player ID; no year, so a player keeps his motivations) | `MotivationOf` |
| 90001 | Hashed stream per player for learning speeds (seed, 90001, player ID) | `Aptitude` |
| 100000 | Hashed stream per player for personality badges (seed, 100000, player ID; three draws: Leader, Mentor, Star) | `personality` |
| 110000 | Coaches: hashed per team at league creation and in the 3-to-4 upgrade (seed, 110000, 0, team ID: name, age, three ratings, favourite system); `dayRNG(year, 110001 + n)` for offseason candidate n; `dayRNG(year, 110050)` for the computer teams' replacement chances | `initCoaches`, `openCoachPool`, `finishCoaches` |
| 120000 | Morale: `(seed, 120000, player ID, year*100+week)` hashed for a trade request starting; `(seed, 120000, 1, year*100+week)` for the weekly swap with a requester; `(seed, 120000, 2, year)` for the offseason swaps | `requestStep`, `moveRequesters`, `moveRequestersOffseason` |
| 130000 | Draft night: `(seed, year, 130000, slot)` hashed once per user pick on the clock: the chance of a trade-up offer, then the order teams are tried | `EnsureDraftOffer` |
| 140000 | Owners: `(seed, 140000, team ID, k)` hashed, no draw order: k = 1 the market-size ranking, 2 the personality, 3 and 4 the name. Nothing saved | `OwnerOf` |
| 150000 | Real-data pedigree: `(seed, 150000, hash of the real player id)`, two correlated normal draws (first-season overall, peak), no draw order, nothing saved | `pedStream` |

| 160000 | Attributes and tendencies of fictional players: `NewRNG(mix64(160000, player id, hash of name))`, 22 offset draws then 7 tendency draws, saved on the player | `fictionalAttributes` |

| 170000 | Defensive Player voting panel: `NewRNG(mix64(seed, 170000, year))`, 100 voters' noise draws; result saved in the season's awards | `defensiveAwards` |

Next free offset: 180000.

The hashed streams (`mix64`) are built from the seed, year, offset and ids, so they do not depend on the order in which picks are made or screens are opened. `MidSeasonTradeStep` (7500) is defined in `trade.go` as a suggested offset for a mid-season AI trade call, but no code uses it.

## 10. Saving and loading

`League.Save(path)` stamps `Version = SaveVersion`, prunes each team's lineup, marshals the whole league with `encoding/json`, creates the folder if needed, writes `path + ".tmp"` and renames it over the target (so a crash does not leave a half-written save). There is one save file; the web server uses `saves/league.json` unless `-save` says otherwise.

`SaveVersion` is currently 5. `saveUpgrades[i]` upgrades a league from version `i` to `i+1`:

| Step | What it does |
|---|---|
| 0 to 1 | Saves from before versioning: makes sure `Careers` exists |
| 1 to 2 | Draft picks became owned objects: if `Picks` is empty, gives every team its own picks (`initPicks`) |
| 2 to 3 | Contracts and the cap arrived: if nobody has a contract, assigns market-salary contracts (`assignInitialContracts`) |
| 3 to 4 | Coaches and systems arrived: every team gets a generated coach (`initCoaches`, deterministic from the seed and team ID); `Team.System` stays empty (the coach's favourite) |
| 4 to 5 | Detailed attributes and tendencies arrived: every player without them gets a set by the fictional rule (`ensureAttributes`, deterministic from name and ID, stream 160000) |

`Load` reads the file and then:

- A save with no version field counts as version 0 and goes through every step.
- A version higher than `SaveVersion` is refused with a message that it was made by a newer build; nothing is half-loaded.
- A negative version is refused.
- Otherwise it applies the steps from the file's version up to the current one and sets `Version`.

Fields added after version 3 were designed so their zero value means the old behaviour (injuries, lineup, options, scouting, usage tendency, proposals), so they need no upgrade step. The server's `reportSeen` flag is not saved; after loading it is true, so a save made while the offseason report was unseen resumes at the draft.

**Lazy repair of an old mid-draft save.** A draft saved by an older build may lack the two-round order and the scouting state. `League.ensureDraft` (in `scouting.go`) repairs this the first time the draft is used (`DraftOnClock`, `DraftPick`, `ScoutView`, `ScoutRatings`, `Scout`, `ScoutPointsLeft` all call it): if `Order2` has a different length from `Order` it copies `Order`; if the scouting errors are missing it draws them from hashed per-prospect streams and gives the user the scouting points; and it makes sure `ScoutLevel` exists. It does nothing for a draft made by the current build.

## 11. API reference

All routes are registered in `routes()` in `cmd/web/main.go`. "Needs league" routes answer 409 `no league loaded` before a game is started or loaded. Every other path under `/api/` answers 404; anything else is served by `static`. File names below are in `cmd/web/`.

| Method | Path | What it does | Handler (file) |
|---|---|---|---|
| GET | `/api/meta` | Is a league loaded, is real data available, does a save exist, team lists for both modes; `realTeams` (the 2011 list) and `realSeasons: [{season, label, teams: Team[]}]` newest first, 2026 to 2011 (team ids are franchise indexes; built from `engine.RealSeasons`, no league is built) | `meta` (main.go) |
| POST | `/api/new` | Start a game: body `{mode, seed, team, season?}`; `mode` is `fictional` or `real`; `season` (2011 to 2026, missing or 0 = 2011) is only read in real mode, outside the range is a 400 | `newGame` (main.go) |
| POST | `/api/load` | Load the save file | `load` (main.go) |
| POST | `/api/save` | Write the save file | `save` (main.go) |
| GET | `/api/state` | Phase, day, `realSeason` (0 for a fictional league), record, next game, last result, payroll summary, `nextAction` and `actions`, `owner:{trust,label,fired,alert}` (alert = the newest warn or bad owner message of the current week, else null) | `state` (state.go) |
| POST | `/api/sim` | Sim days: `{days, toEnd, auto}`; returns day results, standings strip, new state, optional `pause` `{reason, text}` (reasons `deadline`, `offer`, and `assistant` when the GM trade-alert switch is on and a new trade idea appears; text is the idea's title). `state` also has `gm: {count}`, left out when `auto` is true (it costs more than simming the day; the app refetches the state when the sim window closes) | `sim` (state.go) |
| GET | `/api/standings` | Conference standings | `standings` (league.go) |
| GET | `/api/leaders` | Top 10 in points, rebounds, assists; optional `?badge=<key>` keeps only players with that badge (unknown key: 400) | `leaders` (league.go) |
| GET | `/api/badges` | Badge catalogue `{badges:[{key,name,group,kind,rule,effect}]}` | `badgeCatalogue` (badges.go) |
| GET | `/api/players` | Player search over every team and free agency (not prospects): `q`, `team` (id or `fa`), `pos`, `minOvr`/`maxOvr`, `minAge`/`maxAge`, `maxSalary`, `yearsLeft`, `badge`, `tradeRequest=1`, `morale`, `sort`/`dir`, `limit`/`offset` → `{total, players:[rows]}` | `players` (players.go) |
| GET | `/api/teams` | All 30 teams: record, rank, payroll, cap room, top-8 average, best player, status, pending offers | `teamsList` (teams.go) |
| GET | `/api/team/{id}` | A team's roster, record, payroll (for the user's team the `payroll` object also has `budget`, the owner's payroll budget; omitted before the owner state exists), `coach` (name, system in use) and `teamFit` | `teamPage` (league.go) |
| GET | `/api/player/{id}` | A player's page (prospects get ranges only; others get `badges`, read-only `attributes` [{key,label,group,value 25-99}] x22 and `tendencies` [{key,label,value 0-100}] x7) | `player` (league.go) |
| GET | `/api/schedule` | A team's games; `?team=` (default user) | `schedule` (league.go) |
| GET | `/api/box/{id}` | A box score (`last` or a playoff game id) | `box` (league.go) |
| GET | `/api/game/{id}/events` | Play-by-play events for the replay | `gameEvents` (league.go) |
| GET | `/api/history` | Finished seasons, newest first; each `awards` object also has `allDefensive` (two teams of five, same row shape as `allLeague`) and `dpoyVotes` (top five: `id, name, team, first, points`) | `history` (league.go) |
| GET | `/api/playoffs` | The bracket | `playoffs` (flow.go) |
| POST | `/api/playoffs/{action}` | `start`, `day`, `series`, `round`, `all`, `watch` | `playoffAction` (flow.go) |
| GET | `/api/offseason` | The offseason report | `offseasonReport` (flow.go) |
| POST | `/api/offseason/begin` | Run `BeginOffseason`; sets `reportSeen` false | `offseasonBegin` (flow.go) |
| POST | `/api/offseason/to-draft` | Marks the report seen | `offseasonToDraft` (flow.go) |
| POST | `/api/offseason/finish` | Finish the offseason and start the next season (opens free agency first if it was never opened) | `offseasonFinish` (flow.go) |
| GET | `/api/draft` | Picks, prospects (ranges), lottery, scouting points | `draftState` (flow.go) |
| POST | `/api/draft/pick` | The user's pick: `{playerId}` | `draftPick` (flow.go) |
| POST | `/api/draft/scout` | Spend a scouting point: `{playerId}` | `draftScout` (scouting.go) |
| POST | `/api/draft/step` | Computer picks up to `{max}`, stopping when the user is on the clock | `draftStep` (flow.go) |
| POST | `/api/draft/auto` | Auto-draft all remaining picks | `draftAuto` (flow.go) |
| GET | `/api/trade/status` | Is the window open, deadline day, limits | `tradeStatus` (trade.go) |
| GET | `/api/trade/block/{id}` | A team's players and picks with values and tiers | `tradeBlock` (trade.go) |
| GET | `/api/owner` | Owner goals and finances: `{active, owner:{name, personality:{key,label,blurb}}, trust:{score,label,trend,lastChange}, goals:[{key,kind,title,detail,weight,progress,status}], money:{budget,payroll,overBudget,marketSize:{key,label},revenue:{market,wins,playoffs,total},costs:{salaries,deadMoney,tax,total},profit,projected}, ledger:[{year,wins,losses,playoffs,revenue,costs,profit,trustStart,trustEnd,goals:[{title,met}]}] (newest first), messages:[{year,day,text,tone}] (newest first, at most 30, day 1-based), fired, firedText, jobs:[{team,owner,marketSize,record,payroll,direction:{key,label}}] (only while fired), firing}`. `active` is false only for an old save before its next season start (the other keys are then empty) | `ownerGet` (owner.go) |
| POST | `/api/owner/job` | Body `{teamId}`; after being fired, moves the user to one of the three teams in `jobs`. Answers `{message, owner, state}`; 409 when not fired, 400 when the team is not one of the jobs | `ownerJob` (owner.go) |
| GET | `/api/news` | `?filter=all|mine|trades|signings|injuries|games|awards|draft&limit=n` (default 100, most 400). `{items:[{id, year, day (1-based, 0 outside the regular season), stage, kind, text, big, mine, teams:[team], players:[{id,name}]}], filters:[{key,label,count}], total}`. 400 for an unknown filter or a bad limit. `/api/history` season rows also carry `awards:{roy, dpoy, sixthMan, mip, coach:{name,team,w,l}, allLeague, allRookie}` and the response carries `current:{year, mvp, scoringLeader, awards}` or null; `/api/player/{id}` carries `awards:[{year,title}]`. |
| GET | `/api/gm` | Assistant GM: `{plan, plans:[{key,label,blurb}], auto:{lineup,training,contracts,freeAgency,draft,tradeAlerts}, areas:[{key,label,blurb,canAuto,autoKey,autoLabel}], suggestions:[{id,area,title,reasons,action,playerId|null,link|null}], counts:{total,lineup,training,contracts,free_agency,draft,trades}, log:[{year,day,area,text,auto}]}` (log newest first, at most 100, day 1-based) | `gmGet` (gm.go) |
| POST | `/api/gm/settings` | Body `{plan?, auto?:{any of the six keys}}`; answers the same body as GET; 400 for an unknown plan or auto key | `gmSettings` (gm.go) |
| POST | `/api/gm/apply` | Body `{id}`; carries out one suggestion (a trade too: the click is the approval). Answers `{message, gm, state}`; 409 when it no longer applies, 400 for a malformed id | `gmApply` (gm.go) |
| GET | `/api/trade/needs/{id}` | What a team wants: `{team, direction, values, lacks, summary}` | `tradeNeeds` (assistant.go) |
| GET | `/api/trade/whatwouldittake/{playerId}` | Packages from your roster and picks the player's team would accept: `{player, team, possible, reason, packages:[{label, give, receive, note, cost, cheapest, deal:{moves}}]}`; `deal` is the body for `/api/deal/evaluate` and `/api/deal/execute`; 400 for one of your own players | `whatWouldItTake` (assistant.go) |
| GET | `/api/trade/advisor` | Keep / Shop / Sell for your roster: `{team, direction, summary, players:[{id, name, pos, age, ovr, pot, salary, years, advice, reasons}]}` | `tradeAdvisor` (assistant.go) |
| GET | `/api/trade/upgrade/{playerId}` | Find an upgrade for one of your players: `{player, possible, reason, upgrades:[{player, team, direction, gain, shopped, shopReason, possible, reason, package?:{label, give, receive, note, cost, cheapest, deal:{moves}}}]}`; `package` only when `possible`; `upgrades` is `[]` when empty or trades are closed; the package always includes your player and loads as a deal the other team accepts; 400 for a player who is not on your team or does not exist | `tradeUpgrade` (upgrade.go) |
| POST | `/api/trade/find` | Trade finder. Body `{players:[id], picks:[{year, round, original}], want}` (`want` optional, default `any`; keys `any`, `players`, `picks`, `young`, `relief`; the pick keys are the same as in `/api/deal/*` moves). Answer `{possible, reason, want, wants:[{key,label}], give, giveValue, offers:[{team, direction, receive, value, salaryIn, salaryOut, note, deal:{moves}}], passed:[{team, reason}]}`; `deal` is the body for `/api/deal/evaluate` and `/api/deal/execute`. 400 for an unknown want, an unknown or foreign player or pick, more than 3 players or 4 picks, or an empty selection | `tradeFind` (finder.go) |
| POST | `/api/trade/evaluate` | Two-team swap verdict (older path) | `tradeEvaluate` (trade.go) |
| POST | `/api/trade/counter` | Suggest a counter to a refused two-team swap | `tradeCounter` (trade.go) |
| POST | `/api/trade/execute` | Execute a two-team swap (older path) | `tradeExecute` (trade.go) |
| POST | `/api/deal/evaluate` | Verdict on a multi-asset deal: `{moves}` | `dealEvaluate` (trade.go) |
| POST | `/api/deal/execute` | Execute a deal if every computer team accepts | `dealExecute` (trade.go) |
| GET | `/api/transactions` | Trade log, newest first, plus `events` (morale events: `type` trade_request, request_withdrawn or request_traded, `text`, `year`, `day`, `playerId`, `name`, `team`); `?limit=` (default 100) | `transactions` (trade.go) |
| GET | `/api/offers` | Pending proposals from computer teams | `offersList` (offers.go) |
| POST | `/api/offers/{id}/accept` | Accept a proposal | `offerAccept` (offers.go) |
| POST | `/api/offers/{id}/reject` | Reject a proposal | `offerReject` (offers.go) |
| GET | `/api/options` | The option switches (`noDeadlineStop`, `noOfferStop`, `noInjuries`, `noInSeasonDev`, `commissioner`, `noFiring`) | `optionsGet` (offers.go) |
| POST | `/api/options` | Change any of them (only keys sent are changed) | `optionsSet` (offers.go) |
| GET | `/api/lineup` | The user's lineup and minutes | `lineupGet` (lineup.go) |
| POST | `/api/lineup` | Set starters and minutes | `lineupSet` (lineup.go) |
| POST | `/api/lineup/auto` | Clear the custom lineup | `lineupAuto` (lineup.go) |
| GET | `/api/coach/{teamId}` | A team's coach, the system in use, `systems` (with this team's fit under each), `teamFit`, `players` (fit with score, grade and up to three reasons, by minutes); `canChangeSystem`, `canHire` and `editable` are true only for the user's team | `coachGet` (coach.go) |
| POST | `/api/coach/system` | Body `{system}`: change the user's system any time (400 unknown key) | `coachSetSystem` (coach.go) |
| GET | `/api/coach/pool` | `{open, candidates:[{id,name,age,offense,defense,development,system,systemName}]}`; open only in the offseason | `coachPool` (coach.go) |
| POST | `/api/coach/hire` | Body `{id}`: fire the user's coach and hire the candidate (409 outside the offseason or for an unknown id) | `coachHire` (coach.go) |
| GET | `/api/injuries` | Injury report; `?team=` an id or `all` (default user) | `injuries` (admin.go) |
| GET | `/api/contracts/expiring` | The user's expiring players and their asks | `expiring` (contracts.go) |
| GET | `/api/contracts/extension/{id}` | Extension ask for one of the user's players: `{ok:true, salary, maxSalary, maxYears, current}` or `{ok:false, reason}` (200 both ways) | `extensionAsk` (motivation.go) |
| POST | `/api/training` | Set a user-team player's focus `{playerId, focus}`; returns `{training, message}` (`training` block also on `GET /api/player/{id}`, never for prospects) | `setTraining` (training.go) |
| POST | `/api/contracts/extend` | Extend `{playerId, salary, years}`; returns `{message, state}` | `extend` (motivation.go) |
| POST | `/api/contracts/resign` | Re-sign `{playerId}` at his ask | closure over `League.ReSign` (main.go), `contractAction` (contracts.go) |
| GET | `/api/contracts/release/{id}` | What releasing this player would do: allowed, reason, `deadSalary`, `deadYears`, the refill signing | `releasePreview` (contracts.go) |
| POST | `/api/contracts/release` | Release `{playerId}` (any time; leaves dead money) | closure over `League.Release` (main.go), `contractAction` (contracts.go) |
| GET | `/api/photo/{id}` | A real-data player's photo file, else 404 (not through the JSON wrapper; section 16) | `photoFile` (photos.go) |
| GET | `/api/photo/{id}/credit` | `{artist, licence, source}` for that photo | `photoCredit` (photos.go) |
| GET | `/api/freeagents` | Pool, the user's offers, cap numbers, day | `freeAgents` (freeagency.go) |
| POST | `/api/freeagents/begin` | Open free agency | `faBegin` (freeagency.go) |
| POST | `/api/freeagents/offer` | Make an offer `{playerId, salary, years}` | `faOffer` (freeagency.go) |
| POST | `/api/freeagents/withdraw` | Withdraw `{offerId}` | `faWithdraw` (freeagency.go) |
| POST | `/api/freeagents/day` | Advance one day; returns signings | `faAdvance` (freeagency.go) |
| POST | `/api/freeagents/sheet` | Answer an offer sheet for one of the user's restricted players: `{playerId, match}`; returns `{signings, freeAgency, state, voided}` | `faSheet` (freeagency.go) |
| POST | `/api/admin/player/{id}` | Commissioner edit (age, potential, ratings, overall, heal; `EditForm` in `PlayerDrawer.tsx` has an Overall field); refused unless the option is on | `adminPlayer` (admin.go) |
| POST | `/api/player/{id}/position` | `{pos:"PG", alt:"SG"|""}`; sets main and second position, returns the player page; 400 bad or equal positions, 404 unknown player, 409 not your player (without commissioner) or a prospect. The player page carries `posOverall:{PG,SG,SF,PF,C}` and `canSetPosition` (both absent for pool prospects); `PositionPanel` in `PlayerDrawer.tsx` | `setPosition`, `addPosition` (position.go) |

**Response conventions.**

- Responses are plain maps (`type M = map[string]any` in `main.go`), built by hand. The `api()` wrapper takes the one server lock, checks a league is loaded when asked, and turns errors into JSON.
- Money is an integer in thousands of dollars. The front end formats it with `money()` in `web/src/ui.tsx`.
- Days are 1-based in the API (`"Day 1"` is engine day 0; free-agency `day` is `min(fa.Day+1, fa.Days)`). The engine counts from 0.
- Errors are `{"error": "sentence"}` with 400 (bad request), 404 (does not exist), 409 (not allowed right now) or 500 (unexpected). Helpers: `bad`, `missing`, `conflict`.
- Team objects always come from `server.team(id)` (id, abbr, city, name, fullName, primary and secondary colours, conference); player rows come from shared row helpers (`playerRow`, `prospectRows`, `addContract`, `addInjury`) so every screen shows the same fields.
- Action routes usually return the new `state` object so the front end can update at once.
- Request bodies are limited to 1 MB and decoded by `readJSON`.

## 12. Front end map

The app is React 19 with TypeScript, built with Vite, styled with Tailwind v4, using `react-router-dom` for routes, `@tanstack/react-query` for server data, `@tanstack/react-table` for tables, `motion` for animation, and `three` with `@react-three/fiber` for the 3D court. Source is in `web/src/`.

**Routing** (`App.tsx`). `App` first loads `['meta']`. If no league is loaded it shows the `Start` page (new game or load). Otherwise it wraps `Shell` in `FlowProvider` and routes:

| Path | Page file | Purpose |
|---|---|---|
| `/` | `pages/Dashboard.tsx` | Home: next game, last result, standings snapshot, offers, injuries, the continue button; the "League news" card is last, below the Next game grid |
| `/team/:id` | `pages/TeamPage.tsx` | A team's roster and contracts (`/roster` redirects to the user's team) |
| `/lineup` | `pages/Lineup.tsx` | Starters and minutes, with a half-court picture (`CourtLineup.tsx`) to place starters; a starter out of position gets an amber ring and "PG, not SG" inside the circle; the Rotation table marks the five with a blue "Starting 5" label (the grey chip is the talent tier) |
| `/trade` | `pages/Trade.tsx` | Build and evaluate deals, trade block, transactions; "What they want" panel per partner, "What would it take?" on each partner player (`?team=<id>&want=<playerId>` opens it), Players/Advisor tab on your roster, a "Find offers" button on your roster (opens the finder for the players and picks you ticked, works before a partner is chosen; `?find=<playerId>` ticks that player of yours and opens it; "Load this offer" sets the partner and loads the moves like a package) (panels in `TradeAssistant.tsx`) |
| `/coach`, `/coach/:teamId` | `pages/Coach.tsx` | A team's coach, the system it runs, roster fit; hiring and system choice for the user's team |
| `/players` | `pages/Players.tsx` | Player search over the whole league with filters in the URL |
| `/standings` | `pages/Standings.tsx` | Conference standings |
| `/teams` | `pages/Teams.tsx` | All teams with direction (contender, buyer, seller, rebuilding), offers for the user, filters |
| `/leaders` | `pages/Leaders.tsx` | Statistical leaders |
| `/schedule`, `/schedule/:id` | `pages/Schedule.tsx` | A team's schedule and results |
| `/box/:id` | `pages/BoxScore.tsx` | Box score |
| `/playoffs` | `pages/Playoffs.tsx` | Bracket |
| `/game/:id` | `pages/GameViewer.tsx` | Replay of a recorded game (2D, with a lazy 3D court) |
| `/offseason` | `pages/Offseason.tsx` | Offseason report (retirements, risers, fallers, AI trades) |
| `/draft` | `pages/Draft.tsx` | Lottery, prospect list with scouting ranges, picks |
| `/free-agency` | `pages/FreeAgency.tsx` | Free-agent pool, offers, daily signings |
| `/history` | `pages/History.tsx` | Past seasons |
| `/assistant` | `pages/Assistant.tsx` | Assistant GM: plan (Win now / Balanced / Rebuild), suggestions per area with reasons and a "Do it" button (`POST /api/gm/apply`; `link` gives "Look first", `playerId` opens the drawer), one auto switch per area (`POST /api/gm/settings`; trades only get alerts), and the log of what it did. Count badge in the top bar from `state.gm.count` |
| `/owner` | `pages/Owner.tsx` | Owner goals and finances (`GET /api/owner`): owner and personality, trust meter with label and trend, three season goals with status chips, money (budget vs payroll, revenue and costs, profit), "From the owner" messages (10, show more), season history table. `active: false` shows one sentence. Nav link "Owner" in the top bar with a dot coloured by `state.owner.label` (`trustTone` in `ui.tsx`) |
| `/news` | `pages/News.tsx` | League news (`GET /api/news`): filter buttons with counts, stories under date headings, a kind chip, team badges, headline stories in bold, the user's team marked; "Show more" up to 400. The story row itself is `NewsStory` in `NewsCard.tsx`, also used by the "League news" card on the Dashboard (latest five). The History page shows the new awards under each season with a fold-out All-League section and a "This season's awards" card; the player drawer has an Awards block. |
| `/settings` | `pages/Settings.tsx` | Options (including "Owner can let you go", the inverse of `noFiring`) and commissioner switch; a link "Assistant settings" to `/assistant` (no duplicate switches) |

Unknown paths show the Dashboard. A player's detail opens as a side drawer driven by the `?player=<id>` URL parameter (`PlayerDrawer.tsx`; `useOpenPlayer` in `Inline.tsx` sets it), so any page can open one.

**Shared pieces.**

- `api.ts`: one typed `api` object with a function per route, plus hand-written TypeScript types for every response (`GameState`, `Phase`, `DraftData`, ...). It is a hand-kept copy of the server's maps.
- **Colour rule** (owner 2026-11-17): accent orange means an action or the current selection only (buttons, active tab). Status is shown with tones through `Chip` in `ui.tsx` (tokens in `index.css`): good = green, warn = amber, bad = red, info = blue, violet for Contender, neutral = grey outline (tiers, what a player values, levels). A new chip uses `Chip` with a tone, never its own colours. A name with chips beside it uses `NameCell` (name on the first line, chips wrapping below inside the cell), so chips cannot run into the next column. `PayrollBar` shows only tick marks on the bar; the Cap/Tax/Max amounts sit in a line under it. When the payroll object carries `budget` (the user's team only), it adds a blue tick and "Budget $X" to that line.
- `ui.tsx`: small components and formatters used everywhere: `Chip`, `NameCell`, `RfaChip`, `Card`, `Page`, `DataTable`, `Q` (renders a query's loading and error states), `TeamBadge`, `TeamLink`, `PlayerLink`, `TierChip`, `InjuryTag`, `RangeBar` and `rangeText` (scouting ranges), `PayrollBar`, `ConfirmDialog`, `money`, `ovrColor`.
- `flow.tsx`: `FlowProvider` and `useFlow()`. It owns the `['state']` query, the `run(id)` action runner from section 4, the busy flag, the action error, and the latest free-agency signings. It decides whether to ask for confirmation first.
- `FiredDialog.tsx`: mounted once in `Shell` (`App.tsx`). Opens on every page while `state.owner.fired` is true and cannot be closed: shows `firedText` and the three jobs from `GET /api/owner`; "Take this job" calls `POST /api/owner/job`, writes the returned `state` and `owner` into the cache (as the Assistant page does), invalidates the rest and goes to the Dashboard. The Dashboard has a small "Owner" card (trust, goals, `state.owner.alert`) and the Assistant page a one-line list of the goals; both read the same `['owner', ...]` query.
- `SimOverlay.tsx`: the full-screen progress view for multi-day sims; it calls `POST /api/sim` one day at a time with `auto: true` so the server can pause for the deadline or a new offer. A new offer is shown and answered inside it (`OfferList` and `useOffers` from `OffersCard.tsx`). With "Watch my games" on, a day whose result has `hasReplay` plays in `LiveGame.tsx` (events from `/api/game/last/events`; `SimDay` records play-by-play for the user's game only) before the next day is simmed. A pause with reason `assistant` shows the text with "Open the assistant" (goes to `/assistant`) and "Keep simming"; it has no "don't stop" box.
- `TopBar.tsx`: navigation, the season stepper, the continue button, save, and the search box (`PlayerSearch.tsx`, a dropdown of matches from `/api/players`). `TradeRequestCard.tsx` shows trade requests on the Dashboard. `App.tsx` also binds Space and Enter to the continue button.
- Cards used on several pages: `TradeAssistant.tsx` (`NeedsPanel`, `TakePanel`, `FinderPanel`, `AdvisorList`; the "What would it take?" action is also in the player drawer and on the Players page; the drawer's "See offers for him" on your own players goes to `/trade?find=<id>`), `ExpiringCard.tsx` (re-sign or release), `InjuriesCard.tsx`, `OffersCard.tsx` (computer proposals), `TxItem.tsx` (one trade in a log).
- `scout.ts`: the `useScout` hook that spends a scouting point and updates the cache.

**Fetching and refreshing.** `main.tsx` creates one `QueryClient` with no retries, no refetch on window focus and a 5-second stale time. Query keys worth knowing: `['meta']`, `['state']` (the central game state), `['team', id]`, `['player', id]`, `['standings']`, `['draft']`, `['freeagents']`, `['lineup']`, `['playoffs']`, `['offers', ...]`, `['injuries', ...]`, `['contracts', 'expiring', ...]`, `['trade-status', ...]`, `['trade-block']`, `['transactions']`, `['options']`, `['gm', year, phase, day]` (assistant data; the Dashboard "Assistant" card shows up to 3 suggestions from it when `state.gm.count` > 0), `['owner', year, phase, day]` (owner page, Dashboard card, top bar and fired dialog; `ownerKey` in `pages/Owner.tsx`), `['history']`, `['box', id]`, `['events', id]`. After every run action `FlowProvider.apply` writes the new state into `['state']` and invalidates every other key; some keys also include state values (day, phase, offer count) so they refetch when those change.

**Replay and 3D court.** `replay.ts` is plain TypeScript with no React: it turns the list of play-by-play events from `/api/game/{id}/events` into a running score, clock and box score at any event index. `GameViewer.tsx` uses it for the 2D view, and `court3d/Court3D.tsx` (loaded lazily, so the large three.js code is its own chunk) draws the same replay state on a 3D court.

## 13. Tests

Two packages have tests; `cmd/sim`, `cmd/realcheck` and the whole of `web/` have none. The whole suite now takes about 4 to 5 minutes, nearly all of it in `engine` (239 to 325 s in the runs logged on 2026-11-16; it was about 35 s before badges, coaches and morale), so run it in the background. The real-data tests skip themselves when `data/real/` is missing.

**Speed (perf/tests).** Every Go test calls `t.Parallel()` except the ones that write package state; those stay serial (Go runs serial tests first, so they finish and restore before the parallel ones start): `TestSeriousInjuryDropsRatings` (`InjuryTuning`), `TestMinutesDevelopment` (`Progression`), `TestTradeRequestStartsAndEnds` (`MoraleTuning`), `TestExtensionAskAndRefusals` and `TestStanceKeys` (`MotivationTuning`), `TestNewsTrimmedAndIDsRise` and `TestNewsDoesNotChangeResults` (`NewsTuning`), `TestPotentialBlur` (`RealTuning`), `TestOwnerDoesNotChangeTheGame` and `TestOwnerOldSaveGetsOwnerAtNextSeason` (the `ownerOff` hook). Three timing tests are serial so load from other tests cannot fail them: `TestFindOffersSpeed`, `TestWhatWouldItTakeSpeed`, `TestFindUpgradesSpeed`; `TestFindOffersWorkBounded` is serial because it reads the finder work counters. A new test that assigns a package-level variable must stay serial and restore it with `defer`. The `finderEvals` and `finderSalaryChecks` counters are `atomic.Int64`; `badgeIdx` builds its map under `sync.Once`. `go test -short` skips the 20 slowest tests (each starts with `if testing.Short() { t.Skip(...) }`). `readCSV` (`realdata.go`) caches parsed rows per process, keyed by path, size and modification time; rows are read-only for every caller, so building many real leagues parses each CSV once. Same cache serves `cmd/sim` and `cmd/realcheck`. Race check: `go test -race ./engine -short` is clean. The API tests use a temporary save folder and a temporary web folder.

| File | What it covers |
|---|---|
| `engine/game_test.go` | Determinism, league-average game numbers, basic invariants |
| `engine/season_test.go` | Season basics, determinism, long-run stability, team balance |
| `engine/playoffs_test.go` | Playoff step-by-step equals all-at-once, saving mid-playoffs, recording does not change results, events rebuild the box score |
| `engine/phase_test.go` | The full phase cycle |
| `engine/history_test.go` | Save and load round trip, stepped draft and history |
| `engine/save_test.go` | Round trip, old save without a version, newer save refused, version 2 save gets contracts |
| `engine/picks_test.go` | Initial picks, draft order matches standings, traded picks select, pick window rolls, version 1 save gets picks |
| `engine/lottery_test.go` | Lottery order, frequencies, traded pick keeps its slot |
| `engine/scouting_test.go` | Scouting ranges, spending points, computer draft noise and determinism, old save repair |
| `engine/contract_test.go` | Market salary, initial contracts, signing rules, rookie scale, trade salary rules, contract value effect, offseason contracts, computer re-signing, a six-season run |
| `engine/freeagency_test.go` | Free-agency flow and offers (`starPoolSeed` scans seeds 21 to 60 for a pool with a star asking 8000 to 30000), market, saving during free agency, stars sign |
| `engine/matchup_test.go` | A much better defender holds his man's FG% down; defended FGA/FGM equal the opponents' FGA/FGM; deflections >= steals; determinism |
| `engine/trade_test.go` | Accept and refuse, trade window, save and load, computer trades, tiers, values, deadline |
| `engine/deal_test.go` | Deal validation, pick-for-player, three-team deals, agreement with the two-team path, determinism |
| `engine/negotiate_test.go` | Asks, proposals generated, accept, reject and drop, proposals leave game results alone, deadline pause |
| `engine/injury_test.go` | Determinism with and without injuries, sitting and healing, rates, serious injuries, offseason clearing, saving |
| `engine/lineup_test.go` | Automatic minutes, custom lineup rules and effect, injured starter, departed player, saving, minutes-based development |
| `engine/attributes_test.go` | Same seed gives the same season twice (`TestGamesDeterministic`), each attribute or tendency moves its stat the right way over 400 games (`TestAttributesSteerTheGame`: Free Throw, Draw Foul, Foul, Three, Steal, Steal Gamble, Block, OffRebound, Ball Handle), fatigue and pace (`TestStaminaAndSpeedInSide`), durability factor, steals and blocks in season totals, group weights sum to 1 and offsets balance, bigs dunk more and guards are quicker, deterministic draws, a version 4 save gains a full set and round-trips |
| `engine/position_test.go` | Unmoved overall = best of listed, moved overall = at the new main, badge tiers unchanged by a move, flag survives JSON, moving back clears it, `SetPositions` rules (own player, other team, commissioner, prospect, equal second); `TestSetPositionAPI` in `cmd/web/api_test.go` covers the route |
| `engine/coach_test.go` | Coach determinism, the version 3 save upgrade, fit grades and reasons, the off-favourite penalty, centred effects, system shifts, offseason-only hiring, computer teams replacing weak coaches, system choice |
| `engine/commissioner_test.go` | Player editing |
| `engine/progression_test.go`, `engine/inseason_test.go` | The yearly change record; in-season steps (deterministic, switch off, games untouched, yearly totals kept, saving) |
| `engine/motivation_test.go` | Motivations, stance keys, extension asks and refusals, extensions taking over, old saves |
| `engine/training_test.go` | Learning speeds, focus moves growth without adding any, decline untouched, saving, computer focus |
| `engine/badges_test.go` | Personality badges, tiers and position limits, stat boosts, effects centred on the league mean, Mentor growth, determinism |
| `engine/morale_test.go` | Weekly drift, trade requests starting, ending and lowering value, computer teams moving requesters, centred effect, saving |
| `engine/release_test.go` | In-season refill, hard-ceiling refusal, offseason release, dead money counting down, computer cuts, saving |
| `engine/drafttrade_test.go` | The draft-night window, trading this year's picks and draftees, trade-up offers |
| `engine/assistant_test.go` | Team needs, "What would it take?" packages accepted and executed, impossible cases, speed, the advisor |
| `engine/finder_test.go` | Trade finder: every offer accepted and executable, one per team, each filter, combinations, refusals, draft night, determinism, league untouched, speed, work counted (full and salary checks bounded) |
| `engine/upgrade_test.go` | Find an upgrade: every possible package accepted by `EvaluateDeal` and holds the selected player (3 seeds, 5 players each), order and candidate rules, league unchanged (JSON before and after), errors and closed window, nobody better, speed |
| `engine/gm_test.go` | Assistant GM: zero value changes nothing (identical season and save bytes), old save loads, plan validation, each area's suggestions apply and log, draft choice equals the `ScoutView` recomputation, auto lineup/contracts/free agency/draft/training over full offseason cycles with no stall and a full roster, trades never made by auto mode, trade alerts, log cap, determinism, counts cache; auto free agency offers and signs in the seed 2 / team 3 case, offer-and-release on a full roster, no upgrade trade for rebuild or a seller/rebuilding team, upgrade package limits, a player is never both sold and extended |
| `engine/teamstatus_test.go` | Team direction labels |
| `engine/owner_test.go` | Owners and market spread deterministic, finances arithmetic (taxed team with dead money loses, big market earns more), goals fit the roster over 90 rosters, trust by personality, over-budget weeks, pace warning, an old save gets its owner at the next season start, save round trip and ledger, firing and job list, guards refuse while fired, `TakeJob` and a full cycle after it, `NoFiring`, a winning user is not fired, a neglected team (seed 2, team 3) is fired in seasons 2 to 5, losing patience and rebuild grace, wins-goal floor, spend-floor money goal, stricter rebuild goal, honest goal status, assistant respects the budget, the game is identical with and without the owner |
| `cmd/web/owner_test.go` | `TestOwnerAPI`: shape and types of `GET /api/owner`, state key, options round trip, budget on the user's team page only, the fired flow (409 on the offseason steps, three jobs, 400 for a wrong team, 409 when not fired), `checkNoImpact` on everything |
| `engine/awards_test.go` | Awards deterministic; every winner meets his rule (rookie, Sixth Man outside the top five by minutes, Most Improved really improved, All-League 2 G / 2 F / 1 C with nobody twice); `PlayerAwards`, `CurrentAwards`; an old-style save without the new fields loads and plays on. |
| `engine/news_test.go` | Trimming to `Kept` with rising IDs, story content, `NewsFor` filters, and that the feed does not change results for a seed. |
| `cmd/web/store_test.go` | `TestMemoryStoreRoundTrip` (new, sim, save, load with the save kept in memory; real mode refused), `TestAutoSimSkipsAssistantCount` (no `gm` in an `auto` sim; same league either way). |
| `cmd/web/news_test.go` | `TestNewsAndAwardsAPI`: shape of `/api/news`, the eight filters, limit cap, 400s, `/api/history` awards and `current`, player `awards`; all through `checkNoImpact`. |
| `cmd/web/assistant_test.go` | The trade assistant routes |
| `cmd/web/finder_test.go` | The trade finder route: shape, filters, a returned deal executes, bad input |
| `cmd/web/upgrade_test.go` | The find-an-upgrade route: shape, `package` only when possible, a package passes `/api/deal/evaluate`, 400s, trades closed |
| `cmd/web/gm_test.go` | The GM routes: shape, settings round trip, apply once then 409, 400s, state count, the `assistant` pause, draft suggestion shows scouting ranges, auto draft does not stop on the user |
| `engine/realcoaches_test.go` | Real coaches match the file for 2011 and 2026 (name, age, rating range), same coach same ratings in 2015 and 2016, rating and system rules on hand-made inputs, no `coaches.csv` keeps the generated coaches (real-data parts skipped without the file) |
| `engine/realstanding_test.go` | Target override on a hand-made league (no real data), `standing.csv` loading, and (skipped without `standing.csv`) every season 2011 to 2025 has at least 11 of the reference 15 in the top 30 nobody under 20 mpg in the top 40 and nobody under 15 mpg rated 75 or more |
| `engine/realprospect_test.go` | Pedigree fit on a hand-made fixture (band sizes, means, age slopes, bands), the ceiling rule (never below overall; pedigree part never below the shown peak), deterministic draws that vary by league seed, `shiftToOverall`, and (skipped without `data/real/`) the 2025 top-3 picks have ceilings of 82 or more in a 2026 league |
| `engine/realdata_test.go` | Real league shape, determinism, potential blur; every season 2011 to 2026 builds (30 full rosters, no duplicate player, no earlier draft class); abbreviations of every season against `Team Abbrev.csv`; invalid seasons refused; ceiling blend (2011 equals the old rule, 2026 young players have potential above overall) (skipped without data) |
| `engine/realseason_test.go` | `SeasonLabel` for four seasons, including the zero-padded "1999-00" |
| `cmd/web/api_test.go` | The API end to end through the handlers: a full flow, hidden number never present, real conferences, trades and deals, negotiation, offers, injuries and commissioner, contracts, free agency, lineup, lottery and scouting, prospect secrecy, scouting points running out |

Not covered: the front end (no tests; the type check in `npm run build` is the only automatic check), `cmd/sim`, `cmd/realcheck`, and the real-data mode through the API beyond conferences. `RULES.md` asks for an end-to-end pass with a scratch server and headless browser on top of these tests.

## 14. Where to change what

| Task | Files to touch, in order |
|---|---|
| Add an option switch | `engine/negotiate.go` (`Options`, name it so `false` is the old behaviour) -> the engine code that reads it -> `cmd/web/offers.go` (`optionsGet`, `optionsSet`) -> `web/src/api.ts` (`Options`) -> `web/src/pages/Settings.tsx` -> a test in `cmd/web/api_test.go` |
| Add a saved field | The struct in `engine/` (zero value = old behaviour, `omitempty` if optional) -> only if an old save would be wrong, bump `SaveVersion` and append a step in `engine/save.go` with a test in `engine/save_test.go` -> expose it in a `cmd/web/` handler if needed -> `web/src/api.ts` |
| Add a route and a screen | Engine function in `engine/<feature>.go` with a test -> handler in `cmd/web/<feature>.go` -> register it in `routes()` in `cmd/web/main.go` -> type and function in `web/src/api.ts` -> `web/src/pages/<Feature>.tsx` -> route in `web/src/App.tsx` and a link in `TopBar.tsx` -> an API test |
| Add a league stage | `engine/phase.go` (constant, `Phase`, `NextActions`, a `Can...` guard) -> the engine step -> `cmd/web/` handler and route -> `web/src/api.ts` (`Phase` type) -> `web/src/flow.tsx` (`homeRoute`, a `case` in `exec`) and the step list in `TopBar.tsx` -> update `phase_test.go` |
| Tune salaries, the cap or free agency | `Cap` in `engine/contract.go`; `FATuning` in `engine/freeagency.go` |
| Tune injuries | `InjuryTuning` in `engine/injury.go` |
| Tune player development, rookies, retirement, roster and draft size | `Progression` in `engine/progression.go` |
| Tune scoring in games | Constants at the top of `engine/game.go` |
| Tune the stats-to-ratings formula for real data | `RealTuning` in `engine/realdata.go` |
| Tune scouting or the lottery | `ScoutTuning` in `engine/scouting.go`; `LotteryOdds` in `engine/lottery.go` |
| Tune trade values and proposals | Constants at the top of `engine/trade.go`, `engine/deal.go`, `engine/negotiate.go` |
| Add a new random stream | A new offset constant in its engine file, `lg.dayRNG(year, offset+n)`, then record it in the table in `RULES.md` and in section 9 here |
| Add a field to a player row on every screen | The row helper in `cmd/web/` (for example `addContract`, `playerRow`) -> `web/src/api.ts` -> the page |

## 15. Known structural weak points

- **Untyped API, hand-kept types.** Handlers build `map[string]any` responses and `web/src/api.ts` holds hand-written copies of their shape. Nothing checks that they agree; a renamed key fails only at run time.
- **One lock around everything.** `server.mu` is held for the whole of every request, so a long action (simulating a season) blocks all other requests, and only one league can exist in the server.
- **A single save slot.** There is one save file and the server keeps one league; starting a new game replaces the one in memory, and saving overwrites the file.
- **`reportSeen` is not saved.** The phase also depends on a server-side flag outside the league. Loading always sets it to true, so a game saved on the unseen offseason report resumes at the draft.
- **Positions are not used in the game sim or in who starts; they only decide which slot each automatic starter is shown in.** `newSide` in `game.go` weighs players by minutes and effective ratings only. `Team.Rotation` picks the five best by overall, `StarterSlots` and `AutoLineup` only seat them in PG..C, and the overall formula is position-based, so position matters to how good a player looks, not to who plays or how a lineup plays together.
- **Engine trade tests halve salaries.** `tradeLeague` in `engine/trade_test.go` halves every salary so all teams have cap room; salary matching is covered separately in `contract_test.go` and `deal_test.go`, but the trade value tests do not run under realistic payrolls.
- **The compiled binary is no longer tracked (2026-11-17).** `cmd/web/web` (about 11 MB) was committed until then; it is now in `.gitignore`. A plain `go build` inside `cmd/web` still produces that file, which is why `RULES.md` says to build with `-o` outside the repository. Older commits still contain it.
- **Real data is detected indirectly.** `server.isReal()` looks at the first player on the first roster for a `RealID`; the mode is not stored on the league (only the start season, `League.RealSeason`, through `server.realSeason()`, which team abbreviations and colours use).
- **Prospect secrecy depends on each handler.** The draft pool is saved with true values and the API hides them handler by handler (`prospectRows`, `prospectPlayer`, `ScoutView`). A new screen that reads `Draft.Pool` directly would leak them; `RULES.md` rule 1.2 and `TestProspectSecrecy` exist for this.
- **Scattered phase logic.** Which trades, signings and releases are allowed is decided in several places by looking at `Draft`, `FA` and `Season` (`TradeWindowOpen`, `inOffseason`, `offseasonOpen` in `cmd/web`), not only through `Phase`. A new stage has to be checked against all of them.
- **Year means two things.** During an offseason `League.Year` is still the season just played, and `Season.Year < Year` is how several functions detect "offseason with no draft". The draft pick `Year` follows the same rule.
- **Old offsets are not in the rules table.** See section 9; a newcomer adding a stream should read the table here as well as `RULES.md`.
- **Player ID 0 is valid.** That is why an empty starter slot is `NoPlayer` (-1); code that treats 0 as "none" would be wrong.

## 16. Player photos (private, local only)

**What exists.** `data/real/photos/` holds one free-licence photo per real-data player, named by the player's Basketball-Reference ID, which is `Player.RealID` in the engine: `data/real/photos/jamesle01.jpg` (a few are `.png`). `credits.csv` there has one row per photo (`player_id,name,file,wikipedia_page,licence,artist,descriptionurl`); `skipped.csv` lists players with no usable photo and why. `data/real/phototool/photos.py` is the downloader (see its `README.txt`): it reads `wikidata_p18.csv` (player ID to Wikimedia Commons file name, from one Wikidata query on property P2685), asks the Commons API for thumbnails and licences in batches of 50, keeps only Creative Commons and public domain files, and is safe to re-run. `python3 -I data/real/phototool/photos.py --status` prints the counts. The whole of `data/real/` is git-ignored; none of this is ever committed or shipped.

**What the game does with them today** (piece 6, built 2026-11-15). `cmd/web/photos.go`: `loadPhotos()` reads the folder (flag `-photos`, default `data/real/photos`) and `credits.csv` once when a game is started or loaded; `addPhoto(row, p)` sits next to every `addDev` call and on the player page (not for draft-pool prospects) and sets `"photo": true`; `GET /api/photo/{id}` serves the file for a player found with `FindPlayer` (path only from the cached file name, never from request text; 404 otherwise); `GET /api/photo/{id}/credit` returns `{artist, licence, source}` (artist cleaned by `cleanArtist`). Screens: `Avatar` in `web/src/ui.tsx` (photo cropped from the top, else initials on the team colour, same fallback on a load error) in the player drawer (with the credit line under the career line), roster rows on the team page and the court tokens. Trade, expiring, injury and free-agent rows carry `photo` but do not show `Avatar` yet.

**What has to change to show them** (plan piece 6 in `HANDOFF.md` section 12), following the layer rules:

| Step | File | Change |
|---|---|---|
| 1 | `cmd/web/main.go` | A new flag for the photo folder (default `data/real/photos`), kept on the server like the real-data folder |
| 2 | `cmd/web/photos.go` (new) | Route `GET /api/photo/{playerId}`: look the player up with `FindPlayer`, and if he has a `RealID` and a file `<RealID>.jpg` or `.png` exists in the photo folder, serve it with a cache header; otherwise answer 404. Never build a path from request text: only from the `RealID` of a player found by id. Never serve a photo for a draft-pool prospect if that would reveal who he is beyond what the prospect row already shows |
| 3 | `cmd/web/main.go` | Register the route in `routes()`. It serves a file, so it does not go through the JSON `api()` wrapper |
| 4 | the row helpers in `cmd/web` | A shared helper next to `addDev` that sets `"photo": true` on a player row when a photo file exists (check the folder once and keep the set of ids in memory; refresh it when a game is started or loaded) |
| 5 | `web/src/api.ts` | `photo?: boolean` on the player row types and the player page type |
| 6 | `web/src/ui.tsx` | An `Avatar` component: when `photo` is true an `<img src="/api/photo/{id}">` cropped to a circle or rounded square (the photos are ordinary pictures, not headshots, so crop from the top: `object-fit: cover; object-position: top`); otherwise a generated avatar drawn from the player id (initials on a team-coloured shape is enough to start), and the same fallback when the image fails to load |
| 7 | pages | Use `Avatar` in the player drawer first, then roster rows, the court view tokens, trade and free agency rows as wanted |
| 8 | `cmd/web/api_test.go` | The route answers 404 in a fictional league and for an unknown id; a row has `photo` only when a file exists (use a temporary folder with one small file) |
| 9 | a credits view | Because the licences ask for attribution, show the author and licence from `credits.csv` somewhere reachable (for example in the player drawer under the photo, from a small `GET /api/photo/{playerId}/credit`) |

The fictional league has no `RealID`, so it always uses generated avatars.

**Before going live.** The owner will say when. Then: delete `data/real/photos/` and `data/real/phototool/` (or simply ship without `data/real/`, which is already the rule). With no files present the route answers 404 and every screen falls back to generated avatars, so no code has to change. If the photo route and the `photo` key are to go as well, remove steps 1 to 4 and 9 and keep the `Avatar` fallback.

**To refresh or extend.** `python3 -I data/real/phototool/photos.py --refresh-wikidata` re-runs the Wikidata query; a plain run then downloads anything new. It skips players who already have a file.

## 17. Browser edition (static site, fictional league only)

The same Go server compiled to WebAssembly, so the game runs on GitHub Pages with no server. Game rules, routes and screens are shared; nothing is duplicated.

```
page (React) --postMessage--> web/browser/worker.js --hoopRequest()--> cmd/web routes() --> engine/
                                     |
                                     +-- IndexedDB "hoopsim" (one save)
```

| File | Job |
|---|---|
| `cmd/web/main_native.go`, `cmd/web/main_js.go` | The two `main` functions, chosen by build tag (`!js` / `js && wasm`). The browser one exposes `hoopRequest`, `hoopSetSave`, `hoopGetSave`; `realDir` and `photoDir` are empty, so real mode is refused. |
| `cmd/web/store.go` | Where the save lives: `fileStore` (default, `savePath`) or `memStore` (browser; the worker persists the bytes). |
| `web/browser/worker.js` | Loads the wasm, answers requests strictly in order, saves to IndexedDB. Autosaves 3 s after the last change and when the page is hidden. |
| `web/src/browserServer.ts` | Page side of the worker. `req` in `api.ts` uses it when `BROWSER_EDITION` (`VITE_BROWSER=1`) is set; the normal build does not ship it. |
| `web/build-browser.mjs`, `web/serve-browser.mjs` | Build into `web/dist-browser` (base path `/hoop-sims/`, override with `VITE_BASE`; `404.html` is a copy of `index.html` so deep links work) and a local test server that behaves like GitHub Pages. |
| `.github/workflows/pages.yml` | Builds and deploys on every push to `main`. Needs no private data. |

- Only in this edition: a saved league is offered as "Continue saved game", starting a new one asks before replacing it, and Settings has "New league".
- WebAssembly runs on one thread and is about six times slower than native. Avoid work per simmed day that the screen does not show.
- The save in the visitor's browser holds everything, hidden numbers and true prospect values included, as `saves/league.json` always has. The API still never sends them.
- Two tabs share one save; the last to save wins.
