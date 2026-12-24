---
id: 01MAN16V5G9PJK8KMV0KHX1E36
title: "Modell und Effort der Worker je Projekt waehlen, mit eigener Einstellung im Board"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "In einem Projekt laufen die Worker auf dem Modell, das dieses Projekt nennt, z.B. Sonnet oder Haiku, waehrend alle anderen Projekte bleiben, wie sie sind."
context: |-
  Alex am 2026-12-24: will Sonnet und Haiku in der Entwicklung ausprobieren, aber nur in einem Projekt.
  Heute startet spawn.sh Worker ohne Modell, also mit dem, was Claude Code vorgibt; nur die Chats Explain und Discuss haben eine Wahl (.jaira/chat-model).
  Berk hat die Wahl fuer den ganzen Rechner gebaut (CXH98W, Zweig feat/CXH98W-models auf upstream, 53a5a56a, in signoff seit November, nicht in master): settings.json 'models' mit orchestrator, worker, strong, cheap, je Modell und Effort. Es fehlt die Wahl je Projekt.
  Der Zweig ist zwei Monate alt und muss mit master zusammengefuehrt werden.
definition-of-done: Der Code aus feat/CXH98W-models ist mit seinen Commits uebernommen und mit upstream/master zusammengefuehrt; Berks Commits behalten ihren Autor
tags:
  - cli
  - roles
blocked-by: []
related: []
follows: 01M658C7SP4V29E95574CXH98W
commits: []
created-at: 2026-12-24T22:02:09Z
updated-at: 2026-12-24T23:53:57Z
updated-by: Sascha
claimed-by: NVV6MG-1648297
claimed-at: 2026-12-24T22:02:49Z
outcome-what: "feat/CXH98W-models merged with its authors; .jaira/models (kind, model, effort per line) read before settings.json by roles list, show --for-lane, spawn.sh and the settings screen; validate reports bad lines; move --executed-by leaves a note per lane; role texts say when a lane goes to another agent"
outcome-why: A project could not run its workers on another model without changing every project on the machine
outcome-resolves: "worker sonnet in one project's .jaira/models starts its workers on sonnet and the review on strong or the account default; every other project has no entry and starts as before. Checked: bad and dangerous values, CRLF, byte order mark, wrong JSON shapes, a broken settings.json. Open for a person: the real tab started on sonnet"
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "round 2, the fix since b23dd14b4: nothing to remove; SetMachineModel and SetBoardModel stay two functions, one edits JSON, the other lines with comments. Round 1: nextModelChoice lost its second return value; the two guards on the model name stay, in settings and in spawn.sh, because the script also runs against an older jaira"
test-verdict: "pass: affected tests green (core/settings, core/shipped, wintrap, core/role in two parts, internal/tui Settings|NewTickets, internal/cli ForLane|RolesList|MoveNotes), builds for Linux and Windows; DoD 1-7 and 9 checked in the tree; two scratch projects: 'worker sonnet high' in one gives its worker sonnet, the other keeps the account default; a flag as model name and an unreadable file give the account default and a bad_models warning; four writers at once all land; claude --model sonnet --effort high starts on claude-sonnet-5-6. Not run: the whole internal/cli and internal/tui suites (tests: affected). DoD 8, a real worker tab, is the person's"
hunt-verdict: "fail: bughunt done at c46c24a5d, 1 change (edge): the brief guesses from a note's text whether a move wrote it"
round: 4
back-from: testing
back-by: lane
back-count: "0"
---

# Modell und Effort der Worker je Projekt waehlen, mit eigener Einstellung im Board

## Definition of Done

- [x] Der Code aus feat/CXH98W-models ist mit seinen Commits uebernommen und mit upstream/master zusammengefuehrt; Berks Commits behalten ihren Autor
  proof: merge commit c486232d7, second parent 53a5a56a3; git log c486232d7^1..c486232d7^2 --format=%an names berkc on all nine
- [x] Eine mit dem Board eingecheckte Datei .jaira/models nennt Modell und Effort fuer orchestrator, worker, strong und cheap; sie geht vor settings.json, einzelne Eintraege duerfen fehlen; ein falscher Wert wird von jaira validate gemeldet und nie in eine Kommandozeile gesetzt; Test
  proof: core/settings/models.go BoardModels, ModelFor; TestModelsBoardBeforeMachine, TestModelsRejectBadValues (core/settings/models_test.go), TestRolesListAndValidateReadTheBoardModels (internal/cli/models_test.go); second guard in spawn.sh, TestSpawnStartsEachAgentOnItsModel (core/role/spawnmodel_test.go)
