---
id: 01MAY2VEW5YJZVR7CRYB868H39
title: "Das Modell ist je Ticket waehlbar, nicht nur je Projekt"
status: done
ready: true
creator: alex
assignee: Sascha
goal: "Der Teamlead schaetzt ein Ticket ein und gibt ihm sein Modell; jeder Worker dieses Tickets startet damit, auch nach einem Neustart."
context: |-
  Wunsch von Alex am 2026-12-28, ueber den Teamlead eines anderen Projekts gemeldet: klein (z.B. ein Bugfix) Haiku, mittel Sonnet, gross oder weitreichend Opus.
  Heute gilt ein Worker-Modell fuer das ganze Projekt: .jaira/models, sonst 'models' in ~/.jaira/settings.json. Ein Ticket kann keins haben.
  Wer ein einzelnes Ticket anders fahren will, aendert .jaira/models, startet spawn.sh und aendert die Datei zurueck. Starten zwei Tickets zugleich, bekommt eins das falsche Modell.
  Anlass: Haiku trug fuenf kleine Tickets, blieb aber an zwei grossen haengen; Sonnet machte beide fertig.
  Stellen: Modellwahl in core/role/builtin/jaira-dispatcher/scripts/spawn.sh (ab etwa Zeile 894), 'jaira roles list --json' (worker_model, worker_model_source), 'jaira show --for-lane' (model, model_source), Give back im Cockpit, 'jaira worker start'.
definition-of-done: "Ein Feld am Ticket nennt Modell und optional Effort, gesetzt bei 'jaira create' und spaeter mit 'jaira set'; es geht vor .jaira/models und settings.json; ohne das Feld bleibt alles wie bisher; Test"
tags:
  - core
  - roles
  - cockpit
blocked-by: []
related:
  - 01MAN16V5G9PJK8KMV0KHX1E36
  - 01M658C7SP4V29E95574CXH98W
  - 01M803BW9Q21K6F982HTHT600Q
commits:
  - 93bced7257bf613a6d4715fc59dad3fb27b20fdf
  - d759186a3e333f617de1c9f1803ecd352653f89d
  - 2930cfb44a8c45ff09b7942211125be5a9739a81
