---
id: 01MAS5K1QEDG315CX6XGMXTWXJ
title: "Ein Teamlead startet und steuert Worker auf einem anderen Rechner ueber jaira-Nachrichten, ohne ssh"
status: testing
ready: true
creator: Sascha
goal: "Alex sagt am Laptop 'starte AB12CD auf dem Server'; der Worker laeuft dort, und Fragen und Ergebnis kommen von selbst zurueck."
context: |-
  Heute geht der Start auf einem zweiten Rechner ueber Herdr und ssh (spawn.sh --on, server.sh). Ohne beides geht es nicht.
  Wunsch: Alex am 26.12.2026. Befehl und Rueckmeldung laufen ueber jaira; auf dem Zielrechner darf Herdr weiter der Starter sein.
  Grundlage: verschluesselte, unterschriebene Nachrichten aus SA3BER, Zustellung ohne Nachfragen aus AHVD53, der Startbefehl aus 0BF3AG.
  Gefahr: Das ist Fernsteuerung. Wer pushen darf, darf damit nichts starten koennen. Der Text eines Tickets ist fuer den Worker eine Anweisung; auf einem oeffentlichen Repo koennte ihn jemand kurz vor dem Start aendern.
  ZQS9X7 beschreibt dieselbe Idee und ihre Risiken; dieses Ticket setzt nur den engen Teil um.
definition-of-done: "Nur Rechner derselben Person, die auf dem Zielrechner von Hand freigegeben sind, koennen Befehle schicken; alles andere wird abgelehnt und gemeldet; Test"
tags:
  - cockpit
  - concurrency
blocked-by:
  - 01MAS5JXDE9600FQYV8J0BF3AG
  - 01MAS4JM1N0HVYHB4WJKSA3BER
related:
  - 01M8MATD6TCN6MSZ6GS4ZQS9X7
  - 01MAS4E8694595N3DHNJAHVD53
commits: []
created-at: 2026-12-26T12:35:41Z
updated-at: 2026-12-27T14:55:18Z
assignee: "Sascha"
updated-by: Sascha
claimed-by: NVV6MG-4097926
claimed-at: 2026-12-27T14:26:00Z
executed-by: opus-5-6 medium
outcome-what: "jaira worker start|stop|ls|answer --on <computer>, worker watch, allow and listen: another computer of the same person starts and steers workers over signed, encrypted git refs. A Herdr tab whose claude is not up yet counts as running for three minutes."
outcome-why: "Work could only be moved to another computer over ssh and Herdr. The two computers share the board's remote and have keys since SA3BER, so four fixed commands over refs of their own are enough, and none of them can run text."
outcome-resolves: "On the laptop 'start AB12CD on the server' works without ssh; the question, the answer and the end travel by themselves."
review-summary: "none"
round: 7
back-from: testing
back-by: lane
back-count: 2
review-gaps: none in the delta since acd58349d
test-verdict: "pass: affected tests green (RC=0), whole suite not run"
hunt-verdict: "fail: bughunt done at acd58349d, 1 blocker: the one-hour limit is checked when a command is taken, not when it is carried out"
review-verdict: "accept: no blocker, DoD 1-6 and 8-12 are met by the code and their tests; two small edges to close first; DoD 7 is the person's and open; the whole suite has not run yet"
review-round: 4
review-verdict-gaps: |-
  note: edge: fix-now: core/remote/listener.go Open, the branch for another clone - a start, stop or answer cut off in the middle (Begun) is told like one that only waited: "Send it again if it is still wanted", so the person sends it again and a second worker can start in the other clone; ADR 0081 point 5 promises "does not know". Fix: for a Begun job say that it ended in the middle and to look in the old clone first; test with a cut off start
  note: edge: fix-now: core/remote/remote.go Read, "denied" - a command of a computer not allowed yet is reported as refused with "Then send it again" by any jaira command on the target, but where no listener took it, it is still carried out once the computer is allowed within the hour (tried: reported as refused, then allow, then started). Fix: let the line say so: allowed within an hour of sending it, it is still carried out, later send it again; test over both
  note: limit: the worker reads the ticket as it is after the start, and the default branch is not pinned (ADR 0081, known limits)
  note: limit: two clones that name one remote by different host names both listen; a command is still carried out once (ADR 0081, known limits)
