---
id: 01MAN16V5G9PJK8KMV0KHX1E36
title: "Modell und Effort der Worker je Projekt waehlen, mit eigener Einstellung im Board"
status: testing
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
updated-at: 2026-12-24T23:04:38Z
updated-by: Sascha
claimed-by: NVV6MG-1648297
claimed-at: 2026-12-24T22:02:49Z
outcome-what: "feat/CXH98W-models merged with its authors; .jaira/models (kind, model, effort per line) read before settings.json by roles list, show --for-lane, spawn.sh and the settings screen; validate reports bad lines; move --executed-by leaves a note per lane; role texts say when a lane goes to another agent"
outcome-why: A project could not run its workers on another model without changing every project on the machine
outcome-resolves: "worker sonnet in one project's .jaira/models starts its workers on sonnet and the review on strong or the account default; every other project has no entry and starts as before. Checked: bad and dangerous values, CRLF, byte order mark, wrong JSON shapes, a broken settings.json. Open for a person: the real tab started on sonnet"
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "nextModelChoice lost its second return value and one of its loops (internal/tui/settings.go); Berk's DefaultModels and his tests of them went with the decision of 2026-12-24. Left: the two guards on the model name, in settings and in spawn.sh, because the script also runs against an older jaira"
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
