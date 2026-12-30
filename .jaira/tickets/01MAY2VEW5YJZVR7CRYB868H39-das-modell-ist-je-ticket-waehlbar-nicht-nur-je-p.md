---
id: 01MAY2VEW5YJZVR7CRYB868H39
title: "Das Modell ist je Ticket waehlbar, nicht nur je Projekt"
status: in-progress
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
commits: []
created-at: 2026-12-28T10:24:03Z
updated-at: 2026-12-30T14:02:23Z
assigned-by: Sascha
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T13:17:40Z"
claimed-by: NVV6MG-4004321
claimed-at: 2026-12-30T13:17:56Z
outcome-what: "A ticket has a field 'model' (<model> [<effort>]): jaira create --model, jaira set <id> model=; shown by show, show/list --json and the cockpit's pane; spawn.sh starts worker and dispatcher on it, cheap lanes follow it; teamlead role chooses it by size."
outcome-why: "The model was one choice for the whole project, so one small and one large ticket could not run side by side, and tokens are saved by sizing per ticket."
outcome-resolves: "DoD 1-7: ticket model goes before .jaira/models and settings.json for worker, dispatcher and cheap lanes; strong lanes and review keep the board's; invalid values are refused at set/create and ignored when hand-written. Checked: concurrency (one scalar, no new writer), error paths (bad value refused, unreadable show falls back to roles list), unusual input (quotes, ; $() newline, flag-like, bad effort), permissions (value reaches a shell only after ParseModel and spawn.sh's regex)."
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none
test-verdict: "pass: tests of the changed packages green (settings, validate, merge, role, shipped, wintrap, cli subset, tui; cockpit plugin test 1440 pass), web UI built, no type errors; scratch board: create --model, show, refusal of 'x;id' rc=2, two parallel sets both land. core/ticket TestDecodeParsesOnce... fails on a clean HEAD of batch/3 too (old logbook file), not this change. whole suite: not run yet"
hunt-verdict: "fail: review subagent can inherit the cheap model (worker/dispatcher skill compares with the ticket's value, not the session's model)"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
