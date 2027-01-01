---
id: 01MB2W389H965JPWC05E87PK8C
title: "Sammel: Warteschlange (jaira queue) - kleine Fehler"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: Die Warteschlange zaehlt richtig und raeumt hinter sich auf.
context: |
  Zusammengelegt am 2026-12-30 auf Wunsch der Person: was zusammen gemacht werden kann, wird zusammen gemacht (ein Worker, ein Review, ein PR).
  Jeder Teil unten war ein eigenes Ticket; die Punkte der Checkliste tragen seine Nummer.

  ## EFVG49 - Hintergrundlaeufe: gleichzeitige Befehle starten sie doppelt, und ein Stempel aus der Zukunft haelt sie an
  Ziel: Ein faelliger Hintergrundlauf startet genau einmal, auch bei gleichzeitigen Befehlen und nach einer verstellten Uhr.
  Zwei Fehler an derselben Stelle: Due/Spawn in core/bgrun/bgrun.go und Stale/PollCache in core/selfupdate/cache.go.
  1. Pruefen und Stempeln sind zwei Schritte ohne Sperre. Gleichzeitige Befehle sehen alle den alten Stempel, jeder startet einen eigenen Lauf. Im Versuch mit 8 Goroutinen: 30 von 200 Runden.
  2. Ein Stempel aus der Zukunft gilt als frisch. Ging die Uhr einmal 1000 Stunden vor, stehen fetch, snapshot und Release-Pruefung bis dahin still, ohne Meldung.
  Gefunden vom Bughunt zu XP80GG am 2026-12-24, war schon vorher da.
  Zuerst ansehen: 5NKCF2 (Branch feat/5nkcf2) bringt core/bgrun/lock.go mit und sperrt den fetch schon; hier bleibt nur, was danach noch offen ist.

  ## V8JV37 - jaira queue run gibt jedem Lauf einen eigenen temporaeren Ordner auf der Platte
  Ziel: Viele Testlaeufe auf einem Rechner fuellen /tmp nicht mehr, und kein Lauf scheitert, weil ein anderer den Platz verbraucht hat.
  Am 2026-12-24 um 21:09 war /tmp auf dem Server voll (tmpfs im RAM, 7,9 GB): Tests aller Sessions und eine Landung brachen mit 'No space left on device' ab, die Ursache sah aus wie ein Fehler im Code.
  Auf dem Server macht es seitdem das Hilfsskript 'heavy' so: je Lauf ein neuer Ordner unter /var/tmp als TMPDIR, am Ende geloescht, auch bei TERM. 'jaira queue run' ersetzt dieses Skript und kann es noch nicht.
  Falle: TMPDIR war dort ueberall schon auf /tmp gesetzt; 'gesetzt gewinnt' allein haette nichts geaendert.

  ## TCMV8M - Schlange unter Windows: eine kurze Speicherspitze gilt bis zum Ende des Laufs als Dauerverbrauch
  Ziel: Auch unter Windows zaehlt in der Schlange, was ein Lauf dauernd braucht, nicht seine hoechste Spitze.
  Rest aus dem Review von 5KQQRJ (2026-12-28), nur unter Windows; im Code gelesen, nicht auf Windows ausgefuehrt.
  core/queue/run_windows.go:93 liefert den bisherigen Hoechstwert des Speichers, der nie sinkt. queue.go:250 nimmt ihn als 'steady'. Nach einer Spitze ueber dem Plan duerfen kleine Laeufe bis zum Ende des Laufs wieder an einem wartenden grossen vorbei.

  ## 3ZWDH6 - Schlange: angehaltene Laeufe zaehlen falsch
  Ziel: Ein angehaltener Lauf verfaelscht keinen Plan und haelt die Schlange nie an.
  Zwei alte Fehler, gefunden beim Review von TS5QW2:
  1. core/queue/run_unix.go: die Zeit im Stillstand (Ctrl-Z) zaehlt als Arbeitszeit; so ein Lauf lernt zu wenige Kerne.
  2. core/queue/queue.go registry: wird ein Prozess genau dann angehalten, wenn er registry.lock haelt, steht die ganze Schlange, bis er geweckt wird (1 Treffer in 729 Versuchen).