- [x] Ohne jede Einstellung startet alles wie heute, mit dem Modell, das Claude Code vorgibt: kein Worker wechselt still auf Haiku (decision Alex 2026-12-24, anders als CXH98W Punkt 3); Test
  proof: TestModelsNothingConfigured (core/settings/models_test.go); 'a worker with nothing configured keeps the account default' in TestSpawnStartsEachAgentOnItsModel (core/role/spawnmodel_test.go)
- [x] Die Review laeuft auf dem Modell fuer strong, auch wenn der Worker ein kleineres hat; wer eine Lane auf welchem Modell und Effort gearbeitet hat, steht am Ticket, damit man Modelle vergleichen kann
  proof: TestForLaneCarriesTheTierModel: review stays on opus while the board's worker is sonnet; TestMoveNotesWhichModelWorkedTheLane (internal/cli/models_test.go); jaira-worker/SKILL.md 'No Herdr' names opus so a subagent does not inherit
- [x] Ein Worker auf kleinerem Modell gibt nur die Lanes ab, deren Modell sich wirklich unterscheidet; ob der Effort zaehlt, ist festgelegt und beschrieben
  proof: core/role/builtin/jaira-worker/SKILL.md 'A lane on another model'; docs/COMMANDS.md 'Which model the agents start on': effort alone never counts
- [x] Im Einstellungsbildschirm (S) steht, welches Modell gilt und woher es kommt: Projekt, Rechner oder Vorgabe von Claude Code; umschaltbar fuer beide Orte
  proof: TestSettingsStepsTheModels (internal/tui/settings_test.go): enter steps the project, m the machine, the row names the source
- [x] roles list --json nennt alle vier Eintraege mit Quelle; docs/COMMANDS.md; core/release/notes/<ID>.md
  proof: TestRolesListAndValidateReadTheBoardModels (internal/cli/models_test.go); docs/COMMANDS.md 'Which model the agents start on'; core/release/notes/HX1E36.md