created-at: 2026-12-28T10:24:03Z
updated-at: 2026-12-30T19:31:08Z
assigned-by: Sascha
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T13:17:40Z"
claimed-by: NVV6MG-2868360
claimed-at: 2026-12-30T14:52:32Z
outcome-what: "A ticket has a field 'model' (<model> [<effort>]): jaira create --model, jaira set <id> model=; shown by show, show/list --json and the cockpit's pane; spawn.sh starts worker and dispatcher on it, cheap lanes follow it; teamlead role chooses it by size."
outcome-why: "The model was one choice for the whole project, so one small and one large ticket could not run side by side, and tokens are saved by sizing per ticket."
outcome-resolves: "DoD 1-7: ticket model goes before .jaira/models and settings.json for worker, dispatcher and cheap lanes; strong lanes and review keep the board's; invalid values are refused at set/create and ignored when hand-written. Checked: concurrency (one scalar, no new writer), error paths (bad value refused, unreadable show falls back to roles list), unusual input (quotes, ; $() newline, flag-like, bad effort), permissions (value reaches a shell only after ParseModel and spawn.sh's regex)."
executed-by: sonnet-5-6 medium
review-summary: "A ticket now has an optional field \"model\" (\"<model> [<effort>]\"), set with \"jaira create --model\" or \"jaira set <id> model=\". For that ticket it goes before .jaira/models and settings.json: its worker or dispatcher (spawn.sh reads it from \"jaira show\", so also worker start, continue and give back) and its cheap lanes start on it; strong lanes and the review keep the board's. Values that are no model name or effort are refused on write and ignored when hand-written. show, show --json and the cockpit pane name it; the teamlead role chooses it by ticket size. Without the field the start is as before. Full review of 93bced725 and d759186a3."
review-gaps: "note: edge: spawn.sh:1016 asks the worktree's copy of the ticket; on a shared board without a remote a model set but not yet committed is not seen there, and the project's model starts (fix needs a choice of which copy counts)\\nnote: limit: where the board names no strong model, the strong lanes a worker works itself run on the ticket's model (said in docs/COMMANDS.md and the teamlead role, not in the release note)\\nnote: limit: the TUI and the web page do not present the model; DoD 4 asks for show and the cockpit\\nnote: elsewhere: core/ticket TestDecodeParsesOnceAndMatchesBefore fails on the base batch/3 (65ceb3103) on a logbook ticket of M9JEDZ; PR 423 will likely see it"
test-verdict: "pass: tests of the changed packages green (settings, validate, merge, role, shipped, wintrap, cli subset, tui; cockpit plugin test 1440 pass), web UI built, no type errors; scratch board: create --model, show, refusal of 'x;id' rc=2, two parallel sets both land. core/ticket TestDecodeParsesOnce... fails on a clean HEAD of batch/3 too (old logbook file), not this change. whole suite: not run yet"
hunt-verdict: "pass: hunts at 93bced725 (1 blocker, fixed in d759186a3), fix check 0, closing hunt 1 change non-blocker edge (worktree copy of the ticket on a remote-less shared board). No secrets-only hunter: no key, token, permission check or outgoing data touched"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: DoD 1-7 are met by the code; no blocker found; targeted tests of internal/cli, core/role, core/settings, core/validate and wintrap are green"
review-round: 3
review-check: "1. cd ~/projects/.worktrees/jaira-868h39 && go run ./cmd/jaira set 868H39 model=\"haiku low\" && go run ./cmd/jaira show 868H39 - you see the line \"model   haiku low (from the ticket)\"  2. go run ./cmd/jaira show 868H39 --json - worker_model is haiku, worker_effort low, worker_model_source \"from the ticket\"  3. go run ./cmd/jaira set 868H39 model=\"haiku;id\" - it is refused with \"is no model\"  4. go run ./cmd/jaira show 868H39 --for-lane review --json - model is not haiku  5. go run ./cmd/jaira set 868H39 model= && go run ./cmd/jaira show 868H39 - the model line is gone"
review-verdict-gaps: "note: edge: spawn.sh:1016 asks the worktree's copy of the ticket; on a shared board without a remote a model set but not yet committed is not seen there, and the project's model starts (fix needs a choice of which copy counts)\\nnote: limit: where the board names no strong model, the strong lanes a worker works itself run on the ticket's model (said in docs/COMMANDS.md and the teamlead role, not in the release note)\\nnote: limit: the TUI and the web page do not present the model; DoD 4 asks for show and the cockpit\\nnote: elsewhere: core/ticket TestDecodeParsesOnceAndMatchesBefore fails on the base batch/3 (65ceb3103) on a logbook ticket of M9JEDZ; PR 423 will likely see it"
given-back: 0 before round 3
accepted-while-away: "2026-12-30T14:58:43Z"
---

# Das Modell ist je Ticket waehlbar, nicht nur je Projekt

## Definition of Done

- [x] Ein Feld am Ticket nennt Modell und optional Effort, gesetzt bei 'jaira create' und spaeter mit 'jaira set'; es geht vor .jaira/models und settings.json; ohne das Feld bleibt alles wie bisher; Test
  proof: TestATicketNamesItsOwnModel (internal/cli/models_test.go)
- [x] spawn.sh, 'jaira worker start' und Give back starten den Worker mit dem Modell des Tickets; Test je Weg
  proof: spawn.sh: TestSpawnStartsEachAgentOnItsModel (core/role/spawnmodel_test.go); worker start: TestWorkerStartsListsReadsAndStops with own model (core/role/worker_test.go); give back: board.test.ts 'Give back twice in a row: one worker' - it starts spawn.sh with lane worker, which reads the model
- [x] Festgelegt und getestet ist, was fuer die Lanes strong und cheap und fuer das Review eines solchen Tickets gilt
  proof: settings.ModelForTicket: ticket goes first for worker and cheap, strong and review keep the board's; TestATicketNamesItsOwnModel
- [x] 'jaira show' (auch --json, mit Quelle) und das Cockpit zeigen das Modell des Tickets
  proof: show/show --json: TestATicketNamesItsOwnModel; cockpit: board.test.ts "the pane names the model a ticket's worker starts on"
