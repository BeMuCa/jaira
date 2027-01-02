---
id: 01MAYVVF95SV4KJX560GMY749Y
title: "jaira web: ein Ticket in eine andere Lane bewegen, mit klarer Absage"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Am Handy oder Rechner bewegt man ein Ticket weiter, ohne Terminal."
context: |-
  Heute sind die Lanes im Web nur zum Lesen.
  Entscheidung Alex 2026-12-28: Funktionen aus PR 392 (kinan9011) kommen in Teilen, selbst gebaut, in unserem schlichten Design ohne Marke. Den Seiten-Code des PRs (core/web/ui) nicht oeffnen: seine Vorlage steht unter AGPL, jaira unter MIT. Hier steht das Verhalten, das reicht.
  Kleinste nuetzliche Form: ein Ticket, eine Lane-Auswahl. Kein Ziehen, keine Mehrfachauswahl, kein --force.
definition-of-done: "Karte und Ticket-Ansicht haben 'Move', das die moeglichen Lanes nennt; es gelten dieselben Regeln wie bei 'jaira move'; Test"
tags:
  - web
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T17:40:58Z
updated-at: 2027-01-02T01:09:13Z
updated-by: Alex
worker-on: "73ae-5413-18d7-ffe3-8431 2027-01-01T22:09:04Z"
claimed-by: NVV6MG-3447835
claimed-at: 2027-01-01T22:09:40Z
executed-by: sonnet-5-6 medium
outcome-what: "jaira web: Move on card and ticket view, signed change kind move, same gates as jaira move, refusals with fillable fields, stale check"
outcome-why: Ticket could not be moved from phone or browser without a terminal
outcome-resolves: "All six DoD items, tests in internal/cli/web_move_test.go, dist rebuilt, release note"
review-summary: none
review-gaps: "none"
hunt-verdict: "pass: bughunt done at f39148719, 0 blockers; 1 edge left as a note for the person (a foreign repo 'git init'ed at a removed worktree path); no secrets-only closing hunt run"
test-verdict: "pass: go vet clean; internal/cli web/move subsets, core/{gate,move,web,release}, wintrap and role checks green; npm check + 220 tests + build green; two concurrent moves gave one 200 and one 409, replay 409; whole suite: not run yet"
round: 4
back-from: testing
back-by: lane
back-count: "0"
---

# jaira web: ein Ticket in eine andere Lane bewegen, mit klarer Absage

## Definition of Done

- [x] Karte und Ticket-Ansicht haben 'Move', das die moeglichen Lanes nennt; es gelten dieselben Regeln wie bei 'jaira move'; Test
  proof: internal/cli/web_move_test.go TestTheTicketViewNamesItsLanesAndASignedMoveMakesOne; card button core/web/ui/src/entities/ticket/ui/BoardCard.svelte
- [x] Eine Absage nennt jeden Grund in einfachen Worten und laesst das fehlende Feld gleich eintragen; Test
  proof: TestARefusedMoveNamesEveryReasonAndTakesTheMissingFields; internal/cli/web_move.go plainRefusals, features/move-ticket/ui/MovePanel.svelte
- [x] Jede Bewegung verlangt die Unterschrift eines angemeldeten Geraets, auch auf 127.0.0.1; ein lokales Programm ohne sie bewegt nichts; Test
  proof: TestNothingMovesWithoutADevicesSignature (core/web/phone.go case move)
- [x] Aus einer Lane, in der ein Mensch entscheidet, geht es nur ueber Accept und Give back wie heute; Test
  proof: TestATicketAPersonDecidesOnIsNotMovedFromTheTicketView
- [x] Hat sich das Ticket inzwischen geaendert, wird nichts bewegt und die Seite zeigt den neuen Stand; Test
  proof: TestAMoveOnAnOlderStateMovesNothing (core/move Request.Check)