review-check: "1. On the server and on the laptop, each in a checkout of feat/mxtwxj (server: ~/projects/.worktrees/jaira-mxtwxj): go build -o ~/jaira-mxtwxj ./cmd/jaira  2. On both run ~/jaira-mxtwxj worker allow in the repository; each prints its own fingerprint as \"this computer\". Confirm the other one on both with ~/jaira-mxtwxj people trust, as the output says; then both lists show two computers  3. On the server, with \"max-workers\" in ~/.jaira/settings.json, run ~/jaira-mxtwxj worker allow <laptop fingerprint> and then ~/jaira-mxtwxj worker listen in a terminal in Herdr: it says \"listening as <server>\"  4. seen by a person: on the laptop run ~/jaira-mxtwxj worker start <ticket> --on <server>, then ~/jaira-mxtwxj worker watch: within a minute it prints \"its worker was started\", and the server has a new tab  5. When watch, run again, prints \"its worker asks\", run ~/jaira-mxtwxj worker answer <ticket> \"<text>\" --on <server>: watch prints \"the answer reached its worker\", and the worker goes on  6. Run watch until it prints \"its worker is done\"; ssh was never used"
stop-after-fix: ""
---

# Ein Teamlead startet und steuert Worker auf einem anderen Rechner ueber jaira-Nachrichten, ohne ssh

## Definition of Done

- [x] Nur Rechner derselben Person, die auf dem Zielrechner von Hand freigegeben sind, koennen Befehle schicken; alles andere wird abgelehnt und gemeldet; Test
  proof: core/remote/remote_test.go TestOnlyAllowedComputersOfTheSamePersonAreHeard; internal/cli/workers_remote_test.go TestAPersonAllowsAComputerAtATerminal
- [x] Es gibt genau vier Befehle: starten, stoppen, Stand, Antwort weitergeben; freier Text oder Shell-Befehle werden nie ausgefuehrt; Test
  proof: core/remote/remote_test.go TestTheFourCommands, TestCommandsThatAreNone; core/role/remoteworker_test.go TestAWorkerOnAnotherComputer (answer text never reaches a terminal)
- [x] Der Startbefehl nennt den Stand des Tickets, den die Person sah; ist das Ticket inzwischen anders, startet nichts und es kommt eine Rueckfrage; Test
  proof: core/remote/remote_test.go TestAStartIsForTheTicketThePersonSaw; core/role/remoteworker_test.go TestAWorkerOnAnotherComputer
- [x] Ein alter oder doppelt geschickter Befehl wirkt nicht noch einmal; Test
  proof: core/remote/remote_test.go TestACommandWorksOnce, TestClocks
- [x] Der Zielrechner prueft freien Platz und die Hoechstzahl Worker; ist er voll, wartet der Befehl in der Reihe und der Absender erfaehrt es; Test
  proof: core/remote/remote_test.go TestStartsWaitInLineForRoom; internal/cli/workers_remote_test.go TestNoStartOnAFullDisk
- [x] Gestartet, neue Lane, Frage, fertig und abgestuerzt kommen von selbst beim Absender an; Test
  proof: core/remote/remote_test.go TestNewsOfAWorkerArrivesOnce, TestNewsWaitsForTheRemote; core/role/remoteworker_test.go TestAWorkerOnAnotherComputer
- [ ] seen by a person: vom Laptop aus ein Ticket auf dem Server gestartet, eine Frage beantwortet, das Ergebnis erhalten, ohne ssh
- [x] docs, ADR zum Sicherheitsmodell und core/release/notes/<ID>.md
  proof: docs/COMMANDS.md, README.md, docs/adr/0081-sync-workers-on-another-computer-over-signed-commands.md, core/release/notes/MXTWXJ.md
- [x] Ein Herdr-Tab, dessen claude noch nicht hochgekommen ist, gilt nach dem Start eine Weile als laufend; ein zweiter 'worker start' oeffnet keinen zweiten Worker im selben Worktree; Test (offene Kante aus 0BF3AG, internal/cli/workers.go:161; decision Teamlead 2026-12-26)
  proof: core/role/worker_test.go TestWorkerLateClaudeCountsAsRunning
