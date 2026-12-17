# HoopSim handoff

Last full refresh: 2026-11-14. Sections 0, 7 and 10 updated 2026-11-22. Module `hoopsim`, Go (standard library only) with a React + TypeScript front end.

Legend: **verified** means a person or session ran it or read the code and saw it. **reported** means a helper said so and it was not re-run.

## 0. Where things stand (2026-12-17), read this first

**Work in progress: none. Browser edition published 2026-12-17 on the owner's word:** https://axnav.github.io/hoop-sims/ The whole game runs in the visitor's browser with no server, fictional league only (`ARCHITECTURE.md` section 17). Every push to `main` redeploys it through `.github/workflows/pages.yml`, so a push is now also a release: check the live game after one. The portfolio (separate repo) links to it.
- `origin/main` was one commit behind until 2026-12-17 although this file said it was pushed; `89c8714` was pushed that day on the owner's word. Check with `git ls-remote`, not from memory.

**`main` = `origin/main` (pushed 2026-11-22 with section 26: matchups, deflections, NBA-style Defensive Player of the Year; all tests pass).** Built and pushed 2026-11-20 to 2026-11-22 (details in sections 23 to 25 and the update log):
- Real-data ratings that resemble real life at any start year (2011-2026): volume + per-minute value, injured regulars blended with earlier seasons, tuned to a 2K-style list written from memory (private `data/real/ref2k.csv`, `standing.csv`); `cmd/sim -mode realratings [-ref2k]`.
- Rookies grow into what they became (real-only growth rules) and new classes get 2K-style pedigree ceilings by draft slot (`engine/realprospect.go`); `cmd/sim -mode realrookies`.
- Commissioner: set overall directly; an edited potential sticks at any age (`EditedCeiling`).
- 2K-style attributes: 22 attributes + 7 tendencies (offsets from the seven group ratings, save version 5), phase 3: the game sim reads them (shot choice, shot success vs interior/perimeter defence, free throws, steals, blocks, rebounds, assists, stamina, speed, durability); new stats Stl, Blk, OReb. `cmd/sim -mode attributes`.
- Change a player's position (drawer Position panel; moved players' overall at main position).
- Faster checks: quick `go test ./... -short -count=1` ~1 min, full `go test ./... -count=1 -timeout 30m` ~3 min.

**Fixed 2026-11-22 (section 26):** the two tests broken by phase 3 were rewritten to be robust (owner allowed test edits); all tests pass on `main`.

