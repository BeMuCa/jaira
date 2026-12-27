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
updated-at: 2026-12-27T14:03:50Z
assignee: "Sascha"
updated-by: Sascha
claimed-by: NVV6MG-3303465
claimed-at: 2026-12-27T13:32:32Z
executed-by: opus-5-6 medium
outcome-what: "jaira worker start|stop|ls|answer --on <computer>, worker watch, allow and listen: another computer of the same person starts and steers workers over signed, encrypted git refs. A Herdr tab whose claude is not up yet counts as running for three minutes."
outcome-why: "Work could only be moved to another computer over ssh and Herdr. The two computers share the board's remote and have keys since SA3BER, so four fixed commands over refs of their own are enough, and none of them can run text."
outcome-resolves: "On the laptop 'start AB12CD on the server' works without ssh; the question, the answer and the end travel by themselves."
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "takeBranch looked for a branch's worktree itself: now gitrepo.WorktreeOf; gitHere folded into its one caller. Left: load/save/change in core/remote (each state file in core has its own such pair, a shared one is another subject)"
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