definition-of-done: "[EFVG49] Test: viele gleichzeitige Spawn-Aufrufe auf einen Stempel starten einen Lauf, fuer bgrun und selfupdate"
tags:
  - cli
  - concurrency
  - core
blocked-by: []
related: []
commits:
  - 882a7f0a61b008bd4f05340490f21c74fb9ffd9d
  - 4c86c68d58568bee59b9d619ce6f393afb7ffab1
  - 43c744d94265473c857356f27f55a8e1b196c831
  - 6eec558d8d5cc2b151e64b16688aa17029da0596
  - 073d88f23a4a7a51e6335799f2272c919abd6e38
  - 834b5505dcbf53763eedcce33f4d5522e9c1407c
created-at: 2026-12-30T07:02:10Z
updated-at: 2026-12-30T12:34:03Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T08:37:18Z"
claimed-by: NVV6MG-3811520
claimed-at: 2026-12-30T10:22:28Z
executed-by: sonnet-5-6 medium
outcome-what: "bgrun/selfupdate claim a run under a lock, future stamp is due; queue run makes a per-run temp folder on disk and removes it; Windows reports current job memory; suspended time is left out; a registry.lock held 5s by one holder is taken away"
outcome-why: "fifth batch of queue faults: double background runs, /tmp filled, Windows peak counted for good, suspended runs falsifying plans and stopping the line"
outcome-resolves: "items 1-5,7-9 with tests; item 6 (CI windows-latest) needs a PR and stays open"
review-summary: "Full review of 073d88f23 (all 27 files). Background runs: look and stamp happen under a lock, so one of many starts; a stamp far in the future is due. 'jaira queue run' gives each run a locked temp folder on disk, removes it at the end and sweeps what killed runs left. registry.lock held by one holder for 5s is taken away, and writes are redone if it was lost. Suspended time is left out of what a run is measured with. On Windows 'steady' reads the job's current memory."
review-gaps: |-
  note: limit: DoD 6 (windows-latest CI green) is open: CI runs only on a pull request, which is the maintainer's to open; Windows code is compiled and vetted, never run
  note: edge: core/queue/run_unix.go:559 a look that finds the whole tree stopped takes the whole gap off but keeps the CPU time used in it, so cores can read ~76 for one look; fix: take only the part not worked off (small)
  note: edge: core/queue/tmp.go:81 filepath.Glob takes the root as a pattern, a queue folder with [ ] * ? sweeps nothing; fix: os.ReadDir and match the names (few lines)
  note: edge: core/queue/tmp.go:24 a caller with a TMPDIR/TMP of their own returns before leftovers(), so killed runs' folders stay although the docs say the next run removes them; fix: sweep before that check, only roots that pass the ownership check
  note: edge: core/queue/tmp_windows.go:23 and tmp_unix.go:31 a relative JAIRA_HOME gives a relative TMP/TMPDIR; fix: filepath.Abs (one line)
  note: edge: core/queue/tmp.go:39 a new TMPDIR per run makes go test miss its cache for packages that read it (t.TempDir); needs a design choice
  note: edge: core/queue/tmp.go:48 only "queue run" holds the folder lock, not the guard, so after kill -9 another run can remove the folder while the command still cleans up
  note: limit: a process stopped between the last still() check and the write can still write old data (stated in queue.go rewrite)