- [x] Eingabeklassen: leere, sehr lange und nicht lesbare Zeilen, Steuerzeichen und Zeilenumbrueche in der Antwort, unbekannte Felder und Befehle, falsche Uhren (Befehl zu alt oder aus der Zukunft), zwei listen im selben Clone, Neustart von listen mitten in einem Befehl; Test je Klasse
  proof: core/remote/remote_test.go TestLinesThatCannotBeRead, TestCommandsThatAreNone, TestClocks, TestAListenerEndedInTheMiddle, TestADamagedRecordStopsTheListener; internal/cli/workers_remote_test.go TestAnAnswerIsOneCleanLine, TestListenNeedsALimitAndRunsOncePerClone
- [x] Ein Befehl aus einem anderen Clone oder von einem anderen Ref wirkt nicht: Empfaenger, Absender und volle Ticket-ID sind unterschrieben, die gesehenen Befehle merkt sich der Rechner ueber alle Clones; Test
  proof: core/remote/remote_test.go TestACommandWorksOnce, TestAMessageIsNoCommand
- [x] acceptance rule: ein Befehl, der zu Unrecht nicht startet und das meldet, ist besser als einer, der zu Unrecht startet
  proof: core/remote/listener.go accept/take: the id is stored before the command runs; core/remote/remote_test.go TestAListenerEndedInTheMiddle, TestAStartIsForTheTicketThePersonSaw

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Keys: seal/open for control lines beside messages, own signature domain (core/inbox)
- [x] gitref: control refs - read, write, list, ls-remote of one machine
- [x] core/remote: command and event types, checks, allow list, seen ids, queue, sender side
- [x] late claude counts as running for a while (internal/cli/workers.go)
- [x] listener: worker listen, runs commands through the same code as worker start/stop, watches workers, sends events
- [x] sender: worker start/stop/ls/answer --on, worker watch, inbox entries on fetch
- [x] tests per DoD item, git-backed and with stubbed herdr and claude
- [x] ADR, COMMANDS, README, teamlead role, release note

