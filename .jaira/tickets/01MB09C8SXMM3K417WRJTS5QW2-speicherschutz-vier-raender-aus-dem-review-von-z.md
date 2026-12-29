---
id: 01MB09C8SXMM3K417WRJTS5QW2
title: "Speicherschutz: vier Raender aus dem Review von ZZAX2Y"
status: in-progress
ready: true
creator: Sascha
goal: jaira queue und der Hinweis auf beendete Worker sagen nie etwas Falsches und verschweigen kein fehlendes Limit.
context: |-
  Der Speicherschutz (ZZAX2Y) ist abgenommen, das Review liess vier kleine Fehler offen.
  1. 'jaira queue run --memory 50' ohne systemd-run laeuft ohne Limit und sagt nichts.
  2. internal/cli/queue.go druckt den Prozessnamen aus /proc/<pid>/comm roh: Steuerzeichen aus einem Container erreichen das Terminal.
  3. causeOf in core/queue/limit_linux.go urteilt nach dem Hoechststand der Kontrollgruppe. Darin steckt auch Datei-Cache, darum heisst es 'eigenes Limit ueberschritten', obwohl die Maschine voll war.
  4. wakeForDied in core/mod/builtin/jaira-cockpit/hooks/register.tsx: zwei Sitzungen in derselben Minute koennen den Teamlead zweimal wecken.
  Dazu: scheitert systemd-run nach geglueckter Probe, endet der Lauf mit 1 statt 125.
definition-of-done: Ohne moegliches Limit steht bei --memory eine Zeile auf stderr; Test
tags:
  - concurrency
  - cockpit
blocked-by: []
related: []
follows: 01MAZ9FD31GA2AXXG7MGZZAX2Y
commits: []
created-at: 2026-12-29T06:56:34Z
updated-at: 2026-12-29T18:55:03Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-2703321
claimed-at: 2026-12-29T18:34:13Z
---

# Speicherschutz: vier Raender aus dem Review von ZZAX2Y

## Definition of Done

- [x] Ohne moegliches Limit steht bei --memory eine Zeile auf stderr; Test
  proof: internal/cli/queue_unix_test.go TestQueueTellsWhenThereIsNoLimit (no limit, --memory; inside another)
- [x] Der Prozessname wird vor dem Drucken gesaeubert, wie in inbox.Clean; Test
  proof: internal/cli/queue_unix_test.go TestQueuePrintsNoControlCharacters
- [x] Die Ursache kommt aus den Limit-Kills der Gruppe, nicht aus dem Hoechststand; Test
  proof: core/queue/limit_linux.go scope.cause; core/queue/limit_linux_test.go TestWhichMemoryRanOut; real kill: TestQueueEndsARunOverItsLimit
- [x] Ein beendeter Worker weckt den Teamlead genau einmal; Test mit zwei Sitzungen
  proof: core/mod/builtin/jaira-cockpit/hooks/register.tsx markOnce; tests/board.test.ts 'two sessions in the same minute tell of an ended worker once' (red on the old register.tsx)
- [x] Ein Fehler von systemd-run ergibt 125; Test
  proof: core/queue/run_unix.go ErrLimit; internal/cli/queue_unix_test.go TestQueueTellsWhenThereIsNoLimit (systemd-run fails)
- [x] core/release/notes/<ID>.md und core/shipped/shipped.sha256 stimmen
  proof: core/release/notes/TS5QW2.md; scripts/shipped-history.sh --check
- [x] Ein angehaltener Lauf (Ctrl-Z) in der Schlange haelt niemanden ohne Ende auf; Test
  proof: core/queue/queue.go admit (away); internal/cli/queue_unix_test.go TestQueueGoesPastASuspendedRun; TestAdmit

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 14:50 · Sascha** — Aus dem Review von YAK569 dazu: --again erreicht nur den aeussersten Befehl; ein 'jaira queue run' darin antwortet weiter mit 'already green' (internal/cli/queue.go runQueued). Weiterreichen oder in der Hilfe sagen.
- **2026-12-29 18:25 · Sascha** — Aus dem Review von YA7DJ0 dazu: 1. queue.go:256 kleine Laeufe, die alle zehn Minuten gewartet haben, verlieren ihre Reihenfolge. 2. learn.go:146 ein sehr kurzer erster Lauf (Test-Cache, sleep 3) plant den naechsten echten mit fast 0 Kernen. 3. queue.go:511 ein Lauf mit kurzer Spitze und dann voller Maschine wird zu leicht gelernt. 4. queue.go:207 ein angehaltener schwerer Lauf (Ctrl-Z) in der Schlange haelt alle schweren dahinter ohne Ende auf; gab es schon vorher.
- **2026-12-29 18:33 · Sascha** — Teamlead 2026-12-29: branched from feat/ya7dj0 (accepted, pull request 415). Core part first; item 4 (register.tsx) last and small, after merging upstream/master, because 3YBZEQ and XX4FK3 change that file. The notes on this ticket from YAK569 (--again in nested runs) and YA7DJ0 (four edges of the queue) belong to it only where a few lines close them: say in the help what stays. No new rule in the queue. Order of worth: the suspended heavy run that blocks all behind it, then the very short first run that plans with 0 cores.
- **2026-12-29 18:34 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 18:36 · Sascha** — decisions before the work (no open question): 1. A suspended run is recognised by the state of its process (Linux /proc, macOS sysctl), not by a heartbeat: a machine that stalls would make living runs look suspended. Everybody passes it by, waiting or running; it keeps its place. 2. The limit kills: the scope is gone right after the kill, so its own memory.events cannot be read then; the kernel adds its 'oom' to the group above it, which stays, and that is compared with the last look. 3. systemd-run failed = 'jaira queue exec' never reported over an inherited pipe; not ExtraFiles, that would overwrite a descriptor 3 the caller gave the command. 4. Edges from YA7DJ0: order of small runs and the short first run get fixed, the short peak and nested --again are said in the help.
- **2026-12-29 18:42 · Sascha** — code for all items written, tests running. Found: cgroup probe on this machine confirmed it: a kill at the scope's limit raises 'oom' in app.slice by 1, a kill at a limit further up (like a full machine) leaves it at 0 and only raises oom_kill. The mark 'told' in the cockpit is now written over the version it was read at (markOnce); the same race was in wakeForStalled and wakeForQuestions, one line each.
- **2026-12-29 18:48 · Sascha** — waiting: go tests of internal/cli TestQueue* and claude plugin test (own background runs in the queue) since 18:48