**Done 2026-11-22, section 26:** defensive matchups (by lineup slot; shot defence = team + 0.5 x matchup defender's InteriorD/PerimeterD vs the team average), deflections (~13.7 per team), defended FGA/FGM, and a Defensive Player of the Year modelled on the NBA (65-game rule, score from team defence, defended FG%, stocks, attributes, availability; 100-voter 5/3/1 panel on stream 170000; All-Defensive First and Second Teams). Screens for the new stats and awards are not built (they are in the API).

**Next:** attributes phase 4 (screens to show and edit attributes and tendencies). Later list: `TestTeamBalance` thin after phase 3; league FT% 79 (target ~76); Durant 2025 ranks 27th; our overall scale ~2x wider than 2K's; a correction target lifts all seven groups evenly (Klay 2018 playmaking 87); code walk-through for the owner when asked.

**Open owner question (shown, not answered):** usage. `general-purpose` helpers were 39% of usage; in this session they all ran on Sonnet (model passed per call). Proposed: (1) `"env": {"CLAUDE_CODE_SUBAGENT_MODEL": "sonnet"}` in `~/.claude/settings.json` so no helper inherits Opus; (2) project agents `.claude/agents/coder.md` (sonnet) and `measurer.md` (haiku). Make nothing until the owner chooses.

**Owner rules added this stretch:** nothing is committed until the owner has reviewed it and said go ahead (CLAUDE.md); tune for all seasons, never one team or season; the main session can push now (SSH key unlocked in the keychain).

### Older state notes (2026-11-21 and before)

**Built and merged to `main` on 2026-11-15 and 2026-11-16** (details in the update log, newest first):
- Player photos and avatars (real mode), what players want and contract extensions, training focus and learning speeds, automatic lineup starts the best five.
- Badges in the style of a console basketball game (40 badges, five tiers), coaches with six team systems and roster fit (save version 4), weekly morale and trade requests with a player news list.
- Release any time with dead money; trades on draft night with trade-up offers; player search (top bar and Players page).
- Trade assistant (section 16 piece B) DONE and merged 2026-11-16: needs panel, "What would it take?" packages, Keep/Shop/Sell advisor.
- Test changes the owner approved: `TestLongStability` drift 2.5, 90+ limit 20, FT% ceiling 81; `TestTeamBalance` allows one team-season outside 12-70 wins (hard limits 9-73).
- Effects kept small for now (owner's choice): coach and fit, morale. Raise later in `CoachTuning`/`SystemTuning`/`MoraleTuning`.

**Pushed:** everything, including the news feed and awards (`17b5a34`) and the small fixes batch (`50c4f6c`); pushed by the main session on the owner's word on 2026-11-17. Confirm with `git status -sb` (it should show `main` level with `origin/main`).

**Documents (2026-11-16):** `ARCHITECTURE.md` was checked against the code and brought up to date, and keeping it current is now `RULES.md` hard limit 7 (owner's request). Folder structure reviewed: Go tests stay beside the code; no restructuring. Merged locally, not pushed.

**Built and merged locally 2026-11-17 (not pushed):**
- Trade finder: tick up to 3 of your players and 4 picks, "Find offers" shows the best package from each team, with a filter (anything, players, picks, young players, cap relief); "Load this offer" fills the trade builder; "See offers for him" in the drawer (`/trade?find=<playerId>`). `engine/finder.go`, `POST /api/trade/find`. Read-only, no saved field, no stream.
- Interface: chips wrap under the name (`NameCell`), payroll amounts under the bar, top bar no longer collides (short step labels; "HS" mark on phones), and a colour rule: orange for actions only, status chips by tone (`Chip`). See `ARCHITECTURE.md` section 12.

- Assistant GM (section 17), merged locally 2026-11-17, not pushed: an Assistant page (`/assistant`) with a plan (Win now, Balanced, Rebuild), suggestions with reasons and a "Do it" button in six areas (lineup, training, contracts, free agency, draft, trades), an auto switch per area and a log. Trades are never automatic; a "tell me about trade ideas while simming" switch only pauses a multi-day sim. `engine/gm.go`, routes `/api/gm`, `/api/gm/settings`, `/api/gm/apply`, `gm:{count}` in `/api/state`, `cmd/sim -mode gm`. `League.GM` is nil unless used (no version bump).

**Owner, 2026-11-17: wants HoopSim on a CV and a detailed walk-through of the code; said "finish and merge both first, then start the walk-through".** Later the same day the owner said "walk-through later": it waits until the owner asks for it; session 1 text was shown once but not answered. Advice given: describe it truthfully (designed and directed, built with AI assistants) and learn it well enough to explain and change it. Six short sessions, each ending with a few lines the owner writes (use the Learning output style's "Learn by Doing" requests): 1 big picture and request flow; 2 Go basics through `player.go` and `rng.go`; 3 one game in `game.go` and determinism; 4 release with dead money end to end; 5 tests and tuning; 6 trades and the assistant. Then CV bullets and a README in the owner's words. Style (sessions with typing, or a written guide first) not yet answered. Sessions done so far: none.

- Assistant GM tuned 2026-11-17 (merged locally, not pushed): saner trade ideas, a star may be kept slightly over the tax line, "offer X and release Y" when the roster is full (click only). See the log.

- Owner goals and finances (section 18), merged locally 2026-11-17, not pushed: every team has an owner with a personality (win-now, patient, cheap) and a market size; the user's team gets a payroll budget, a revenue/costs/profit statement (luxury tax and dead money now cost profit), three goals a season (results, money, building), a trust meter, and is let go at zero at the start of the offseason, choosing one of three teams that are hiring. Owner page (`/owner`), `FiredDialog`, Dashboard card, budget mark on the payroll bar, Settings switch "Owner can let you go". Computer teams and game results unchanged. `engine/owner.go`, stream 140000 (next free 150000), `Options.NoFiring`, `cmd/sim -mode owner`.

**Not pushed:** real head coaches and "Find an upgrade" (both merged to `main` locally on 2026-11-17). Everything older is pushed. (Lines above that say "not pushed" for the assistant tuning and owner goals are older: those are pushed now.)

**Small fixes batch, 2026-11-17 (new session), merged and pushed on the owner's word:** the Dashboard "League news" card moved to the bottom of the page (below the Next game grid); `cmd/web/web` untracked and ignored (owner said yes; the file stays on disk); the last status uses of orange are now blue (Lineup "Custom" chip and "Starter" label, Draft scouting dots and POT bar); duplicated paragraphs removed from this section; on the Lineup court the out-of-position message is now inside the circle (amber "PG, not SG" in place of the position line, also in the spot's aria-label) so a neighbouring spot cannot cover it; the blue in-the-five label in the Rotation table reads "Starting 5" so it no longer repeats the grey tier chip "Starter". **Work in progress: none.**

**Real-league start year (section 20), built 2026-11-17, merged and pushed on the owner's word:** the Start page offers "Real league" with a season picker, 2010-11 to 2025-26 (data was already in `data/real/`); that season's rosters, ratings and team names; young players' ceilings near the end of the data are projected. `NewRealLeagueSeason`, `League.RealSeason`, `/api/meta` `realSeasons`, `/api/new` `season`, `realcheck -season`. **Work in progress: none.**

**Real head coaches (section 21), built 2026-11-17, merged locally, NOT pushed:** a real-data league shows each team's real head coach for its start season (name, age, offence and defence ratings from his teams' real results, favourite system from their pace and three-point rate; development rating stays generated). Data: private `data/real/coaches.csv`, written from memory by the main session (owner's choice, no download; may hold a few mistakes, the owner can edit it). Without the file nothing changes. `engine/realcoaches.go`. The hiring pool and later coach changes are still generated coaches. **Work in progress: none.**

**"Find an upgrade" (section 22), built 2026-11-17, merged locally, NOT pushed (real coaches, also merged locally, are not pushed either):** a "Find an upgrade" button in the drawer of one of your players opens an "Upgrades for <name>" panel on the Trade page: better players at his position on computer teams, a "Shopped" chip when their team would move him (the advisor's Keep/Shop/Sell rule applied to that team), a package that includes your player and that the team accepts, "Load this offer"; the rest listed as out of reach with the reason. `engine/upgrade.go`, `GET /api/trade/upgrade/{id}`, `web/src/UpgradeFinder.tsx`. Read-only, no saved field, no stream. **Work in progress: none.**

**Resolved 2026-11-21:** the 602 s engine failure was only Go's 10-minute test timeout. Re-run with `-timeout 40m`: every engine test passes in 697 s (slowest: `TestLongStability` 208 s, `TestGMUpgradePackageLimits` 49 s, `TestOwnerGoodUserNotFired` 36 s, `TestWhatWouldItTakeAccepted` 35 s). The checks command now carries `-timeout 30m` (CLAUDE.md, section 2).

**Committed and merged 2026-11-21 on the owner's word (pushed if `git status -sb` shows level):** section 24 phase 2 (22 attributes + 7 tendencies stored as offsets from the seven group ratings, save version 5) and section 25 (change a player's position). Games identical (digest test), real ratings line unchanged. Edited potential and the 2K tuning are committed (`4ae2574`; pushed by the owner or still 1 ahead, check `git status -sb`). Next: owner review, then phase 3 (sim reads attributes). Open: Durant 2025 ranks 27th; our scale ~2x wider than 2K; a correction target lifts all seven groups evenly (Klay 2018 playmaking 87).

**Next (before 2026-11-20):** ask the owner. Open question to the owner, not answered: should free agency be explained on its page, give rejection hints, or get a difficulty switch. Possible follow-ups: real out-of-work coaches in the hiring pool; generous ratings for low-minute big men in recent seasons; 2011 `realcheck` error 6.9 vs 5.1 earlier; several seasons from a late start, photo coverage for recent players and an old real save not tried; `cmd/web/upgrade.go` repeats about ten lines of the what-would-it-take handler (could share one function). The owner prefers the main session to write code rather than fill in "Learn by Doing" blanks (said so once, 2026-11-17, about `SeasonLabel`).

**Older next list:** ask the owner what to build. Choices left from the owner's list: several save slots; a tuning batch; the code walk-through (only when asked). Small open item seen in the 2026-11-17 browser pass: on a phone (390 px) the avatar on a Lineup court spot covers part of the player's last name. Owner feature follow-ups: building goals are met about 70% of the time (a bit easy); the assistant-run team is let go in about 2 of 5 leagues within eight seasons, in the leagues where it sinks late; real-data mode not tried. The code walk-through still waits until the owner asks.

**News feed and awards (section 19), built 2026-11-17 on `feat/news-awards`, merged and pushed:** a News page (`/news`) with filters and a "League news" card on the Dashboard; the engine writes each story when it happens (trades, signings, injuries, big scoring nights, streaks, playoffs, draft, awards, retirements, coach changes); new awards (Rookie, Defensive Player, Sixth Man, Most Improved, Coach of the Year, three All-League teams, All-Rookie team) on the History page and in the player drawer. No new random stream (next free is still 150000), no save version bump. **Work in progress: none.**
  Decisions the main session made for the brief: no new league stage; when fired at the start of the offseason the engine sets `Owner.Fired` and the guards that move the offseason on refuse until `TakeJob(teamId)`; the switch is `Options.NoFiring` (firing is on by default, also for an old save once its owner state is created at the next season start); stream 140000 for owners and market sizes.
  Contract: `GET /api/owner` returns `{active, owner:{name, personality:{key,label,blurb}}, trust:{score,label,trend,lastChange}, goals:[{key, kind, title, detail, weight, progress, status}], money:{budget, payroll, overBudget, marketSize:{key,label}, revenue:{market,wins,playoffs,total}, costs:{salaries,deadMoney,tax,total}, profit}, ledger:[{year, wins, losses, playoffs, revenue, costs, profit, trustStart, trustEnd, goals:[{title, met}]}], messages:[{year, day, text, tone}], fired, firedText, jobs:[{team, owner, record, payroll, direction}], firing}`; `POST /api/owner/job {teamId}` returns `{message, owner, state}`; `/api/state` gains `owner:{trust, label, fired, alert}`; `/api/options` gains `noFiring`; the user's team page `payrollObj` gains `budget`. Note for it: the assistant may now take payroll up to $15M over the tax line to keep a star (`GMTuning.StarTaxRoom`); the budget must be allowed to overrule that. The walk-through waits until the owner asks for it. Assistant GM follow-ups worth doing: tune it (seed 2 falls to 17 to 29 wins late; one trade idea offered three starters and two firsts for one star; see `GMTuning`), check why auto free agency made no offers in the browser run, see the lineup suggestion fire. Other open choices: owner goals and finances, news feed and awards, save slots, tuning batch. Remaining polish: the finder's best offer can be several low-rated players (raise `FinderTuning.PieceCost`); two clear buttons in the phone search box; advisor marks many players Sell on rebuilding teams.

**Earlier (2026-11-14 to 2026-11-15):**
- Progression arrows on every player list (last change, this season or last year) and per rating in the player drawer.
- In-season progression: four steps a season; switch on the Settings page; `go run ./cmd/sim -mode develop -seasons 16` measures the development target.
- Sim window: live game ("Watch my games", speeds 1x to 64x), trade offers answered in the window, a Development box. "Watch next game" in the sim menu.
- Teams tab and team direction labels (Contender, Buyer, Seller, Rebuilding).
- Court view on the Lineup page (plan piece 1).
- Free agency: mid-level exception and restricted free agency with offer sheets.
- `TestLongStability` reworked to five seeds and a drift check (owner approved).
- Player photos downloaded to `data/real/photos/` (1,754), NOT shown in the game yet.

The owner will play a test stretch of games and may ask for changes; treat that feedback as higher priority than the next piece.

**Cost preference (owner, 2026-11-15):** keep token use low. Helpers on a named cheaper model; a small model for downloads, searching and measuring; scripts instead of an AI watching a long job; short answers.

**Lessons from this stretch:**
- Two helpers on one feature need the exact JSON shape written out, including what each route returns. "Same as the other routes" caused a page-blanking bug.
- The browser pass on port 8097 found two bugs that the tests and the type check missed. Keep doing it.
- A small-model helper told to "stop your background work" may stop other jobs too, and can loop. Give it one foreground task, one report, no background processes.
- Timings taken while another test run is going are not trustworthy; re-time on a quiet machine before calling something slow.

## 1. Summary

- HoopSim is a text and web basketball franchise simulation: you run one team (GM mode) through seasons, trades, free agency and drafts. There is no on-court graphics engine, only simulation (plus a replay viewer of recorded games).
- State today: the whole approved roadmap (trade negotiation, injuries, commissioner mode, contracts and soft cap, free agency, lineups, draft lottery, scouting) is built and merged to `main`. `go vet` is clean and all tests pass (verified 2026-11-14).
- The most important thing to know: the question that started this work, "why do the same real players always become stars in real-data mode?", is only partly solved (see problem 1 in section 5).
- Read next: `RULES.md` (the rules everyone follows, including the random-stream table and save rules) and `ARCHITECTURE.md` (how the code is built, file map, API routes, save format). Use `ARCHITECTURE.md` whenever you need to find or change code.
- This file is about state: what exists, what was decided and why, what is verified, what is wrong, what is next.

## 2. Get going in ten minutes

Your shell may need `export PATH="/usr/local/bin:$PATH"`. Run everything from the project root.

| What | Command |
|---|---|
| Checks (Go) | `go vet ./... && go test ./... -count=1 -timeout 30m` (engine tests take about 12 minutes since 2026-11-21, past Go's default 10-minute limit; run them in the background; earlier: verified 2026-11-16 on `dd7c11c`: vet clean, all pass, engine 202 s, `cmd/web` 15 s) |
| Build the web app (needed once, and after screen changes) | `cd web && npm install && npm run build` |
| Run the game | `go run ./cmd/web` then open http://localhost:8080 (flags `-port`, `-save`, `-web`) |
| Front-end dev server | `cd web && npm run dev` (proxies `/api` to port 8095, so also run `go run ./cmd/web -port 8095`) |
| League-average game check | `go run ./cmd/sim -mode sanity` (flags `-seed`, `-games`) |
| Rating distributions | `go run ./cmd/sim -mode ratings` |
| Multi-season run | `go run ./cmd/sim -mode seasons -seasons 10` (`-reveal` shows the hidden number; debug only) |
| Real-data check vs real 2010-11 | `go run ./cmd/realcheck -runs 30` (needs `data/real/`) |

How to test safely without touching the owner's game:
- Port 8080 and `saves/league.json` belong to the owner. Do not start, stop or write to them without asking.
- Build the server to a place outside the repository, for example `go build -o <scratch dir>/hoopsim-test ./cmd/web`. Never run a plain `go build` inside `cmd/web`: it writes a file called `web` there, and that file is tracked in git (problem 10).
- Run it on port 8097 with a scratch save: `<scratch dir>/hoopsim-test -port 8097 -save <scratch dir>/test.json`. Drive it with a script and headless Chromium. `RULES.md` section 7 describes the end-to-end pass.
- To try a real old save, copy it to the scratch folder first.

## 3. What the game has now

Everything below was built on 2026-11-14 unless noted. "Verified" means the main session ran an end-to-end pass on a throwaway server (port 8097, scratch save, headless Chromium) on that date. File names are the main engine file; `ARCHITECTURE.md` has the rest.

- **Core simulation** (older work). Players with seven ratings, a visible potential and a hidden `Impact`; possession-based games with box scores and play-by-play; 82-game season, two conferences, steppable playoffs, awards; offseason with progression, retirements and a 60-pick two-round draft; career history; save and load. Fictional league by default (30 teams). Verified by the test suite.
- **News feed and awards** (2026-11-17, section 19). A league news feed written by the engine as things happen (saved `League.News`, newest 400), read at `GET /api/news`, shown on the News page and a Dashboard card. Awards at the end of the regular season: MVP, scoring leader, Rookie, Defensive Player, Sixth Man, Most Improved, Coach of the Year, three All-League teams, an All-Rookie team; Finals MVP after the playoffs. Save version still 4. Verified by tests, `cmd/sim -mode news` and a browser pass.
- **Save versioning** (`engine/save.go`). Saves carry a version; an older one is upgraded on load, a newer one is refused. Current version 4 (since 2026-11-16: coaches; the owner's own save has not been loaded with version 4 yet). Verified: a COPY of the owner's own save (no version, year 2032) loaded, was upgraded with picks and contracts, and ran a full season cycle.
- **Draft picks as owned, tradeable objects** (`engine/picks.go`). Four drafts ahead, two rounds, no protections or swaps.
- **Multi-team deals** (`engine/deal.go`). Up to three teams, players and picks, each computer team judges its own side and all must accept. Verified: pick-for-player, a rejected lowball, a three-team evaluate, a bad request, an executed deal. Not tried: executing a three-team deal by hand in the browser.
- **Trade negotiation** (`engine/negotiate.go`). Tier labels beside the numbers, a mood (accept, close, far, no) and a concrete ask, offers from computer teams, the sim pauses when an offer arrives and before the deadline (day 50), with "don't stop" switches. Verified: tiers shown, a lowball got an ask and adding it made the team accept, an offer paused an auto sim, Accept executed a trade, the deadline dialog appeared on day 50. Not tried: the Decline and "Change it" buttons by hand.
- **Injuries** (`engine/injury.go`). Mostly missed games (about 85 player-games per team per season), 0.4% serious with a permanent athleticism drop of 2 to 4. Can be switched off. Verified: injured players sat out and counted down; switching off stopped new ones. Not tried: serious injuries, playoffs with injuries, offseason carry-over.
- **Commissioner mode** (`engine/commissioner.go`). Option switches (Settings page) and editing a player's visible ratings, age, potential and healing. Refused when the mode is off. Cannot touch `Impact`. Verified: edit refused when off, worked when on, out-of-range refused.
- **Stage rules in the engine** (`engine/phase.go`). Which stage the league is in and what may happen next now lives in the engine, not the web layer. Evidence it changed no behaviour: the API tests ran unedited. No browser pass was done for this piece.
- **Contracts, soft cap, tax, hard ceiling** (`engine/contract.go`). Cap 140,000, tax line 170,000, hard ceiling 190,000 (thousands of dollars), minimum 1,200, maximum 49,000; trades must roughly match salaries; contract value adjusts trade value. Verified: league payroll averaged $137.4M, a swap breaking the hard ceiling was refused with a sentence, re-sign and release worked, rosters stayed at 13 with everyone under contract.
- **Free agency over ten days** (`engine/freeagency.go`). A stage between the draft and the new season: expiring players go to a pool, you make offers, rival teams bid, asking prices soften over the days. Verified: confirmations appeared, an unaffordable offer was refused, a lowball lost to another team, an offer at the ask signed a player, stars signed (a first play-through left a 98-rated star unsigned; that was fixed and re-checked). Six seasons of payroll stayed between 97% and 107% of the cap (helper report). Not tried: withdrawing an offer by hand.
- **Lineups** (`engine/lineup.go`). Pick five starters and minutes per player (total 240, no more than 42 each, at least 8 players). Injured players' minutes are redistributed. Young players (24 and under) develop faster with many minutes and slower with few. Verified: saving at 248 minutes blocked, 240 allowed, a custom lineup produced exactly the minutes set, an injury redistributed minutes, Reset returned to automatic.
- **Draft lottery** (`engine/lottery.go`). Fourteen lottery teams, four slots drawn, round two in record order. Verified: the lottery moved teams.
- **Scouting** (`engine/scouting.go`). Prospects show ranges that always contain the truth; 12 scouting points per draft narrow them. The Draft page waits for "Start the draft" so there is time to scout. Verified: two scouts narrowed the top prospect from 53-67 / 81-99 to 58-64 / 85-93; the browser never received true prospect values or `Impact`; after the draft all true values were inside the ranges shown.
- **Blurred ceilings in real data** (`RealTuning.PotentialBlurSD` 4.0 in `engine/realdata.go`). Each real-data league gets its own noise on young players' potentials, so ceilings depend on the seed.
- **Real-data mode** (older work, private). Builds the real 2010-11 league from `data/real/`. Verified: a full cycle ran cleanly on 2026-11-14.
- **Screens** (React in `web/`). Dashboard, roster, lineup, trade, free agency, draft, offseason, injuries, settings, standings, playoff bracket, game viewer (2D and a lazy-loaded 3D court), history, Coach page, Players page (search).
- **Added 2026-11-15 and 2026-11-16** (each verified in a browser pass on port 8097; details and what was not tried are in the update log): photos and avatars (`cmd/web/photos.go`); motivations, stances and extensions (`engine/motivation.go`); training focus (`engine/training.go`); best-five automatic lineup (`Team.Rotation`, `StarterSlots`); badges (`engine/badges.go`); coaches, systems, fit (`engine/coach.go`, `engine/system.go`); morale, trade requests, league events (`engine/morale.go`); release with dead money (`League.Release`, `Team.DeadMoney`); draft-night trades (`engine/drafttrade.go`); player search (`cmd/web/players.go`); trade assistant (`engine/assistant.go`).
- **Added 2026-11-17** (verified in a browser pass on port 8097): owner goals and finances (`engine/owner.go`, Owner page); assistant GM (`engine/gm.go`, Assistant page); trade finder (`engine/finder.go`); chip tones, `NameCell` and the payroll legend (`web/src/ui.tsx`).

## 4. Decisions made and why

- **Browser edition through WebAssembly, not a hosted server** (owner, 2026-12-17). Free on GitHub Pages, every visitor gets their own league, and the rules stay in one place. Fictional league only, because `data/real/` is private.

Owner decisions and standing preferences:
- Simulation only. The default game is fictional. Real-data mode is for private local testing and must never ship (the data's licence is unclear; lookalike names were rejected because being identifiable, not spelling, is the legal risk).
- Trade screen keeps its numbers and also shows plain tier labels. Teams negotiate (a mood and a concrete ask) instead of flatly refusing.
- Soft cap with a luxury tax and a hard ceiling, no long list of exceptions. Free agency by offers over several days. Scouting by fuzzy ranges narrowed with points. Lineups by starters plus minutes sliders. Injuries mostly missed games with rare serious ones, switchable off. A commissioner mode.
- News feed and awards (owner 2026-11-17): full award set; news about the whole league with the user's team marked; a News page plus a Dashboard card. The Defensive Player award uses visible defence ratings, minutes and team points allowed, and Sixth Man means outside the team's top five by minutes, because steals, blocks and games started are not tracked.
- Later, not built (older note): owner goals and job security, a full news feed. Both are built now. (Morale, trade requests and coaches were built on 2026-11-16.)
- 2026-11-16: badges in the 2K style (about 40, five tiers, effects measured against the league average, earned by ratings plus position); release any time with dead money; trades on draft night; a built-in trade advisor (rules, offline), not an AI chat.
- The interface is React (the owner knows it) with an animated flow that never dead-ends; a 3D court viewer was asked for.
- 2026-11-16: `ARCHITECTURE.md` is updated in the same commit as any piece that changes a file, route, page, saved field, stream, stage, test file or game rule (`RULES.md` hard limit 7). Go tests stay beside the code they test (`x.go` with `x_test.go`): the owner asked whether to separate them; that is the Go standard and lets tests reach unexported functions, so the layout stays, and the engine stays one flat package.
- 2026-11-17: trade finder choices (players and picks combined, best offer per team with a filter, trades only, Trade page panel plus drawer button). Colours must carry meaning: orange is for actions only, status chips use green/amber/red/blue/grey. Assistant GM choices: suggestions with a "Do it" button plus auto mode switched on per area, with a log; areas free agency, contracts, trades, and lineup/training/draft; trades always ask the owner, even in auto mode; it follows a plan the owner picks (Win now, Balanced, Rebuild).
- 2026-11-17, owner goals and finances: a simple budget (season revenue from market, wins and playoff games; costs are salaries, luxury tax and dead money; no ticket prices); an owner trust meter, at zero you are fired and pick another team that is hiring, with a Settings switch to turn firing off; only the user's team at first (computer teams unchanged); goals of three kinds (results, money, building) weighted by an owner personality (win-now, patient, cheap).
- 2026-11-17: the assistant's auto mode never releases a player (owner chose "suggest it and let me click"); with trades, that makes two things auto mode never does.
- Checks run once per finished piece of work. Every feature gets one end-to-end pass on port 8097. The owner gave standing permission to commit and merge to `main` locally when the code is correct, and on 2026-11-14 asked for `main` to be pushed.

Design decisions from earlier work (checked against the code):
- **Ratings.** Seven ratings per player, players may have a second position. The visible overall is position-weighted and takes the best position the player can play.
- **Hidden number `Impact`** (about -8 to +8, never shown). It shifts real in-game performance and, with potential, sets the true ceiling (ceiling = potential + Impact x `CeilingImpactMult`). `ImpactSD` was weakened during tuning so booms and busts come more from yearly luck. All tunables are in `Progression` in `engine/progression.go`.
- **Progression.** Growth to about 27, prime 27 to 30, decline from 31, retirement from 34, forced at 40. Leap and stall events for young players. The owner chose development "in the middle" (target 55 to 65% of top-10 picks finishing within 4 points of their draft-day potential).
- **Balance.** Stars were first too dominant. Fixed by retuning individual shares, and mainly by dealing talent evenly at league creation (`dealEvenly` in `engine/generate.go`). Each draft class has exactly two star prospects so a minimum of two 90+ players holds over 30 seasons.
- **Shot tendency.** Each player has a usage tendency that affects who shoots, separate from shooting skill; real-data mode seeds it from historical usage.
- **Real-data recipe.** Ratings come from season percentiles of box-score and value statistics; the hidden `Impact` is the gap between value statistics and the box-score rating (clamped to 5); potential is set with hindsight (the player's later best level, then blurred); real draft classes from 2011 replace generated rookies. The tunables are in `RealTuning`.
- **Interactive playoffs.** Steppable; games record play-by-play so the viewer can replay them; tests confirm recording does not change results.
- **Pace.** The engine is tuned to modern scoring, so real-mode 2010-11 scoring runs about 14 points per team too high on purpose.
- **Saves.** Any new or changed saved field follows the rules in `RULES.md` section 4. New random-number features get their own stream (table in `RULES.md` section 3).

## 5. Known problems and open decisions

1. **The same real players become stars.** On real data over 10 seeds and 10 seasons, after all the work: six different players finish as the best young player (before: one player in 7 of 10), but the elite group is the same names (top-ten overlap 0.48, was 0.51) and Derrick Rose still ends 87 to 96 in every seed. Ryan Anderson (hidden Impact +5, doubled into his ceiling by `CeilingImpactMult` 2.0) reaches 88 to 95 in every league. Below-median youngsters peaking at 70 or more went from 12.8% to 15.4%. Blurring changed the order at the top, not who is at the top. Untried levers: a larger `RealTuning.PotentialBlurSD` (now 4.0), a smaller `CeilingImpactMult`, more consequential injuries. Decision needed: which lever to pull first.
2. **Automatic lineup and positions. FIXED (branch `feat/autolineup`): the automatic rotation now starts the five best healthy players by overall, and `StarterSlots` only seats them in PG..C for the court view; positions stay out of the sim.** Original problem: The game sim ignores positions (only ratings and minutes count), but the automatic rotation picks starters by position, so weak players can start over far better ones (a 48-rated forward started over an 80-rated 20-year-old). This is why some weak players get heavy minutes league-wide. Choose between "the automatic lineup plays the best players" and "make positions matter in the game sim". The first is simpler.
3. **Pick values are small next to stars.** A top pick is worth about 32, a 99-rated star about 180. Untuned; nobody measured what top picks are worth right after the draft, so picks may be under- or over-priced (possible exploit either way).
4. **Fictional rosters are very top-heavy.** For example a 97 next to several players under 50 on one team.
5. **Retirement may be too eager for stars.** A 91-rated 35-year-old retired in a test league.
6. **Few trades in real-data mode.** Only one trade was logged in a year, against 26 in the owner's fictional save. Computer teams may trade less under the salary rules there.
7. **Hands-off teams suffer.** A team that ignores re-signing and free agency ends with leftovers (a hands-off team went 4-78 in a helper test). An over-the-cap team can only sign players whose ask is the minimum. This is intended but harsh; the screens warn before both steps.
8. **Money is thin.** A released player's contract simply ends (no money still owed). The luxury tax is recorded but has no consequence because teams have no finances. When a full roster receives extra players the game releases the lowest-valued ones without asking.
9. **Tests.** `TestFreeAgencyMarket` was loosened by a helper (top ten signing early: at least 4, was 5). `TestLongStability`'s home-win band (54 to 60%) sits near its edge; the test was reworked on 2026-11-15 to check drift on five seeds (see the update log), and seed 3 sits close to the drift band (+1.93 of 2.0). The engine trade tests halve salaries in a fixture. Engine tests take about 4 to 5 minutes (202 s on a quiet machine, 2026-11-16). `cmd/web` has API tests; `cmd/sim` and `cmd/realcheck` have none.
10. **Tracked binary. FIXED 2026-11-17:** `cmd/web/web` is untracked and listed in `.gitignore` (owner agreed). It is still in older commits, so the repository's history keeps its size. Still build with `-o` outside the repository.
11. **Old save mode label.** The owner's old save reports mode "fictional" although it holds real player names.
12. **Cheaper helpers.** Two changes were proposed for helper cost and not applied: an environment setting in the user's Claude settings making helpers default to a cheaper model, and a note that helpers must always be given a named model. The note is now in `CLAUDE.md` and `RULES.md`; the settings change was not made and needs the owner's say.
13. **Front end.** The 3D court at fast replay speed (figures still mostly in transit near half-court because possessions change ends faster than they can run) and visible scrollbars on the nav strip are open. The trade screen's counter-offer button, accepted-trade animation and several other buttons were never clicked by hand. Playoff stats are tracked but not on player pages; only the latest regular-season game keeps a box score.
14. **Product basics missing.** API responses are untyped maps with hand-kept TypeScript types (`web/src/api.ts`); there is one save slot; there is no packaged build that leaves out `data/real/`.
15. **Scoring distribution.** Real mode still under-scores pure scorers and under-passes pure passers (Carmelo Anthony 18.0 vs 25.6 real PPG, Rajon Rondo 7.1 vs 11.2 assists, `realcheck -runs 10`). The simulated win spread is wider than real (SD 16.2 vs 13.0).
16. **Never tested.** Real mode over many seasons (possible free-agent shortage late), the tax display with a taxed team, withdrawing an offer by hand, serious injuries.

## 6. Measured results

- Engine league averages (reported, earlier): about 110 points per team, FG 47%, 3P 36.6%, home win rate 55.8%.
- `realcheck -runs 10` (reported, 2026-11-14): win correlation 0.943, mean absolute error 5.1 wins vs real 2010-11, simulated win SD 16.2 vs real 13.0.
- Free agency: league payroll 107%, 105%, 103%, 99%, 97%, 99% of the cap over six seasons (helper). Contracts pass: average payroll $137.4M in year one, $134.7M in year two.
- Star variety (the 10 seeds x 10 seasons run in problem 1): the "before" numbers were measured by a helper and spot-checked by the main session; the "after" numbers were run by the main session on the finished code (verified 2026-11-14). The measuring program was a throwaway in a scratch folder and is not in the repository; it would need to be rewritten to repeat the run.
- Checks run for this refresh (verified 2026-11-14): `go vet ./...` clean; `go test ./... -count=1` passes (`cmd/web` 3.8 s, `engine` 34.9 s).

## 7. What to do next, in recommended order

A. Open decisions that block nothing (ask the owner, with a recommendation):
   1. Pick a variety lever (problem 1). Recommended: first lower `CeilingImpactMult` or cap its effect for real players, then raise `PotentialBlurSD` to 5 or 6, then re-run the 10 seeds x 10 seasons measurement and compare the top-ten overlap (target clearly below 0.4).
   2. Automatic lineup (problem 2). Recommended: make the automatic lineup pick the best players by rating, and leave positions out of the sim for now. Change `AutoLineup` in `engine/lineup.go` and `Team.Rotation()`, then check the league's minutes by rating.
B. Tuning:
   3. Pick values (problem 3): measure what drafted rookies are worth, then adjust `PickValueFor` in `engine/deal.go`.
   4. Real-mode trade frequency (problem 6): find why computer-to-computer trades are rare under the salary rules, using a copy of a real league.
   5. Retirement of stars (problem 5), roster balance at league creation (problem 4), the scoring distribution (problem 15).
   6. Tests: restore the stricter free agency assertion if possible and widen seeds on the long-stability test.
C0. Assistant GM built 2026-11-17 (section 17); tuning it is open. The code walk-through for the owner (section 0) waits until the owner asks.
C. The news feed and the full award set were built 2026-11-17 (section 19). Open follow-ups: computer teams' routine releases and trade requests of minor players make no story; real-data mode not tried. Owner goals, job security and finances were built 2026-11-17 for the user's team only; budgets for computer teams are a possible later step that needs balance measuring. (Morale, trade requests and coaches: done 2026-11-16.)
D. Product basics: multiple save slots; typed API responses (generate TypeScript types from Go or add schemas); a packaged build that leaves out `data/real/`; front-end tests.

## 8. How the owner likes to work

The owner is learning Go and often dictates by voice, so restate the request in plain words, ask either/or questions with a recommendation, write the code for them and explain briefly. The main session designs and reviews, helpers write code with a named model, checks run once per finished piece, and results are reported honestly. The owner holds the main session responsible for what helpers do. Full list: `RULES.md` sections 9 to 11.

## 9. Glossary

- **Overall**: the visible single number, position-weighted, best across a player's positions.
- **Potential**: the visible estimate of what a player can grow into; equals overall from about age 27.
- **Impact**: the hidden number (-8 to +8) shifting real performance and the true ceiling. Never shown.
- **True ceiling**: potential plus Impact times `CeilingImpactMult`. Internal only.
- **Real mode**: a league built from real 2010-11 data; private testing only.
- **Hindsight potential**: in real mode, potential set from the player's best later level.
- **Blur**: random per-league noise added to real players' potentials.
- **Soft cap**: you may exceed the cap to re-sign your own players or sign minimum deals; the tax line and hard ceiling limit how far.
- **Throwaway server**: a test copy of the game on port 8097 with a scratch save.
- **Stream**: a separate random-number sequence for one feature (table in `RULES.md`).
- **dealEvenly**: league-creation step spreading talent across teams.

## 10. Prompt to paste into a new session

Updated 2026-11-22. Copy everything inside the block.

```
You are taking over HoopSim, a Go basketball GM simulation (GM mode, simulation only) in
/Users/apple/Documents/sim. Go standard library only in engine/ and cmd/; React +
TypeScript + Vite + Tailwind + react-query in web/.

1. Read, in this order: CLAUDE.md, HANDOFF.md (section 0 first; then section 26 if it is
   still open, sections 23 to 25 for the recent ratings/attributes/positions work, and the
   newest update-log entries), RULES.md (section 1 is the hard limits), and ARCHITECTURE.md
   when you need to find or change code. These files replace any earlier conversation.
2. Run: export PATH="/usr/local/bin:$PATH"; git status -sb; go vet ./... && go test ./... -short -count=1
   (about 1 minute). The full check is go test ./... -count=1 -timeout 30m (about 3 minutes,
   run it in the background). Tell me the result. Two engine tests are known to fail on main
   until section 26 step 1 is done.
3. Restate in two or three sentences what you understand the state to be, then continue the
   work in progress in section 0 (section 26 unless it is done) or ask me what is next.

What exists: everything in HANDOFF.md section 3, a browser edition (section 0), plus (2026-11-20 to 22) real-life ratings
at any start year tuned to a 2K-style list, rookie growth and pedigree ceilings, set overall
and sticky edited potential in commissioner mode, 22 attributes and 7 tendencies that the
game sim reads (save version 5), steals/blocks/offensive rebounds in box scores, changing a
player's position, and a parallel test suite with a quick -short mode.

How we work (RULES.md sections 9 to 11):
- The owner is learning Go and dictates by voice (expect misheard words: "hamdog.md" or
  "handoff.nd" mean HANDOFF.md, "key clock" meant Keycloak). Restate the request in plain
  words, ask simple either/or questions with a recommendation, write the code, keep answers
  short and use tables for numbers.
- NOTHING IS COMMITTED until the owner has reviewed the changes and said go ahead; then
  commit, merge to main and push (the main session can push).
- Main session designs, briefs and reviews; helpers write code. Always give a helper a named
  model (sonnet for code, haiku for searching/measuring), one layer only, one or two at a
  time, and a brief naming the files it may edit, the exact JSON keys, the tests, and the
  measurements before/after. Re-run the key numbers yourself before reporting them as
  verified. A helper whose edit is blocked by permissions reports it; do not make that edit
  for it without the owner's word.
- Tune for all seasons and the whole league, never toward one team or one season.
- One branch per piece; quick check while working, full check once per finished piece;
  a browser pass on port 8097 with a scratch save and headless Chromium (Playwright from
  /Users/apple/Documents/pluggy-frontend/node_modules/playwright, executablePath
  ~/Library/Caches/ms-playwright/chromium_headless_shell-1234/chrome-headless-shell-mac-x64/chrome-headless-shell;
  scripts to copy in the session scratchpad are not kept, write new ones); build the server
  with go build -o <scratch dir>/... ./cmd/web.
- Game changes are measured: go run ./cmd/sim -mode sanity (league averages), go run
  ./cmd/realcheck -runs 10 -season 2011 and -season 2018 (win error, now 5.32 and 4.98),
  go run ./cmd/sim -mode realratings -season all [-ref2k], -mode realrookies, -mode attributes.
  TestTeamBalance and TestLongStability have thin margins: report numbers and ask before
  changing any limit.

CORE RULE (RULES.md hard limit 6): HANDOFF.md is always current. After every finished
piece, owner decision or push, and before a session ends or moves, update the update log
AND sections 0, 3, 4, 7 and 10 where they changed; note work in progress (branch, done,
left) in section 0. A piece is not finished while the handoff is stale.
SECOND CORE RULE (RULES.md hard limit 7): ARCHITECTURE.md matches the code. A piece that
adds or changes a file, route, page, saved field, stream, stage, test file or game rule
updates it in the same commit. Go tests stay beside the code (x.go with x_test.go). A test
that writes a package global stays serial (no t.Parallel) and restores it.

Hard limits: never touch port 8080 or saves/league.json (ask first); never show the hidden
Impact number or true prospect values (checkNoImpact in cmd/web/api_test.go); never commit
data/real/, saves/, web/dist, node_modules; randomness only through engine.RNG with a new
stream offset per feature (next free 180000); saved-field changes follow RULES.md section 4
(SaveVersion is 5); ask before anything leaves the machine (pushing to the owner's GitHub
is allowed once he says commit and push).
Report what you ran and saw separately from what a helper reported, and what was not tried.
```

## 11. Reference: what a full console-style GM mode has that HoopSim lacks

Written 2026-11-14 from the main session's general knowledge of console franchise modes (the NBA 2K MyGM / MyNBA family). It was not checked against any one release online; treat it as a checklist of ideas, not a spec. Items already planned in section 7 are marked (planned).

**Have already:** trades with picks and three teams, negotiation and incoming offers, soft cap with tax and ceiling, free agency by days, draft lottery, scouting ranges, injuries, lineups and minutes, steppable playoffs, awards, history, commissioner edits, replay viewer.

| Area | Missing |
|---|---|
| Players | In-season progression; training or practice focus; badges or traits; hot and cold streaks; fatigue and durability; morale, chemistry, roles and promises, trade requests (planned); personalities |
| Staff | Coaches and coaching systems (planned); scouts and trainers with their own ratings; hiring and firing |
| Owner and GM | Owner goals and job security (planned); team finances, budget, ticket prices; GM skills; relocation and rebranding |
| Contracts | Player and team options; no-trade clauses; restricted free agency and offer sheets; in-season extensions; exceptions (mid-level and others); dead money and buyouts; two-way and ten-day deals; a development league |
| Trades | Pick protections and swaps; a trade finder ("who would give me X"); a public trading block; draft-day trades; cash and trade exceptions |
| Draft | Workouts and a combine; a mock draft and big board; draft-and-stash |
| League | All-Star weekend; All-League teams and more awards (defensive, rookie, sixth man, most improved); Hall of Fame and records; play-in games; expansion; rule changes; several save slots |
| Presentation | News feed (planned); live game view while simming (being built, see the update log); box scores for every game; player comparison; milestones |
| Game model | Positions that matter (problem 2); playbooks and strategy sliders; fatigue; clutch |

**Ideas to improve player progression, in recommended order:**
1. Show it: save each player's last yearly change and show it beside the overall on every screen (being built). Then a per-season overall line on the player page.
2. In-season progression: done 2026-11-14 (four steps a season; see the update log).
3. Training focus: the user picks a focus per player (shooting, defense, body) that tilts which ratings get the growth, not how much.
4. Performance-based growth: playing above expectation adds a little, for all ages (today only minutes count, and only for ages 24 and under).
5. Different peak ages per player (late bloomers, early decliners) from a hidden per-player number, which would also help problem 1 (star variety).
6. Mentors (a veteran at the same position helps a young player) and, once coaches exist, coach development ratings.
7. Injuries that cost development time (a long absence slows that year's growth).

## 12. Approved plan (owner approved 2026-11-15)

Six pieces, in this order, one at a time, each with checks, a pass on port 8097 and a local merge. Ideas come from researching the NBA 2K franchise modes and EA FC career mode online; no formulas or names are copied.

1. **Court view for the lineup.** Half-court picture on the Lineup page with five spots and the bench; tap or drag a player onto a spot; out-of-position warning. Screens only.
2. **What players want, and extensions.** Visible motivations per player (Money, Winning, Role, Loyalty: Low/Medium/High). Each of the user's players shows a stance: Will re-sign, Open to it, Will test free agency, with reasons. "Offer extension" for a player in his last contract year, in season or offseason (first-year salary limit like the NBA's 140% rule). The same motivations weight a free agent's choice between offers (extend the appeal score in `playersDecide`).
3. **Coaches, systems and roster fit.** One head coach per team (Offense, Defense, Development, a preferred system), hired from a pool in the offseason, no salary. Six systems of our own: Balanced, Pace and Space, Run and Gun, Inside-Out, Star-Led, Defense First; each sets pace, three-point share, star usage and defensive effort and names the skills it needs. Per-player fit grade and a team fit score from the players who get minutes; small game effect. The user may run a system other than the coach's favourite at a cost. Needs a before/after measurement of scoring and home-win rate.
4. **Training focus.** A focus per player (Balanced, Shooting, Inside scoring, Playmaking, Defense, Rebounding, Body). Each player has his own learning speed per skill (derived from seed and player ID, no saved field) and age windows. The focus moves where growth goes; it does not add growth. The coach's Development rating feeds in.
5. **Badges.** About twelve of our own in four groups (finishing, shooting, playmaking, defense/rebounding), tiers Bronze/Silver/Gold, earned by rating thresholds and by performance, small effect on the matching kind of play; three personality badges (Leader, Mentor, Star). Badges count toward system fit.
6. **Player pictures.** Photos are downloaded (2026-11-15): 1,754 of 1,966 real-data players, in `data/real/photos/<RealID>.jpg|png`. NOT yet shown in the game. Still to build: generated avatars for everyone, and in real-data mode the photo when a file exists. The exact changes are listed in `ARCHITECTURE.md` section 16. The owner said the photos are for local use and will say when to remove them before going live (section 16 has the removal steps).

Left for later on purpose: fatigue on back-to-backs, chemistry between personalities, promises with a trust rating, the room and bi-annual exceptions, more 3D court work (the owner parked it for cost).

## 13. Build plan for pieces 6, 2 and 4 (owner approved 2026-11-15)

Run each piece the usual way: its own `feat/` branch, two helpers on a named mid-size model with ONE written contract that spells out every JSON key and what each route returns, checks once, a browser pass on port 8097, local fast-forward merge, update log. Push only on the owner's say.

**Owner decisions for these pieces:**
1. A player whose stance is "Will test free agency" refuses to re-sign or extend early. The user can still keep him by matching an offer sheet if he is restricted, or by winning the bidding.
2. Extensions have a pay limit like the NBA's: the first-year salary may be at most 140% of the current salary. A player whose market value is well above that will not extend.
3. Learning speeds are visible for every player except draft prospects.

### Piece 6: photos and avatars (small; no engine change, no saved field)
- `cmd/web/photos.go` (new): `GET /api/photo/{playerId}` serves `data/real/photos/<RealID>.jpg|png` for a player found by id, else 404; `addPhoto(row, p)` sets `"photo": true` on player rows. Full step list, path-safety and prospect rules, credits route and removal steps: `ARCHITECTURE.md` section 16.
- `web/src/ui.tsx`: `Avatar` (photo when `photo` is true, cropped from the top; otherwise a drawn avatar from initials and team colour; same fallback when the image fails). Use it in the player drawer, roster rows and the court tokens.
- Tests: 404 in a fictional league and for an unknown id; `photo` only when a file exists (temporary folder).
- Browser pass needs a real-data league (`data/real/` is present on this machine).

### Piece 2: what players want, and extensions (medium)
- `engine/motivation.go` (new): `Motivation{Money, Winning, Role, Loyalty}` each Low/Medium/High, derived from the league seed and player ID with a hashed stream (offset 90000; add it to the tables in `RULES.md` section 3 and `ARCHITECTURE.md` section 9), so nothing is saved. `Stance(player)` returns a key (`resign`, `open`, `test`), a label ("Will re-sign", "Open to it", "Will test free agency") and reasons in plain words, from: minutes against what his rank on the roster deserves, the team's direction (`TeamStatusOf`), and years with the team.
- New saved field `Player.TeamSince` (league year he joined; 0 = unknown, treated as neutral; set on draft, signing and trade). No version bump.
- `engine/contract.go`: `ExtensionAsk(player)` and `Extend(team, player, salary, years)`, allowed when `Contract.Years == 1`, in the regular season and in the offseason before free agency. New saved contract fields `NextSalary`, `NextYears` (zero = none) that take over when the current deal runs out in `BeginOffseason`. Ask: market salary for `resign`, about 10% more for `open`, refused for `test`; refused when the ask is above 140% of the current salary (tunables in `Cap`). `ReSign` also refuses a `test` player. Computer teams follow the same stance rule in `reSignComputerTeams`.
- `engine/freeagency.go`: in `playersDecide` the existing appeal score (salary, years, team quality, top-eight role) is weighted by the player's motivations; Loyalty adds a bonus for his previous team.
- API: `motivation` on the player page and on free-agent rows; `stance` on the user's roster and expiring rows; `GET /api/contracts/extension/{id}` (ask, or the refusal sentence) and `POST /api/contracts/extend`.
- Screens: "What he wants" panel and "Offer extension" in the player drawer; a stance chip on roster rows; what each free agent values on the Free Agency page.
- Measure: league payroll over six seasons before and after; how many players re-sign, extend, and reach free agency per offseason.

### Piece 4: training focus (medium)
- `engine/training.go` (new): saved field `Player.Focus` (Balanced, Shooting, Inside scoring, Playmaking, Defense, Rebounding, Body; zero = Balanced = today's behaviour). `Aptitude(player)`: a learning speed per rating from a hashed stream (offset 90001), shown as Fast/Normal/Slow. Age windows as tunables in `Progression` (Body closes at 25 like athleticism today).
- `engine/progression.go`, `engine/inseason.go`: both already send every rating change through `ratingStep`. Add a weight per rating there (focus x learning speed x age window), scaled so total growth is unchanged; decline is not affected. `ProgressMinutes` is a `Player` method with no league, so the weights must be passed in. Computer teams pick a focus each offseason.
- API: `POST /api/training {playerId, focus}`; a `training` block on the player page (focus, options, each skill's speed and whether its window is open, a rough "about N steps for +2"); `focus` on roster rows.
- Screens: a Training panel in the player drawer with the focus picker.
- Measure: `go run ./cmd/sim -mode develop -seasons 16` with everyone Balanced against automatic focus; the share must stay in 55 to 65%.

## 14. Build plan for pieces 5 and 3 (owner approved 2026-11-15)

Order: piece 5 (badges) first, because piece 3's system fit uses badges. Each piece the usual way: `feat/` branch, an engine + API helper then a screens helper (named mid-size model) coding against the final JSON, checks once, browser pass on port 8097, local merge, update log.

**Owner decisions:** (1) Mentor makes teammates aged 24 and under grow about 5% faster. (2) Coach Development makes growth up to about 8% faster or slower, centred so the league average is unchanged. (3) Coaches are hired and fired in the offseason only. (4) System fit effect is small: perfect against terrible fit is about 1.5 points of team shooting %.

### Piece 5: badges, redesigned 2026-11-16 (owner: "like NBA 2K, about 40 badges, stars with 25 to 35")
Owner choices (2026-11-16): 2K-size (about 40 badges, 6 groups, 5 tiers Bronze/Silver/Gold/Hall of Fame/Legend; stars 25-35 badges, starters about 12-25, bench 5-15); effects measured against the league average (a player with an average badge load plays like today, more helps, fewer hurts, so league scoring stays put); earned by ratings plus position limits (no height field exists, position stands in for height; real heights would be a later piece), last season's stats can raise a badge one tier. Names are our own, never 2K's.
- Forty badges. Finishing: Rim Finisher, Power Inside, Foul Magnet, Soft Touch, Lob Target, Post Craft, Above the Rim, Contact Finisher. Shooting: Spot-Up, Midrange Maestro, Deep Range, Catch and Fire, Off the Dribble, Corner Specialist, Clutch Shooter, Charity Stripe. Playmaking: Floor General, Ball Security, Lob Passer, Needle Threader, Transition Pusher, Breakdown Dribbler, Steady Hands. Defense: Lockdown, Rim Protector, Pickpocket, Passing Lane, Perimeter Wall, Post Anchor, Help Defender, Charge Taker. Rebounding: Glass Cleaner, Box-Out Boss, Tip Master, Outlet Starter. General: Motor, Iron Will, Leader, Mentor, Star (the last three are personality badges without tiers, offset 100000).
- Each skill badge feeds one of the sim's existing hooks (shot make chance by kind, fouls drawn, assists, turnovers, steals/forced turnovers, team defense, rebounds, shot share, pace). Our sim has no separate contests or dunks, so badges that share a hook each carry part of it. Per hook: player effect = scale x (his badge points on that hook with diminishing returns - the minutes-weighted league mean), the mean cached per season (derived, not saved).
- The first build (twelve badges, plain bonuses) failed `TestTeamBalance` (a 73-9 team) because stars stacked the badges; centring plus diminishing returns is the answer to that.

### Piece 5 (first plan, replaced by the redesign above)
- `engine/badges.go` (new): twelve badges of our own in four groups (finishing: e.g. Rim Finisher, Power Inside, Foul Magnet; shooting: Spot-Up, Midrange Maestro, Deep Range; playmaking: Floor General, Ball Security, Lob Passer; defense/rebounding: Lockdown, Rim Protector, Glass Cleaner), tiers Bronze/Silver/Gold.
- Rating badges derived from rating thresholds (not saved). Performance badges from last season's stats, awarded at season end, saved field `Player.PerfBadges` (omitempty, no version bump). Personality badges Leader, Mentor, Star from a hashed stream at offset 100000 plus age and experience (not saved). Add the offset to `RULES.md` section 3 and `ARCHITECTURE.md` section 9.
- Small game effects through existing sim hooks (`engine/game.go`): shot badges add to that shot kind's make chance, playmaking badges lower turnovers and raise assists, defense badges add to team defense, Glass Cleaner to offensive rebounds, Star raises shot share, Leader a tiny team boost; Mentor +5% growth for teammates 24 and under (through the training weights / growth path). All as tunables.
- API and screens: `badges` on the player page (name, group, tier, rule, effect) and a count on roster rows; chips in the drawer; badge filter on Leaders. No badges for draft prospects.
- Measure: points, home wins, FT%/3P% before and after (`-mode sanity`); badges per tier league-wide; `TestLongStability` must pass.

### Piece 3: coaches, systems and roster fit (large)
- `engine/coach.go` (new): `Coach{Name, Offense, Defense, Development, System}`, fictional names in both modes, no salary. Saved `Team.Coach` and an offseason coach pool: **SaveVersion 3 -> 4** with an upgrade that gives every team a generated coach (`RULES.md` section 4). Random stream offset 110000.
- `engine/system.go` (new): six systems of our own (Balanced, Pace and Space, Run and Gun, Inside-Out, Star-Led, Defense First), each setting pace (`possMean`), three-point share (`threeShotWt`), star usage (`shootExp`) and defensive effort, and naming the ratings and badges it needs.
- Fit: grade A to D per player, team fit = minutes-weighted average of players with minutes; small effect (decision 4). Running a system other than the coach's favourite costs fit. Coach Offense/Defense small game effect; Development per decision 2 (feeds training growth).
- Offseason only: the user may fire the coach and hire from the pool; computer teams replace weak coaches.
- API and screens: Coach page (coach, system picker, team fit, player grades with reasons), fit grades on the Lineup page, hiring step in the offseason flow.
- Measure: scoring, home-win rate and the spread of wins before and after; `TestLongStability`.

## 15. Build plan for morale and trade requests (owner approved 2026-11-16)

Owner choices: morale moves week by week (saved); a small on-court effect measured against the league average (about +-1 point of shooting at the extremes); a trade request builds pressure (known league-wide, so his trade value to computer teams drops a little; if he stays, his mood sinks further and teammates dip slightly; trading him or fixing his situation ends it).
- `engine/morale.go` (new): saved `Player.Morale` (int, -50..+50, zero = content, omitempty, no version bump) and `Player.TradeRequest` (omitempty). Each sim week morale drifts part of the way toward a target built from role vs minutes, team winning, pay vs market value, years with the team, weighted by the player's motivations (piece 2), plus Leader teammates. Offseason events: re-signed or extended (up), traded (back toward content). Random stream offset 120000 (timing of requests).
- Effects: game make chance centred on the league mean; low morale pushes the stance toward "test" and raises extension asks; a request lowers his trade value to computer teams; computer teams move their own requesters more readily.
- API and screens: `morale` (score, label, trend, reasons, tradeRequest) on the player page and roster rows, team morale on the team page, a request flag on trade screens, an event in the existing transactions/news list.
- Measure: sanity before/after, morale spread and requests per season, `TestLongStability` and `TestTeamBalance` with no limit changes.

## 16. Build plan for draft-night trades and the trade assistant (owner approved 2026-11-16)

Found on checking: `TradeWindowOpen` (engine/trade.go) closes trades for the whole draft and between the end of the playoffs and the offseason; the draft already lets a pick's owner select (`PickOwner`), so trading picks during the draft mostly needs the window opened. The trade screen shows each team's block, an accept/reject evaluation and a counter, but not what a team wants or who the user should move.

Owner choices: (1) trades open during the draft, including this year's unused picks and just-drafted players, and a computer team may offer to trade up when the user is on the clock; (2) on another team: a needs panel (direction, what they value, missing positions/skills) plus "What would it take?" on any of their players, which builds the package from the user's roster they would accept; (3) a built-in advisor (rules, offline, advice only) labelling each of the user's players Keep / Shop / Sell with a reason.

**Contract for piece B (as briefed to the helper):** new `engine/assistant.go` (no saved fields, deterministic, tunables in `AdvisorTuning`). Routes: `GET /api/trade/needs/{teamId}` → `{team, direction:{key,label}, values:[..], lacks:[..], summary}`; `GET /api/trade/whatwouldittake/{playerId}` → `{player, team, possible, reason, packages:[{label, give:[..], receive:[..], note, deal}]}` where `deal` is a body the trade evaluate/execute routes accept and every package must pass `EvaluateTrade` and `ValidateDeal` (bounded search, at most 3 outgoing players and 2 picks, up to 3 alternatives); `GET /api/trade/advisor` → `{players:[{id,name,pos,age,ovr,advice:"keep"|"shop"|"sell",reasons}], summary}` for the user team. Screens: "What they want" panel on the Trade page for the selected partner; "What would it take?" on their players with "Load this offer"; the same action from the drawer of a computer team's player and from Players page rows (`/trade?team=<id>&want=<playerId>`); advisor chips (Keep green, Shop amber, Sell red) on the user's side of the Trade page and in the drawer. Tests: every package accepted (several seeds), impossible case has a reason, advisor cases (rebuilding team's old expensive vet sells, young cornerstone keeps, requester sells/shops), speed budget, API keys, no impact.

Pieces, in order (shared files): A. draft-night trades (`feat/draft-trades`); C. player search (owner asked 2026-11-16: no search existed; a search box in the top bar plus a Players page filtering every player in the league and free agency by name, team, position, age, overall, contract, badge, morale/trade request, sortable; `GET /api/players` with query parameters; prospects excluded, as their true values are secret); B. trade assistant (`feat/trade-assistant`), whose "What would it take?" can then start from a search result.

## 17. Build plan for the assistant GM (owner approved 2026-11-17)

Owner's words: improve the manager's assistant so it gives suggestions, can run the market and do trades for me, with an auto mode. Not an AI chat: rules in the engine, offline, like the trade advisor.

- `engine/gm.go` (new) with `engine/gm_test.go`. Saved `League.GM` (omitempty, zero value = everything off = today's behaviour, no version bump): `Plan` ("" = Balanced, `win_now`, `rebuild`), `Auto` switches per area (`Lineup`, `Training`, `Contracts`, `FreeAgency`, `Draft`; there is NO auto switch for trades), `Log` (newest 200 entries: year, day, area, text).
- `Suggestions()`: a list of `{id, area, title, reasons, action}` built from existing engine functions, never from `Impact` or true prospect values (draft suggestions use the user's scouting ranges only): lineup (`AutoLineup` differs from the custom one), training (`autoFocus`), contracts (re-sign or extend when worth the ask and the stance allows, release clear dead weight), free agency (targets from `NeedsOf` lacks, cap room and exception, offer at the ask), draft (best prospect by scouting range midpoints, tilted by the plan), trades (Sell/Shop players from `AdvisorOf` with the best `FindOffers` package; upgrades at lacked spots through `WhatWouldItTake`).
- `ApplySuggestion(id)` runs the matching existing engine call (`SetLineup`, `SetFocus`, `ReSign`, `Extend`, `MakeOffer`, `DraftPick`, `ExecuteDeal`) and logs it. Auto mode: at the natural moments (each sim day for lineup, each offseason step for contracts and training, each free agency day, each user pick) the engine applies that area's suggestions and logs them. Trades are suggestions only; in auto mode a trade suggestion pauses the sim like a computer offer does.
- Random-free if possible; if a tie-break needs randomness use stream 140000 and record it in `RULES.md` section 3 and `ARCHITECTURE.md` section 9.
- API: `GET /api/gm` (plan, auto switches, suggestions, log), `POST /api/gm/settings`, `POST /api/gm/apply {id}`. Screens: an Assistant page (plan picker, switches, suggestion cards with "Do it", the log), a count badge in the nav, a short list on the Dashboard.
- Measure: a hands-off team with every auto switch on over six seasons against the same team run by the computer logic (`Offseason()` path) and against a hands-off team today (4-78 in problem 7); it should land near an average computer team.
- Suggested split: piece 1 engine + API for suggestions and apply (no auto), piece 2 auto mode and the log, piece 3 screens; or one helper for engine/API and one for screens with the JSON contract written first.

## 18. Build plan for owner goals and finances (owner approved 2026-11-17)

Owner's choices are in section 4. This is the piece that gives the luxury tax and dead money a real cost (problem 8).

- `engine/owner.go` (new) with `engine/owner_test.go`. Saved `League.Owner *OwnerState` (nil = feature not started = today's behaviour; created for a new league and lazily for an old save at the next season start, so no version bump unless an old save would be wrong).
- **Owner:** a fictional name and a personality (`win_now`, `patient`, `cheap`) per team, hashed from seed and team id with stream 140000 (record it in `RULES.md` section 3 and `ARCHITECTURE.md` section 9; next free becomes 150000). Only the user's team's owner acts in this version; the others exist so a fired user can read who he would work for.
- **Money (user's team only):** each season `Revenue = market base (hashed per team, three sizes) + per home win + per playoff home game`, `Costs = payroll (including dead money) + luxury tax`. `Budget` for next season's payroll is set by the owner from revenue and personality (cheap: below the tax line; win-now: may allow the tax when contending). A ledger row per season is saved. All numbers in `OwnerTuning`, scaled so an average team at the cap roughly breaks even.
- **Goals:** set at the start of each season from the roster's standing (`TeamStatusOf`, top-eight rank), never asking a rebuilding roster for a title: one results goal (wins or playoff round), one money goal (stay within budget, or stay under the tax, or no loss), one building goal (a player 24 or under improves by N, or keep the star, or a lottery pick during a rebuild). Each has a weight from the personality.
- **Trust:** 0 to 100, starts at 60. Moves at season end from each goal met or missed times its weight, plus small in-season moves (a long losing run against expectations; going over budget). At 0, or after `OwnerTuning.BadSeasons` failed seasons in a row below a line, the user is fired at the end of the season: phase flow shows a "You were let go" step with the teams that are hiring (the worst three by trust-free rule: bottom records without the user), and `League.UserTeamID` moves; a new owner, trust 60, new goals. `Options.NoFiring` (false = firing on... careful: name it so false is the OLD behaviour, i.e. the saved default for old saves must be no firing: use `Options.Firing` true only for new leagues, or keep `Owner` nil for old saves until the user opts in on the Settings page).
- **Effects on the game:** the budget limits the user's signings and trades softly: going over budget is allowed but costs trust each week it lasts and at season end; the hard rules (cap, tax line, hard ceiling) stay as they are. Computer teams are untouched, so league balance and the stability tests must not move (verify a league where the user does nothing is byte-identical in game results).
- **Assistant GM:** suggestions respect the budget (free agency and re-sign limits use the lower of the tax guard and the budget), and the Assistant page shows the goals.
- API: `GET /api/owner` (owner, personality, trust with label and trend, goals with progress, budget, this season's projected revenue/costs/profit, ledger, messages), `POST /api/owner/job {teamId}` after being fired, `owner:{trust, alert}` in `/api/state`. Screens: an Owner page (goals, trust meter, money), a Dashboard card, a budget marker on `PayrollBar`, the fired step with job choices, the Settings switch.
- Measure: six seasons hands-off, with the assistant on auto, and a deliberately overspending run; report trust by season and that a sensible GM is not fired while a 15-win overspender is.
- Split: helper 1 engine + API (contract written first by the main session), helper 2 screens.

## 19. Build plan for the news feed and awards (owner approved 2026-11-17)

Owner's choices: the full award set; news about the whole league with the user's team marked; a News page with filters plus a five-story card on the Dashboard.

- **Awards** (`engine/awards.go`, tuning block `AwardTuning`): the existing MVP, scoring leader and Finals MVP stay. New at the end of the regular season: Rookie of the Year, Defensive Player of the Year (visible defence ratings, minutes and team results, because steals and blocks are not tracked; never `Impact`), Sixth Man (not in his team's top five by minutes), Most Improved (against last season's career row), Coach of the Year, three All-League teams (two guards, two forwards, one centre each) and one All-Rookie team. Saved inside `Season.Awards` and `SeasonRecord` (new fields, zero value = none, no `SaveVersion` bump). A player's award list is derived from the records, not saved.
- **News** (`engine/news.go`, tuning block `NewsTuning`): saved `League.News []NewsItem` (omitempty, newest 400 kept; nil in an old save). The engine writes the sentence when the thing happens. Kinds: trade, signing, release, injury, request, game (big scoring nights), streak, playoffs, draft, award, retire, coach, league. No random numbers, so no new stream and no change to results for a seed. The older `League.Events` and the `events` key of `/api/transactions` stay as they are.
- **API contract** (additive): `GET /api/news?filter=<key>&limit=<n>` returns `{items:[{id, year, day, stage, kind, text, big, mine, teams:[team], players:[{id, name}]}], filters:[{key, label, count}], total}` (day is 1-based, 0 outside the season; filters all, mine, trades, signings, injuries, games, awards, draft). `/api/history` season rows gain `awards:{roy, dpoy, sixthMan, mip, coach:{name, team, w, l}, allLeague:[[award]], allRookie:[award]}` and the response gains `current:{year, awards}|null` for a season whose awards are decided but not yet archived. The player page gains `awards:[{year, title}]`. Every new response goes through `checkNoImpact`.
- **Screens**: `web/src/pages/News.tsx` at `/news` (top menu link), a News card on the Dashboard, the new awards on the History page, an awards list on the player page.
- **Measuring**: `cmd/sim -mode news` prints stories per kind per season, to keep the volume sane.

## 20. Build plan for the real-league start year (owner asked 2026-11-17)

Owner's words: "the ability to start the league from 2010 to 2026". The CSVs in `data/real/` already hold every season through 2025-26 (plus a few games of 2026-27, not usable); only the code fixed the start at 2010-11. No download. Order agreed with the owner: 1 start year (this section), 2 real head coaches in real mode (owner chose "download it"; ask about the exact source before fetching), 3 "Find an upgrade" for one of your players (better players at his position, who is being shopped, a package for each; rules, no AI).

A "season" is named by its ending year, as in the data: 2011 = 2010-11. Allowed start seasons: 2011 to 2026.

Engine (`engine/realdata.go`, `engine/realteams.go`, `engine/realseason.go`):
- `NewRealLeagueSeason(dataDir, seed, season)`; `NewRealLeague(dataDir, seed)` stays and means season 2011, with identical results to before (same seed, same league).
- Teams per season: the 30 franchises with that season's abbreviation, city and name (NJN to BRK from 2013, NOH to NOP from 2014, CHA Bobcats to CHO Hornets from 2015). Team index order is fixed by franchise (the 2011 order: West 0-14, East 15-29), so a franchise keeps its id whatever the season. `RealTeamAbbrevsFor(season)`; `RealTeamAbbrevs()` stays (2011).
- `RealSeasons(dataDir) ([]RealSeasonInfo, error)`: `{Season int, Label string, Teams []RealTeamInfo{Abbr, City, Name}}` for 2011..2026 without building leagues (cheap).
- `SeasonLabel(season) string` ("2010-11") lives in `engine/realseason.go`; the OWNER writes its body (Learn by Doing). Helpers call it and do not edit that file.
- Only draft classes of the start season's year and later are stored. Later drafts with no data are generated rookies, as today.
- Ceilings: a young player's potential comes from his best later real season ("hindsight"). Near the end of the data there are no later seasons, so the ceiling is a blend: weight w = (full seasons of data after the start season) / (seasons until he turns `Progression.PotentialEqualAge`), capped at 1; potential = w x hindsight + (1 - w) x a projection from age and current overall taken from the same growth numbers the fictional generator uses. For 2011 w is 1 for everyone, so nothing changes. Same rule for draft prospects.
- Saved field `League.RealSeason int` (`omitempty`; 0 in an old save or a fictional league; an old real save means 2011). No `SaveVersion` bump (zero value = old behaviour). No new random stream.
- `cmd/realcheck -season N` (default 2011) so each start year can be compared with its real results.

API contract (exact):
- `GET /api/meta` gains `realSeasons: [{season: 2026, label: "2025-26", teams: Team[]}, ...]`, newest first, all sixteen; `Team` is the existing team object (`id, abbr, city, name, fullName, primary, secondary, conf, confName`). `realTeams` stays (the 2011 list). `realAvailable` unchanged.
- `POST /api/new {mode, seed, team, season?}`: `season` only read when `mode` is `real`; missing or 0 means 2011; outside 2011..2026 is a 400 with a sentence. Returns the state as now.
- `GET /api/state` gains `realSeason` (number, 0 for fictional).
- Team abbreviation and colours of a loaded real league come from `League.RealSeason` (0 = 2011), not from the 2011 table; colours for BRK, NOP and CHO are added.

Screens (`web/src/pages/Start.tsx`, `web/src/api.ts`, `web/src/pages/Trade.tsx`): the "Real 2010-11 league" button becomes "Real league" with a season picker (default the newest, 2025-26) and the team grid shows that season's teams; `Trade.tsx` takes its team list from the loaded league (`/api/teams`), not from `meta.realTeams`.

Known limits to state in the report: a player drafted before the start season who first played after it is missing; photos exist only for players who had one downloaded; the salary cap is the game's fixed cap in every year; coaches stay fictional until piece 2.

## 21. Build plan for real head coaches (owner asked 2026-11-17)

Real-data leagues get the real head coach of each team for the chosen start season. Data: private `data/real/coaches.csv` (`season,abbreviation,coach,birth_year`; 480 rows, the opening-day head coach of each team for seasons 2011 to 2026), written from memory by the main session on 2026-11-17 because the owner chose "no download". It may hold a few mistakes; the owner can correct it by hand. Never committed (inside `data/real/`).

- New `engine/realcoaches.go` (+ test). The file is optional: without it, or for a team with no row, the coach stays the generated one, exactly as before.
- After `initCoaches` in `NewRealLeagueSeason`: name from the file; age = season - birth_year (kept generated if the year is missing).
- Ratings from results, with hindsight like the players: over all of the coach's rows in the file, the average of his teams' offensive and defensive rating against that season's league average (`Team Summaries.csv` `o_rtg`, `d_rtg`, in league standard deviations), shrunk towards zero by seasons / (seasons + `RealCoachShrink`) because players explain most of a team's rating, then mapped onto the generated coaches' scale (`CoachTuning.RatingMean`, `RatingSD`, min, max). Development stays the generated draw.
- Favourite system from the same teams' average pace and three-point rate (`pace`, `x3p_ar`) and the offence/defence split, mapped to one of the six system keys; "balanced" when nothing stands out.
- No new random stream, no saved field (a coach is already saved as `Team.Coach`), no API or screen change. The coach pool and later hirings stay generated coaches.
- Follow-up idea, not in this piece: real out-of-work coaches in the hiring pool.

## 22. Build plan for "Find an upgrade" (owner asked 2026-11-17)

Owner's words: "if I want to upgrade for this player, and trade blocks and everything". Chosen version: per player. On one of your players you press "Find an upgrade"; the game lists better players at his position on computer teams, marks the ones their team is shopping, and shows a package that includes your player and that the other team would accept. Rules only, no AI, read-only: no saved field, no random stream, never reads `Impact`.

Engine (`engine/upgrade.go` + test; small refactors in `engine/assistant.go` allowed if `WhatWouldItTake` and `AdvisorOf` keep returning exactly what they return now):
- `FindUpgrades(playerID) (UpgradeResult, error)`: error if the player is not on the user's team. Not possible (with a sentence) when trades are closed.
- Candidates: players on computer teams who can play his position (main or alternative position matches his main position), visible overall at least `UpgradeTuning.MinGain` (2) above his, not out injured for more than `UpgradeTuning.MaxInjuryDays`. Keep the best `UpgradeTuning.MaxCandidates` (12) by a score of gain, with shopped players favoured.
- Shopped: the Keep / Shop / Sell rule of the advisor applied to the other team (advice shop or sell), with its first reason as `shopReason`.
- Package: the cheapest package (same search and acceptance test as `WhatWouldItTake`) that MUST include the selected player; candidates with none are returned as not possible with the reason.
- Order of the list: possible first; then shopped first; then larger gain; ties by player id.
- Speed: a full league answer in about 2 seconds or less on a quiet machine; a test guards a generous limit.

API contract (exact): `GET /api/trade/upgrade/{playerId}` returns
`{player: TradeAssetRow, possible: boolean, reason: string, upgrades: [{player: TradeAssetRow, team: Team, direction: TeamStatus, gain: number, shopped: boolean, shopReason: string, possible: boolean, reason: string, package?: TakePackage}]}`.
`TradeAssetRow`, `Team`, `TeamStatus` and `TakePackage` (`{label, give, receive, note, cost, cheapest, deal:{moves}}`) are the existing objects, built by the same functions `/api/trade/whatwouldittake/{id}` and `/api/trade/find` use. `package` is absent when `possible` is false. `upgrades` is `[]`, never null. 400 with a sentence for a player who is not on the user's team or does not exist.

Screens (`web/src/api.ts`, `web/src/PlayerDrawer.tsx`, `web/src/pages/Trade.tsx`, new `web/src/UpgradeFinder.tsx`): a "Find an upgrade" button in the drawer of one of your players, beside "See offers for him" (`/trade?upgrade=<playerId>`); the Trade page then shows an "Upgrades for <name>" panel: one row per candidate (name link, team, position, age, OVR with the gain, a "Shopped" chip with the reason as its title, what you give and get, the note) and "Load this offer", which fills the trade builder the way the finder's button does. Not-possible candidates are listed below, greyed, with the reason. Colour rule: orange for the action button only; chips through `Chip`.

## 23. Build plan for real-life ratings at the start year (owner asked and approved 2026-11-20)

Owner's answers (2026-11-20): reference list from memory, yes; small correction file, yes (built now, filled only where the formula misses).

Owner's words: "it might be accurate to the database, but it is not accurate to the real thing ... it should have some sort of resemblance when we are starting from that particular year ... we need to fix the data entirely." Goal: a real league started in any season 2011 to 2026 shows players roughly where they really stood that season (stars at the top, starters in the middle, bench players low).

What was seen (main session, 2026-11-20, seed 1, `NewRealLeagueSeason(2018)`): Warriors Curry 93, Durant 87, David West (37, 14 minutes a game) 81, Jordan Bell (rookie, 14 min) 77, Pachulia 75, Draymond Green 74, Klay Thompson 66, Iguodala 57. League: Harden 97, Davis 94, LeBron 89, Westbrook 82; Montrezl Harrell 82 and Greg Monroe 80 in the top 30.

Causes in `engine/realdata.go` (`rate`, `valueZ`, `baseRatings`):
1. Per-minute numbers only: the value score is BPM, WS/48 and PER, so 14 efficient minutes beat 35 minutes as a starter (West BPM 3.1 vs Klay -0.4). Volume columns already loaded (`vorp`, `ws`, `g`, `gs`) are unused.
2. The low-minute discount (`ShrinkPower`) uses season minutes against `MinQual` 500, so 800 to 1,000-minute bench players count in full.
3. Box-score defence (DBPM, steals, blocks, DWS) misses perimeter defenders (Klay defence 40).
4. Rebounds and blocks lift big men (open problem "generous ratings for low-minute big men").
5. The top is compressed (`CompressZ` 1.8): LeBron (BPM 8.7, VORP 8.2) ends 89.

Steps:
1. **Measuring tool (permanent).** `go run ./cmd/sim -mode realratings -season Y [-team NAME]` prints a team's roster and the league top 40 with minutes a game and VORP, and a summary line per season for `-season all`: (a) how many of the reference top 15 are in the game's top 15 and top 30; (b) players under 20 minutes a game inside the top 40; (c) correlation of overall with VORP. Replaces throwaway programs; every later step is measured with it.
2. **Reference list (private, from memory, no download).** `data/real/standing.csv`: season, player_id, band (`top` = All-NBA that season, 15 a season; optionally `starter`). Written by the main session from memory like `coaches.csv`; may hold a few mistakes, the owner can edit it. Used only by the measuring tool and a test that skips without it; never by the game.
3. **Formula change.** Value score gets a volume part (VORP and total win shares percentiles, minutes a game) beside the per-minute part; the low-minute discount uses minutes a game (full weight from about 28) as well as season minutes; positions compared within guards / wings / bigs for the box part; top compression rechecked. All numbers in `RealTuning`. Tuned by running 2 to 3 candidate settings in one script run, not by an agent watching.
4. **Small correction file (owner's choice, optional).** `data/real/standing.csv` may also give a target overall for a few players the stats cannot see (perimeter defenders like Klay); applied after the formula, ratings keep their shape. Only where the formula misses the reference band.
5. **Checks.** Targets: Warriors 2018 Curry and Durant 92+, Klay and Draymond 80 to 87, West and Bell 70 or less; across 2011 to 2026 at least 11 of the reference 15 in the game's top 30 every season; no player under 20 minutes a game in the top 40; `realcheck -runs 10` win error for 2011 and 2018 no worse than before (measure "before" first); `go vet`, `go test` once at the end; one browser pass (start a 2018 real league on port 8097, open the Warriors roster).

No saved field, no save version change, no new random stream: ratings are made when a real league is created, so existing saves keep their ratings; only new real leagues change. Files: `engine/realdata.go` (+ test), `cmd/sim` (new mode), `ARCHITECTURE.md`, this file. Not in this piece: how ratings move in later simulated seasons (check once after, with one 2018 league simmed a season).

Owner, 2026-11-21: "do not make it specific for the 2018 season, make it for all seasons." Settings are chosen by the all-seasons numbers only; the Warriors 2018 stay a printed example, not a target or a test.

**Part B, later rookie classes (owner, 2026-11-21):** "rookies like Anthony Edwards do not develop into the players they became ... one of the main issues, the later rookie classes." How a real prospect gets his ceiling (`prospect`, `ceilingFor`, `ceilingWeight`, `projectedPotential` in `engine/realdata.go`): rookie ratings from his first real season minus `RookieDrop` 4; ceiling = his best later rated season (hindsight peak), blurred by `PotentialBlurSD` 4, then blended with a plain projection (overall + 1.5 a year to 28) by weight = seasons of data after his first / years until 27. Edwards (first season 2021, age 19): weight 5/8, so 3/8 of his ceiling is the plain projection even though his real peak is already in the data; the hindsight peak itself comes from the per-minute formula that underrates high-volume young scorers (part A); the blur can lower it by 4 or more; then the sim's growth must still reach it. Steps:
1. Measure first (after part A): for draft classes 2015 to 2023, each top-14 pick's rookie overall, hindsight peak, stored ceiling, and the overall he reaches after 3 to 5 simulated seasons in a 2011 and a 2016 league (3 seeds), against his real peak; list the biggest shortfalls.
2. Likely fixes, in order: (a) part A's volume term raises the peaks of high-volume young stars; (b) the projection may only add room, never pull a ceiling below a peak the data already shows (ceiling = at least the blurred hindsight peak); (c) check the sim's growth reaches ceilings for real prospects (development target 55 to 65% within 4 points); (d) owner choice if still short: blur only upward for players whose real peak is top-15 standing.
3. Check: real top-15 players from the 2015-2023 classes reach within about 5 of their real peak in most seeds; problem 1 (same stars every seed) not made worse (top-ten overlap measured as before).

**Part C, scouting-style ceilings for new classes (owner, 2026-11-21):** "how do they [NBA 2K] evaluate Cooper Flagg's potential ... we should do something like that for the rookie classes ... the database has potential max at 81 or 83 ... not ideal for a game that goes 10 to 20 seasons from the current season." Owner: plan it and proceed at once; more tokens allowed for this. Seen (seed 1, 2026 start, after part A): the 2026 class has no real season, so `prospect` makes placeholder players (Dybantsa #1 overall 47, ceiling 61); the 2025 class gets the plain projection (Flagg 74/88, Harper 67/81, Bailey 50/64, Johnson 48/62); low rookie minutes shrink their first-season rating.
How the console game does it, in short: a rookie's potential comes from his draft pedigree and scouting (where he was picked, his age, his tools), not only from his rookie numbers. Our version uses our own data as the scout:
1. **Pedigree table from the data.** For draft classes with at least six real seasons after (2011 to 2019), the distribution of each pick's real peak overall (part A formula) and of his rookie-season overall, by pick band (1, 2-3, 4-5, 6-10, 11-14, 15-30, 31-60), adjusted for age at the draft (younger = more room). Computed when a real league is built; numbers in `RealTuning`.
2. **Ceiling for young real players and prospects** = the trusted part of the hindsight peak (as now, weight = seasons seen / seasons needed) blended with a pedigree draw from his band (own seed per league and player, so stars differ between leagues), replacing the flat 1.5-a-year projection; never below a peak the data already shows, never below his overall.
3. **Rookie rating** for a prospect with no real season (2026 class and any later stored class): drawn from his band's rookie-overall distribution (position and shape from the generator), instead of the 36-overall placeholder; for a first season with few minutes, his rating is blended toward his band's rookie median by minutes played.
4. **After the data ends**, classes are generated as in the fictional game (two star prospects a class); check the star count holds.
Checks: in a 2026 league (3 seeds) the 2025 and 2026 top-3 picks get ceilings mostly 85 to 97 and differ between seeds; over 15 simulated seasons from 2026 the league keeps at least as many 90+ players as the fictional game does; in a 2016 league (3 seeds, 9 seasons) real 85+ players from the 2015-2023 classes reach within 5 of their real peak in most seeds (part B measure); top-ten overlap between seeds not worse.

Agents and token plan (one layer, named models, at most two at a time):
- Main session (Opus): writes `standing.csv` from memory, writes the two briefs with exact formula targets, reviews the diff and the tables only (no full-file reads), updates this file and commits.
- Writer helper (Sonnet): steps 1, 3 and 4 code, the test and `ARCHITECTURE.md`; may edit only `engine/realdata.go`, `engine/realdata_test.go`, `cmd/sim/*.go`, `ARCHITECTURE.md`. Returns a short report: what changed, the summary table, test result.
- Measurer helper (Haiku): runs the "before" numbers (tool, `realcheck` 2011 and 2018) and the final full check, one foreground job, returns tables only; no code edits.
- Saving tokens: the measuring tool prints compact tables; the writer runs the full test suite once at the end, in the background, and reports pass/fail lines only; the browser pass is one scripted run.

## 24. Map: 2K-style detailed ratings and tendencies (owner asked 2026-11-21, NOT approved, nothing built)

Owner's words: "we should be able to edit the player's overall directly, and the shooting tendencies and everything, all the metrics that are in 2K. Get it mapped once, and then we can do the rating rehaul."

Today: seven ratings (`Ratings` in `engine/player.go`), one tendency (`UsageTendency`, how often he shoots), a position-weighted overall computed from the seven, hidden `Impact`. The game sim (`engine/game.go`) reads only these. Commissioner mode (`EditPlayer` in `engine/commissioner.go`) edits the seven ratings, age, potential and healing, not the overall.

Proposed shape: about 35 detailed attributes in 2K's six groups, plus about 14 tendencies. Each of the seven current ratings becomes the weighted average of its group's attributes, so the sim behaves the same on day one; then the sim reads the detailed ones where a game event exists. The overall stays computed (position-weighted), and "set overall" moves every attribute by the same amount until the overall matches (the same loop the real-data formula uses).

| 2K attribute | Our group today | Sim would use it for | Real-data source (`data/real/`) |
|---|---|---|---|
| Close Shot, Layup | Inside | shots at the rim | 2P%, 2PA per 36 |
| Standing Dunk, Driving Dunk | Inside | rim finishing, and-ones | none (height/weight, ORB% as proxy) |
| Post Hook, Post Fade, Post Control | Inside | post-up shots | none (height + 2P% proxy) |
| Draw Foul | Inside | free-throw trips | FTA/FGA |
| Hands | Playmaking | turnovers on catches | TOV% |
| Mid-Range | Mid | mid shots | 2P% (non-rim not in data) |
| Free Throw | Mid | free throws | FT% (exact) |
| Three-Point | Three | threes | 3P%, 3PA rate |
| Shot IQ | (none) | shot quality | TS% minus shot mix |
| Offensive Consistency | (none) | game-to-game spread | none |
| Pass Accuracy, Pass Vision, Pass IQ | Playmaking | assists, turnovers | AST%, TOV% |
| Ball Handle, Speed with Ball | Playmaking | turnovers, drives | TOV%, AST% |
| Interior Defense | Defense | defending the rim | DBPM, BLK%, height |
| Perimeter Defense | Defense | defending shooters | DBPM, STL% (weak: stats miss it) |
| Help Defense IQ, Pass Perception | Defense | team defence, deflections | DWS, STL% |
| Steal | Defense | steals | STL% (exact) |
| Block | Defense | blocks | BLK% (exact) |
| Defensive Consistency | (none) | game-to-game spread | none |
| Offensive Rebound | Rebounding | offensive boards | ORB% (exact) |
| Defensive Rebound | Rebounding | defensive boards | DRB% (exact) |
| Speed, Acceleration | Athleticism | pace, drives, transition | none (age, STL%, FTr proxy) |
| Strength | Athleticism | post, rebounding fights | weight (career file) |
| Vertical | Athleticism | dunks, blocks, boards | none (BLK%, ORB% proxy) |
| Stamina | Athleticism | minutes before tiring | minutes a game |
| Hustle | Athleticism | loose balls | ORB%, STL% |
| Durability | Athleticism | injury chance | games played over seasons |
| Potential, Intangibles | Potential exists | growth | hindsight/pedigree (section 23) |

Tendencies (0 to 100): Shot (= today's `UsageTendency`), Three (3PA share, exact: `x3p_ar`), Mid-range, Drive / at the rim (2PA rate), Dunk (none), Post-up (none), Draw foul (FTr), Pass (AST%), Isolation (usage proxy), Steal (STL%), Block (BLK%), Foul (PF per 36, exact), Crash offensive glass (ORB%), Pull-up vs catch-and-shoot (none).

Phases (each its own piece, owner approves each):
1. **Set overall directly** (small, now possible): commissioner editor gets an "Overall" field; all seven ratings move by the same amount until the overall matches; potential kept at least the overall. No saved field change.
2. **Detailed attributes and tendencies stored** (save version 5, upgrade old saves by spreading each of the seven ratings onto its attributes): generated for fictional players, from stats for real players; the seven become group averages; proof that games come out the same for the same seed.
3. **Sim reads the details**: free throws, rim/post/mid/three shots, steals, blocks, offensive and defensive boards separately, shot choice from tendencies, stamina to minutes, durability to injuries. Retune with `cmd/sim -mode sanity` and `realcheck`.
4. **Screens**: player page in 2K groups, commissioner editor for every attribute, tendency and the overall.
5. **Rating overhaul** (section 23 formula) pointed at the detailed attributes.

**Phase 2 design (main session, 2026-11-21, owner said "start phase 2"):**
- The trimmed list, 22 attributes in the seven groups the game already has: Inside (Close Shot, Layup, Dunk, Post Scoring, Draw Foul), Mid (Mid-Range, Free Throw), Three (Three-Point), Playmaking (Pass Accuracy, Ball Handle, Pass Vision), Rebounding (Offensive Rebound, Defensive Rebound), Defense (Interior Defense, Perimeter Defense, Steal, Block), Athleticism (Speed, Strength, Vertical, Stamina, Durability). Seven tendencies besides the existing shot tendency (`UsageTendency`): Three, Mid-Range, Drive, Post-Up, Pass, Steal Gamble, Foul (0 to 100).
- Stored as offsets from the group rating: attribute = clamp(group rating + offset, 25, 99); each group's weighted offsets average 0. The seven ratings stay the stored truth, so the game sim, progression, editing and real-data code are untouched and games come out identical; attributes move with their group automatically. Phase 3 lets the sim read the attributes; phase 4 lets the owner edit one attribute (changing its offset and the group).
- Fictional players: offsets from position and ratings plus a per-player draw on a new stream (160000); tendencies from position, ratings and shot tendency. Real players: offsets and tendencies from stats and body (height `ht_in_in`, weight `wt` in `Player Career Info.csv`; FT%, FTr, AST%, TOV%, ORB%, DRB%, STL%, BLK%, PF, 3P attempt rate, minutes, games).
- Save version 5: old saves get attributes and tendencies on load (deterministic, same rule as new fictional players). No screen yet (phase 4); `cmd/sim -mode attributes` prints them for checking; the player API gains read-only `attributes` and `tendencies` so phase 4 can show them.

**Phase 3 design (main session, 2026-11-22, owner said "start phase 3"; branch `feat/attributes-sim`):** the possession model in `engine/game.go` reads the detailed attributes where a game event exists. Attribute = group + offset, and each group's offsets average 0, so league averages move little; base constants are retuned to keep them.
- Shot choice: inside / mid / three weights also follow the Drive+PostUp, MidRange and Three tendencies.
- Shot success: mid uses MidRange, three uses ThreePoint, inside uses a mix of CloseShot, Layup, Dunk and PostScoring weighted by his Drive and PostUp tendencies; the defence faced is the on-court minutes-weighted InteriorD for inside shots and PerimeterD for mid and three (instead of the one team Defense number).
- Free throws: chance from FreeThrow (not Mid); being fouled on an inside shot from DrawFoul; the defending team's Foul tendency raises the opponent's foul chance.
- Turnovers: BallHandle (not Playmaking); the defence's Steal and StealGamble raise the turnover chance, and a steal is credited to a defender (new stat).
- Blocks: part of the missed inside shots are blocks credited to a defender weighted by Block (new stat); team Block lowers inside success a little.
- Rebounds: OffRebound and DefRebound (and a little Strength) replace Rebounding on each side.
- Assists: PassVision and PassAccuracy replace Playmaking; the Pass tendency raises assist share.
- Stamina: a player above his stamina's minutes plays slightly worse; Durability scales injury chance (`engine/injury.go`); Speed adds a little pace.
- New box-score stats Stl and Blk (box score, season totals, player API; screens in phase 4); the Defensive Player award may use them.
- Checks: `cmd/sim -mode sanity` league averages stay near today's (about 110 points, FG 47%, 3P 36.6%, FT about 76%, offensive rebound rate, turnovers); `realcheck` MAE no worse than 6.05 (2011) / 6.39 (2018), plus new lines: correlation of simulated with real FT%, 3P attempt rate, offensive rebound %, assist %, steals and blocks per 36; long-stability and balance tests pass unedited. `TestAttributesDoNotChangeGames` was the phase-2 proof that attributes changed nothing; phase 3 changes games on purpose, so it is replaced by a determinism test (same seed, same results) with new recorded digests.

Owner's answers (2026-11-21): trimmed set (about 22 attributes + 8 tendencies, each changes something in the sim); phase 1 (set overall) now, first; section 23 parts B and C finish first, then the attribute work. Phase 1 started 2026-11-21 on `feat/real-standing` (same branch, separate files).

## 25. Build plan: change a player's position (owner asked 2026-11-21, "a core feature, like 2K")

Owner's answers: (1) the user changes the main and second position of his own players any time (player drawer); commissioner mode allows any player; (2) the overall is the overall AT HIS MAIN POSITION ONLY (2K style), not the best of his listed positions; (3) no effect on simulated games yet (revisit in attributes phase 3).
Design (main session):
- `Player.Overall()` becomes the overall at `Pos` (the per-position maths `overallAt` stays). To keep every overall the same on the day this lands: when a league is created (fictional generator, real data, generated rookies, prospects) and when an old save is loaded, each player's main position is set to the best-scoring of his listed positions (the old one moves to second). From then on only the user (or nobody) changes positions; progression never reorders them.
- Every place that relied on "best of listed positions" (real-data `rate` loop and `overallOfRatings`, trade value, automatic lineup, `dealEvenly`, awards, badges, the assistant) uses the new `Overall()` consistently; real start-year ratings must stay identical (`realratings -season all` line unchanged) because of the reorder.
- Engine `SetPositions(playerID, main, second)`: allowed for the user's own players, or any player in commissioner mode; not for draft prospects; second may be empty and must differ from main. `PlayerPositionPreview`: overall at each of the five positions.
- API: `POST /api/player/{id}/position {pos, alt}` returns the player page; the player page gains `posOverall: {PG, SG, SF, PF, C}`. Screen: in the drawer a "Position" control (main and second) that shows the overall at each position before saving, for the user's players (and any player with commissioner on).
- Same branch and save version as phase 2 (`feat/attributes`, version 5).
- **As built (main session decision after a helper found the first design changed games and league balance):** no reorder at all. Only players the user has moved get "overall at main position"; they carry `NaturalPos`/`NaturalAlt` (saved, omitempty), and badge caps, All-League groups and trade/upgrade fit keep using the natural position (`NatPos()`), so moving a player changes his shown overall and trade value but not games. Un-moved players keep the old best-of-listed overall. Moving back to the natural positions clears the flag. First design (global reorder + main-only for everyone) failed `TestAttributesDoNotChangeGames`, `TestUneditedPlayersUnchanged`, `TestTeamBalance` (a 74-8 team) and a GM test: ratings drift, so a stale main lowers overalls that drive rotations and computer decisions.

## 26. Build plan: fix two tests, defensive matchups, steals/blocks/deflections count (owner asked 2026-11-22)

Owner's words: "we can make edits in the test files ... add the impact of steals and blocks and [deflections] in the player, one of the most important steps ... the player that he is guarding, the field goal percentage, should also come into play."
1. **Tests (owner allowed edits):** `TestUneditedPlayersUnchanged` rewritten to compare, in the same run, a league where one player was edited with an identical league where nobody was: every other player ends the season the same (no recorded numbers). `TestFreeAgencyFlowAndOffers` picks its star free agent robustly (scan seeds from 21 up to the first with a free agent asking 8000 to 30000, or build one), so it no longer depends on one league.
2. **Matchups (main session defaults):** at the start of each game both sides match their five on-court players by lineup slot (PG guards PG ... C guards C; automatic lineups use `StarterSlots`); bench players take the slot of the starter they replace, by minutes share. Shot defence for a shot = `MatchupShare` (0.6) x the matchup defender's PerimeterD (mid, three) or InteriorD (inside) + the rest from the team's help defence as today. Blocks and steals are credited to the matchup defender with a higher weight than other defenders. New stat per player: defended field-goal attempts and makes (opponent FG% when he was the defender), in box scores and season totals.
3. **Deflections:** a new stat. On a possession, a defender may get a hand on the ball (chance from Steal, StealGamble and PerimeterD); some deflections become steals (as now), the rest only lower that shot's success a little. Counted per player.
4. **Count for the player:** Stl, Blk, deflections and defended FG% appear in season stats and the player API (`stl`, `blk`, `defl`, `dfga`, `dfgm`, `dfgPct`, per-game); the Defensive Player award uses them (with the existing visible-rating part); badges or trade value only if the measurements say they are needed (not in this piece).
5. **Checks:** league averages unchanged (`cmd/sim -mode sanity`: points ~110, FG 47%, 3P 36.6%, steals ~7.4, blocks ~4.7, deflections NBA-like ~14 per team); `realcheck` MAE no worse than 5.32 / 4.98; new: a strong perimeter defender lowers his man's FG% over many games (test); `TestTeamBalance` and `TestLongStability` pass unedited; save fields omitempty (version stays 5 unless RULES 4 says otherwise).

## Update log (newest first)

### 2026-12-17, browser edition built, committed and published on the owner's word
- Main session designed, reviewed and play-tested; a Sonnet helper wrote the first version. Main session then fixed two gaps in `worker.js` (a crashed engine left requests waiting forever; a failed autosave was dropped).
- Speed: the assistant's suggestion count (`GMCounts`) was 74% of every simmed day. `POST /api/sim` with `auto: true` now leaves it out and the app refetches the state when the sim window closes. Helps the normal edition too. Same league either way (`TestAutoSimSkipsAssistantCount`).
- Verified by the main session in the built-in browser on port 8097 (very busy machine): new league, all 16 nav pages, box score, autosave and refresh, full season, playoffs, draft after a mid-draft reload, free agency, season two, live game view, New league, replace warning, 375 px width. A season takes about 8 s of engine time in WebAssembly.
- Checks: `go vet` clean for both targets; full `go test ./... -count=1` passes (cmd/web 10.751s, engine 160.301s); `npm run build` and `npm run build:browser` pass. The real-data tests skip in this worktree (no `data/real/` here).
- Not tried: a real phone, Safari, Firefox, private browsing.

### 2026-11-22, matchups, deflections, NBA-style Defensive Player of the Year (section 26), committed and pushed on the owner's word
- Main session researched how the NBA picks the DPOY (media panel, top three 5/3/1, 65-game rule, winners mostly rim protectors from top defences, All-Defensive teams positionless since 2024) and set the design; Sonnet helper built it. `MatchupShare` 0.5 (0.6 made balance outliers 11-71 and 72-10), `MatchupCredit` 2.0, deflection coefficients cut (stronger ones widened win spread). Inside-shot 1.5x weight applied as x1.5 for PF/C because defended shots are not split by area.
- Tests: `TestUneditedPlayersUnchanged` now compares two leagues in one run; `TestFreeAgencyFlowAndOffers` finds a seed with a star free agent (`starPoolSeed`, 21 to 60); main session made `TestGMAutoFreeAgencyMakesOffersAndSigns` robust (every league checked fully, the release-and-offer idea required in at least one of seeds 2 to 6; seed 2 shows none, seed 3 shows 5; 33 s). New `engine/matchup_test.go` (PerimeterD 99 holds his man to ~46% FG vs ~51% for 25), DPOY tests, `cmd/web/news_test.go` checks `allDefensive` and `dpoyVotes`.
- Verified by the main session: `go vet ./...` clean; full `go test ./... -count=1 -timeout 30m` pass (engine 258 s, cmd/web 25 s); sanity PTS 111.4, FG 47.5, 3P 36.8, FT 79.1, TOV 13.9, STL 7.5, BLK 4.7, DEFL 13.7, home 56.0, defended FGA = FGA; realcheck 2018 MAE 5.01 (was 4.98). Reported by the helper: realcheck 2011 MAE 4.93 (was 5.32); seed-7 DPOYs C, PF, SF from defence ranks 1, 1, 10.

### 2026-11-22, attributes phase 3: the game sim reads attributes (committed with two failing tests)
- Sonnet helper, design in section 24 "Phase 3 design"; all coefficients in `GameTuning` (`engine/game.go`). New stats Stl, Blk, OReb (omitempty, no version bump); API `stl`, `blk`, `spg`, `bpg`.
- Reported by the helper, not re-run by the main session: sanity 8000 games before/after PTS 110.4/110.8, FG 47.3/47.3, 3P 36.8/36.6, FT 79.3/79.2, TOV 14.0/14.1, home 55.5/56.3, STL 7.4, BLK 4.7; realcheck MAE 2011 6.05 -> 5.32, 2018 6.53 -> 4.98; sim-vs-real correlations 2018 FT% .78 -> .86, 3PA rate .83 -> .91, ORB .68 -> .78, AST .89 -> .94, STL .91, BLK .83. `TestAttributesDoNotChangeGames` replaced by `TestGamesDeterministic`; new `TestAttributesSteerTheGame` and others. Full run: only the two tests in the TO DO list fail.

### 2026-11-22, test suite made faster (branch `perf/tests`, uncommitted)
- Owner: 12 minutes of checks is too long. Cause measured by the main session: 0 of 275 engine tests ran in parallel (sum of test times 691 s = wall 697 s) on a 4-core / 8-thread Intel i7 with 16 GB (15 GB in use: Docker, browser); real-data loading only ~64 s of it.
- Sonnet helper: `t.Parallel()` on 267 of 275 engine tests and all cmd/web tests; kept serial the tests that write package tuning globals or hooks (`InjuryTuning`, `Progression`, `MoraleTuning`, `MotivationTuning`, `NewsTuning`, `RealTuning`, `ownerOff`) and the wall-clock speed tests; `testing.Short()` skips the 20 tests of 5 s or more; finder work counters made atomic and `badgeIdx` built under `sync.Once` (no behaviour change); `readCSV` caches parsed rows per process (key path + size + mtime). `go test -race ./engine -short` clean (reported). Peak memory of the full run 1.18 GB (reported). realratings line unchanged (reported).
- Verified by the main session: quick `go test ./... -short -count=1` 68 s wall, full `go test ./... -count=1 -timeout 30m` 179 s wall (engine 178 s, cmd/web 18 s), all pass; load average rose from 2 to 23 during the full run.

### 2026-11-21, attributes phase 2 and position change built (uncommitted)
- Phase 2 (Sonnet helper): `engine/attributes.go`, `AttrOffsets [22]`, `Tendencies [7]`, `AttrTuning.Weights`, stream 160000 keyed by player id and name, real players from stats/height/weight, save v5 upgrade, player API `attributes`/`tendencies` (not for prospects), `cmd/sim -mode attributes`. `engine/coach_test.go` version check changed from `!= 4` to `< 4` (required by the bump). Main session re-ran the digest and save tests and the realratings line (unchanged) and read the Warriors 2018 table (Curry FT/3PT 99, Draymond pass vision 99, Looney stamina 99).
- Positions (Sonnet helper, two rounds, see section 25 "As built"): `engine/position.go`, `SetPositions`, `POST /api/player/{id}/position`, `posOverall`, `canSetPosition`, drawer Position panel with per-position overalls and "Overall 91 becomes 83" preview. Main session re-ran the four previously failing tests (pass, original values), the position engine and API tests, and read the screenshot. Helper browser pass: Kenji Marchetti PG 91 -> C 83 -> PG 91, badge count 33 throughout, no console errors.

### 2026-11-21, edited potential sticks; ratings tuned to a 2K-style reference (uncommitted)
- Owner: an edited potential went back down; ratings still not like the NBA. Choices: "he grows toward it"; "2K-style list from memory".
- Potential (Sonnet helper): cause was `Potential = Overall` from age 27 in `progression.go` and `inseason.go`. New saved `Player.EditedCeiling` (omitempty, no version bump per RULES 4 rule 2). Un-edited players unchanged (seed-7 digest equal to main, `TestUneditedPlayersUnchanged`). Main session browser pass on 8097: 34-year-old set to potential 81, at day 60 still 81 and overall 71 -> 72 while other 33-year-olds fell.
- Ratings (Sonnet helper; main session re-ran the tools and got the same numbers): `VolPPG` 0.6, `PrevWeight` 0.2, `BoxWeight` 0.1, `VolWeight` 0.65, `VolVORP` 0.8, injury blend (`InjuryGames` 45, `InjuryMPG` 24). Spearman with the 2K list: 2014 0.81 -> 0.85, 2018 0.73 -> 0.88, 2022 0.77 -> 0.91, 2025 0.66 -> 0.77. Guard rails: All-NBA in top 15 10.9, worst top 30 12, under-20-mpg in top 40 0, corr with VORP 0.901 (limit 0.90, tight), realcheck MAE 2011 6.05, 2018 6.39. Davis 2026 65 -> 82. Rookies (`realrookies` 2016): 10 of 12 real-85+ within 5 in most seeds, shortfall 2.9.
- A helper's full test run failed `TestRealStandingMatchesReference` because it ran while the ratings helper was mid-change; re-run by the main session on the finished code: pass.

### 2026-11-21, real-life ratings (section 23 A, B, C) and set overall (section 24 phase 1) built, uncommitted
- Part A (Sonnet helper, checked by the main session): value score gets a volume part (VORP, total WS, minutes a game), shrink by minutes a game and games, box percentile within guards/wings/bigs, top stretched (`CompressZ` 1.5, slope 1.35). `cmd/sim -mode realratings`. All seasons 2011-2025: All-NBA players in game top 15 9.6 -> 10.8, in top 30 worst season 10 -> 12, under-20-mpg players in top 40 3.2 -> 0, corr(overall, VORP) 0.84 -> 0.93. `realcheck -runs 10`: 2011 MAE 6.79 -> 6.74, 2018 8.28 -> 6.51. Klay 70, Draymond 75 in 2018 (stats miss perimeter defence; target file can fix). `standing.csv` targets give Impact 0 (main session change).
- Parts B and C (Sonnet helper; main session re-ran `realrookies` and got the same summary): real players' growth target uses `RealImpactMult` 0.25 instead of 2.0 x Impact, `RealCeilingOffset` 1, smaller minutes penalty; pedigree table by pick band from the 2011-2019 classes gives ceilings and rookie ratings for classes without data (`engine/realprospect.go`, stream salt 150000, next free 160000). 2016 start, 3 seeds: real 85+ draftees within 5 of real peak in most seeds 6 -> 13 of 14, mean shortfall 6.1 -> 2.8. 2026 start: Flagg ceiling 94/97/97 by seed, Dybantsa 92/97/82 (was 61); 90+ players per year 11.0 vs fictional 9.7, no collapse by 2040. Not met: Brunson (pick 33) 18 short in one seed; `TestRealCeilingBlend` kept, so a fully trusted ceiling can sit a few points under the real peak.
- Set overall directly (Sonnet helper): `PlayerEdit.Overall`, editor field, tests; main session re-ran the engine tests and read the screenshot (71 -> 81).
- Verified by the main session: `go vet ./...` clean; helper's full `go test ./... -count=1` pass (engine 374 s) reported, not re-run; targeted tests re-run pass; browser pass on 8097 (2026 real league, Dallas roster, Flagg 74/94, no console errors, no Impact in the API), server stopped. Not tried: a ratings-plus-overall edit in the browser.

### 2026-11-20, plan for real-life ratings (section 23), approved
- Owner said real-data ratings at a start year do not match real life (Golden State 2017-18). Main session measured with a throwaway program (deleted) and wrote section 23; owner approved it with both options. Owner also changed the commit rule: nothing is committed before the owner reviews it (CLAUDE.md). Separately, the owner asked to stop the Docker container `agentiq-keycloak` holding port 8080 (another project's Keycloak); stopped with `docker stop`, not removed.

### 2026-11-17, "Find an upgrade" built and merged locally
- Two Sonnet helpers against section 22 (engine + API; screens). Engine: `WhatWouldItTake`'s search moved into `takeSearch` with a "must include this player" option; `AdvisorOf` now calls `advisorFor(team)`, and `AdvisorRow.Against` holds the reasons to move a player (used for "Shopped"). The existing assistant and finder tests pass unedited.
- Reported by the engine helper (not re-run): 3 seeds x the user's five best players, every "possible" package (58 of 137 candidates) is a valid deal the other team accepts and holds the selected player; one answer takes 4 to 40 ms.
- Main session changes: the panel shows the API's own sentence when the list is empty ("Nobody at his position on another team is clearly better."); an OLD display bug fixed in `cmd/web/trade.go`: the deal evaluation sent the acceptance multiplier rounded to one decimal, so the Trade page could say "They accept" next to "They want at least 55.6" when 53.5 was the real bar (now two decimals, like the other verdict route).
- Verified by the main session: `go vet ./...` clean and `go test ./... -count=1` pass (engine 488 s, `cmd/web` 35 s), then `go test ./cmd/web/` again after the rounding fix (pass, 154 s on a busy machine). Browser on port 8097 (seed 1, team 3, day 10): from the Roster page, a player's drawer, "Find an upgrade", panel "Upgrades for Nikola Toure" with 6 offers and 4 Shopped chips at 1400 and 390 px, no sideways scroll; "Load this offer" filled the builder with a deal the Lions accept (meter 53.7 against 53.5 after the fix); Close keeps the loaded deal; the best player on the team gets only out-of-reach rows (franchise players) with their reasons; no console errors. Server stopped; port 8080 and `saves/league.json` untouched.
- Not tried: executing a loaded upgrade and watching the panel refresh; a real-data league; the 390 px layout by eye (the full-page screenshot was too long to read; checked by page probes only).

### 2026-11-17, real head coaches built and merged locally
- Owner changed the coach data choice from download to "write from memory" when shown the source. Main session wrote `data/real/coaches.csv` (480 rows, 98 coaches, opening-day head coach per team and season, birth years) and checked that every season and abbreviation matches `Team Abbrev.csv`. Names, stints and birth years are from memory and unverified.
- One Sonnet helper built `engine/realcoaches.go` and its test against section 21. Reported by it: system spread over the 98 coaches is balanced 34, defense_first 20, pace_space 15, inside_out 14, star_led 9, run_gun 6 after it lowered its thresholds; top by offence + defence are Mazzulla, Kerr, Rivers, Udoka, Snyder; bottom are Byron Scott, Stephen Silas, Keefe, Flip Saunders, Paul Silas. Coaches are matched by name only.
- Verified by the main session: read `applyRealCoaches`; `go vet ./...` clean and `go test ./... -count=1` pass (engine 480 s on a busy machine, `cmd/web` 63 s). Browser on port 8097 (1400 and 390 px): Coach page shows Steve Kerr (age 61, Pace and Space) for Golden State in a 2025-26 league and Erik Spoelstra (41, Defense First) for Miami in 2010-11, no console errors, no sideways scroll. Also tried, which was open from the start-year piece: a 2019-20 league saved, replaced by a fictional league and loaded again came back as 2019-20 with Brooklyn and its real coach. Server stopped; port 8080 and `saves/league.json` untouched.
- Not tried: firing or replacing a real coach in the offseason, a coach file with a wrong or missing row.

### 2026-11-17, real-league start year built and merged locally
- Owner asked for real coaches, newer data and a start anywhere from 2010 to 2026, plus an "upgrade this player" trade search. Found: `data/real/` already runs through 2025-26; only the code fixed 2010-11. Owner's choices: start year first; upgrade search per player; coach data by download.
- Built by two Sonnet helpers against section 20 (engine + API; screens). Main session read both diffs and changed one thing: a draft prospect's ceiling weight counts later seasons from his own first season, not from the league start (otherwise a 2025 draftee in a 2011 league kept a ceiling equal to his rookie rating). This changes late draft classes in a 2011 league; rosters at the start are unchanged.
- Reported by the engine helper (not re-run): the JSON of `NewRealLeague(dir, 7)` hashed the same before and after its change apart from the new `RealSeason` field (measured before the main session's prospect change). `realcheck -runs 5`: 2011 correlation 0.926, MAE 6.85, win SD 18.1 vs 13.0; 2016 0.898, 6.71, 17.4 vs 13.7; 2021 0.818, 8.92, 16.0 vs 9.8 (72-game real season, not comparable); 2026 0.930, 6.17, 18.3 vs 13.6. The 2011 MAE is higher than the 5.1 measured on 2026-11-14 with 10 runs; the league build is unchanged, so this is either the 5-run sample or the features added since (coaches, morale, owner). Not investigated.
- Verified by the main session: `go vet ./...` clean, `go test ./... -count=1` pass (engine 337 s, `cmd/web` 88 s) after the prospect change; web build. Browser pass on port 8097 at 1400 and 390 px: Start page picker lists 16 seasons, team grid switches (Brooklyn in 2026, New Jersey and Bobcats in 2012), a 2020 league started by clicking (state `realSeason` 2020); a 2026 league by API (seed 3, team 24): Dashboard, Trade (Brooklyn in the partner list, no New Jersey), Teams, Standings, Roster without sideways scroll; season simulated to the draft, 60 real 2026 prospects with ranges; no console errors. Server stopped; port 8080 and `saves/league.json` untouched.
- Seen and not fixed: in the 2026 league a 901-minute bench big (Paul Reed) rates 89 and Jalen Duren 89/98; the stats-to-ratings model flatters efficient low-minute big men (old model, more visible in recent seasons). `realcheck` assumes 82 games in short seasons (2012, 2020, 2021).
- `SeasonLabel`: offered to the owner as a Learn by Doing piece; the owner asked the main session to write it. Written with `engine/realseason_test.go`; `go vet`, the real-data engine tests and `go test ./cmd/web/` pass after it (the full suite ran before it). Merged to `main` locally, then pushed when the owner said so.
- Not tried: saving and loading a non-2011 real league through the app, several seasons from a late start (draft classes after 2026 are generated), photos coverage in late seasons, an old real save.

### 2026-11-17, small fixes batch (new session)
- Owner chose the small fixes batch and said yes to untracking the binary, then asked for the two Lineup items found in the browser pass to be fixed too.
- Done: Dashboard "League news" card moved below the Next game grid (the grid holds all six cards, so it is now the last card); `cmd/web/web` removed from git's tracking and added to `.gitignore` (file kept on disk; still present in older commits); orange replaced by blue info on the Lineup "Custom" chip and starter label, the Draft scouting dots and the POT bar; Lineup court out-of-position message moved inside the circle ("PG, not SG", amber, plus aria-label); Rotation table label renamed "Starting 5"; two duplicated paragraphs removed from section 0.
- Who did what: a Sonnet helper made the Dashboard, Draft and first Lineup edits (three files); the main session read its diff, made the two later Lineup edits (`CourtLineup.tsx`, `pages/Lineup.tsx`), the git change and the documents.
- Verified by the main session: `go vet ./...` clean and `go test ./... -count=1` pass (engine 355 s, `cmd/web` 29 s; started before the last two Lineup edits, which touch no Go code); `npx tsc --noEmit` and `npm run build` pass after the last edit. Browser pass on port 8097 (scratch save, seed 2, team 3, 1400 and 390 px): Dashboard card order, Lineup custom chip and label colours, Draft page with the blue POT bar, court with four starters deliberately out of position (message inside the circle and not covered), no console errors, no page-level sideways scroll. Server stopped afterwards; port 8080 and `saves/league.json` untouched.
- Not seen: a filled scouting dot (nothing was scouted in the run; it is a one-class change). Not fixed: at 390 px the avatar on a court spot covers part of the last name.
- Merged to `main` locally, then pushed the same day when the owner said "push it".

### 2026-11-17, news feed and awards pushed; owner moving to a new session
- Owner said "push this and we will move on to a new session". `main` pushed to origin with the news feed and awards and this handoff update. No work in progress, no server running on 8097, port 8080 and `saves/league.json` untouched. To play the new screens the owner runs `cd web && npm run build` and restarts their own server.

### 2026-11-17, news feed and awards built
- Two Sonnet helpers in parallel against the contract in section 19: one engine + API (`engine/awards.go`, `engine/news.go`, `cmd/web/news.go`, `cmd/sim/news.go`, one-line hooks in twelve engine files), one screens (`pages/News.tsx`, `NewsCard.tsx`, Dashboard card, History awards, drawer Awards block).
- Main session review: read `news.go`, the hooks and the handler; no `Impact`, no random draw. Fixed after the browser pass: streak and scoring-night stories flooded the feed (117 streak stories in two seasons), so thresholds raised (win streaks 10/15/20, losing 10/15, scoring nights from 50 points, headline at 60); coach changes after the Finals were labelled "playoffs" (now "offseason"); sentences now start with "The <team>".
- Seen by the main session: `go run ./cmd/sim -mode news -seed 1` gives 102, 113 and 125 stories for three seasons, spread over kinds. Browser pass on port 8097 (seed 3, team 4, two seasons, 1400 and 390 px): News page, filters, refresh after Continue, Dashboard card, History awards with the All-League fold-out, `current` awards after the regular season, player awards list; no console errors, no sideways scroll; 400 for a bad filter or limit. Season one has no Rookie of the Year or Most Improved (nobody is a rookie and there is no earlier season): shown as "-".
- Helper reported (not re-run by the main session): seed 1 and 2 results identical before and after over three seasons.
- Not tried: real-data mode; a save older than this feature loaded in the browser (covered by a unit test only). No release or trade-request story appeared in the runs (they need a player rated 70 or more, or the user's team).
- Checks run by the main session: full `go vet ./... && go test ./... -count=1` passed (engine 316.7 s, `cmd/web` 31.5 s) on the helpers' code; after the main session's fixes to `engine/news.go`, `go vet ./...`, `go test ./engine -run 'News|Award|OldSave'` and `go test ./cmd/...` passed again (the whole engine suite was not repeated). `npm run build` passed.

### 2026-11-17, pushed; news feed and awards started
- Owner said "push it, then do the news feed and awards". Checked that no private folders are tracked, then pushed `main` to origin: 974850d..8ac4a0a (assistant tuning, owner goals and finances, finder speed fix). Seen by the main session.
- Owner's choices for the new piece (asked as three either/or questions): full award set; whole-league news; News page plus Dashboard card. Plan and API contract written as section 19. Branch `feat/news-awards`. Nothing coded yet.


### 2026-11-17, trade finder cap-relief search made faster
- `TestFindOffersSpeed` (1 s per filter) had failed three times on a busy machine (relief 1.9 to 4.5 s; 0.34 s alone). One Sonnet helper profiled it: for the test's selection every relief candidate fails the salary rules, so each of 29 teams spent its whole budget of 4000 salary checks, each building an error sentence and recomputing payroll, after a stable sort of about 17,000 packages per team. Fix in `engine/finder.go`: `salaryFits` (the same test as `salaryProblem` without the message, payrolls computed once per team), a heap of (score, index) keys instead of the full sort (same order), buffers reused across teams. `FinderTuning` and the speed test are unchanged; the limit was not touched.
- New test `TestFindOffersWorkBounded` counts full deal checks and salary checks per call instead of time (any: 94 full checks, relief: 0 full and 116,000 salary checks).
- Helper reported: offers byte-identical before and after over seeds 1 to 3, user teams 0 and 3, six selections, all five filters (5,400 lines compared); full `go vet` and `go test ./... -count=1` pass (engine 251 s).
- Verified by the main session: `go vet ./...`; the finder and assistant engine tests pass; relief 57 ms and any 17 ms in the speed test. The full suite was not re-run by the main session after this change (engine-only change inside `finder.go`).

### 2026-11-17, owner goals and finances (section 18)
- Built by two Sonnet helpers (engine + API, then screens), with a second engine round after the main session's browser run. Owner's four choices are in section 4.
- Engine: `OwnerOf(team)` (name, personality, market size; hashed, stream 140000, nothing saved); `League.Owner` (pointer, created for a new league and lazily at the next `StartSeason` for an old save, no version bump); budget set each season from last season's revenue and the personality (floor: the salary cap; win-now may go over the tax line for a contender or buyer); revenue = market base (105/120/140 million) + 1.0M per home win + 2.5M per playoff home game; costs = salaries + dead money + luxury tax. Goals by roster rank (conference finals for the top 3, a playoff round for 4 to 8, playoffs for 9 to 14, else a wins total with a floor of 29 and "last season plus 4" after a losing year); money goal by situation (a payroll under 88% of the cap, 72% for a cheap owner, gets "put a real team on the floor"; over the tax line gets "get under the tax"; else stay within budget); building goal (a young player improves, keep the star, or for a rebuilding roster own the first-round pick and have two real prospects: 23 or under with overall 62+ or potential 74+ among the ten best). Trust: goals met and missed times weight and the personality's speed, a wins term around 38, a playoff bonus, weekly over-budget and one pace warning; losing patience (a season under 32 wins costs 6 x streak x speed, one rebuild year of grace, two for a patient owner, and a losing season never raises trust); **one season can cost at most 30 trust (main session's addition, so there is a warning season)**. Fired at trust 0 or after 3 missed results goals with trust under 25, unless `Options.NoFiring`. While fired the offseason guards refuse until `TakeJob`; jobs are the three worst records; the old team's lineup and system go back to automatic, proposals are dropped, trust restarts at 60. The assistant GM's money guards also respect the budget.
- Main session's finding that caused the second round: before it, a hands-off team (seed 2, team 3) was never let go in nine seasons and trust rose after a 24-58 season, because all three goals shrank with the roster.
- Verified by the main session: `go vet`, `go test ./... -count=1` pass on a quiet machine (engine 308 s, `cmd/web` 58 s; an earlier run on a busy machine failed only `TestFindOffersSpeed`, relief 1.88 s). Port 8097, seed 2, team 3: Owner page, Dashboard card and Team page budget mark at 1400 and 390 px; hands-off seasons 30-52 (trust 60 to 60, grace), 25-57 (60 to 30), 19-63 (30 to 0, let go); the let-go dialog on every page with three jobs; to-draft refused with the sentence (409), a team not on the list refused (400), job when not fired 409; "Take this job" clicked on the page moved the user to that team with trust 60, the offseason ran and the new season started with a roster of 13 and new goals; `noFiring` through the options API shows as `firing:false`; no console errors, no horizontal scroll, no impact key. Fixed by the main session: the doubled word in the market label.
- Measurement (main session ran `go run ./cmd/sim -mode owner` on the final code: seeds 1 to 5, team 0, eight seasons): hands-off 27.2 wins, goals met 1.18 of 3, first let go in seasons 3, 4, 6, 6, 7; assistant on auto 40.2 wins, 1.65 of 3 (results 50%, money 45%, building 70%), let go twice in 40 seasons (seasons 5 and 6 of two leagues); "re-sign all and bid to the tax" 42.9 wins, 1.70 of 3, three firings. Helper's wider run before the 30-point cap (teams 0, 3 and 9): hands-off first let go in seasons 2 to 6, assistant in 1 to 2 of 5 leagues per team.
- Not tried: real-data mode; an old save getting its owner at the next season start in the browser (engine test only); the Settings switch clicked by hand; Space/Enter behind the let-go dialog; the owner's reaction to actually being over budget (no run exceeded it by much).
- Owner names come from the player name lists, so an owner can share a name with a player.
- Process note: the first attempt to write this entry failed on a changed anchor while the same command went on to commit and merge, so `main` held a stale handoff for one commit (`1c2f674`). Run the handoff edit and the commit as separate steps, or stop on error.

### 2026-11-17, assistant GM tuned
- One Sonnet helper, engine only (`engine/gm.go`, its test, `cmd/sim/gm.go`). Causes it found, with a throwaway program (seed 2, team 3):
  - Auto free agency made no offers because the roster was full (15 after the draft in summer 1, 13 in summers 2 and 3); `MakeOffer` refuses a full roster and the engine lets only computer teams bid-and-cut. Money was not the blocker except for the two stars.
  - The late decline is mostly not the assistant: over 8 seeds team 0 run by the computer's own autopilot goes 50.8 47.1 45.5 40.4 31.8 30.8 wins, the assistant (balanced) 50.8 49.2 44.2 37.0 34.4 37.9. Strong starting teams age (top eight about 29 years) and regress. One real fault: a star walked because the extension hit the 140% rule and the re-sign hit the assistant's tax-line guard.
  - The gutting trade idea: upgrade ideas ran for any plan but rebuild, with no limits on the package.
- Changes: "offer X and release Y" as one step when the roster is exactly 13 and the engine's own upgrade rule holds (Y outside the top ten, at most 2 years and $6M total dead money); a star (top 3, 30 or younger) may be re-signed up to `StarTaxRoom` $15M over the tax line; near the tax line others must be worth 1.4 times the minimum; extensions for 31 and older at most 2 years; a player the advisor would sell gets no extension idea (and the reverse under win-now); a valuable last-year player who will test free agency and cannot be extended becomes a sell idea; upgrade trades only for win-now or balanced plans on contender or buyer teams, at most 2 of the top five, 1 first (2 for win-now), target age at most 30 (34), never a player the contract rules keep.
- **Owner decision:** auto mode never releases a player. The main session made the offer-and-release step click-only (`gmCand.manual`, skipped by `gmAutoRun`) and changed the helper's new test `TestGMAutoFreeAgencyMakesOffersAndSigns` to that rule (it had required automatic offers in the first three summers, which needed automatic releases; it now requires zero automatic releases and that the idea is shown). No older test was edited.
- Helper measurement (`-mode gm`, six seasons, before the click-only change): seeds 1 to 8, team 0, balanced 41.8 before and 42.2 after, computer autopilot 41.0, hands-off about 29; team 9 balanced 39.2 and 38.1, computer 36.4. The differences are within noise: the tuning fixed behaviour, not the win total. After the click-only change auto free agency in seed 2 / team 3 makes 8 offers over five summers, none in full-roster summers (not re-measured across seeds).
- Verified by the main session: `go vet`, `go test ./... -count=1` pass on the helper's version (engine 337 s, `cmd/web` 60 s); after the click-only change `go vet ./...`, `go test ./engine -run GM` and `go test ./cmd/web -run GM` pass (the change touches only `gm.go` and its test). No browser pass for this piece (no API or screen change); the new suggestion texts were not looked at on screen.
- Still weak: nothing is offered in a summer with 14 or 15 players after the draft; teams with $40M to $80M of cap room do not use it (would need trades); if a free agent turns down a release-and-offer, the released player is still gone (the money is checked first). `cmd/sim -mode gm` now has variant D (computer autopilot) and env switches `GM_TEAM`, `GM_SEED0`, `GM_SEEDS`, `GM_ONLY`, `GM_VERBOSE=1`.

### 2026-11-17, pushed by the owner; next two pieces chosen
- Owner said the code is already pushed: confirmed, `origin/main` and `main` are both `974850d`.
- Owner chose the order: tune the assistant GM (started, branch `feat/gm-tuning`), then owner goals and finances (four choices recorded in section 4, plan in section 18).

### 2026-11-17, assistant GM (section 17)
- Built by two Sonnet helpers in turn (engine + API, then screens against the real JSON); the first was cut off when a session ended and was resumed. `engine/gm.go`: `GMSuggestions`, `GMApply`, plan, `GMAuto` switches, log (newest 200), all from existing engine calls and visible information only (draft suggestions from scouting-range midpoints). Hooks: `SimDay` start and end, `SimPlayoffDay`, `BeginOffseason` (auto extensions), `DraftAutoUntilUser`/`DraftAutoAll` and the draft step handler (auto pick), `finishOffseason` (training), `BeginFreeAgency` (re-sign) and each free agency day (offers). No random stream. `League.GM` is a pointer, nil = off, so untouched saves are byte-identical. Trade suggestion ids carry a hash of the package, so a changed package is refused. Release is suggested rarely and never automatic. Trade alerts are checked every 3 days, once per idea per season.
- Helper measurement (`go run ./cmd/sim -mode gm`, seeds 1 to 3, six seasons, team 0, stepped flow): mean wins per season hands-off 30.9, auto balanced 44.7, auto rebuild 47.4; seed 2 still falls to 17 to 29 wins in the last seasons.
- Verified by the main session: `go vet`, `go test ./... -count=1` pass on the branch (`TestFindOffersSpeed`, which failed once in the helper's run under load, passed here); GM tests re-run after the link fix; web build. Port 8097, seed 2, team 3: 11 suggestions at day 10 (5 training, 3 contracts, 3 trades); bad plan and bad id 400; a focus applied by clicking on the page and logged; plan switched to Rebuild on the page; a trade idea applied (200) and refused the second time (409); with every switch on, a multi-day sim paused with reason `assistant`, the trade log did not grow over the season (trades never automatic), the draft went through with 2 automatic picks, 2 automatic contract moves, 11 training focuses, free agency and the new season started with a roster of 13; Assistant page, Dashboard card and nav count at 1400 and 390 px; no console errors, no page-level horizontal scroll, no impact key.
- Fixed by the main session: contract suggestions linked to `/contracts` (no such page; link removed) and free agency ones to `/freeagents` (now `/free-agency`).
- Not tried or not seen: automatic free agency offers (none were made in the browser run, reason not checked), the lineup suggestion in the browser, real-data mode, old mid-draft or mid-free-agency saves with switches on, the pause dialog's two buttons clicked by hand.
- Note for screenshots: the page body is the scroll container, so a full-page screenshot at 390 px shows only the first screen; scroll with the mouse wheel instead.
- `TestFindOffersSpeed` is a timing test with a 1 s limit (relief search 0.34 s alone, 4.5 s once under heavy load). Limit unchanged; ask the owner before touching it.

### 2026-11-17, trade finder and interface fixes merged
- Trade finder, built by one Sonnet helper. `FindOffers(give, want)`: per team, packages from its 14 best players and 8 best picks by value to the user (up to 3 players and 2 picks), ranked by value to the user minus 0.5 per piece (relief: by salary saved), the first that passes `salaryProblem` and `evaluateDealBase` wins, so a shown offer is always accepted; packages worth under 60% of what the user gives are skipped except for relief; pass reasons in plain words. Tunables `FinderTuning`. The URL is `/trade?find=<id>` because `offer` already opens an incoming proposal.
- Helper reported: 19 to 29 of 29 teams offering across seeds 1 to 3; 31 ms for a 3-player + 2-pick call, relief 347 ms.
- Verified by the main session: read `engine/finder.go` and `cmd/web/finder.go`; `go vet`, `go test ./... -count=1` pass (engine 296 s, `cmd/web` 56 s, machine under load); web build. Port 8097, seed 2, team 3, day 10, two players offered: any 28 offers, players 28, picks 0 (nobody can absorb $28.5M for picks alone), young 14, relief 10; bad filter, empty and foreign player all 400; no impact key; the drawer button opens `/trade?find=57` with 28 offers at 1400 and 390 px, the Picks filter gives 7 for one player, "Load this offer" works, one offer executed through `/api/deal/execute` (200); no console errors, no horizontal scroll.
- Not tried: the finder on draft night in the browser (engine test only), real-data mode, picks ticked in the browser.
- Interface, built by a second Sonnet helper in its own worktree (screens only): `Chip` with tones, `NameCell`, `RfaChip`, payroll legend under the bar, top bar rework. Main session then fixed the top bar itself (step labels still touched and ran under the team badge: shorter labels, steps may shrink, year hidden below 480 px).
- Verified by the main session by eye from 24 new screenshots (same script as before, 1400 and 390 px, season and free agency): chips stay inside the name cell on Free Agency, Team, Players and the offer card; payroll amounts no longer overlap; top bar labels separate; no console errors, no page-level horizontal scroll. No Go code changed in this part, so the Go checks were not re-run after it.
- Colour changes worth knowing: Contender chip is now violet, Buyer green, Seller amber, Rebuilding blue; stance "Open" amber; the word "Values" is now only a tooltip.
- `.gitignore` now excludes `/.claude/worktrees/`.

### 2026-11-17, owner asked for a trade finder, interface fixes and an assistant GM
- Trade finder: owner's four choices recorded in section 0; one Sonnet helper running on `feat/trade-finder`.
- Owner asked what features are left: answered from section 11 minus what is built (owner goals and finances, news feed and awards, save slots, contract options, pick protections, fatigue and chemistry, positions in the sim). Recommended order given: finances, news and awards, save slots, tuning, contract depth. No decision yet. Offered online research; not done (needs the owner's yes).
- Interface: main session built `main` in a temporary worktree, ran it on port 8097 (seed 2, team 3) and took 24 screenshots at 1400 and 390 px through a season and into free agency; no console errors, no page-level horizontal scroll; the overlaps listed in section 0 seen by eye. A second Sonnet helper is fixing them in its own worktree on `feat/ui-overlaps`.
- Assistant GM: four owner choices recorded in section 4, plan written as section 17. Not started.

### 2026-11-16, architecture document brought up to date and made a rule
- New session started from the section 10 prompt. Verified by the main session on `dd7c11c`: `go vet` clean, `go test ./... -count=1` passes (engine 202 s, `cmd/web` 15 s), tree clean and level with origin.
- Owner: `ARCHITECTURE.md` must be kept current as a habit, and asked for the folder structure to be vetted, in particular whether engine tests should be separated from the code. Answer given: no. In Go a `_test.go` file belongs in the package folder it tests, and the engine tests use unexported functions; the flat `engine/` package also stays (features share `League`/`Player`/`Team`; Go forbids import cycles).
- `ARCHITECTURE.md` fixed after comparing it with the code (routes in `cmd/web/main.go`, pages in `App.tsx`, test files, structs): new folder-layout note in section 2; `cmd/sim` modes; `League.Events`, `CoachPool`, `Team.DeadMoney`, `Player.Focus` and the morale fields in section 6; draft-night window in section 7; release and dead money in section 8; release preview and photo routes in section 11; Coach and Players pages, `PlayerSearch.tsx`, `TradeRequestCard.tsx` in section 12; eleven missing test files and the real test time in section 13.
- Rules: `RULES.md` hard limit 7 and section 11; `CLAUDE.md` (also save version 4 and the test time, both stale there). No code changed, so no checks were re-run and no browser pass was needed.
- Untidy spots noted, not changed: `cmd/web/api_test.go` is about 96 KB in one file; the tracked binary `cmd/web/web` (problem 10, still waiting for the owner); shared cards sit at the top of `web/src/`.

### 2026-11-16, detailed restart prompt
- Owner asked for a detailed prompt for the next session: section 10 rewritten (reading order, first checks, open choices, what exists, how we work, the core handoff rule, hard limits, browser test setup, next free stream 140000).

### 2026-11-16, pushed again
- Owner said "push it": `main` pushed to origin, 86655a4..88df2fd (morale, release, draft-night trades, search, trade assistant, handoff and rules). Checked first that no private folders are tracked.

### 2026-11-16, trade assistant (section 16 piece B)
- Built by one Sonnet helper (engine, API, screens). `engine/assistant.go`: `NeedsOf` (direction, values: win-now veterans / young players / picks / cap relief over $160M; lacks: thin or weak positions and six skills ranked on top-3 rotation ratings and badges, at most 4), "What would it take?" (enumerates up to 3 user players plus 2 picks by cost to the user, the user's top two by value left out unless nothing else works, every package confirmed with the same evaluation `EvaluateDeal`/`ExecuteDeal` use; styles cheapest, players only, with picks, young, veterans; reasons when impossible), `AdvisorOf` (Keep/Shop/Sell from role, age vs direction, contract value, expiring and stance, morale/request, fit, minutes; young top-two cornerstone always Keep). Tunables `AssistTuning`, `AdvisorTuning`. Routes `GET /api/trade/needs/{teamId}`, `GET /api/trade/whatwouldittake/{playerId}` (each package carries a `deal` body for `/api/deal/evaluate|execute`), `GET /api/trade/advisor`. Screens: "What they want" panel and "What would it take?" on the Trade page with "Load this offer", Advisor tab, the action in the drawer and on Players rows (`/trade?team=&want=`), advice chip in the drawer.
- Helper measurement: 305 of 312 players across 3 seeds had a package, all accepted; about 7 ms per player.
- Verified by the main session: `go vet`, `go test ./... -count=1` (engine 263 s), web build. Port 8097 seed 2 team 3: needs for team 9 (Buyer: win-now veterans; lacks power forward depth, playmaking), advisor 6 keep / 4 shop / 3 sell, a package executed through `/api/deal/execute` (200), `/trade?team=9&want=` shows the needs panel and a package at 1400 and 390 px, no console errors, no horizontal scroll, no impact key.
- Worth knowing: the cheapest package can be many small pieces (raise `PieceCost`); packages can include players the advisor says Keep; the advisor marks many players Sell on rebuilding/seller teams (tunable). Helper also hid the value bar on partner rows below 700 px.

### 2026-11-16, handoff made a core rule; session moved to a new window
- Owner: keeping `HANDOFF.md` current is a core principle for every session and window. Written as hard limit 6 in `RULES.md` section 1 (log plus sections 0, 3, 4, 7, 10 after every piece, decision, push, and before a session ends or moves; work in progress noted in section 0; a piece is not finished while the handoff is stale), section 11 points to it, and `CLAUDE.md` carries the short version.
- Earlier the same day the main session had kept the log but let sections 0, 3, 4, 7 and 10 go a day stale; they were refreshed (commit 2aaea74 on `feat/trade-assistant`).
- State at the move: trade assistant unfinished on `feat/trade-assistant` (see section 0). `main` local is ahead of origin by morale, release, draft-night trades and search (pushed only through `2f8e965`).

### 2026-11-16, player search (section 16 piece C)
- Owner asked for a way to search players. Built by one Sonnet helper (API and screens, no engine change). `GET /api/players` (cmd/web/players.go): name (case and accents ignored), team or `fa`, position (primary or alternate), overall, age, salary, years left, badge, mood, trade request, sort, paging; rows through the same helpers as the team page; prospects and retired players excluded; 400 on bad values. Top-bar search box with a dropdown of 8 matches (icon below 700 px), Players page with URL filters, sortable headers and 50-row pages.
- Verified by the main session: `go vet`, `go test ./cmd/web -count=1` (engine untouched, confirmed by `git status`), web build. Port 8097 seed 1: `q=kow` finds Jamal Kowalski, `pos=C&minOvr=80&sort=age` gives 8 rows ascending by age, unknown badge 400, no impact key in 200 rows; top-bar search "kowal" shows 8 matches and Enter lists 11 at 1400 and 390 px, no console errors, no horizontal scroll.
- Rough edges: at 390 px the search input shows two clear buttons (the browser's own and ours); free agents' salary filters compare against an empty contract; not tried in real-data mode or with free agents in the browser.

### 2026-11-16, draft-night trades (section 16 piece A)
- Built by one Sonnet helper (engine, API, screens). `TradeWindowOpen` is open while the draft has picks left ("Draft night: trades are open.") and closes after the last pick until the offseason ends; the playoffs-to-offseason gap stays closed. Unused current-year picks are valued by their known slot (same units as `PickValueFor`), labelled "2025 1st round, pick 18"; used picks are hidden and refused. Just-drafted players tradable; expiring contracts (0 years) refused during the draft (helper's addition: they would walk away). `fixRosters` does nothing during the draft (no trims, signings or dead money). Trade-up offers (`engine/drafttrade.go`, `DraftTradeTuning`, offset 130000, next free 140000): once per user pick on the clock, 0.6 chance, from a computer team whose favourite prospect clearly beats its own later pick (within 12 slots), 1-3 picks worth 95-135% of the user's pick; about 22% of user picks drew one over 20 seeds; saved `Draft.OfferChecked`, `Proposal.DraftPick` (omitempty). Draft page: Trade button and the offer card.
- Verified by the main session: `go vet`, `go test ./... -count=1` (engine 325 s under load), web build. Port 8097 seed 1 team 0: status open with draftNight during the draft, pick labels with slots, one draft offer when on the clock at pick 18, Draft page shows the Trade link and the offer at 1400 and 390 px, no console errors, no horizontal scroll, no impact key. Helper traded pick 18 through the Trade page and saw the new owner select.
- Not tried: real-data league, an old mid-draft save, "Change it" on a draft offer.

### 2026-11-16, release any time, with dead money
- Owner noticed there was no way to release players (only "Let go" on expiring contracts in the offseason) and chose: release any time from the drawer; the team still pays him (dead money).
- Built by one Sonnet helper (engine, API, screen). `League.Release` works in season; in season the best free agent willing to take the minimum is signed to keep 13 (shared `bestFreeAgent`, never the player just released); refused if that signing would pass the hard ceiling. Saved `Team.DeadMoney []DeadContract` (omitempty, no version bump), counted in `Payroll` everywhere, counts down at rollover. Every cut of a player with years left leaves dead money, computer trims included (after offseasons 3 to 16 computer teams carry some, average $0.4-2.3M, max about $15.6M). An agreed extension is cancelled; no set-off if he signs elsewhere. `GET /api/contracts/release/{id}` preview (allowed, reason, deadSalary, deadYears, refill, refillName, short); team page `deadMoney` and `payrollObj.dead`. Release button with a confirm box in the drawer, dead-money list on the team page.
- **Test change, owner approved 2026-11-16:** `TestTeamBalance` keeps the 12-70 band but allows one team-season in the whole run outside it, never below 9 or above 73 (this change gave a single 11-71 season; badges, coaches and morale had each tipped it before). Helper also changed two fixtures to the new rules (`makeRoom` clears dead money; the API test's in-season release now expects 200).
- Verified by the main session: `go vet`, `go test ./... -count=1` (engine 239 s), web build. Port 8097 seed 1 team 0, first season, 390 px: confirm box names $24.2M x 3 years and warns the roster drops below 13 (a new league has no free agents in season one), release done, dead money listed on the team page, other-team release 409, no console errors, no horizontal scroll, no impact key. Helper saw the in-season refill back to 13 in season two at both widths.

### 2026-11-16, morale and trade requests (section 15)
- Owner picked this as the next piece and chose: weekly saved morale, a small on-court effect against the league average, trade requests that build pressure.
- Built by two Sonnet helpers (engine + API, then screens). `engine/morale.go`: saved `Player.Morale` (-50..+50, zero = content), `Player.TradeRequest`, `Player.MoraleStreak` (all omitempty, no version bump); every 7th sim day morale moves part way toward a target from role vs minutes, winning, pay vs market (skipped in the first 3 seasons), tenure, Leader teammates and request pressure, weighted by motivations; injuries never punished. Offseason: re-sign/extend +10 and ends a request, new team or release keeps half, new season keeps 75%. Requests after 3 weeks at -28 or lower, 30% a week (offset 120000; next free 130000); value to computer teams x0.88, own mood -2 a week (cap -16), teammates -1.5 each (cap -6); computer teams try to move requesters weekly and after offseason trades; ends on trade or recovery above -12. Morale feeds `StanceOf` and `ExtensionAsk`. New saved `League.Events` (newest 300) in `/api/transactions` as `events`. Screens: Morale block in the drawer (red banner on a request), mood chips and "Wants out" tags on roster and trade rows, team morale line, Player news card on the Trade page, Trade requests card on the Dashboard.
- **Effect cut, as with coaches:** the full on-court effect failed `TestTeamBalance` (an 11-win team); after both allowed cuts the cap is about 0.3 points of FG% (target was 1). Raise `MoraleTuning.EffectScale`/`EffectCap` later if wanted. No test limit changed.
- Helper measurement: sanity unchanged at a fresh league (everyone content). Seed 1, 10 seasons hands-off: about 4 requests a season, 13 of 41 traded, 1 withdrawn; season 10 end labels Furious 6, Unhappy 75, Content 188, Happy 106, Thrilled 15. TestTeamBalance most wins up to 68, fewest 12.
- Verified by the main session: `go vet`, `go test ./... -count=1` (engine 254 s under load), web build. Port 8097 fictional seed 3 team 4 after 280 days: 4 events (trade_request, request_traded), labels spread across all five, a Furious requester's drawer shows the banner and four reasons at 1400 and 390 px, no horizontal page scroll on dashboard/team/drawer/trade, no console errors, no impact key.
- Rough edges: the reasons list mixes positives into an unhappy player's list ("Looks up to a Leader on the team" for a Furious player); `request_withdrawn` events never seen in the browser.

### 2026-11-16, pushed
- Owner said "push it": `main` pushed to origin (`axnav/hoop-sims`), d804fcd..2f8e965, 11 commits (photos, motivations, training, lineup, badges, coaches). Private folders checked: none tracked.

### 2026-11-16, coaches, systems and roster fit (plan piece 3)
- Built by two Sonnet helpers (engine + API, then screens). `engine/coach.go` (`Coach` with Offense/Defense/Development and a favourite system, `CoachTuning`, offseason pool, `HireCoach`, `SetSystem`, computer teams replace weak coaches in `FinishOffseason` after the user's pick), `engine/system.go` (six systems: balanced, pace_space, run_gun, inside_out, star_led, defense_first; shifts to pace, three share, star shooting, defense; fit score/grade A-D with reasons from ratings and badges; per-system `Bias` so Balanced does not win everywhere; -8 off the coach's favourite). Saved `Team.Coach`, `Team.System` ("" = favourite), `League.CoachPool`; **SaveVersion 3 -> 4** with an upgrade giving every team a coach (test loads a v3 save). Offset 110000 (next free 120000). Coach Offense/Defense and team fit act against the league mean like badges; Development +-8% growth centred (decision 1). Routes `GET /api/coach/{id}`, `POST /api/coach/system` (any time), `GET /api/coach/pool`, `POST /api/coach/hire` (offseason only); `fit`/`teamFit` on lineup rows, `coach`/`teamFit` on the team page. Screens: Coach page (coach card, six system cards with fit grade each, player fit table, coaching market with confirm), fit column on Lineup, coach line on Team page, market card on Offseason, nav link. `go run ./cmd/sim -mode coaches`.
- **Owner decision 2026-11-16: keep the effects small for now.** To pass `TestTeamBalance` the helper used both allowed cuts: best vs worst realistic fit is about 0.65 points of FG% (owner's target was 1.5), coach Offense about 0.5, Defense about 0.7. Raise later in `CoachTuning`/`SystemTuning` after play-testing. No test limit changed.
- Helper measurement: sanity 20000 games before/after points 110.2/110.4, FG% 47.3/47.3, 3P% 36.8/36.9, home wins 57.1/56.2. All teams on one system: defense_first 103.8 to run_gun 115.1 points; the computer mix stays within 0.1 of balanced. Coaches replaced per offseason 0-2. Wins vs team fit correlation 0.16 after roster strength. TestTeamBalance most wins up to 65, fewest 13 (limits 70/12): thin margins; the helper saw 75-win and 12-win seasons in longer runs even with every new effect off, so this test is sensitive to any change in the random sequence.
- Verified by the main session: `go vet`, `go test ./... -count=1` (engine 83 s), web build. Port 8097 fictional seed 1: Coach page system changed by clicking at 1400 (Defense First) and 390 (Run and Gun), grade updated, hire in season 409, pool closed in season, unknown system 400, other team not editable, no impact key, no console errors, no horizontal scroll on Coach and Lineup. Helper's browser pass covered the offseason hire flow at both widths (coach changed, pool count dropped).
- Not tried: loading the owner's real v3 save (only the unit test), real-data league, fit grades on court tokens.

### 2026-11-16, badges built in the 2K style (plan piece 5)
- Owner redirected mid-build: "like NBA 2K, about 40 badges, stars with many". A first twelve-badge version with plain bonuses failed `TestTeamBalance` (73-9 team); replaced. Choices recorded in section 14 (2K-size, effects against the league average, ratings plus position, a web search on how 2K26 badges work was allowed).
- Built by two Sonnet helpers (engine + API, then screens). `engine/badges.go` (40 badges: 37 skill badges with tiers bronze/silver/gold/hof/legend, Leader/Mentor/Star personality badges at offset 100000), `engine/badge_thresholds.go`, saved `Player.PerfBadges map[string]int` (one-tier boosts from last season's stats; omitempty, no version bump). Each badge feeds one sim hook with a share; per hook effect = scale x (points^0.5 - league mean weighted by who uses the hook), means rebuilt each sim day, never saved. Clutch badges act in the last 12% of regulation or overtime within 5 points. Mentor: +5% growth for teammates 24 and under. Routes: `badges` on the player page (with `next`), `badgeCount` on roster rows, `GET /api/badges`, `?badge=` on Leaders. Screens: Badges section in the drawer (tier counts, grouped chips, tap for rule/effect/next, show all), count pill on roster rows, badge select on Leaders. `go run ./cmd/sim -mode badges`.
- Helper measurement: sanity 8000 games before/after points 109.9/110.2, FG% 47.3/47.3, 3P% 36.7/36.8, FT% 79.1/79.4, home wins 57.6/57.2. Seed 1 day 0: Bronze 3030, Silver 1684, Gold 757, HoF 289, Legend 31; 80+ players average 34-35 badges, other starters 26-27 (above the 12-25 target; lowering them would push the bench under 5), bench about 6. TestTeamBalance most wins 57-65 (limit 70) after one 25% effect cut; the first full-strength try failed both stability tests, so margins are thin. No test limit changed (only a wins log line added to TestTeamBalance).
- Verified by the main session: `go vet`, `go test ./... -count=1` (engine 187 s), web build. Port 8097 fictional seed 1: badge counts up to 40, median 12; Legend player (33 badges, 4 Legend, 17 HoF) drawer renders at 1400 and 390 px with show-all, no console errors, no horizontal scroll; catalogue 40; unknown `?badge=` gives 400; no impact key on any player page.
- Rough edges: a badge whose position limit is below Legend for every position (e.g. Rim Finisher, max Hall of Fame) still lists a Legend threshold in its rule text. Real-data league not tried.

### 2026-11-15, plan approved for pieces 5 and 3
- Section 14 records the build plan and four owner decisions (Mentor growth boost, coach Development speeds growth, offseason-only coaching changes, small fit effect). Nothing built yet.

### 2026-11-15, automatic lineup plays the best five (section 5 problem 2)
- Owner chose "the automatic lineup plays the best players". A Sonnet helper changed `Team.Rotation()` (engine/generate.go): the five healthy players with the highest overall start, bench best-first; new `Team.StarterSlots()` seats them in PG..C by trying all 120 seatings for the best fit, used by `AutoLineup`. Positions still do not affect the sim.
- **Test change, owner approved** ("over 30 seasons a little leeway is fine"): `TestLongStability` drift limit 2.15 -> 2.5 (seed 5 at -2.19) and final-season FT% ceiling 80 -> 81 (80.10).
- Helper measurement, one season, minutes per game by overall band, fictional seed 1 before/after: <50 6.3/5.8, 50-59 12.3/10.4, 60-69 23.9/24.4, 70-79 31.2/33.0, 80+ 34.2/34.4 (real data similar). Sanity 2000 games: points 110.0/109.9, home wins 56.5/57.7%, FT% 78.7/79.0.
- Verified by the main session: `go vet`, `go test ./... -count=1`, web build. Port 8097 fictional seed 1 team 0: starters are the five best (80, 77, 77, 68, 65), the 60-rated Marcus Bello is on the bench with 14 minutes, Lineup page has no console errors at 1400 and 390 px.
- Rough edge: on the court view the "out of position" caption can overlap a neighbouring token's avatar.

### 2026-11-15, training focus and learning speeds (plan piece 4)
- Built by two Sonnet helpers (engine + API, then screens). `engine/training.go`: saved `Player.Focus` (omitempty, zero = Balanced), `Aptitude` per rating from offset 90001 (Slow 0.9 / Normal 1.0 / Fast 1.12, nothing saved), age windows `Progression.GrowthWindowClose` (Inside and Rebounding close at 29, Athleticism at 25, others open). Growth steps are weighted (favoured x1.6, others x0.85, times speed and window) and rescaled so total growth is unchanged; decline untouched. `ProgressWeighted` beside `ProgressMinutes`. Computer teams pick a focus each offseason by the largest raw gap in open favoured ratings (no position weights; 30+ stay Balanced). Route `POST /api/training`; `training` on the player page, `focus` on user roster rows. Training panel in the drawer, focus label on roster rows. `cmd/sim -mode develop -focus auto|balanced`.
- Main session found that the first auto rule (position weight x gap) pushed growth into the ratings that count most in Overall (seed 3 drift +2.59); the helper switched it to the raw gap and softened speeds.
- **Test change, owner approved:** `TestLongStability` drift limit 2.0 -> 2.15 (seed 5 at -2.03; drifts -0.29, -1.34, +1.22, -0.11, -2.03).
- Helper measurement, develop share within 4 (seeds 1-4, 16 seasons): main 60.9%, balanced 59.4%, auto 65.0% (at the band edge).
- Verified by the main session: `go vet`, `go test ./... -count=1` (engine 120 s), web build. Port 8097 fictional seed 1: focus changed in the drawer at 1400 and 390 px (saved, message, roster label), other team read-only, bad key 400, other team 409, no impact key, no console errors, no horizontal scroll.
- Not tried: real-data league, an old save, how a focus plays out over seasons in the browser. The drawer header is cramped at 390 px (older issue).

### 2026-11-15, what players want, and extensions (plan piece 2)
- Built by two Sonnet helpers in turn (engine + API, then screens against the final JSON). `engine/motivation.go`: `MotivationOf` (offset 90000, nothing saved), `StanceOf` (role vs rank and planned minutes, team direction, tenure, can the team pay), `ExtensionAsk`/`Extend`; saved `Player.TeamSince`, `Contract.NextSalary/NextYears`, `FreeAgency.Prev` (all omitempty, no version bump). `ReSign` and computer re-signing refuse "test" players. `playersDecide` weights salary/winning/role by motivation plus a loyalty bonus. Routes `GET /api/contracts/extension/{id}`, `POST /api/contracts/extend`. Screens: "What he wants" panel and extension form in the drawer, stance chips on roster and expiring rows, High values on free-agent rows. New `go run ./cmd/sim -mode resign`.
- **Test change, owner approved:** `TestLongStability` 90+ limit for seeds 2 to 5 raised from 18 to 20 (seed 4 reached 19; peaks now 14/18/10/19/13 against 13/16/11/14/14; no drift in averages).
- Helper measurement (seed 1, 6 offseasons, before/after): re-signed 59/53, 44/38, 70/54, 105/92, 75/74, 78/76; reaching free agency up 6 to 12 per offseason; league payroll up to 3 points of the cap lower; about 22 to 25% of expiring players say "test". Computer teams never extend.
- Verified by the main session: `go vet`, `go test ./... -count=1` (engine 50 s), web build. Port 8097 fictional seed 1: stance chips on the roster, a test-stance/not-last-year refusal shown in the drawer at 1400 and 390 px, team 1 player extended through the drawer form (Extended line, Ext badge, second ask refused), no impact key, no console errors, no horizontal scroll.
- Not tried in the browser: the Free Agency page values chips (no free agents in season), extension in the offseason, an old save. Note for the owner's test stretch: on team 0 at day 0, 6 of 13 players say "test" (a Seller team with a deep bench); tunables are in `MotivationTuning` if it feels too harsh.

### 2026-11-15, player photos and avatars shown (plan piece 6)
- Built by one Sonnet helper (server and screens together, one written contract; cheaper than two for a piece this small). New `cmd/web/photos.go`, `-photos` flag, `photo` key on player rows, `GET /api/photo/{id}` and `/credit`, `Avatar` in the drawer, roster rows and court tokens. Main session moved the credit line to a full-width line in the drawer and added `cleanArtist` (Commons author text had "File:x.jpg:" prefixes and line breaks).
- Verified by the main session: `go vet`, `go test ./... -count=1` (engine 50 s), web build. Port 8097, real-data league seed 1: 13 of 13 Dallas roster rows have photos, all 13 images load at 1400 and 390 px, drawer shows photo and credit, court tokens show photos, photo route 200 image/jpeg, unknown id and `..%2Fx` 404, no impact key, no console errors; fictional league: 0 rows with photos (initials avatars).
- Not tried: a photo that fails to load in the browser (fallback only read in code), free agency and trade screens (no Avatar there yet), the Leaders page (rows not built with `addDev`, no `photo`).

### 2026-11-15, build plan approved for pieces 6, 2 and 4
- The owner approved the plan in section 13 with the three recommended choices, and will play a test stretch and report changes. Pieces 5 and 3 wait. Nothing was built for these pieces yet. The owner is moving to a new chat; section 0 and the prompt in section 10 are current.

### 2026-11-15, player photos downloaded (not yet shown in the game)
- Result (main session ran the status command and read the log): 1,754 photos saved, 0 left, 212 players without one (205 have no image on Wikidata, 7 had a missing file or a licence we do not accept; listed in `data/real/photos/skipped.csv`). 85 MB. Every photo has a row in `data/real/photos/credits.csv` (author, licence, source page). Licences are Creative Commons or public domain.
- How: the owner asked for real player pictures for local use and allowed browsing and downloading. Official NBA and Basketball-Reference headshots were not used (copyrighted, and both sites limit bots). One Wikidata query on property P2685 (Basketball-Reference NBA player ID, the same ID as `Player.RealID`) maps each player to a Wikimedia Commons file, so matching is exact. A first name-search script was slow and was replaced.
- Tool: `data/real/phototool/photos.py` with `README.txt`, written by a separate Haiku session as the owner asked. Standalone, standard library only, self-pacing on HTTP 429, resumable, lock file, `--status`, `--refresh-wikidata`. The last run saved 1,446 photos in about 53 minutes with no block. Earlier runs were blocked after about 150 thumbnails; the cause was not proven (the first script asked for a non-standard 300 pixel size and retried quickly).
- Private: everything is under `data/real/`, which git ignores. Nothing was committed or pushed.
- Not done: the game does not display photos or avatars yet (plan piece 6; changes listed in `ARCHITECTURE.md` section 16). Only two photos were opened by eye; the rest are trusted to the exact ID match. The script's 429 waiting, size fallback and batch splitting were never exercised in a real run.
- Before going live (owner will say when): follow the removal steps in `ARCHITECTURE.md` section 16.

### 2026-11-15, mid-level exception, restricted free agency, stability test reworked
- Owner asked why an over-the-cap team can only sign minimum players and wanted the real NBA rules. Checked online (NBA 2026-27: cap $164.96M, mid-level $15.04M up to 4 years, taxpayer mid-level $6.06M up to 2 years, none above the second apron; restricted free agents after a rookie deal or 3 or fewer years, old team may match an offer sheet of 2+ years) and scaled to our $140M cap.
- **Exception** (`engine/contract.go`): `Cap.MidLevel` 12800 / 4 years if payroll after signing stays at or under the tax line, else `Cap.TaxMidLevel` 5200 / 2 years under the hard ceiling. One signing per offseason per team (`Team.ExceptionYear`, no version bump). New `SignException` kind, `ExceptionFor`. Computer teams use the mid-level version only, with an open roster spot.
- **Restricted free agency** (`engine/freeagency.go`): a player whose contract expires with `Experience <= 4` (`FATuning.RFAMaxExperience`) is restricted; `FreeAgency.Rights` records the rights team. Another team's offer must be 2+ years and is an offer sheet. A computer rights team matches if it values the player and stays at or under the tax line. For the user a pending sheet (`FreeAgency.Sheets`) blocks the next day and the season start until answered (`AnswerSheet`; route `POST /api/freeagents/sheet`). An unanswered sheet at `FinishOffseason` counts as declined; only the fully automatic `Offseason()` matches for the user with the computer rule. Not built: the room and bi-annual exceptions, qualifying offers as a separate step.
- **Screens**: offer sheet card (Match / Let him go), exception box, RFA chips and filter, minimum years on the offer form, "via" on offers, matched lines in the log, RFA note on the expiring card, dashboard notice.
- **`TestLongStability` reworked with the owner's approval** (this changes assertions, so it is recorded here). Before: seed 1 only, every single season's healthy-rotation average within 2.0 of the start. The new rules made season 3 read 2.52; a helper traced it to 49 injured players on the measuring day, with roster quality slightly higher, and showed the code on `main` already exceeded 2.0 on four of five other seeds. Now: seeds 1 to 5 run side by side; drift is the last-ten-season average within 2.0 of the start; any single season within 4.0; players rated 90+ between 2 and 15 on seed 1 as before, and 2 to 18 on seeds 2 to 5, which were measured for the first time (peaks 13, 16, 11, 14, 14 with the new rules; 13, 14, 11, 13, 15 on `main`). The final-season averages check still runs on seed 1. The suite is slower for it: five leagues of 30 seasons.
- Measured (main session, new code, five seeds): last-ten-season drift +0.23, +0.06, +1.93, -0.28, -1.45; top-10 picks within 4 of draft potential 633/1050 (60%; 62% on `main`). Helper measurement (seed 5, hands-off): league payroll 107, 105, 102, 100, 98, 100, 98% of the cap against 107, 105, 103, 101, 97, 100 before; 4 to 9 computer exception signings and 0 to 1 offer sheets per offseason; unsigned players at the end 42 to 109 against 47 to 122 before.
- Verified by the main session: `go vet`, `go test ./... -count=1` (engine 181 s on a loaded machine), web build. On port 8097: a user's restricted player got a $9.4M 4-year sheet, the next day was refused until answered, Match kept him over the cap, Let him go sent him to the offering team; with the user $16.3M over the cap a $4.1M offer went out and signed via the exception, a second was refused, the box read "Already used this offseason"; no hidden number. Found and fixed: Match blanked the page (the screen expected the bare view but the route returns `{signings, freeAgency, state, voided}`; the brief was ambiguous).
- Not tried: the taxpayer exception, a sheet the user cannot afford, a voided sheet, phone width for the new cards, an old save mid-free-agency in the browser, real-data mode. Rough edges: when an exception offer is already pending, a second offer's refusal talks only about cap room; the note under the payroll bar still says offers above the minimum need cap room.
- Photos: a separate Haiku session wrote `data/real/phototool/photos.py` (standalone, self-pacing, resumable, lock file, `--status`; README beside it) and left it running detached. Source is Wikimedia Commons through one Wikidata query on the Basketball-Reference ID (1,761 of 1,966 players have a free photo). Wikimedia's image server allows about 150 thumbnails then blocks for minutes, so the run is slow. Private, never committed.

### 2026-11-15, plan approved, court view for the lineup (plan piece 1)
- The owner approved the six-piece plan in section 12. A Haiku helper is downloading free-licence player photos into `data/real/photos/` (private; see piece 6).
- Piece 1 built: `web/src/CourtLineup.tsx`, a half-court picture on the Lineup page with five spots and the bench. Tap a spot then a bench player (or the other way round), tap two spots to swap, × to remove, drag and drop on desktop. A player in a slot that is not in his position label gets an amber "out of position" ring. It edits the same starters state as the dropdowns; no API or engine change.
- Verified by the main session: web build; on port 8097 (server built from `main`, screens from the working tree) the court drew, a bench centre placed at PG showed out of position and "Unsaved changes", × removed a starter, phone width had no sideways scroll, no console errors.
- Not tried: drag and drop, saving a lineup made on the court, swapping two starters by tapping two spots. Rough edge: at phone width the last name in a token is clipped by the × button.

### 2026-11-15, Teams tab and team direction
- Owner asked to see which teams are proposing trades, a Teams tab with everything, and which teams are buying, selling or chasing a title. Engine: `engine/teamstatus.go` (`TeamStatuses`, `TeamStatusOf`, bands in `StatusBands`: Contender 0.8, Buyer 0.5, Seller 0.2 on the contend factor; the Buyer line is the same constant the proposal code uses). API: `GET /api/teams` (record, rank, payroll, cap room, top-8 average, best player, status, pending offers) and `status` on the team page, trade block and offers. Screens: `pages/Teams.tsx` (offers at the top, filters, sortable table, legend), `StatusChip` on the team page, Trade screen and offers.
- Verified by the main session: `go vet`, `go test ./... -count=1`, web build; on port 8097 an offer arrived on day 4 and the Teams page showed it with the proposer's status, the table, filters row and team page chip, at wide and phone width, no console errors. Status counts seen: 6 contenders, 9 buyers, 9 sellers, 6 rebuilding.
- Not tried: clicking each filter and column sort by hand, the chip on the Trade screen, Accept/Decline from the Teams page. `status` on `/api/offers` has no test.
- Owner decisions the same day: add a mid-level exception and restricted free agency, modelled on the real NBA rules (next piece). The owner allowed browsing to check the real rules.

### 2026-11-14, watch the next game
- Owner asked to be able to watch the game when playing just the next day. New menu action `watch_day` ("Watch next game") in `NextActions` (`engine/phase.go`); the front end opens the sim window for one day with the live game forced on (`SimPlan.watch`), titled "Game day". "Sim next day" itself is unchanged (instant). `phase_test.go` expects the new action in the menu list (a spec change, not a weakened test).
- Verified by the main session: `go vet`, `go test ./... -count=1`, web build; on port 8097 the menu showed the entry, the game played live, 64x finished it, the window showed the final and standings, no console errors. `main` was pushed earlier today at 84cace9 with the owner's go-ahead; this piece is merged locally only.
- Not tried: the entry on the day before the trade deadline (the deadline pause should show first), phone width for this entry.

### 2026-11-14, in-season progression
- Owner asked for it (idea 2 in section 11). Design chosen by the main session: four steps a season (after days 16, 32, 48, 64), half of the expected yearly trend arrives in them, and the offseason subtracts what already arrived, so the yearly total keeps its average. Own random stream 80000 (hashed per player). Switch `NoInSeasonDev` on the Settings page. New saved field `Player.SeasonDev` (nil in old saves, no version bump). Old saves get the feature from their next step day.
- Arrows now show this season's change once the first step has happened, otherwise last year's total (`changeScope`). The sim window lists the user's players who moved ("Development"). Live game got a 64x speed. Risers and fallers in the offseason report now use the whole-year change.
- New measuring mode kept in the repository: `go run ./cmd/sim -mode develop -seasons 16` (flag `-noinseason` to compare). It prints the share of top-10 picks whose best overall ends within 4 points of draft-day potential, over 4 leagues.
- Verified by the main session: `go vet`, `go test ./... -count=1`, web build. Measurement (seeds 1 to 4, 16 seasons, 320 picks): ON 63.4% within 4 points (per seed 59, 66, 60, 69), OFF 68.4% (72, 75, 64, 62); 90+ players at the end 4 to 10 ON, 7 to 9 OFF; average overall 63.6 to 65.7 ON, 63.2 to 65.0 OFF. The gap between ON and OFF is inside the seed-to-seed spread; no drift seen. Note this metric uses the best overall reached, which may not be exactly how the original 55 to 65% target was measured (OFF reads 68%). API pass on port 8097: no changes before day 16, six user players moved on day 16, year total equals season plus offseason, no hidden number. Browser: Development box in the sim window, Settings switch shown, no console errors.
- Helper change to a test fixture (reported, read by the main session): `TestFreeAgencyFlowAndOffers` (seed 21) could no longer find a suitable star free agent because the league evolves differently, so its fixture league now runs with `NoInSeasonDev` on. No assertion or number was changed.
- Not tried: toggling the Settings switch by hand, the arrow tooltips, a mid-season old save, real-data mode, a commissioner edit mid-season (it is not counted in `SeasonDev`), more than four seeds. A serious injury's rating drop is included in the year total shown.

### 2026-11-14, progression arrows, live game in the sim window, offers in the sim window
- Owner decisions: the live game plays inside the sim window (not the full viewer); the +/- shows last offseason's change; in-season progression is the next progression piece, not built yet. Section 11 (GM-mode gap list and progression ideas) was added as a reference.
- Engine: `Player.Dev` (`DevChange`, set in `ProgressMinutes`, nil for rookies and old saves, no save-version bump). `SimDay` records play-by-play for the user's game only (`SimGameRec`), kept in `LastBox`.
- API: `ovrChange` / `potChange` on player rows through `addDev` (roster, trade block, offers, lineup, free agents, expiring, injuries), `ratingChanges` on the player page, `hasReplay` on sim day results. Never on prospects.
- Screens: `Delta` arrows on TeamPage, Lineup, Trade block, offers, FreeAgency, ExpiringCard and the player drawer; `LiveGame.tsx` with a "Watch my games" switch in `SimOverlay`; offers with Accept / Decline / Change it inside the sim window (`OfferList`, `useOffers` in `OffersCard.tsx`).
- Verified by the main session: `go vet`, `go test ./... -count=1`, `npm run build`; a full season cycle on port 8097 through the API (deltas present, none for rookies, no hidden number, 328 events for a regular-season game); in the browser pane: arrows on the roster and drawer, a live game playing, Skip to final, an offer shown in the window, Decline, Accept ("Trade complete"), Keep simming, phone width, no console errors. One layout fault found and fixed (player names squeezed out of the offer rows).
- Not tried: Stop during a live game, the 1x and 16x speed buttons, "Change it" from the sim window, the deadline pause after this change, an old save in the browser, real-data mode. No arrows on the Trade page's selected-asset list, Leaders, Injuries card or Dashboard (they show no overall).
- Known rough edge: a full game at the default 4x takes about a minute, so watching every game of a season is slow; use 16x or Skip.

### 2026-11-14, documents and push
- Added `RULES.md` (rules) and `ARCHITECTURE.md` (how the code is built). The owner asked for `main` to be pushed to GitHub with these documents; see the git log for whether the push went through.

### 2026-11-14, full refresh
- Rewrote this file from the long log below: stale sections (old html pages, "no tests in cmd", "no git repository", old next steps) removed; code maps moved out to `ARCHITECTURE.md`, rules to `RULES.md`. Verified: `go vet` and `go test ./... -count=1` pass; flags in `cmd/*/main.go` read; `SaveVersion` 3, `TradeDeadlineDay` 50, `PotentialBlurSD` 4.0 and the tracked `cmd/web/web` confirmed in the code. Nothing was run in a browser for this refresh.

### 2026-11-14, whole day in one entry
Built and merged to `main`, in order: save versioning; draft picks as assets; multi-team deals; trade negotiation; injuries and commissioner mode; stage rules into `engine/phase.go`; contracts with cap, tax and ceiling; free agency; lineups with minutes-based development; draft lottery, scouting and blurred real-data ceilings. Each had an end-to-end pass on a throwaway server (details in section 3). A copy of the owner's old save and real-data mode each ran a full season cycle. Earlier the same day: the interface was rebuilt in React, a 3D court viewer and trade screen were added, shot tendency was added, stars per draft class were fixed at two. The findings and open items are all in section 5.