round: 2
back-from: testing
back-by: lane
back-count: 1
test-verdict: "pass: at 073d88f23 core/queue, bgrun, selfupdate, wintrap, shipped-list test and internal/cli Queue tests green, vet for linux/windows/darwin; by binary: own folder per run and gone after (rc 0/3/127), own TMPDIR kept, two parallel runs get two folders, stopped registry holder passed after 5.4 s, 30 s suspended not counted (learned 8 s). Whole suite: not run yet. DoD 6 (CI windows-latest) open: needs a PR."
hunt-verdict: "pass: first, two fix checks, secrets-only and closing hunt done at 073d88f23; 2 blockers found and fixed; secrets hunt 0 blockers; rest are edges as notes (relative JAIRA_HOME, glob characters in the run-root path, no sweep while the caller has an own TMPDIR, go test cache misses through a new TMPDIR, sweep during cleanup after kill -9, one look's cores too high after a stop)"
review-verdict: "accept: no blocker; DoD 1-5,7-9 hold in the code and queue, bgrun, selfupdate tests are green; DoD 6 (Windows CI) waits for the PR; edges noted, not sent back (teamlead: blockers only)"
review-round: 2
review-verdict-gaps: |-
  note: limit: DoD 6 (windows-latest CI green) is open: CI runs only on a pull request, which is the maintainer's to open; Windows code is compiled and vetted, never run
  note: edge: core/queue/run_unix.go:559 a look that finds the whole tree stopped takes the whole gap off but keeps the CPU time used in it, so cores can read ~76 for one look; fix: take only the part not worked off (small)
  note: edge: core/queue/tmp.go:81 filepath.Glob takes the root as a pattern, a queue folder with [ ] * ? sweeps nothing; fix: os.ReadDir and match the names (few lines)
  note: edge: core/queue/tmp.go:24 a caller with a TMPDIR/TMP of their own returns before leftovers(), so killed runs' folders stay although the docs say the next run removes them; fix: sweep before that check, only roots that pass the ownership check
  note: edge: core/queue/tmp_windows.go:23 and tmp_unix.go:31 a relative JAIRA_HOME gives a relative TMP/TMPDIR; fix: filepath.Abs (one line)
  note: edge: core/queue/tmp.go:39 a new TMPDIR per run makes go test miss its cache for packages that read it (t.TempDir); needs a design choice
  note: edge: core/queue/tmp.go:48 only "queue run" holds the folder lock, not the guard, so after kill -9 another run can remove the folder while the command still cleans up
  note: limit: a process stopped between the last still() check and the write can still write old data (stated in queue.go rewrite)
review-check: |-
  1. cd ~/projects/.worktrees/jaira-87pk8c && env -u TMPDIR go run ./cmd/jaira queue run -- sh -c 'echo $TMPDIR; ls -d $TMPDIR' -- both lines show the same folder under /var/tmp/jaira-<your id>/run-...
  2. Type ls -d and that folder -- "No such file or directory".
  3. In the same directory: TMPDIR=~/.cache go run ./cmd/jaira queue run -- sh -c 'echo $TMPDIR' -- your own .cache folder is printed, not a run- folder.
  4. After the pull request is opened: look at the windows-latest job -- it is green (only then is point 6 of the checklist done).
given-back: 0 before round 2
---

# Sammel: Warteschlange (jaira queue) - kleine Fehler

## Definition of Done

- [x] [EFVG49] Test: viele gleichzeitige Spawn-Aufrufe auf einen Stempel starten einen Lauf, fuer bgrun und selfupdate
  proof: core/bgrun/claim_test.go TestOneOfManyStartsTheRun; core/selfupdate/claim_test.go TestOneOfManyRefreshes
- [x] [EFVG49] Test: ein Stempel aus der Zukunft gilt als faellig, fuer bgrun und selfupdate
  proof: core/bgrun/claim_test.go TestAStampFromTheFutureIsDue; core/selfupdate/claim_test.go TestOneOfManyRefreshes (from the future)
- [x] [V8JV37] jaira queue run setzt TMPDIR (Windows: TMP und TEMP) auf einen neuen Ordner je Lauf ausserhalb eines RAM-Dateisystems; ein eigener Wert ausser dem Standardordner bleibt; Test
  proof: core/queue/tmp.go TempDir; core/queue/tmp_test.go TestTempDir; internal/cli/queue_tmp_unix_test.go TestQueueRunHasATemporaryFolderOfItsOwn
- [x] [V8JV37] Der Ordner ist nach dem Ende weg, auch nach Ctrl-C, TERM und mit schreibgeschuetzten Dateien darin; Reste eines gekillten Laufs raeumt der naechste weg; Test
  proof: internal/cli/queue_tmp_unix_test.go TestQueueRunHasATemporaryFolderOfItsOwn (end, SIGINT, SIGTERM, kill -9); core/queue/tmp_test.go TestTempDir (read-only)