- [x] Ein ungueltiger Wert wird abgelehnt und erreicht nie eine Shell; Test
  proof: TestATicketNamesItsOwnModel (bad values refused by set and create); TestSpawnStartsEachAgentOnItsModel ('a ticket's model that is no name is dropped')
- [x] Die Teamlead-Rolle sagt: Groesse einschaetzen und das Modell beim Anlegen oder Starten setzen, mit der Zuordnung klein, mittel, gross
  proof: core/role/builtin/jaira-teamlead/SKILL.md, 'Choose the model in the same step'
- [x] core/shipped/shipped.sha256 stimmt; docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: TestEveryInstalledFileIsAShippedVersion; docs/COMMANDS.md; core/release/notes/868H39.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 13:17 · Sascha** — Teamlead 2026-12-30: the person wants this one - choosing the model per ticket is how tokens get saved. subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR. Branch starts from batch/3 (PR 423, not merged yet).
- **2026-12-30 13:18 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 13:18 · Sascha** — decision (worker 2026-12-30): frontmatter 'model' = "<model> [<effort>]", same words as .jaira/models. It goes first for the worker, the dispatcher and the cheap lanes. Strong lanes (review included) and the teamlead keep the board's: the review must not follow the model it checks. A group started as one worker takes the first ticket's. All start paths go through spawn.sh, so the value is read there.
- **2026-12-30 13:32 · Sascha** — waiting: queued go tests and 'claude plugin test' of the cockpit (jaira queue) since 13:34
- **2026-12-30 13:46 · Sascha** — found, not this ticket: core/ticket TestDecodeParsesOnceAndMatchesBefore fails on a clean HEAD of batch/3 (65ceb3103) on .jaira/logbook/sascha-20261230/01MAYY5W...M9JEDZ...md. PR 423's CI will likely see it too.
- **2026-12-30 13:54 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:55 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:55 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:55 · Sascha** — waiting: bug hunt (background agent) since testing start
- **2026-12-30 14:00 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-worker/SKILL.md:521 and jaira-dispatcher/SKILL.md:429 - class: the guard that keeps the review off the running model ("model empty AND you run on worker_model of show <id> => pass model: opus") now compares with a per-ticket value, not with the model the session was started on, so it goes false and the review subagent inherits the cheap model; examples (no Herdr, no strong line in .jaira/models): (a) one worker for two tickets starts on the first one's haiku, show <second> gives worker_model "" or the board's; (b) model= or model=opus is set on a ticket while its haiku worker runs. Same class, docs: the strong lanes the worker works itself (model empty) run on the ticket's haiku even where the board names "worker opus", though docs/COMMANDS.md and the release note say strong lanes keep the board's. ran: two tickets, one created --model haiku: show --json worker_model "haiku" vs "" ; skill text read
- **2026-12-30 14:00 · Sascha** — bughunt: change: core/role/builtin/jaira-teamlead/SKILL.md:549 - class: the text names keys that mean something else in the payload it points to; example: "model and effort are the worker's from jaira show <id> --json" - that payload has a key "model" (the ticket's own, "" without one, or "sonnet high" which Agent does not take) and no key "effort"; the values meant are worker_model and worker_effort, so a teamlead reading .model starts the subagent worker on its own model and drops the board's worker model. ran: jaira show <id> --json on a ticket without model ("model": "", "worker_model" separate); read
- **2026-12-30 14:00 · Sascha** — waiting: bug hunt (background agent) since testing start; tests are done
- **2026-12-30 14:00 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/board.ts:452 - class: a surface shows the raw field as the model in use without the ParseModel check that show and spawn apply; example: a hand-written or merged "model: gpt 4 turbo" shows in the Acceptance pane as "Model gpt 4 turbo" although no agent is started on it (jaira show says "no model, ignored"); read
- **2026-12-30 14:00 · Sascha** — hunt report: 3 findings, all change, 1 blocker, as notes on 868H39 | read: the whole diff plus core/settings/models.go, the model and group parts of spawn.sh and of the worker/dispatcher/teamlead skills, create/set/show code paths; the other listed files as diff only (flow.go, tickets.go, schema.go, validate.go, mod files, tests, dist), not as whole modules | not checked: no real claude or Herdr start, --on remote start, the test suites (not run by me)
- **2026-12-30 14:00 · Sascha** — bughunt: done at 93bced725 - first hunt, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/words.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/868H39.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/spawnmodel_test.go core/role/worker_test.go core/settings/models.go core/shipped/shipped.sha256 core/ticket/schema.go core/validate/validate.go core/web/ui/dist/assets/index-CSIEv9OD.js core/web/ui/dist/index.html docs/COMMANDS.md internal/cli/create.go internal/cli/flow.go internal/cli/models_test.go internal/cli/setfields.go internal/cli/tickets.go
- **2026-12-30 14:01 · Sascha** — testing: class: the guard 'do not review on the running model' compares a configured value with itself; example: group worker on A's haiku, show B says ''; fix: compare with the model the system prompt names. Plus edges: teamlead text names model/effort instead of worker_model/worker_effort; list/show --json hand the cockpit an invalid raw model.
- **2026-12-30 14:02 · Sascha** — waiting: tests of the correction (jaira queue)
- **2026-12-30 14:19 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:19 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:20 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:20 · Sascha** — waiting: bug hunt fix check (background agent)
- **2026-12-30 14:48 · Sascha** — hunt report: no findings | read as a diff since 93bced725 with what it touches: the three role SKILL.md files, shipped.sha256, docs/COMMANDS.md, internal/cli/models_test.go, internal/cli/tickets.go (usableModel, against ParseModel, show, set, --for-lane and spawn.sh) | the full core/role run hit go test's 10m timeout on a loaded machine (its text, install and model tests pass when run alone); I saw the two commit subjects in the session-start git status before reading
- **2026-12-30 14:48 · Sascha** — bughunt: done at d759186a3 - fix check, 0 findings (0 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/words.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/868H39.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/spawnmodel_test.go core/role/worker_test.go core/settings/models.go core/shipped/shipped.sha256 core/ticket/schema.go core/validate/validate.go core/web/ui/dist/assets/index-CSIEv9OD.js core/web/ui/dist/index.html docs/COMMANDS.md internal/cli/create.go internal/cli/flow.go internal/cli/models_test.go internal/cli/setfields.go internal/cli/tickets.go
- **2026-12-30 14:48 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:48 · Sascha** — waiting: closing bug hunt (background agent). No secrets-only hunter: the change touches no key, token, permission check or data leaving the machine; the model value reaching a command line is covered by ParseModel, spawn.sh's regex and tests.
- **2026-12-30 14:51 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/spawn.sh:1018 - class: the model is asked from the worktree's copy of the ticket, which on a shared board without a remote is the last committed one, so a model set since that commit is silently not used; example: jaira set <id> model=haiku uncommitted in the main checkout, then a new worktree: show there says worker_model empty and spawn.sh starts the project's model; same stale copy for the cheap lanes (--for-lane, spawn.sh:1026). Edge, not a blocker: every other uncommitted ticket edit is invisible there too, and boards with a remote or unshared boards read the new value; ran: probe boards, main=haiku, wt= (empty)
- **2026-12-30 14:51 · Sascha** — hunt report: 1 finding (change, not a blocker), note above | change read whole with its callers: spawn.sh model and start paths, settings model code, set/create/show write and read paths, worker start, cockpit model display; web bundle diffed (it only compiles board.ts) | not checked: test suite not run, no real claude/Herdr start, Windows and WSL start lines read only, a remote-machine start (--on) not tried
- **2026-12-30 14:51 · Sascha** — bughunt: done at d759186a3 - closing hunt, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/words.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/868H39.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/spawnmodel_test.go core/role/worker_test.go core/settings/models.go core/shipped/shipped.sha256 core/ticket/schema.go core/validate/validate.go core/web/ui/dist/assets/index-CSIEv9OD.js core/web/ui/dist/index.html docs/COMMANDS.md internal/cli/create.go internal/cli/flow.go internal/cli/models_test.go internal/cli/setfields.go internal/cli/tickets.go
- **2026-12-30 14:52 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:52 · Sascha** — waiting: fresh review (herdr tab, run-lane.sh)
- **2026-12-30 14:57 · Sascha** — review: done at d759186a3
- **2026-12-30 14:57 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:58 · Sascha** — report: a ticket can name its own model (create --model / set model=) and its worker starts on it | signoff, context 264k of 1000k, cache warm 60 min after the last answer | accept by person or teamlead; review 'accept' with 4 notes; whole suite: not run yet; core/ticket TestDecodeParsesOnce fails on base batch/3 too (PR 423); pushed to origin/feat/868h39, no PR
- **2026-12-30 14:58 · Sascha** — accepted by the teamlead, the person was away
