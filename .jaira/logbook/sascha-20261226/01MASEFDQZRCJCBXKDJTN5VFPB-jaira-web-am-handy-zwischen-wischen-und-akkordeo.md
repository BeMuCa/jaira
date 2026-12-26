---
id: 01MASEFDQZRCJCBXKDJTN5VFPB
title: "jaira web: am Handy zwischen Wischen und Akkordeon umschalten"
status: done
ready: true
creator: Sascha
goal: "Am grossen iPhone sieht man auf Wunsch alle Lanes untereinander und klappt auf, was man braucht."
context: |-
  Heute zeigt die Seite Board am Handy eine Lane auf einmal, seitlich zu wischen (V9S8RN).
  Wunsch: Alex am 26.12.2026, nachdem er sie auf einem grossen iPhone angesehen hat: ueber dem Board ein Umschalter auf eine Liste als Akkordeon.
  Entwurf dafuer: phone-B aus V9S8RN, die Variante mit untereinander stehenden Lanes. Wischen bleibt die Vorgabe.
definition-of-done: "Am Handy steht ueber dem Board ein Umschalter: Wischen oder alle Lanes untereinander zum Auf- und Zuklappen; Test (decision Alex 2026-12-26)"
tags:
  - web
blocked-by:
  - 01M6H72R30DJETQF6HNJV9S8RN
related: []
follows: 01M6H72R30DJETQF6HNJV9S8RN
commits:
  - a7052f2b38d5e99611f758a77977b23d67fdbecf
  - a257db82177604cca8d3cee46cb5bd07de7d6465
  - 8ec74b67da50c8c12d1748e1117e500f738b0211
  - e31be31d6d3f95829ad7ed292d902dcce9db8f59
  - a7a1d7b341fc2ffc610783c5915fb7dde1f51d22
created-at: 2026-12-26T15:10:59Z
updated-at: 2026-12-26T16:53:34Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-1148788
claimed-at: 2026-12-26T15:57:58Z
outcome-what: "jaira web, Board > All tickets on a phone: a switch 'Swipe | List' above the lanes. List puts every lane that holds tickets below each other, folded, to unfold by a tap; every search or filter, and every change of it, unfolds all lanes with a match. Browser keeps the choice for all projects and the open lanes per project; a tap writes only its own lane, so two tabs keep both. A computer keeps its columns"
outcome-why: On a large iPhone one lane at a time hides the rest; Alex asked for a list of all lanes beside the swiping
outcome-resolves: "DoD 1-5: switch, kept state (two tabs too), filter in both views, 390 and 430 px light and dark, release note, edges of the storage. DoD 6 is for the person at the iPhone"
executed-by: opus-5-6 medium
review-summary: "On a phone the page Board > All tickets has two buttons above the lanes, Swipe and List. Swipe is what was there before. List puts every lane that holds tickets below each other, folded, and a tap unfolds or folds one. A search or filter unfolds every lane with a match; once it is cleared the lanes stand as the person left them. The browser remembers the choice for all projects and the unfolded lanes per project. New since the last review: a tap reads the remembered lanes again and changes only the tapped one, so two tabs no longer overwrite each other. A computer keeps its columns. Read as a full review at 8ec74b67d"
review-gaps: |-
  note: limit: where the browser refuses its storage, a search without a match also leads back to Swipe with all lanes folded; the comment in view.ts says so
  note: limit: a long unfolded lane is folded again only at its head, which does not stick while scrolling; the ticket says so
  note: elsewhere: CLAUDE.md and AGENTS.md lie changed and uncommitted in the worktree, their jaira block rewritten by the older installed jaira; not in the diff, and must stay out of every commit
test-verdict: "pass: affected tests green (core/web, release, wintrap, role; npm 149; internal/cli web and docs at a257db821, unchanged since), whole suite: not run yet; the browser run at 390, 430 and 1440 px is all ok, two tabs at once keep both lanes after a reload. DoD 6 (iPhone) left for the person"
hunt-verdict: "pass: stop-after-fix, no hunt in round 3"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: DoD 1-5 hold, the two-tab edge is closed, no blocker; web unit tests (149) and the Go tests of core/web and core/release pass, the built page matches its source; DoD 6 waits for a person at the iPhone; the whole test suite has not run"
review-round: 3
review-check: "1. cd ~/projects/.worktrees/jaira-n5vfpb && go run ./cmd/jaira web --no-open --port 7421 --allow-host \"$(tailscale status --json | jaira json get Self.DNSName | sed 's/\\.$//')\"  2. on the iPhone open https://<your Tailscale name>:8443/#tickets: above the lanes stand Swipe and List, Swipe is chosen and one lane fills the screen  3. tap List: all lanes with tickets stand below each other, folded, each with its count  4. tap two lanes, then reload the page: List and both lanes are still open  5. scroll to the very end: the bar at the bottom covers no card  6. type a word into the search: only lanes with a match are left, all unfolded; clear it and your two lanes are open as before"
review-verdict-gaps: |-
  note: limit: where the browser refuses its storage, a search without a match also leads back to Swipe with all lanes folded; the comment in view.ts says so
  note: limit: a long unfolded lane is folded again only at its head, which does not stick while scrolling; the ticket says so
  note: elsewhere: CLAUDE.md and AGENTS.md lie changed and uncommitted in the worktree, their jaira block rewritten by the older installed jaira; not in the diff, and must stay out of every commit