- [x] [TCMV8M] Fuer steady wird unter Windows der jetzige Speicher des Jobs gelesen; Test mit einer Spitze am Anfang
  proof: core/queue/run_windows.go jobMemory; core/queue/run_windows_test.go TestJobMemoryFallsAfterAPeak (compiled with GOOS=windows, not run here)
- [ ] [TCMV8M] In der CI auf windows-latest gruen
- [x] [3ZWDH6] Stillstand zaehlt nicht als Laufzeit; Test
  proof: core/queue/run_unix.go usage.idle; core/queue/run_unix_test.go TestUsageLeavesOutSuspendedTime
- [x] [3ZWDH6] Ein angehaltener Prozess mit registry.lock haelt die anderen hoechstens eine genannte Zeit auf; Test
  proof: core/queue/lock_unix.go registry (staleAfter 5s); core/queue/registry_unix_test.go TestRegistryIsTakenFromAStuckHolder
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/87PK8C.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 08:37 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR. Branch starts from feat/ts5qw2 (queue code not merged yet). The two 'elsewhere' notes of TS5QW2 (suspended time counted as work; a stopped process holding registry.lock) may be fixed along if small.
- **2026-12-30 08:37 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 08:56 · Sascha** — waiting: internal/cli queue tests in the heavy queue (background) since 08:56
- **2026-12-30 08:56 · Sascha** — decisions: future stamp is due when more than Every ahead (same as selfupdate.Stale already had); temp folder /var/tmp/jaira-<uid>/run-*, else ~/.jaira/tmp, Windows %TEMP%/jaira-runs; registry.lock is taken away from the same holder after 5 s (poll, no pid check: covers SIGSTOP and frozen too); suspended time = all processes T, or a look late by >3 intervals without the work it would have done. DoD 6 (CI windows-latest) can only run on a PR: stays open.
- **2026-12-30 09:14 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:14 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:15 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:17 · Sascha** — bughunt: change: blocker: core/queue/green.go:53-73 - class: a write under registry.lock that never asks still(), so a holder whose lock was taken away (lock_unix.go takeAway) writes its old copy over newer data; also queue.go:540-551 learn (loads.json), queue.go:385-401 join (entry created but not yet locked is removed by the new holder's live(), run ends with '... is gone', exit 125), tmp.go:45-46; only try() checks. example: Keep(green) reads runs.json and is stopped (Ctrl-Z, or a swap stall over 5 s) before the write; another run takes the lock and records the check as red; the first one resumes and writes its map back, the red record is gone and an earlier green for that key makes the next run answer 'already green'. Trigger window is narrow (milliseconds inside the lock). Before the change waiters blocked, so no lost update. read
- **2026-12-30 09:17 · Sascha** — bughunt: change: core/queue/tmp.go:24-28 - class: a TMPDIR that is an earlier run's own folder counts as the caller's choice; example: a server or shell left behind by a finished 'queue run' still has TMPDIR=/var/tmp/jaira-<uid>/run-N (removed), a later 'queue run' from it keeps that path and every mktemp/go test fails with 'No such file or directory' (aroundIt already guards the same leftover case for JAIRA_QUEUE_PID). ran: TMPDIR=/var/tmp/jaira-1001/run-0000gone jaira queue run -- sh -c 'mktemp' (mktemp exit 1)
- **2026-12-30 09:17 · Sascha** — bughunt: change: core/queue/tmp.go:74-76 - class: tryLock's 'not mine' answer is ignored, and the registry lock that guards make-then-lock is per queue dir while the root /var/tmp/jaira-<uid> is per user; example: a run with another JAIRA_HOME (tests do this) sweeps between CreateTemp and tryLock, takes the lock, discards; makeRunDir gets ok=false, err=nil, still makes the folder and hands it out, now without a lock file (never swept) or removed under the command. Window is microseconds. read
- **2026-12-30 09:17 · Sascha** — hunt report: 3 findings (3 change, 1 a blocker), notes on 87PK8C | read whole: core/queue (incl. learn, limit_linux, load*, memory*), core/bgrun non-test, core/selfupdate/cache.go, internal/cli/queue.go; tests of the change as a diff | not checked: Windows and macOS code was only read (no such machine), the suite was not run; secret/permission side: run folders 0700, lock files 0600, ownDir refuses a foreign /var/tmp/jaira-<uid>, nothing found there
- **2026-12-30 09:17 · Sascha** — bughunt: done at 43c744d94 - first hunt, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/bgrun/bgrun.go core/bgrun/claim_test.go core/queue/green.go core/queue/lock_unix.go core/queue/lock_windows.go core/queue/queue.go core/queue/registry_unix_test.go core/queue/run_unix.go core/queue/run_unix_test.go core/queue/run_windows.go core/queue/run_windows_test.go core/queue/tmp.go core/queue/tmp_linux.go core/queue/tmp_other.go core/queue/tmp_test.go core/queue/tmp_unix.go core/queue/tmp_windows.go core/release/notes/87PK8C.md core/selfupdate/cache.go core/selfupdate/claim_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/queue.go internal/cli/queue_test.go internal/cli/queue_tmp_unix_test.go
- **2026-12-30 09:32 · Sascha** — waiting: cli queue tests in the heavy queue (background) since 09:32; then hunt of the correction
- **2026-12-30 09:42 · Sascha** — bughunt: change: blocker: core/queue/tmp.go:21 - class: tempRoot now runs before the caller's TMP/TEMP is checked, and on Windows (core/queue/tmp_windows.go:23) it is built from os.TempDir(), which is that very variable, with MkdirAll; example: TMP=<root>\run-X of an ended run -> run-X\jaira-runs is created, run-X exists again, endedRun says false, the command keeps TMP=run-X, a folder without a lock file that nothing ever sweeps (the fix does nothing on Windows and leaks); same pattern: a caller with their own TMP gets an empty jaira-runs folder created in it, against the doc comment 'nothing is made'; inside a live run one is made in the outer run's folder. tmp_test.go is !windows, so no test sees it. read (Go's Windows TempDir is GetTempPath2, which reads TMP first); not run, no Windows here
- **2026-12-30 09:42 · Sascha** — bughunt: change: core/queue/tmp.go:55 and :108-112 - class: check-then-remove on a run's lock file now that the registry lock is gone: discard closes the lock and only then removes it; example: a sweeper takes a just created run-N.lock before makeRunDir locks it, closes it, makeRunDir's tryLock and same() succeed before os.Remove, the lock file is removed afterwards and the folder has none, so it is never swept if that run is killed. Very narrow window, leak only, not a blocker. read
- **2026-12-30 09:42 · Sascha** — hunt report: 2 findings (2 change, 1 of them a blocker), notes on 87PK8C | read as a diff with the code around it: core/queue green.go lock_unix.go queue.go registry_unix_test.go tmp.go tmp_test.go, plus tmp_unix/tmp_windows/tmp_linux/lock_windows/learn.go and the TempDir caller in internal/cli/queue.go | not run: nothing on Windows; the session context showed me the branch's recent commit subjects
- **2026-12-30 09:42 · Sascha** — bughunt: done at 6eec558d8 - fix check, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/bgrun/bgrun.go core/bgrun/claim_test.go core/queue/green.go core/queue/lock_unix.go core/queue/lock_windows.go core/queue/queue.go core/queue/registry_unix_test.go core/queue/run_unix.go core/queue/run_unix_test.go core/queue/run_windows.go core/queue/run_windows_test.go core/queue/tmp.go core/queue/tmp_linux.go core/queue/tmp_other.go core/queue/tmp_test.go core/queue/tmp_unix.go core/queue/tmp_windows.go core/release/notes/87PK8C.md core/selfupdate/cache.go core/selfupdate/claim_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/queue.go internal/cli/queue_test.go internal/cli/queue_tmp_unix_test.go
- **2026-12-30 09:42 · Sascha** — testing: class: the run root depends on the very variable it judges (Windows os.TempDir = TMP) and is made before anybody needs it; a lock file removed after its lock is let go. fix: fixed candidate roots that nothing creates early; remove the lock file while holding it
- **2026-12-30 09:42 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:51 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 09:51 · Sascha** — waiting: bughunt of the second correction (subagent) since 09:51
- **2026-12-30 09:54 · Sascha** — bughunt: change: core/queue/tmp_windows.go:23 - class: the run folder's path is relative when the queue's folder is, also the fallback in core/queue/tmp_unix.go:31; example: JAIRA_HOME=.jh on Windows sets TMP=.jh\tmp\run-N, which a command that changes directory (go test, a script with cd) cannot find; edge, not a blocker: JAIRA_HOME is normally absolute; read: settings.Path() takes JAIRA_HOME as given, filepath.Join keeps it relative; not run on Windows
- **2026-12-30 09:54 · Sascha** — hunt report: 1 finding (1 change, 0 blockers), note on 87PK8C | read whole: core/queue/tmp_env_test.go; read as a diff since the last round: core/queue/tmp.go tmp_test.go tmp_unix.go tmp_windows.go, with their callers and lock code; core/queue tests pass on Linux, go vet clean for windows and darwin | not checked: nothing was executed on Windows or macOS
- **2026-12-30 09:54 · Sascha** — bughunt: done at 073d88f23 - fix check, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/bgrun/bgrun.go core/bgrun/claim_test.go core/queue/green.go core/queue/lock_unix.go core/queue/lock_windows.go core/queue/queue.go core/queue/registry_unix_test.go core/queue/run_unix.go core/queue/run_unix_test.go core/queue/run_windows.go core/queue/run_windows_test.go core/queue/tmp.go core/queue/tmp_env_test.go core/queue/tmp_linux.go core/queue/tmp_other.go core/queue/tmp_test.go core/queue/tmp_unix.go core/queue/tmp_windows.go core/release/notes/87PK8C.md core/selfupdate/cache.go core/selfupdate/claim_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/queue.go internal/cli/queue_test.go internal/cli/queue_tmp_unix_test.go
- **2026-12-30 09:55 · Sascha** — waiting: secrets-only closing hunter (subagent) since 09:55; the closing hunt follows
- **2026-12-30 09:56 · Sascha** — bughunt: change: core/queue/tmp.go:81 - class: a directory path used as part of a glob pattern (filepath.Glob) without escaping; example: JAIRA_HOME or a home/user name holding [ ] * ? while the run folders are beside the queue (Windows always, unix when /var/tmp is memory or not ours): leftovers() finds nothing there, so a killed run's folder, with whatever secrets it held, stays for good; a[1] also matches the sibling a1 and sweeps its unlocked run folders instead. Not a blocker: needs an unusual path. Fix shape: os.ReadDir(root) and match the names. ran: go test -overlay scratch probe of leftovers() - plain root: 1 found, root a[1]: 0 found
- **2026-12-30 09:56 · Sascha** — bughunt: change: core/queue/tmp.go:24 - class: the sweep of killed runs' folders is skipped together with the making of an own one; example: a run is killed, every later 'queue run' comes with a TMPDIR of its caller's own (or TMP/TEMP on Windows): TempDir returns before leftovers(), the killed run's folder with its files stays, although docs/COMMANDS.md says it goes with the next one. Not a blocker: it stays in a 0700 folder of the same user. read
- **2026-12-30 09:56 · Sascha** — hunt report: 2 findings, both change edges, notes on 87PK8C | secrets only: all files of 'jaira hunt' for the 12 questions (tmp*, queue, run_*, lock_*, green, bgrun, cache, cli/queue); no network, rights or committed-file issue found | not checked: Windows ACLs and behaviour (read only), the unchanged memory-limit code; the session context showed the commit subjects and the coordinator's start line before the hunt
- **2026-12-30 09:56 · Sascha** — secrets hunt: done at 073d88f23 - 2 findings (2 change, 0 of them blockers); all 12 questions answered
- **2026-12-30 09:57 · Sascha** — waiting: closing bughunt (subagent) since 09:57
- **2026-12-30 10:16 · Sascha** — bughunt: change: core/queue/tmp.go:39 (set in internal/cli/queue.go:399) - class: a per-run value in an environment variable that tools put into their cache keys; example: go test hashes TMPDIR for packages that call t.TempDir/os.TempDir, so every "jaira queue run go test" gets a new value and those packages are never "(cached)" again, suites rerun in full; ran: tiny module with t.TempDir(), "TMPDIR=a go test" twice (second is cached), "TMPDIR=b go test" (runs again); not a blocker: results stay right, only slower
- **2026-12-30 10:16 · Sascha** — bughunt: change: core/queue/tmp.go:48 and tmp.go:88 - class: the run folder lock is held only by "queue run", not as long as the processes it started live (the guard at run_unix.go:236 gets the entry lock only); example: kill -9 of "queue run", the guard ends the tree, and a second run starting meanwhile removes the folder under the command cleanup handler; ran: branch binary, command traps TERM and tests -d TMPDIR after 3 s, kill -9, then "queue run true" from a second JAIRA_HOME (same /var/tmp root) -> "TMPDIR gone during cleanup"; not a blocker: the processes are being ended anyway
- **2026-12-30 10:16 · Sascha** — bughunt: change: core/queue/run_unix.go:559 - class: a look that finds everybody stopped takes the whole gap off but keeps the processor time used in it, then divides by max(0.1, 0); example: a 4-core tree stopped (kill -STOP, not of queue run itself) just before the next look reports 76 cores, which admit counts as taken and report averages into Expect of a small run older than 2 min; ran: scratch test u.add with stopped=true, gap 2 s, 7.6 s of CPU -> cores 76; not a blocker: lasts one look (longer only in the small-run average)
- **2026-12-30 10:17 · Sascha** — hunt report: 3 findings, all change, none a blocker, notes on 87PK8C | read whole: all 26 files of the closing list, plus core/bgrun/lock.go | not checked: Windows code (run_windows.go, lock_windows.go, tmp_windows.go) and macOS paths were read only, not run; the full test suite was not run
- **2026-12-30 10:17 · Sascha** — bughunt: done at 073d88f23 - closing hunt, 3 findings (3 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/bgrun/bgrun.go core/bgrun/claim_test.go core/queue/green.go core/queue/lock_unix.go core/queue/lock_windows.go core/queue/queue.go core/queue/registry_unix_test.go core/queue/run_unix.go core/queue/run_unix_test.go core/queue/run_windows.go core/queue/run_windows_test.go core/queue/tmp.go core/queue/tmp_env_test.go core/queue/tmp_linux.go core/queue/tmp_other.go core/queue/tmp_test.go core/queue/tmp_unix.go core/queue/tmp_windows.go core/release/notes/87PK8C.md core/selfupdate/cache.go core/selfupdate/claim_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/queue.go internal/cli/queue_test.go internal/cli/queue_tmp_unix_test.go
- **2026-12-30 10:17 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:17 · Sascha** — waiting: fresh review agent (run-lane.sh) since 10:17
- **2026-12-30 10:22 · Sascha** — review: done at 073d88f23
- **2026-12-30 10:22 · Sascha** — review: no fix-now round: the teamlead note of 08:37 says blockers only, edges as notes; the four small edges in review-gaps (run_unix.go:559, tmp.go:81, tmp.go:24, relative JAIRA_HOME) can be closed in one short round if wanted. Reran core/queue, core/bgrun, core/selfupdate, wintrap, shipped test: green; GOOS=windows go vet core/queue clean.
- **2026-12-30 10:23 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 10:23 · Sascha** — report: queue gives each run its own temp folder, background runs start once, suspended time not counted, stuck registry.lock is taken after 5 s, Windows reads current job memory; branch feat/87pk8c pushed, no PR | signoff, context 236k of 1000k, cache warm 60 min | open: DoD 6 (windows-latest CI) needs a PR; whole suite not run yet; review edges are notes; go test cache misses with the new TMPDIR need a design choice; acceptance = 4 shell steps in review-check
- **2026-12-30 10:24 · Sascha** — Accepted from signoff: Alex 'можешь все принять' / 'ты сделаешь сам все' (2026-12-30). DoD 6 (windows-latest) is proven by the CI of batch PR 3. The go-test cache with a fresh TMPDIR per run stays a known limit.