## Progress
- **2026-12-27 13:34 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 13:34 · Sascha** — decision (worker 2026-12-27), open shapes settled without a question:
- Transport: refs of their own, refs/jaira/control/<target machine>/<sending machine>, named by key fingerprint. Not refs/jaira/inbox: an older jaira would show commands as chat, and one ref per direction has a single writer, so no races. Encryption, signature and keys are those of SA3BER; the signature has another first line, so a chat message can never be passed off as a command.
- Who listens on the target: 'jaira worker listen', started there by a person, one per clone, asks the remote for its own refs every 20 s (git ls-remote), fetches only on a change. AHVD53 is not built, so nothing of it is used.
- Release by hand: 'jaira worker allow <fingerprint>' at a terminal on the target, per clone. On top the key must count as one of the user's own (jaira people trust). Both are checked for every command.
- Ticket state: blob of the ticket on its ref plus tip of its branch on the remote, because a file on the branch hides the ref for the worker.
- Answer: only to the question the person saw (its hash travels along); noted on the ticket, typed as one cleaned line into a tab in which claude runs, else a new worker reads it from the ticket. A background session cannot be typed into: it is stopped and started anew.
- Limit: listen refuses to run without max-workers in settings.json.
- Sender: events go into jaira inbox with every fetch, and 'jaira worker watch' waits and ends on the first new one, which wakes a teamlead without tokens.
- **2026-12-27 13:51 · Sascha** — in-progress: core/remote, gitref control refs, internal/cli/workers_remote.go and their tests are written, not committed yet; open: cli tests for allow/room, docs, ADR 0081, roles, release note
- **2026-12-27 13:59 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 14:00 · Sascha** — critique: core/remote/listener.go:~55 seenFor (24h) is shorter than the time a line stays on its ref (7 days): a day-old command is taken for a new one and refused again; ignore lines older than eventFor in Read, for commands as for events, and keep seen ids longer
core/remote/listener.go tell: the text of an event has no bound, so a status or question too long to seal blocks every later event to that computer; cut it there
core/remote/remote.go Command.Ticket on status: no caller sends it; let status take no ticket and drop the parameter from Host.Status
core/inbox/control.go HasKey: MyKeys already says fs.ErrNotExist; use that and delete HasKey
internal/cli/workers_remote.go listen --every: nobody asked for it, tests use --once; drop the flag
- **2026-12-27 14:00 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 14:01 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 14:02 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 14:03 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 14:04 · Sascha** — waiting: bug hunt (background agent) and tests since 14:04
- **2026-12-27 14:04 · Sascha** — testing: class: a stop acts on starts sent after it; example: 'stop X' then 'start X' in one listener tick: the stop runs first, takes the later start out of the queue and nothing starts (core/remote/listener.go do, case Stop); fix: only starts that stand before the stop, test over both orders
- **2026-12-27 14:13 · Sascha** — bughunt: change: blocker: core/remote/listener.go:296-306 - class: a command cut off by the end of listen (ctx cancelled, Ctrl-C) is reported as refused and dropped, where a killed listen reports it as interrupted; example: Ctrl-C while spawn.sh runs kills it (internal/cli/workers.go exec.CommandContext) after its tab may be open, findWorkers in spawnRemote fails on the same cancelled ctx, the sender reads "refused: signal: killed" and gets no news of a worker that may run (Tracks empty); stop and answer the same way, an answer possibly half done; ran: scratch test in core/remote, fake host cancels ctx during Start, then Open and Tick: told [refused: signal: killed], tracks map[]
- **2026-12-27 14:13 · Sascha** — bughunt: change: blocker: core/remote/listener.go:182-190 with :240-253 - class: the seen list is pruned by this clock at the time of taking, so a command refused while the target clock was far off is forgotten once the clock is right, and is then carried out; example: target boots at 1970, a stop is refused as "in the future"; the clock is set, the sender sends a start, take() prunes the 1970 entry, and the next Tick carries out the refused stop on the new worker (its line is still on the ref and younger than an hour); ran: scratch test in core/remote, clock 1970 -> Tick -> right clock -> start -> 2 Ticks: calls [start, stop]
- **2026-12-27 14:13 · Sascha** — bughunt: change: core/remote/listener.go:333-336, 302-305 - edge - class: a passing failure of the remote takes a waiting start out of the queue, although Waiting said it starts by itself; State fetches and asks ls-remote on every Tick (20 s) for the first start in line, so one lost connection in hours of waiting is enough; example: full, then one Tick with ErrOffline, then room: told "refused: the remote is unreachable", nothing starts; ran: scratch test in core/remote
- **2026-12-27 14:13 · Sascha** — bughunt: change: core/remote/listener.go:225-253, :277 - edge - class: two clones of one repository listening on one computer share key, refs and seen list, and a command does not say which clone it is for, so the first to look takes it; example: allowed in clone A only, clone B looks first, answers "not allowed" and A never carries it out; with both allowed, stop, ls and answer reach a clone that does not have the worker ("no worker runs here"); not in ADR 0081 known limits; ran: scratch test in core/remote with two clones on one home: told refused, neither started
- **2026-12-27 14:13 · Sascha** — bughunt: change: core/remote/remote.go:417-419 - edge - class: the name of a computer is compared with the stored one for each line, not with the last line seen, so after a host name changed old and new name take turns while lines with both are on the ref (up to 7 days); example: build renamed to newname: --on newname finds it after every second read and says "no such computer" in between; ran: scratch test in core/remote, 4 reads: found, not found, found, not found
- **2026-12-27 14:13 · Sascha** — bughunt: change: core/remote/listener.go:359-364 - edge - class: any error of Host.Stop reads as "no worker ran" when a start of the ticket was in the queue; example: Herdr does not answer while a start waits (a start behind a full one is queued without looking for a running worker, :287): told "stopped: no worker ran" though one may; ran: scratch test in core/remote, Stop fails with "herdr gave no answer"
- **2026-12-27 14:13 · Sascha** — bughunt: change: internal/cli/workers_remote.go remoteHost.Stop - edge - class: an old record whose starter does not answer (a Herdr that is gone) makes a stop that worked an error; liveWorker leaves such a replaced record aside, this one does not; example: the running worker is closed, the old record adds its error, the sender reads "refused", the track stays and the next look reports "its worker is gone although the ticket is not finished"; read: Stop -> errors.Join -> listener.go:359-361 -> watch :460-463
- **2026-12-27 14:13 · Sascha** — bughunt: change: internal/cli/workers_remote.go remoteHost.Answer (dir.Look, then pull/note/set, then dir.Type) - edge - class: the state is looked at once, seconds before a line and Enter are typed, so they can land in a dialog that opened meanwhile, and only a person may answer one (ADR 0081); example: a Herdr worker that is Working with its question still on the ticket reaches a permission dialog while note and set push: the typed line and Enter choose an option; a second Look right before Type narrows it to a second; read: worker.Scripts.Type does not check the state, Working is let through for Herdr
- **2026-12-27 14:13 · Sascha** — bughunt: change: core/remote/remote.go:388, :435 - edge - class: refusals are recorded under one key per sender for ever, and inbox.Record drops acknowledged keys (30 days), so a new attempt after the first was acknowledged is not reported in the inbox; example: "denied:<id>" acked, another ticket is started from the same computer: refused, but no entry; the same for "stranger:<id>"; ran: scratch test in core/remote: refusals after ack: []
- **2026-12-27 14:13 · Sascha** — bughunt: change: core/remote/listener.go:129-133 - edge - class: Hello is sent only by Open to computers allowed at that moment, while remote.go:122 says also to one just allowed; example: listen runs and says "no computer is allowed yet", the person runs worker allow: the sender does not learn the name, --on <name> says no such computer until listen restarts or a command by fingerprint was answered; read: grep Hello, the only sender is Open
- **2026-12-27 14:13 · Sascha** — hunt report: 10 findings, all change (2 blocker, 8 edge), as notes on MXTWXJ | read whole: core/remote, internal/cli/workers.go, workers_remote.go, core/worker/worker.go, core/inbox control.go, envelope.go, rows.go; read as the change with its surroundings only, not whole: core/gitref/gitref.go, core/refsync/refsync.go, core/inbox/box.go, inbox.go, internal/tui/inbox.go, README, docs, role texts; tests skimmed | not checked: real Herdr, real claude --bg, Windows; the two notes marked read were not reproduced with stubs, nor the Hello one
- **2026-12-27 14:13 · Sascha** — bughunt: done at 6b7225028 - 10 findings (10 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/inbox/box.go core/inbox/control.go core/inbox/envelope.go core/inbox/inbox.go core/inbox/rows.go core/refsync/refsync.go core/release/notes/MXTWXJ.md core/remote/listener.go core/remote/remote.go core/remote/remote_test.go core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/remoteworker_test.go core/role/worker_test.go core/shipped/shipped.sha256 core/worker/worker.go docs/COMMANDS.md docs/adr/0081-sync-workers-on-another-computer-over-signed-commands.md internal/cli/workers.go internal/cli/workers_remote.go internal/cli/workers_remote_test.go internal/tui/inbox.go
- **2026-12-27 14:14 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 14:16 · Sascha** — in-progress: the bug hunt's 10 findings and the stop order are fixed at the cause: an ended listener says interrupted; no clock prunes the seen list; offline keeps a start waiting; one listener per repository on a computer; last name counts; stop tells no worker from no answer; a dialog is looked for right before typing; a refusal entry per command; a computer allowed later is greeted. Each core/remote one has a test in remote_test.go. Without a test: the second look before typing, and an old record that does not answer beside a remote stop (shares currentWorkers with the local stop, which has one)
- **2026-12-27 14:17 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 14:17 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 14:17 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 14:17 · Sascha** — waiting: second bug hunt (background agent) and tests since 14:17
- **2026-12-27 14:20 · Sascha** — bughunt: change: blocker: internal/cli/workers_remote.go:517-526 with core/remote/listener.go:120-153, 344-390 - class: the listener is now one per repository on a computer, but its queue and the tickets it follows (remote-listen.json) stay in the clone it ran in, so moving it to another clone leaves them behind; example: a start waits for room in clone A, listen is ended there and started in clone B: the start is not carried out and nobody is told, a stop sent then is refused with "no worker of it that jaira started runs here", and when listen runs in A again, days later, the stopped start is carried out if the ticket is unchanged; news of workers A followed stops the same way; not in ADR 0081 (point 6 speaks of workers only); ran: scratch test in core/remote, two clones on one home, 72 h between: B did [], told [refused: no worker of it...], then A did [start], told [started]
- **2026-12-27 14:20 · Sascha** — bughunt: change: core/remote/listener.go:181-195, 223-256 - edge - class: seen ids are dropped by age once there are 5000, not by whether their line is still on a ref, and the list is shared by all repositories and senders of the computer; a line that is still on its ref (7 days) but was dropped is refused anew on every Tick; example: one computer asks worker ls --on every two minutes for a week (5040 ids), another computer sent one command three days ago: it is told "refused: it was sent 72h ago" every 20 s, each a new inbox entry, for days; nothing old is carried out, the one-hour rule still holds; ran: scratch test in core/remote, seen list filled with 5000 newer ids, one new command, 4 Ticks: refused three times
- **2026-12-27 14:20 · Sascha** — bughunt: change: core/remote/remote.go:434-437 - edge - class: Read reports every command line of a computer that is not allowed now as refused, also those carried out while it was; since the entry is per command (before: one per computer) all of the last 7 days, up to 200, land in the inbox at once; example: five commands carried out, then worker allow --rm: five entries "a command from ... was refused"; ran: scratch test in core/remote: 5 refusals for carried out commands
- **2026-12-27 14:20 · Sascha** — bughunt: change: internal/cli/workers_remote.go:565-567, 577-579 with core/remote/listener.go:304-314 - edge - class: every failure of git fetch in takeBranch counts as the remote being away, also a lasting local one (ref that cannot be written, no permission in .git), so the start waits for ever instead of being refused; the sender is told once "It starts by itself once there is room"; example: refs/remotes/origin/feat exists and feat/ab is fetched: ls-remote exit 0, so State is fine on every Tick, fetch exit 1 every time; ran: git in a scratch repository for the two exit codes, the way through takeBranch and work read
- **2026-12-27 14:20 · Sascha** — bughunt: change: internal/cli/workers_remote.go:517-519 - edge - class: the lock is named after the URL of the remote, so two clones that reach one repository under different host names do not exclude each other, and both listen on the same refs; example: git@github.com:o/r and an ssh alias git@github-work:o/r (also ssh://git@github.com:22/o/r): the clone that looks first takes the command, and refuses it when the computer is allowed in the other one only; ran: scratch test of boardName: github.com/o/r, github-work/o/r, github.com:22/o/r
- **2026-12-27 14:20 · Sascha** — hunt report: 5 findings, all change (1 blocker, 4 edge), as notes on MXTWXJ | read as a diff since 6b7225028, with the functions around it: core/remote/listener.go, remote.go, internal/cli/workers.go, workers_remote.go; no file is new | not checked: real Herdr, real claude --bg, Windows; the hunter had seen the whole ticket, its notes included, before reading the code, so the eyes were not fully fresh
- **2026-12-27 14:20 · Sascha** — bughunt: done at 9cefe18e0 - 5 findings (5 change, 0 pre-existing) in 3 modules, follow-up hunt since 6b7225028; concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/inbox/box.go core/inbox/control.go core/inbox/envelope.go core/inbox/inbox.go core/inbox/rows.go core/refsync/refsync.go core/release/notes/MXTWXJ.md core/remote/listener.go core/remote/remote.go core/remote/remote_test.go core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/remoteworker_test.go core/role/worker_test.go core/shipped/shipped.sha256 core/worker/worker.go docs/COMMANDS.md docs/adr/0081-sync-workers-on-another-computer-over-signed-commands.md internal/cli/workers.go internal/cli/workers_remote.go internal/cli/workers_remote_test.go internal/tui/inbox.go
- **2026-12-27 14:21 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 14:22 · Sascha** — in-progress: round 3 closes the second hunt: the listener's state is per repository on the computer and a move to another clone is told, not carried over; what was carried out is no refusal; a lasting fetch failure is refused, only a remote that is away waits; 20000 remembered commands. Left as a limit in ADR 0081: clones that name one remote by different host names
- **2026-12-27 14:22 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 14:22 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 14:22 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 14:22 · Sascha** — waiting: third bug hunt (background agent) since 14:22
- **2026-12-27 14:24 · Sascha** — bughunt: change: core/remote/listener.go:146-151 - edge - class: when the listener moves to another clone, a command that was being carried out (Begun) is told like one that only waited: 'Send ... again if it is still wanted', without a word that it may have run; the same-clone path (:171) says it ended in the middle and to ask for the status first, and ADR 0081 point 5 promises that; start, stop and answer alike; example: listen is ended in clone A while spawn.sh runs, its tab may be open, then listen runs in clone B: the sender reads 'send start again', does so, and B starts a second worker of the ticket, since records and the spawning claim are per clone (findWorkers, gitCommonDir) and B's status cannot show the first; ran: scratch test in core/remote, start cut off by the end of ctx, Open and Tick in a second clone on the same home: told only 'runs in another clone ... Send start again', sent again: calls [start, start]; that B does not see A's record: read
- **2026-12-27 14:24 · Sascha** — hunt report: 1 finding, change (edge, no blocker), as a note on MXTWXJ | read as a diff since 9cefe18e0, with the functions around it: core/remote/listener.go, remote.go, internal/cli/workers_remote.go, ADR 0081, the changed tests; no file is new, none was read as new | not checked: real Herdr, real claude --bg, Windows; the hunter had seen the whole ticket, its notes included, before reading the code, so the eyes were not fully fresh
- **2026-12-27 14:24 · Sascha** — bughunt: done at 6fd557033 - 1 finding (1 change, 0 pre-existing) in 3 modules, follow-up hunt since 9cefe18e0; concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/inbox/box.go core/inbox/control.go core/inbox/envelope.go core/inbox/inbox.go core/inbox/rows.go core/refsync/refsync.go core/release/notes/MXTWXJ.md core/remote/listener.go core/remote/remote.go core/remote/remote_test.go core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/remoteworker_test.go core/role/worker_test.go core/shipped/shipped.sha256 core/worker/worker.go docs/COMMANDS.md docs/adr/0081-sync-workers-on-another-computer-over-signed-commands.md internal/cli/workers.go internal/cli/workers_remote.go internal/cli/workers_remote_test.go internal/tui/inbox.go
- **2026-12-27 14:25 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 14:25 · Sascha** — waiting: review by a fresh agent since 14:25
- **2026-12-27 14:36 · Sascha** — review: done at 6fd557033
- **2026-12-27 14:36 · Sascha** — review: fix-now: (1) core/remote/listener.go Open, listener moved to another clone: a Begun job must be told as cut off in the middle, look in the old clone before sending again; test. (2) core/remote/remote.go Read, denied: the refusal says 'send it again', but the command is still carried out when the computer is allowed within the hour and no listener took it; say so in the line; test
- **2026-12-27 14:36 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 14:37 · Sascha** — stop-after-fix set by the worker: two fix-now notes, under 50 lines, no lock and no parser
- **2026-12-27 14:38 · Sascha** — stop-after-fix cleared again: with its tests the fix is over 50 lines, so this round is a full one
- **2026-12-27 14:38 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 14:38 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 14:38 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 14:38 · Sascha** — waiting: bug hunt of the delta (background agent) since 14:38
- **2026-12-27 14:41 · Sascha** — bughunt: change: blocker: core/remote/listener.go accept (:249-290), also Open (:161-172) - class: accept puts a command into the queue before it is marked as taken and before age, clock and Bad are checked; when save or take fails in between, or listen ends there, the command stays queued unchecked, the next Tick (accept skips what is queued) or the next Open runs it, checking only Allowed; after a failed Tick it is also not in the seen list, so it is taken a second time; examples: (1) a start sent 2 h ago, private/ not writable or remote-seen.json.lock held for one Tick: the next Tick starts it, the one after says 'refused: sent 2h ago'; (2) a fresh start, same failure: carried out twice, on Tick 2 and Tick 3 (a stop or an answer goes the same way); (3) listen killed right after accept's first save: Open queues the 2 h old start and it runs; the listen loop goes on after such an error ('trying again'); the lines were in ce10cbcb5 already and earlier hunts missed them, found while following the Open diff; ran: scratch overlay test in core/remote with chmod 0555, a held lock and a saved untaken job (calls show the late start once, the fresh one twice); the fake Host was used, whether the real Start refuses the second one was not tried
- **2026-12-27 14:41 · Sascha** — hunt report: 1 finding, 1 change (blocker), a note on MXTWXJ | read as a diff since 6fd557033: core/remote/listener.go, remote.go, remote_test.go, with the functions around them; nothing whole, no new file | not tried: two real computers, a real Herdr, Windows; go test ./core/remote passes
- **2026-12-27 14:41 · Sascha** — bughunt: done at c0face489 - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt since 6fd557033; concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/inbox/box.go core/inbox/control.go core/inbox/envelope.go core/inbox/inbox.go core/inbox/rows.go core/refsync/refsync.go core/release/notes/MXTWXJ.md core/remote/listener.go core/remote/remote.go core/remote/remote_test.go core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/remoteworker_test.go core/role/worker_test.go core/shipped/shipped.sha256 core/worker/worker.go docs/COMMANDS.md docs/adr/0081-sync-workers-on-another-computer-over-signed-commands.md internal/cli/workers.go internal/cli/workers_remote.go internal/cli/workers_remote_test.go internal/tui/inbox.go
- **2026-12-27 14:44 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 14:46 · Sascha** — in-progress: accept writes a new command down, then takes and checks it, and nothing of the queue runs before that went through; Open no longer takes commands itself. Tests: TestACommandThatCouldNotBeWrittenDown (queue and seen list, fresh and late, next tick and restart), TestAListenerEndedBetweenTakingAndTheQueue
- **2026-12-27 14:46 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 14:47 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 14:47 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 14:47 · Sascha** — waiting: bug hunt of the delta (background agent) since 14:47
- **2026-12-27 14:50 · Sascha** — bughunt: change: blocker: core/remote/listener.go:306-327 (work), :166 (Open), :263/:271 (accept skips what is Taken) - class: the one-hour limit is checked only when a command is taken, never when it is carried out, so any taken command that has not begun runs at any age; a start is still guarded by blob/tip and an answer by its question, a stop by nothing. Examples: (1) Ctrl-C while the listener carries out one command leaves the stop behind it in the queue file as taken, not begun; the listener is started again 24 h later and the stop ends the worker that runs then; (2) a stop is taken, a write error on the next command holds the queue for 2 h, then the stop runs. ADR 0081 rule 5 and the help of 'jaira worker listen' say a command older than an hour does nothing. ran: scratch tests with go test -overlay ./core/remote -run TestHunt (both FAIL: carried out 'stop', want nothing)
- **2026-12-27 14:50 · Sascha** — hunt report: 1 finding, 1 change (blocker), note on MXTWXJ | read as a diff since c0face489: core/remote/listener.go, core/remote/remote_test.go, with the rest of listener.go and remote.go and the listen loop of internal/cli/workers_remote.go around it; no other file changed; go test -race -count=2 ./core/remote passes | not checked: a real listener with Herdr and two computers, the stale stop was shown with the test host only
- **2026-12-27 14:50 · Sascha** — bughunt: done at acd58349d - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt since c0face489; concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/inbox/box.go core/inbox/control.go core/inbox/envelope.go core/inbox/inbox.go core/inbox/rows.go core/refsync/refsync.go core/release/notes/MXTWXJ.md core/remote/listener.go core/remote/remote.go core/remote/remote_test.go core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/remoteworker_test.go core/role/worker_test.go core/shipped/shipped.sha256 core/worker/worker.go docs/COMMANDS.md docs/adr/0081-sync-workers-on-another-computer-over-signed-commands.md internal/cli/workers.go internal/cli/workers_remote.go internal/cli/workers_remote_test.go internal/tui/inbox.go
- **2026-12-27 14:51 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 14:54 · Sascha** — in-progress: age, clock, Bad and Allowed are asked in one place, right before a command is carried out (refusal in core/remote/listener.go); only a start that was told it waits for room may be older. Test: TestACommandThatStoodInTheQueue
- **2026-12-27 14:55 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 14:55 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 14:55 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 14:55 · Sascha** — waiting: bug hunt of the delta (background agent) since 14:55