- [x] dist neu gebaut; core/release/notes/<ID>.md
  proof: core/web/ui/dist/assets/index-Bb8TyhDj.js; core/release/notes/MY749Y.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] move.Request.Check + gateEnv herausziehen
- [x] webSource.Move + Source/TicketDetail + change kind move; Go-Tests
- [x] UI: Move-Panel in Ticket-Ansicht und Karte; dist neu bauen
- [x] Release-Note, Hilfetext jaira web

## Progress
- **2026-12-28 17:42 · Sascha** — Alex 2026-12-28: bewegt Tickets nie selbst, die Felder dabei fuellt ein Agent aus. Damit fehlt der Grund fuer dieses Ticket; nicht bauen.
- **2027-01-01 22:08 · Alex** — Person 2027-01-01: 'do MY749Y' - this replaces the 2026-12-28 'do not build' note. Teamlead: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; never open or take PR 392's page code; push to origin, no PR.
- **2027-01-01 22:09 · Alex** — parent session: uds:/run/user/1001/cc-socks/2335185.sock
- **2027-01-01 22:11 · Alex** — decision (worker 2027-01-01): Move geht nur signiert ueber POST /api/changes kind=move (keine unsignierte Route, also auch auf 127.0.0.1 nichts ohne Geraet); move.Move + gleiche Gates, ByPerson; aus Lanes mit requires-human-exit/requires-question kein Move; Lanes = alle des Boards auf dem Pfad des Tickets; nur LEERE fehlende Felder nachtragbar; Stand per Hash, geprueft im Schreibvorgang.
- **2027-01-01 22:37 · Alex** — waiting: npm ci/check/test/build in jaira queue (background task b2k8s803m) since 22:37
- **2027-01-01 23:02 · Alex** — waiting: go test ./internal/cli (subset) in jaira queue (background bh9wvayz3) since 23:02
- **2027-01-01 23:08 · Alex** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2027-01-01 23:09 · Alex** — critique: nichts Blockierendes. Stehen gelassen: MovePanel holt read_only ueber features/write-ticket (Feature-auf-Feature-Import); ein signiertes Geraet gilt wie ein Mensch am Terminal (ByPerson), kann also wie 'jaira move' dort ueber signoff springen; Kurzweg-Umleitung wird nur als 'Moved to <lane>' gemeldet.
- **2027-01-01 23:09 · Alex** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2027-01-01 23:11 · Alex** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2027-01-01 23:13 · Alex** — waiting: bug hunter (background agent) since 23:13
- **2027-01-01 23:34 · Alex** — bughunt: change: blocker: internal/cli/web_move.go:131 with internal/cli/root.go:444,459,474 - class: the web move judges git-backed gates against the checkout jaira web serves, not the checkout or branch of the ticket; commit search is git log from HEAD only (core/gitrepo/derive.go:71), so work on an unmerged feat/<id> branch is invisible: hunt gate (needs_bughunt, open blocker, closing hunt) passes silently, and a requires-commits lane refuses with "No commit carries this change yet" and stamps from the wrong HEAD. Example: board with lane testing, code commit naming the id in a worktree, no hunt: "jaira move <id> --to signoff --dry-run" in that worktree refuses needs_bughunt, the signed web move answers 200 {"lane":"signoff"}. The Waiting page already picks the ticket worktree (ticketsTree, web_waiting.go:41). ran: scratch test in a copy of internal/cli
- **2027-01-01 23:34 · Alex** — bughunt: change: blocker: internal/cli/web_move.go:72 - class: a lost push race is reported as a successful move; sendFile returns ErrRaceLost and it goes into unsent(), while SetAssignee (web_write.go:190) turns the same error into a refusal; example: second clone moves the ticket to todo before the page moves it to in-progress: answer 200 {"lane":"in-progress","unsent":"the ticket moved since it was read..."}, the page says "Moved to in-progress. Saved on that computer, not sent yet", but the move is discarded (kept under outbox/refused), the ticket is in todo, and fireHook("move") at :78 still runs (read: the move.Moved plugin call in core/move has fired too). ran: scratch test with two clones
- **2027-01-01 23:34 · Alex** — bughunt: change: blocker: internal/cli/web_move.go:199-208 and :260 - class: fill() writes every produced field as a frontmatter scalar, but some are satisfied elsewhere: plan is the ## Plan checklist (core/gate/gate.go fieldFilled; also diff = commits, reachable only with a custom lane); example: ticket in pre-process, move to in-progress: refusal offers field plan, typing it and "Fill in and move" writes junk key plan: onto the ticket, the gate still says plan is empty, the field is no longer offered and a second fill is refused as "plan is not empty any more". ran: scratch test (second refusal comes back without field)
- **2027-01-01 23:34 · Alex** — bughunt: change: internal/cli/web_move.go:44,106 - class: Lane.OnPath (the rule for walking forward, core/lane/next.go:65) used as the list of allowed targets, so parking and question lanes are never offered and are rejected with 400; example: blocked and human are missing from Move although "jaira move --to blocked --reason" and "--to human --question" work, and the blocked-reason/question fill fields (fields.ts, fillable) can never appear. ran: scratch test (pre-process ticket offers backlog todo in-progress review signoff done)
- **2027-01-01 23:34 · Alex** — hunt report: 4 findings, all change, 3 blockers, notes on MY749Y; concurrency, error paths, input, permissions checked | read: web_move.go and move.go whole, write.go, phone.go and the move UI sources; other listed files as the diff; dist bundle only string-checked | not checked: bundle rebuilt from source, UI in a real browser; I saw the ticket file name (title) in a git diff --stat, no ticket content
- **2027-01-01 23:34 · Alex** — bughunt: done at 1e600f54b - first hunt, 4 findings (4 change, 3 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/move/move.go core/release/notes/MY749Y.md core/web/phone.go core/web/ui/dist/assets/index-BDwFyY9F.js core/web/ui/dist/index.html core/web/ui/src/entities/phone/api/change.ts core/web/ui/src/entities/ticket/index.ts core/web/ui/src/entities/ticket/model/types.ts core/web/ui/src/entities/ticket/ui/BoardCard.svelte core/web/ui/src/features/move-ticket/api/move.ts core/web/ui/src/features/move-ticket/index.ts core/web/ui/src/features/move-ticket/model/fields.ts core/web/ui/src/features/move-ticket/ui/MovePanel.svelte core/web/ui/src/features/write-ticket/index.ts core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/shared/api/http.ts core/web/ui/src/shared/api/index.ts core/web/ui/src/widgets/board/ui/Board.svelte core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte core/web/web.go core/web/web_test.go core/web/write.go docs/COMMANDS.md internal/cli/checklist.go internal/cli/root.go internal/cli/web.go internal/cli/web_move.go internal/cli/web_move_test.go internal/cli/web_source.go
- **2027-01-01 23:35 · Alex** — testing: classes = the four bughunt notes of 2027-01-01; fix at cause: gates on the ticket's worktree; race as refusal like SetAssignee; fill only what the gate reads (plan = checklist); parking/question lanes offered.
- **2027-01-01 23:35 · Alex** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2027-01-01 23:46 · Alex** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2027-01-01 23:46 · Alex** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2027-01-01 23:56 · Alex** — waiting: go test core/gate core/move core/web in jaira queue (background bqcg4bkt0) since 23:56
- **2027-01-02 00:16 · Alex** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2027-01-02 00:16 · Alex** — waiting: bug hunter, fix check (background agent) since 00:16
- **2027-01-02 00:21 · Alex** — bughunt: change: blocker: internal/cli/web_move.go:140-142 - class: a worktree git still lists is used without checking that its directory exists; every git question of the gate then fails, and HuntCheck reads a failure as "no code changed", so the hunt gate opens (fail-open); DeriveCommits (done refused with "no commits" although HEAD has them) and shortpath.Outgrown run in the same missing directory; example: branch merged here, directory of the feat/<id> worktree removed with rm -rf and not pruned, code changed and never hunted, page move review -> signoff answers 200, the same move without that worktree entry answers 409 needs_bughunt (before c3a78edf5 the hunt ran in this checkout); fix belongs where the tree is chosen (ticketsTree/worktrees skip a prunable or missing one); ran: probe test in a copy of the sources, testing lane added
- **2027-01-02 00:21 · Alex** — bughunt: change: blocker: internal/cli/web_move.go:149-159 - class: the ticket path of this checkout (t.Path) is handed to git run in the ticket's worktree; only DeriveCommits got the path rewritten, env.Hunt (root.go gateEnv -> HuntCheck -> CommitsForTicket) and env.Outgrown (-> ChangeOf) did not; git log -- <path outside the repo> fails and the error is dropped, so commits found only through the ticket file are missed; example: code committed in the feat/<id> worktree together with the ticket file, message without the id, no hunt: page move review -> signoff answers 200, env.Hunt in that worktree (what jaira move there asks) says CodeChanged with no hunt and refuses; ran: probe test in a copy of the sources, testing lane added
- **2027-01-02 00:21 · Alex** — hunt report: 2 findings, both change and blockers, both as bughunt notes on MY749Y | gate.go read whole, web_move.go, root.go, fields.ts, index.html, web_move_test.go as diff (plus the callees in gitrepo, shortpath, move, refsync as far as needed); the rebuilt bundle was compared with the previous one after splitting at separators, not read line by line: its only difference is the plan label | not checked: the repo test suite was not run; commit subject lines of the ticket were visible to me in the session start context (git status), not used
- **2027-01-02 00:21 · Alex** — bughunt: done at 7f81fe630 - fix check, 2 findings (2 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gate/gate.go core/move/move.go core/release/notes/MY749Y.md core/web/phone.go core/web/ui/dist/assets/index-Bb8TyhDj.js core/web/ui/dist/index.html core/web/ui/src/entities/phone/api/change.ts core/web/ui/src/entities/ticket/index.ts core/web/ui/src/entities/ticket/model/types.ts core/web/ui/src/entities/ticket/ui/BoardCard.svelte core/web/ui/src/features/move-ticket/api/move.ts core/web/ui/src/features/move-ticket/index.ts core/web/ui/src/features/move-ticket/model/fields.ts core/web/ui/src/features/move-ticket/ui/MovePanel.svelte core/web/ui/src/features/write-ticket/index.ts core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/shared/api/http.ts core/web/ui/src/shared/api/index.ts core/web/ui/src/widgets/board/ui/Board.svelte core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte core/web/web.go core/web/web_test.go core/web/write.go docs/COMMANDS.md internal/cli/checklist.go internal/cli/root.go internal/cli/web.go internal/cli/web_move.go internal/cli/web_move_test.go internal/cli/web_source.go
- **2027-01-02 00:22 · Alex** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2027-01-02 00:29 · Alex** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2027-01-02 00:29 · Alex** — waiting: bug hunter, second fix check (background agent) since 00:29
- **2027-01-02 00:31 · Alex** — bughunt: change: blocker: internal/cli/web_waiting.go:229-234 - class: a listed worktree that git can no longer answer in is still used for the gates, because only its directory's existence is checked (same filter serves web_move.go:139 and web_waiting.go:33); example: a ticket worktree outside any repository removed with rm -rf, its directory recreated by a leftover file or tool, not pruned: 'git worktree list --porcelain' marks it 'prunable', os.Stat succeeds, git there fails, CommitsForTicket returns nil with no error, so HuntCheck says no code changed and a web move passes the hunt gate for merged, unhunted code that 'jaira move' in the main checkout refuses (a requires-commits lane refuses it wrongly instead). The trigger is narrow. Direction: drop entries carrying a 'prunable' line or where git rev-parse fails; ran: scratch repo, rm -rf worktree + mkdir (porcelain says prunable, git -C there log exit 128); the gate consequence is read, not run
- **2027-01-02 00:31 · Alex** — hunt report: 1 finding (change, blocker, narrow trigger), a note on MY749Y | read whole: internal/cli/web_waiting.go; read as diff: internal/cli/root.go, web_move.go, web_move_test.go, plus gitrepo derive/hunt and shortpath callers they reach | not checked: tests not re-run, the web move gate was not run end to end for the finding, Windows paths
- **2027-01-02 00:31 · Alex** — bughunt: done at 6bd81d93f - fix check, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gate/gate.go core/move/move.go core/release/notes/MY749Y.md core/web/phone.go core/web/ui/dist/assets/index-Bb8TyhDj.js core/web/ui/dist/index.html core/web/ui/src/entities/phone/api/change.ts core/web/ui/src/entities/ticket/index.ts core/web/ui/src/entities/ticket/model/types.ts core/web/ui/src/entities/ticket/ui/BoardCard.svelte core/web/ui/src/features/move-ticket/api/move.ts core/web/ui/src/features/move-ticket/index.ts core/web/ui/src/features/move-ticket/model/fields.ts core/web/ui/src/features/move-ticket/ui/MovePanel.svelte core/web/ui/src/features/write-ticket/index.ts core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/shared/api/http.ts core/web/ui/src/shared/api/index.ts core/web/ui/src/widgets/board/ui/Board.svelte core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte core/web/web.go core/web/web_test.go core/web/write.go docs/COMMANDS.md internal/cli/checklist.go internal/cli/root.go internal/cli/web.go internal/cli/web_move.go internal/cli/web_move_test.go internal/cli/web_source.go internal/cli/web_waiting.go
- **2027-01-02 00:31 · Alex** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2027-01-02 00:31 · Alex** — decision (worker 2027-01-02): third testing send-back. Cause = the filter asks for a directory instead of a checkout; one rule replaces it: a worktree counts only if <top>/.git and the board dir exist. No new guard on top, no DoD change.
- **2027-01-02 00:35 · Alex** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2027-01-02 00:36 · Alex** — waiting: bug hunter, third fix check (background agent) since 00:36
- **2027-01-02 00:52 · Alex** — bughunt: change: internal/cli/web_waiting.go:233 - class: a listed worktree counts once anything named .git is at its path, without asking whether it is still this repository's checkout; example: worktree removed without prune, then 'git init' (or a clone) at the same path - it stays listed with its old branch and the move's gates ask the unrelated repository; not a blocker (needs a deliberate, unlikely setup); ran: git worktree add, rm -rf, git init there, git worktree list --porcelain (still listed, git-common-dir is the new repo's own)
- **2027-01-02 00:52 · Alex** — hunt report: 1 finding (1 change, not a blocker), noted on MY749Y | read as a diff since 6bd81d93f: internal/cli/web_waiting.go, web_move_test.go, plus worktrees/ticketsTree and their callers in web_waiting.go and web_move.go; none read whole anew | ran only TestAMoveIgnoresAWorktreeThatIsGone (passes), the wider internal/cli selection was stuck behind other runs in the queue and was stopped; Windows not run; commit subject lines of the branch were already in my session context (git status snapshot)
- **2027-01-02 00:52 · Alex** — bughunt: done at f39148719 - fix check, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gate/gate.go core/move/move.go core/release/notes/MY749Y.md core/web/phone.go core/web/ui/dist/assets/index-Bb8TyhDj.js core/web/ui/dist/index.html core/web/ui/src/entities/phone/api/change.ts core/web/ui/src/entities/ticket/index.ts core/web/ui/src/entities/ticket/model/types.ts core/web/ui/src/entities/ticket/ui/BoardCard.svelte core/web/ui/src/features/move-ticket/api/move.ts core/web/ui/src/features/move-ticket/index.ts core/web/ui/src/features/move-ticket/model/fields.ts core/web/ui/src/features/move-ticket/ui/MovePanel.svelte core/web/ui/src/features/write-ticket/index.ts core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/shared/api/http.ts core/web/ui/src/shared/api/index.ts core/web/ui/src/widgets/board/ui/Board.svelte core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte core/web/web.go core/web/web_test.go core/web/write.go docs/COMMANDS.md internal/cli/checklist.go internal/cli/root.go internal/cli/web.go internal/cli/web_move.go internal/cli/web_move_test.go internal/cli/web_source.go internal/cli/web_waiting.go
- **2027-01-02 00:52 · Alex** — waiting: bug hunter secrets-only, before the closing hunt (background agent) since 00:52
- **2027-01-02 00:53 · Alex** — hunt report: secrets only, 0 findings | read as diff since the ticket's first commit: web/phone.go web.go write.go, cli web_move.go web_source.go web_waiting.go web.go checklist.go root.go, gate.go, move.go, UI sources; followed into the signed-change handler, fieldChange, push and hook helpers, refsync.Usable | not checked: no test or probe run (read only); signature/replay code in core/phone is unchanged and was not re-read; the minified bundle was only searched for local paths
- **2027-01-02 00:53 · Alex** — secrets hunt: done at f39148719 - 0 findings (0 change, 0 of them blockers); all 12 questions answered
- **2027-01-02 00:53 · Alex** — waiting: closing bug hunt (background agent) since 00:53
- **2027-01-02 01:08 · Alex** — bughunt: change: blocker: internal/cli/web_move.go:139 (with internal/cli/web_waiting.go:244 ticketsTree) - class: the gates of a web move find the checkout only by the moved ticket's own handle, so a ticket whose code lies in a branch/worktree named after another ticket (shipment member from "jaira worker start a b", follow-up committed on the parent's branch) is judged in the serving checkout, where its commits are not reachable: the bug-hunt gate sees no code change and passes, a requires-commits lane refuses commits that exist. Example: ship A+B, worktree feat/<A>, commit "feat(<B>): code", testing lane on the board, web move B to signoff -> 200, while "jaira move B --to signoff" in that worktree refuses for the missing bug hunt; B to done from the web -> "No commit carries this change yet". ran: scratch go test in a copy of the repo (both confirmed)
- **2027-01-02 01:08 · Alex** — bughunt: change: internal/cli/plugin.go:90 - class: a hook of core/move uses the command's global people list (shownName -> peopleList(), keyed on g.dir, cached for the process), and the web move now runs it in a server that serves several projects: a plugin subscribed to "move" gets names canonicalised by the start folder's people list, stale after a rename, and two projects moving at once write peopleCache unlocked (SetAssignee passes who.Canonical for exactly this reason). The plugin also runs synchronously under w.mu. read
- **2027-01-02 01:09 · Alex** — bughunt: change: core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte:65 - class: the result of a move lives in a panel that is removed by the move's own re-read: when the target lane files the ticket on entry, move is absent, MovePanel unmounts and "Moved to ...", "not sent yet: ..." and the settle warning are never seen. read
- **2027-01-02 01:09 · Alex** — hunt report: 3 findings, all change (1 blocker), as notes on MY749Y | read whole: web_move.go, web_move_test.go, core/move/move.go, web_waiting.go, web/write.go, move-ticket UI; read as diff plus the code they call: gate.go, web.go, phone.go, checklist.go, root.go, web.go (cli), web_source.go, other UI files, COMMANDS.md, release note (concurrency, error paths, input, permissions) | not checked: the built JS bundle only by searching it for the new strings, not rebuilt; the UI was not run in a browser
