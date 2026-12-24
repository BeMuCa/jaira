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
updated-at: 2026-12-24T22:12:38Z
updated-by: Sascha
claimed-by: NVV6MG-1648297
claimed-at: 2026-12-24T22:02:49Z
---

# Modell und Effort der Worker je Projekt waehlen, mit eigener Einstellung im Board

## Definition of Done

- [ ] Der Code aus feat/CXH98W-models ist mit seinen Commits uebernommen und mit upstream/master zusammengefuehrt; Berks Commits behalten ihren Autor
- [ ] Eine mit dem Board eingecheckte Datei .jaira/models nennt Modell und Effort fuer orchestrator, worker, strong und cheap; sie geht vor settings.json, einzelne Eintraege duerfen fehlen; ein falscher Wert wird von jaira validate gemeldet und nie in eine Kommandozeile gesetzt; Test
- [ ] Ohne jede Einstellung startet alles wie heute, mit dem Modell, das Claude Code vorgibt: kein Worker wechselt still auf Haiku (decision Alex 2026-12-24, anders als CXH98W Punkt 3); Test
- [ ] Die Review laeuft auf dem Modell fuer strong, auch wenn der Worker ein kleineres hat; wer eine Lane auf welchem Modell und Effort gearbeitet hat, steht am Ticket, damit man Modelle vergleichen kann
- [ ] Ein Worker auf kleinerem Modell gibt nur die Lanes ab, deren Modell sich wirklich unterscheidet; ob der Effort zaehlt, ist festgelegt und beschrieben
- [ ] Im Einstellungsbildschirm (S) steht, welches Modell gilt und woher es kommt: Projekt, Rechner oder Vorgabe von Claude Code; umschaltbar fuer beide Orte
- [ ] roles list --json nennt alle vier Eintraege mit Quelle; docs/COMMANDS.md; core/release/notes/<ID>.md
- [ ] seen by a person: in einem Projekt sonnet gesetzt, der Worker dort startet mit sonnet, in einem anderen Projekt nicht
- [ ] input classes covered by tests: no file, empty file, comments, CRLF and byte order mark, unknown entry, entry named twice, bad model (shell characters, leading dash), bad effort, a settings.json whose models has the wrong shape loses no other setting

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [~] merge upstream/feat/CXH98W-models as a merge commit, conflicts resolved, authors kept
- [ ] core/settings: .jaira/models read before settings.json, no built-in models, tolerant JSON, model name never starts with '-'; tests
- [ ] show --for-lane and roles list carry all four entries with source; validate reports bad_models; tests
- [ ] spawn.sh starts tabs on it, empty = no flag; tests with a board file
- [ ] move --executed-by leaves a 'worked:' note per lane; worker, lane, dispatcher, teamlead skills say how; shipped hashes
- [ ] part one green: commit, push, note on the ticket
- [ ] settings screen: value and source, project and machine both switchable; tests
- [ ] docs/COMMANDS.md, release note HX1E36 (and CXH98W's note corrected to the new default)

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