stop-after-fix: "true"
given-back: 0 before round 3
---

# jaira web: am Handy zwischen Wischen und Akkordeon umschalten

## Definition of Done

- [x] Am Handy steht ueber dem Board ein Umschalter: Wischen oder alle Lanes untereinander zum Auf- und Zuklappen; Test (decision Alex 2026-12-26)
  proof: core/web/ui/src/widgets/board/ui/Board.svelte (group 'Show lanes as', {#if isList}); view.test.ts 'a tap opens a lane, the next one folds it'; browser run 'swipe is the default', 'list: 5 lanes, all folded', 'folds'
- [x] Die Wahl und die offenen Lanes bleiben nach dem Neuladen; Suche und Filter gelten in beiden Ansichten; Test
  proof: core/web/ui/src/widgets/board/model/view.ts; view.test.ts 'a reload finds the view and the open lanes again', 'two tabs on one storage: each tap changes its own lane only'; browser run 'reload keeps list and both lanes', 'search: only matches', 'search holds in swipe', 'a changed search unfolds again'
- [x] Bei 390 und 430 px ohne seitliches Scrollen, hell und dunkel, mit Screenshots geprueft
  proof: browser run at 390 and 430 px, light and dark, 'no sideways 0' in both views: ~/.claude/acceptance/jaira/feat-n5vfpb/*.png, browser-run.txt
- [x] Release-Notiz unter core/release/notes/<ID>.md
  proof: core/release/notes/N5VFPB.md
- [x] edges: storage blocked or holding rubbish falls back to Swipe with all lanes folded and the page still works; a lane gone from the board is ignored; very long lane name and 300 tickets do not widen the page; one parametrised test for the storage
  proof: view.test.ts 'a storage holding ...' (6 cases), 'a storage the browser refuses is no error'; browser run with 300 tickets, a lane name of 87 characters, a title of 200 W, 'storage refused: list works'; a kept lane the board lacks is never looked up (Board.svelte isUnfolded)
- [-] seen by a person: on the iPhone, Board > All tickets: switch to List, open two lanes, reload - List and both lanes are still there, and the bar at the bottom covers no card
  proof: nicht von einer Person angesehen; Alex hat die Abnahme am 2026-12-26 dem Teamlead uebertragen ('можешь все принять')

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] model/view.ts: recall and keep the view and the open lanes, which lanes stand open under a filter; tests first
- [x] Board.svelte: switch above the board, stacked lanes from the same markup, ReviewPage passes project and whether a filter narrows
- [x] release note, README, rebuild dist
- [x] browser run at 390, 430 and 1440 px, light and dark, with screenshots

## Progress
- **2026-12-26 15:59 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-26 15:59 · Sascha** — decisions settled without a person, object if wrong: (1) the switch 'Swipe | List' shows only below 768 px, a computer keeps its columns. (2) First visit to List: every lane folded; the counts show what is there. (3) While a search or filter narrows, List opens every lane with a match, as the Epics tab does with epics; after clearing it the lanes are back as the person left them. (4) Empty lanes are left out in List as in Swipe. (5) Stored in the browser (localStorage), not in the address: Swipe/List for all projects, open lanes per project. A shared link does not carry it.
- **2026-12-26 16:07 · Sascha** — Chosen while building: the list scrolls with the page, not inside a box, so the search moves away and leaves the cards the room. Known limit: a lane with 150 cards is folded again only at its head, which does not stick while scrolling. The switch is one more row of 44 px above the swipe view.
- **2026-12-26 16:07 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 16:07 · Sascha** — critique: read the whole diff, no finding. Left alone: a controlled button instead of the native details EpicList uses, because the toggle event of details also fires when the page opens it and would then be kept as the person's choice.
- **2026-12-26 16:07 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 16:07 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 16:08 · Sascha** — testing: note: edge: two browser tabs on the same project each keep their own list of open lanes, the last tap wins after a reload; example: todo opened in one, review in the other, only one is open after a reload. Nothing on the board is touched
- **2026-12-26 16:08 · Sascha** — waiting: bug hunt at a7052f2b3 (background agent) since 16:08
- **2026-12-26 16:11 · Sascha** — bughunt: change: core/web/ui/src/widgets/board/ui/Board.svelte:32 - class: a lane folded under one filter stays folded under the next, because folded is emptied only when no filter is left, not when the filter changes; the new matches then hide folded, against the help text "a filter unfolds every lane with a match" (internal/cli/web.go:68). Example: List, search "alpha", fold todo, change the search to "beta": "todo 1" stays folded, signoff opens. Edge: the count in the lane head still shows. ran: headless Chromium at 390 px on the committed dist with mocked answers
- **2026-12-26 16:11 · Sascha** — bughunt: change: core/web/ui/src/widgets/board/ui/Board.svelte:27 - class: view and open lanes live only in Board and in the storage, so where the browser refuses its storage every unmount of Board loses them, not only a reload as view.ts:15 says. ReviewPage.svelte:214 unmounts Board as soon as no ticket matches. Example: storage refused, List, open todo, search "zzzz", clear it: the page is back on Swipe. Edge: only with a refused storage. ran: the same browser run, localStorage throwing SecurityError
- **2026-12-26 16:11 · Sascha** — bughunt: change: core/web/ui/src/widgets/board/ui/Board.svelte:36 - class: read once, written whole without rereading: change() writes the view and all open lanes from the state this tab read at its start, so the last tab overwrites what another one kept, even on a tap on Swipe or List only. Example: two tabs in List, tab A opens todo and review, tab B opens signoff, reload A: only signoff is open. Edge: only the display is lost. ran: the same browser run with two pages in one context
- **2026-12-26 16:11 · Sascha** — bughunt: change: internal/cli/web.go:68 - class: help text that says something else than the code: "The browser keeps that choice and the open lanes, per project", but Swipe or List is one key for all projects (core/web/ui/src/widgets/board/model/view.ts:12), only the open lanes are per project. Example: List chosen in project shop, project docs opens in List too. Edge. read, and view.test.ts "another project shares the view, not the open lanes"
- **2026-12-26 16:11 · Sascha** — bughunt: change: CLAUDE.md:51, AGENTS.md:24 - class: not committed: the managed jaira block is replaced by the older text of the installed 0.7.1, although its version line rises from 0.6.3 to 0.7.1. Lost against HEAD: the rule to change a ticket through jaira set and jaira dod, jaira boards create and types, and the optional lanes (unchosen_lanes). Example: a commit with git add -A or -u takes these losses along. Edge as long as both files stay out of the commit. read: git diff -- CLAUDE.md AGENTS.md; the text is still in core/board/announce.go
- **2026-12-26 16:11 · Sascha** — hunt report: 5 findings, all change, none a blocker, all as notes on N5VFPB | read whole: widgets/board (view, columns, Board, tests), ReviewPage.svelte, internal/cli/web.go; as a diff: docs/COMMANDS.md, release note, CLAUDE.md, AGENTS.md; dist not read but rebuilt, identical to the committed one; npm test 147 of 147 pass | not checked: real iPhone and Safari (only headless Chromium with mocked answers), Go tests not run; not fully blind: the hunter saw the whole ticket with jaira show before reading the role that forbids it
- **2026-12-26 16:11 · Sascha** — bughunt: done at a7052f2b3 - 5 findings (5 change, 0 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/release/notes/N5VFPB.md core/web/ui/dist/assets/index-BykvsSmW.js core/web/ui/dist/assets/index-CMvMzERK.css core/web/ui/dist/assets/index-Cz_65VCf.css core/web/ui/dist/index.html core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/widgets/board/model/view.test.ts core/web/ui/src/widgets/board/model/view.ts core/web/ui/src/widgets/board/ui/Board.svelte docs/COMMANDS.md internal/cli/web.go
- **2026-12-26 16:12 · Sascha** — testing: sent back for the folded lane (a match hidden is a wrong result of the search) and the wrong help sentence; the write of the view that overwrites another tab's lanes goes along. CLAUDE.md and AGENTS.md were changed on disk by jaira itself, not by this ticket, and stay out of every commit
- **2026-12-26 16:12 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 16:14 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 16:14 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 16:14 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 16:14 · Sascha** — waiting: bug hunt round 2 at a257db821 (background agent) since 16:14
- **2026-12-26 16:16 · Sascha** — bughunt: change: core/web/ui/src/widgets/board/ui/Board.svelte:44 - class: read-modify-write of the kept open lanes from the copy read at mount, without rereading storage, so the last tab to toggle wins; example: tabs A and B of one project both load with no lane open, A unfolds todo, B unfolds review, storage then holds only review and todo is folded after a reload; only keepView was separated from this, keepOpen still writes the whole stale list; ran: a scratch script with recall/toggled/keepOpen over one shared storage (kept [review], exit 1)
- **2026-12-26 16:16 · Sascha** — bughunt: change: AGENTS.md:24 and CLAUDE.md:51 (not committed yet) - class: the generated jaira block was rewritten by an installed jaira 0.7.1 that is older than this source tree, so guidance the tree already has is deleted; example: the rule to change a ticket with jaira set / jaira dod --add, the jaira boards create/types lines and the unchosen_lanes / dod --option lines are gone, though core/board/announce.go:57,94,339 still writes them; goes wrong as soon as the two files are committed with the ticket; ran: git diff --numstat HEAD -- AGENTS.md CLAUDE.md (2 added, 12 deleted in each)
- **2026-12-26 16:16 · Sascha** — hunt report: 2 findings, both change, neither a blocker, as notes on N5VFPB | read as a diff since a7052f2b3: Board.svelte, view.ts, view.test.ts, ReviewPage.svelte, web.go, AGENTS.md, CLAUDE.md, dist/index.html; the new bundle index-fI7U82Xy.js not read line by line but rebuilt from source and identical; the 148 web unit tests pass | not checked: no browser or iPhone run, Go tests not run; the hunter saw the ticket's goal, context and criteria by mistake before starting, so these eyes were not fully fresh
- **2026-12-26 16:16 · Sascha** — bughunt: done at a257db821 - 2 findings (2 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/release/notes/N5VFPB.md core/web/ui/dist/assets/index-BykvsSmW.js core/web/ui/dist/assets/index-CMvMzERK.css core/web/ui/dist/assets/index-Cz_65VCf.css core/web/ui/dist/assets/index-fI7U82Xy.js core/web/ui/dist/index.html core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/widgets/board/model/view.test.ts core/web/ui/src/widgets/board/model/view.ts core/web/ui/src/widgets/board/ui/Board.svelte docs/COMMANDS.md internal/cli/web.go
- **2026-12-26 16:16 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 16:16 · Sascha** — waiting: review (fresh agent) since 16:16
- **2026-12-26 16:22 · Sascha** — review: done at a257db821
- **2026-12-26 16:22 · Sascha** — review: fix-now: two tabs of one project overwrite each other's unfolded lanes (core/web/ui/src/widgets/board/ui/Board.svelte fold()): read the kept list again before writing, change only the tapped lane, test with two tabs on one storage, rebuild dist
- **2026-12-26 16:22 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-26 16:23 · Sascha** — stop-after-fix set by the worker: the review's fix-now is a few lines, no lock, no parser
- **2026-12-26 16:24 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 16:24 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 16:24 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 16:24 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 16:24 · Sascha** — waiting: review of the fix (fresh agent) since 16:24
- **2026-12-26 16:36 · Sascha** — review: done at 8ec74b67d
- **2026-12-26 16:36 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-26 16:38 · Sascha** — report: jaira web on a phone has a switch Swipe | List above the lanes, List unfolds lanes on a tap, choice and open lanes survive a reload; review accepts it at 8ec74b67d, branch pushed to origin, no PR | signoff, context 201k of 1000k, cache warm 60 min after the last answer | open for a person: DoD 6 (iPhone, steps in review-check); the acceptance page is built in ~/.claude/acceptance/jaira/feat-n5vfpb/page.html but not published, as this session may not attach files from that folder (/add-dir ~/.claude/acceptance in this tab allows it); a build to try lies beside it as jaira-n5vfpb; whole suite: not run yet; AGENTS.md and CLAUDE.md are changed in the worktree by the installed jaira and not committed; jaira 0.7.2 is out (update --dry-run: nothing to change in roles and lanes), updating is the person's call
- **2026-12-26 16:43 · Sascha** — hunt report: 0 new findings; AGENTS.md and CLAUDE.md are still changed and uncommitted as noted at a257db821, not noted again | read as a diff since a257db821: view.ts, view.test.ts, Board.svelte, AGENTS.md, CLAUDE.md, dist/index.html; the new bundle index-rrA1b3wU.js not read but rebuilt from source and identical; the 149 web unit tests pass; keepLane run against duplicate, rubbish and non-list storage, storage and screen agree | not checked: no browser or iPhone run, Go tests not run; the hunter read the whole ticket with jaira show before reading the role that forbids it, so these eyes were not fully fresh
- **2026-12-26 16:43 · Sascha** — bughunt: done at 8ec74b67d - 0 findings (0 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/release/notes/N5VFPB.md core/web/ui/dist/assets/index-BykvsSmW.js core/web/ui/dist/assets/index-CMvMzERK.css core/web/ui/dist/assets/index-Cz_65VCf.css core/web/ui/dist/assets/index-fI7U82Xy.js core/web/ui/dist/assets/index-rrA1b3wU.js core/web/ui/dist/index.html core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/widgets/board/model/view.test.ts core/web/ui/src/widgets/board/model/view.ts core/web/ui/src/widgets/board/ui/Board.svelte docs/COMMANDS.md internal/cli/web.go
- **2026-12-26 16:45 · Sascha** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