- [ ] seen by a person: in einem Projekt sonnet gesetzt, der Worker dort startet mit sonnet, in einem anderen Projekt nicht
- [x] input classes covered by tests: no file, empty file, comments, CRLF and byte order mark, unknown entry, entry named twice, bad model (shell characters, leading dash), bad effort, a settings.json whose models has the wrong shape loses no other setting
  proof: core/settings/models_test.go TestModelsNothingConfigured, TestModelsBoardBeforeMachine (byte order mark, CRLF, comments), TestModelsRejectBadValues, TestModelsOfAnyShapeKeepTheOtherSettings, TestSetBoardModelTwoWritersAtOnce

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] merge upstream/feat/CXH98W-models as a merge commit, conflicts resolved, authors kept
- [x] core/settings: .jaira/models read before settings.json, no built-in models, tolerant JSON, model name never starts with '-'; tests
- [x] show --for-lane and roles list carry all four entries with source; validate reports bad_models; tests
- [x] spawn.sh starts tabs on it, empty = no flag; tests with a board file
- [x] move --executed-by leaves a 'worked:' note per lane; worker, lane, dispatcher, teamlead skills say how; shipped hashes
- [x] part one green: commit, push, note on the ticket
- [x] settings screen: value and source, project and machine both switchable; tests
- [x] docs/COMMANDS.md, release note HX1E36 (and CXH98W's note corrected to the new default)

## Progress
- **2026-12-24 22:02 · Sascha** — teamlead 2026-12-24: branch from upstream/master; merge upstream/feat/CXH98W-models (8 files conflict, 1456 commits behind), keep its authors. Read CXH98W (jaira show CXH98W): its item 3 (default haiku for workers) is changed here by Alex' decision, say so in the release note; CXH98W stays Berk's, do not move it. feat/wctrbp changes settings.go and spawn.sh too and merges first or second: keep the change there small. Affected tests only, TMPDIR under ~/.cache, go test with -p 2 through 'heavy --small'. Not a blocker for 0.7.0.
- **2026-12-24 22:02 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 22:03 · Sascha** — teamlead 2026-12-24: Alex wants to start a worker on sonnet or haiku in one project on the morning of 2026-12-25. Build that path first and commit it on its own: .jaira/models is read, spawn.sh starts the worker with its model and effort, the review stays on strong, the model stands on the ticket. The settings screen comes after it. Say on the ticket when that part is green.
- **2026-12-24 22:04 · Sascha** — plan decisions (worker 2026-12-24), nothing left open for a person:
1) .jaira/models: one line per entry, '<orchestrator|worker|strong|cheap> <model> [<effort>]', # comments. An entry wins whole, board before machine; a line with a bad model counts as absent, a bad effort is dropped and the model kept, both reported by validate (bad_models). A model name may not start with '-', so it can never be read as a flag.
2) No entry anywhere = empty model = no --model/--effort = the account default (Alex 2026-12-24, instead of CXH98W item 3).
3) 'cheap' without an entry follows 'worker' (board: cheap, worker; then machine: cheap, worker), so 'worker sonnet' alone also covers the lanes of the dispatcher way of working. 'strong' never follows worker: without an entry it is the account default.
4) A worker hands a lane on only when --for-lane names a model AND it is not the one its session really runs on. Effort alone never counts: a new agent reads the whole ticket again, which costs more than the other effort gains. So 'worker sonnet' alone = one worker does all lanes, review apart; 'strong opus' beside it = the strong lanes go to opus.
5) The fresh review never inherits the worker's model: its own tab gets strong or the account default; a subagent would inherit, so the skill names one.
6) Who worked a lane: move --executed-by '<model> <effort>' keeps writing the field (last one wins) and now also appends a note 'worked: <lane> on <model> <effort>', one per lane and round.
- **2026-12-24 22:12 · Sascha** — waiting: tests of part one through heavy (background run of this session) since 22:12
- **2026-12-24 22:29 · Sascha** — part one (73d372646) is on origin/feat/hx1e36. Its first test run: core/settings, core/role (spawn.sh), core/shipped, core/release, wintrap green; internal/cli red in one test only, TestRolesListAndValidateReadTheBoardModels, whose assertion was wrong (validate exits 3 over the bare test ticket; the bad_models line it looks for was there). Corrected in the worktree, second run waits in the queue.
- **2026-12-24 22:35 · Sascha** — waiting: tests of the settings screen and of core/role through heavy (background runs of this session) since 22:35
- **2026-12-24 22:35 · Sascha** — teamlead 2026-12-24 22:40: probed part one at 73d372646 in two scratch repos with a built binary and spawn.sh of the branch: .jaira/models 'worker sonnet high / strong opus' starts the worker as 'Sonnet 5.6 with high effort' and review resolves to opus; without the file the worker starts on the account default; 'worker x;rm high' is ignored and reported by jaira validate. Not probed: a full worker run through the lanes with the review handed to opus.
- **2026-12-24 22:48 · Sascha** — b139521ce was pushed before its core/role run was read: that run of the whole package hit go test's 10 minute limit on the loaded machine (no failed assertion seen in what was kept of the log). The affected tests run again in two parts; not green until that is noted here.
- **2026-12-24 22:48 · Sascha** — critique: read the whole diff against upstream/master, nothing sends it back. Weighed and let stand: a second reader beside ChatModelFor (one line there, four keyed entries here); modelName now refuses a leading dash for the chat model too, the same command line.
- **2026-12-24 23:04 · Sascha** — core/role green in two parts (Spawn|Chat; Model|Shipped|Skill|Role|Install), core/settings, internal/tui Settings|NewTickets, internal/cli ForLane|RolesList|MoveNotes green: b139521ce had no failing test, its red run was the 10 minute limit. SetBoardModel now takes the store's lock: two settings screens could lose each other's line.
- **2026-12-24 23:06 · Sascha** — waiting: bug hunt (subagent of this session) since 23:06
- **2026-12-24 23:07 · Sascha** — bughunt: change: internal/cli/flow.go:227 - class: every move with --executed-by appends a note, and a reader that takes the newest N notes gets those instead of the findings: internal/cli/tickets.go:968 (briefNotes = 4, handed to the explain and discuss chats, whose prompt says not to read the ticket again), also jaira show --notes-last; a lane without an agent step gets one too (worked: todo, worked: backlog), and so does a second move into the lane the ticket is already in; example: two findings noted, then five moves with --executed-by: notes_last of --brief holds four "worked:" lines and neither finding; ran: jaira move x5 --executed-by "sonnet-5-6 high", then jaira show <id> --brief | jaira json get notes_last. An edge: with a note per lane in between about half of the four are lost, not all
- **2026-12-24 23:07 · Sascha** — bughunt: change: core/settings/models.go:60 - class: a "models" entry of settings.json the reader cannot take is dropped without a word, and the next write of settings.json by any row of the settings screen deletes it from the file, unknown fields inside a good entry too; the "server" entry beside it is kept raw for exactly this reason; jaira validate and roles list report nothing (a bad effort such as "haiku hihg" is dropped as silently); example: {"worker":"claude sonnet high","strong":{"model":"opus","effort":3},"cheap":{"model":"haiku","note":"trial"}} is {"cheap":{"model":"haiku"}} after switching Agents per ticket; ran: scratch test calling settings.Update on that file (removed again), jaira roles list and validate (exit 0, nothing said). An edge, not marked blocker: what is lost had no effect before, but it is a hand-written line
- **2026-12-24 23:07 · Sascha** — bughunt: change: core/settings/models.go:216 - class: a lane tier that is not spelled exactly strong counts as cheap and so follows the worker, also for a lane that judges the work (another case, or a name of its own such as premium in a project lane file); nothing reports it, model_source reads like a normal entry; example: review.md with "model-tier: Strong" and .jaira/models "worker sonnet high": --for-lane review gives model sonnet, "from .jaira/models, shared with the board, as the worker", so the review runs on the model it checks; ran: jaira show <id> --for-lane review --json, jaira validate (no word about the tier). An edge: the shipped lanes all say strong or cheap; an unknown tier is documented in the code comment only, not in docs/COMMANDS.md
- **2026-12-24 23:07 · Sascha** — hunt report: 3 findings, all change, none a blocker, as notes on HX1E36 | first hunt; read whole: core/settings/models.go and settings.go, internal/tui/settings.go, spawn.sh; read as diff against upstream/master with the surrounding functions: flow.go, roles.go, validate.go, the four SKILL.md, docs, release notes, tests, shipped.sha256 | not checked: a real tab on Windows or WSL, whether haiku takes --effort, a full worker run that hands a lane on; the repository test suite was not run. The hunter printed the whole ticket once at the start, so this hunt was not free of its story
- **2026-12-24 23:07 · Sascha** — bughunt: done at b23dd14b4 - 3 findings (3 change, 0 pre-existing) in 21 files, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/CXH98W.md core/release/notes/HX1E36.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/spawnmodel_test.go core/settings/models.go core/settings/models_test.go core/settings/settings.go core/settings/settings_test.go core/shipped/shipped.sha256 docs/AGENTS.md docs/COMMANDS.md internal/cli/flow.go internal/cli/models_test.go internal/cli/roles.go internal/cli/validate.go internal/tui/settings.go internal/tui/settings_test.go
- **2026-12-24 23:08 · Sascha** — testing: back for all three hunt findings. The tier one breaks definition of done 4 (the review on the worker's model), the brief one takes the findings from explain and discuss; the settings.json one is an edge that rides along.
- **2026-12-24 23:08 · Sascha** — hunt findings closed at the cause: a worked: note is left only on the way out of an agent's lane and never fills --brief; the models entry of settings.json is kept raw like server, a step changes its own kind only; a tier that is neither strong nor cheap has no model and says so in model_source, instead of following the worker. Affected tests run now.
- **2026-12-24 23:12 · Sascha** — waiting: bug hunt round 2 (subagent of this session) since 23:12
- **2026-12-24 23:14 · Sascha** — bughunt: change: blocker: internal/cli/flow.go:229 - class: jaira move with an executed-by value (flag --executed-by, or "executed_by" in the --from-lane JSON) on a ticket whose current lane is not installed on its board: "from, _ := env.Lanes.Get(t.Status)" is nil there and from.Agentic panics, before the gate can refuse or --force can override; without executed-by the same move answers properly. example: status gone-lane, "move <id> --to in-progress --executed-by \"sonnet high\"" with and without --force dies with a nil pointer dereference instead of the refusal "unrecognized lane", nothing is moved; ran: on a scratch board (exit 2, SIGSEGV at flow.go:229; the same move without --executed-by --force: exit 0); blame: e21aace41
- **2026-12-24 23:14 · Sascha** — bughunt: change: internal/cli/tickets.go:977 - class: a note written by a person or an agent with jaira note that begins with "worked: " is taken for the note of a move, because only the prefix is compared and not the shape "worked: <lane> on <model>"; it is left out of notes_last in show --brief, so the explain and discuss chats never see it. example: "worked: only after raising the timeout to 30s; without it the push hangs" gives notes_last [] with notes_total 1; ran: jaira note + jaira show --brief on a scratch board (exit 0, note missing); blame: e21aace41
- **2026-12-24 23:14 · Sascha** — hunt report: 2 findings, both change, 1 of them a blocker, both notes on HX1E36 | read whole: internal/cli/tickets.go (new to the list); read as a diff since b23dd14b4: core/settings/models.go, models_test.go, settings.go, docs/COMMANDS.md, internal/cli/flow.go, models_test.go, internal/tui/settings.go; the other files of the list have no change since | not checked: a real agent started through spawn.sh, and the settings screen in a live terminal
- **2026-12-24 23:14 · Sascha** — bughunt: done at e21aace41 - 2 findings (2 change, 0 pre-existing) in 22 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/CXH98W.md core/release/notes/HX1E36.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/spawnmodel_test.go core/settings/models.go core/settings/models_test.go core/settings/settings.go core/settings/settings_test.go core/shipped/shipped.sha256 docs/AGENTS.md docs/COMMANDS.md internal/cli/flow.go internal/cli/models_test.go internal/cli/roles.go internal/cli/tickets.go internal/cli/validate.go internal/tui/settings.go internal/tui/settings_test.go
- **2026-12-24 23:21 · Sascha** — decision (Alex 2026-12-24 23:10, through the teamlead): to signoff tonight for 0.7.0; every edge a hunt or review names is fixed, not left open; limits stay limits; every commit is pushed. Definition of done 8 stays open for a person: a real worker tab on sonnet in one project
- **2026-12-24 23:25 · Sascha** — optimize round 3: nothing to remove in the fix since e21aace41; review-gaps stands
- **2026-12-24 23:26 · Sascha** — waiting: bug hunt round 3 (subagent of this session) since 23:26
- **2026-12-24 23:44 · Sascha** — teamlead 2026-12-24: after hunt round 3 merge upstream/master (1fc9f590b, ZK21KT), rebuild core/web/ui dist if hooks/board.ts or texts.ts changed, then review and signoff
- **2026-12-24 23:53 · Sascha** — bughunt: change: internal/cli/flow.go:341 (isWorkedNote, used in internal/cli/tickets.go:978) - class: a note a move left is told from a person's note by guessing from its text and the lanes the board has now, so show --brief errs both ways. (a) move notes come back and push real notes out of the newest four: a --executed-by with a line break (note written at flow.go:230 is then two lines), or a lane later taken off the board (by the same check also a ticket moved to a board without that lane, read only); (b) a person's one-line note is dropped when it has the shape "worked: <lane> on ...". examples: four moves with --executed-by "sonnet<newline>high" after a note "real finding": notes_last holds four worked: notes and not the finding; "jaira lanes remove pre-process": three "worked: pre-process on opus high" return; note "worked: review on Windows only, Linux still fails": notes_last is []. Not a blocker: the ticket keeps every note, notes_total counts them, only the brief is wrong. ran: jaira built from c46c24a5d on a scratch board, all three seen
- **2026-12-24 23:53 · Sascha** — hunt report: 1 finding, 1 change (an edge, no blocker), as a note on HX1E36 | read whole: internal/cli/jsonget_test.go; read as a diff since e21aace41: internal/cli/flow.go, internal/cli/tickets.go, internal/cli/models_test.go, with the functions around them; the other files have no change since then | not run: the ticket moved to another board (read only); go test ran only for the touched tests of internal/cli (green), not the whole suite
- **2026-12-24 23:53 · Sascha** — bughunt: done at c46c24a5d - 1 finding (1 change, 0 pre-existing) in 23 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/CXH98W.md core/release/notes/HX1E36.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/spawnmodel_test.go core/settings/models.go core/settings/models_test.go core/settings/settings.go core/settings/settings_test.go core/shipped/shipped.sha256 docs/AGENTS.md docs/COMMANDS.md internal/cli/flow.go internal/cli/jsonget_test.go internal/cli/models_test.go internal/cli/roles.go internal/cli/tickets.go internal/cli/validate.go internal/tui/settings.go internal/tui/settings_test.go
- **2026-12-24 23:53 · Sascha** — decision (worker 2026-12-24): the guess goes. A move ends its note with the fixed words '(by jaira move)' and writes it on one line; the brief leaves out exactly those. No lane list, no shape of a sentence any more, which is what rounds 2 and 3 kept finding examples for
