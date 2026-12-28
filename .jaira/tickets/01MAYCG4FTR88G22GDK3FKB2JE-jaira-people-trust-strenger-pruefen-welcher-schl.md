---
id: 01MAYCG4FTR88G22GDK3FKB2JE
title: "jaira people trust: strenger pruefen, welcher Schluessel als eigener Computer bestaetigt wird"
status: critique
ready: true
creator: alex
assignee: alex
goal: "Als eigenen Computer bestaetigt jaira nur, was die Person ausdruecklich so nennt."
context: |-
  'jaira people trust <name> <fingerprint>' (core/inbox/trust.go, Confirm) unterscheidet zwischen dem Schluessel einer anderen Person und dem eines weiteren eigenen Computers. Diese Unterscheidung soll strenger werden.
  Einzelheiten kennt der Teamlead; sie stehen nicht hier.
definition-of-done: Den Schluessel eines eigenen Computers bestaetigt die Person mit einem eigenen Schalter; ohne ihn wird nie einer als eigener aufgenommen oder unterschrieben; Test
tags:
  - core
blocked-by: []
related:
  - 01MAS4JM1N0HVYHB4WJKSA3BER
commits: []
created-at: 2026-12-28T13:12:38Z
updated-at: 2026-12-28T15:06:19Z
claimed-by: NVV6MG-40565
claimed-at: 2026-12-28T14:39:29Z
updated-by: alex
outcome-what: "jaira people trust hat den Schalter --own fuer einen weiteren eigenen Computer; ohne ihn wird ein Schluessel nur als der einer anderen Person bestaetigt. Passt der Schalter nicht zur Zeile, wird mit Exit 3 abgelehnt und nichts gemerkt. Vor der Unterschrift steht, wen man bestaetigt. Schluessel, die schon als eigene gelten, stehen einmal in der Inbox."
outcome-why: "Als eigenen Computer bestaetigt jaira nur, was die Person ausdruecklich so nennt."
outcome-resolves: "Alle fuenf Punkte. Geprueft: gleichzeitige Schreiber (Verzeichnis unter Sperre), Fehlerwege (Ablehnung vor jedem Schreiben, Eintrag vor dem Verzeichnis), ungewoehnliche Namen, Rechte."
executed-by: opus-5-6 medium
review-summary: "Volles Review bei 4a1414af1. Ein Schluessel wird nur mit --own als eigener Computer aufgenommen und unterschrieben, und nur auf einer Zeile, zu der ein auf diesem Computer gehaltener Name fuehrt. Wem ein Name gehoert, wird jetzt einmal gemerkt (names_of_others) und nicht mehr aus den Schluesseln abgeleitet; ein Verzeichnis von 0.8.4 wird dabei uebernommen. people distrust nimmt einen Schluessel wieder heraus, und schon geltende eigene Schluessel nennt die Inbox einmal. Offen ist noch eine Stelle in distrust."
review-gaps: |-
  blocker: falsches Ergebnis - core/inbox/trust.go:319-323 (disown): people distrust muss auch die gemerkten Schluessel eines Namens unveraendert lassen, den das Verzeichnis als fremd kennt; der zweite Teil des vorigen Blockers, Test fehlt
  note: edge: core/inbox/trust.go:311 (disown): distrust soll auch die Schluessel nennen, die mit dem herausgenommenen zusammenhaengen
  note: limit: known-keys.json: die neuen Felder erhaelt nur diese Version; jaira 0.8.4 im selben Klon schreibt sie nicht mit
test-verdict: "pass: at 4a1414af1 affected tests green (RC=0): core/inbox, remote, wintrap, remote-worker and shipped-version tests of core/role, message and key tests of core/refsync and internal/tui, 126 tests of internal/cli; go vet clean on core and internal/cli; a seeded run over random orders of list edits, publishing, confirming and distrusting holds (3000 once, 300 in the repo); a record of 0.8.4 is read. DoD 1-5 verified. Whole suite not run yet, left to CI."
hunt-verdict: "pass: bughunt done at ce833c375, 3 change, all fixed with tests; no further hunt, decided by the teamlead - the fresh review reads the fixes"
round: 7
back-from: review
back-by: lane
back-count: 2
review-verdict: "send-back: people distrust muss die gemerkten Schluessel fremder Namen unveraendert lassen (core/inbox/trust.go:319-323)"
review-round: 6
review-verdict-gaps: |-
  blocker: falsches Ergebnis - core/inbox/trust.go:319-323 (disown): people distrust muss auch die gemerkten Schluessel eines Namens unveraendert lassen, den das Verzeichnis als fremd kennt; der zweite Teil des vorigen Blockers, Test fehlt
  note: edge: core/inbox/trust.go:311 (disown): distrust soll auch die Schluessel nennen, die mit dem herausgenommenen zusammenhaengen
  note: limit: known-keys.json: die neuen Felder erhaelt nur diese Version; jaira 0.8.4 im selben Klon schreibt sie nicht mit
review-check: "1. cd ~/projects/.worktrees/jaira-fkb2je && go run ./cmd/jaira people trust <dein Name> - deine Schluessel erscheinen, einer mit \"this computer\"  2. go run ./cmd/jaira people trust <dein Name> <Fingerprint dieses Computers> - abgelehnt mit Exit 3, die Meldung nennt den Befehl mit --own  3. go run ./cmd/jaira people trust --own <Name eines Kollegen> <sein Fingerprint> - abgelehnt mit Exit 3, nichts bestaetigt  4. go run ./cmd/jaira people distrust <Fingerprint dieses Computers> - abgelehnt mit Exit 3  5. go run ./cmd/jaira inbox - gelten schon andere Computer als deine, stehen ihre Fingerprints dort genau einmal"
---

# jaira people trust: strenger pruefen, welcher Schluessel als eigener Computer bestaetigt wird

## Definition of Done

- [x] Den Schluessel eines eigenen Computers bestaetigt die Person mit einem eigenen Schalter; ohne ihn wird nie einer als eigener aufgenommen oder unterschrieben; Test
  proof: core/inbox/trust.go Confirm(own); TestAnOwnComputerTakesTheSwitchAndTheOwnLine
- [x] Ob eine Zeile die eigene ist, entscheidet dieser Computer aus dem, was er selbst weiss, nicht aus dem, was andere in die Liste schreiben koennen; Test
  proof: core/inbox/trust.go owned, core/identity/identity.go Held; TestAnOwnComputerTakesTheSwitchAndTheOwnLine, TestHeldIsWhatThisComputerKnowsItself
- [x] Die Ausgabe sagt vor der Unterschrift klar, wen man bestaetigt: eine andere Person oder einen eigenen Computer
  proof: internal/cli/people.go newPeopleTrustCmd (before-Aufruf in Confirm); TestPeopleTrustSaysWhomItConfirms
- [x] Alle Stellen, die fragen, ob eine Zeile die eigene ist, sind durchgesehen; Schluessel, die schon als eigene gelten, werden einmal gezeigt, damit die Person sie pruefen kann
  proof: roster, Confirm, Send, Receive, MyKeys, Chats durchgesehen; core/inbox/trust.go unshown; TestKeysThatCountAsOwnAreShownOnce
- [x] core/release/notes/<ID>.md sagt, was zu tun ist
  proof: core/release/notes/FKB2JE.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 13:16 · alex** — Design: der Schalter --own und die eigene Zeile muessen zusammenpassen, sonst wird abgelehnt und nichts gemerkt. Eigene Zeile = ein Name, den dieser Computer selbst haelt (gewaehlter Name, git, Alias-Datei, JAIRA_USER), fuehrt dorthin; die id zaehlt dafuer nicht mehr. Kopien eigener Nachrichten gehen nur noch an Schluessel aus dem eigenen Verzeichnis.
- **2026-12-28 13:34 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 13:34 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 13:35 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 13:35 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 13:39 · alex** — waiting: bug hunt (subagent) since 13:39
- **2026-12-28 13:40 · alex** — bughunt: change: blocker: core/inbox/trust.go:421 (unshown), also core/release/notes/FKB2JE.md:2 and trust.go:265-275, 355-357 - class: the described way to take a key out of the own computers must cover everything jaira keeps about that key, hold afterwards, and name the key the way the file does; ran: package test in core/inbox; details: ~/.cache/jaira-security/FKB2JE-hunt.md (local), H1
- **2026-12-28 13:40 · alex** — bughunt: change: blocker: core/inbox/trust.go:353-357 (owned) - class: the check whether a line is the own one must also use what the record knows about a name without a key (definition of done, item 2); ran: package test in core/inbox; details: ~/.cache/jaira-security/FKB2JE-hunt.md (local), H2
- **2026-12-28 13:40 · alex** — bughunt: change: blocker: core/inbox/trust.go:391-394 (roster.mine), used in control.go:40 - class: keys collected over several own lines are not made unique; example: with a second own line through ~/.jaira/identity and the same other computer on both, MyKeys returns it twice, so 'jaira worker allow' and the overview would list it and its workers twice and '--on <name>' would be refused as two computers; before, only one line was read; narrow case; ran: package test in core/inbox (2 instead of 1), the effects in core/remote: read
- **2026-12-28 13:40 · alex** — hunt report: 3 findings, all change, notes on FKB2JE | read whole: core/inbox trust, box, chat, control, keys; core/identity/identity.go; core/people; internal/cli people and workers_overview; as a diff or in part: core/inbox/inbox.go and envelope.go, core/remote, core/refsync/refsync.go, internal/cli/workers_remote.go, docs, tests, role text | not checked: the command line end to end with two real clones, Windows; the hunter saw the ticket text before reading the skill, so the hunt was not fully blind
- **2026-12-28 13:41 · alex** — bughunt: done at ce833c375 - 3 findings (3 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/identity/held_test.go core/identity/identity.go core/inbox/box.go core/inbox/box_test.go core/inbox/chat.go core/inbox/control.go core/inbox/ownline_test.go core/inbox/trust.go core/inbox/trustmodel_test.go core/refsync/refsync.go core/release/notes/FKB2JE.md core/remote/remote.go core/remote/remote_test.go core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 docs/COMMANDS.md docs/adr/0080-sync-messages-are-encrypted-and-signed.md docs/adr/0081-sync-workers-on-another-computer-over-signed-commands.md internal/cli/msg_test.go internal/cli/people.go internal/cli/workers_overview.go internal/cli/workers_remote.go
- **2026-12-28 13:46 · alex** — Runde nach der Jagd: owned liest auch Namen, die ohne Schluessel gemerkt sind; r.mine ohne Doppelte; neu 'jaira people distrust <fingerprint>' statt Handarbeit an der Datei, weil ein Schluessel an vier Stellen steht (mine, names, Liste, worker allow). Es gilt je Klon und Rechner.
- **2026-12-28 13:46 · alex** — waiting: affected tests in the queue since 13:46
- **2026-12-28 13:53 · alex** — decision (teamlead 2026-12-28): eine Jagd, ein frisches Review, keine Politur ausser bei einem Blocker; die ganze Suite laeuft in der CI.
- **2026-12-28 13:53 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 13:53 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 13:54 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 13:54 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 13:54 · alex** — waiting: fresh review (subagent) since 13:54
- **2026-12-28 13:58 · alex** — review: done at d4e97a450
- **2026-12-28 13:58 · alex** — review: blocker: DoD 2 - core/inbox/trust.go:599 (publishKey) mit owned: die Entscheidung ueber die eigene Zeile muss nach dem Veroeffentlichen dieselbe bleiben; Regressionstest in TestAnOwnComputerTakesTheSwitchAndTheOwnLine ergaenzen. In derselben Runde fix-now: internal/cli/people.go:352. Einzelheiten: ~/.cache/jaira-security/FKB2JE-review.md (lokal)
- **2026-12-28 13:58 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 13:59 · alex** — waiting: affected tests after the review fix, in the queue since 13:59
- **2026-12-28 14:03 · alex** — Runde nach dem Review: Blocker geschlossen (publishKey und keysOf merken den eigenen Schluessel nur auf der eigenen Zeile), Test liest nach dem Veroeffentlichen zweimal; Meldung in people distrust nennt die Ursache. Die Edge zu trust.go disown bleibt eine Notiz, kein Blocker.
- **2026-12-28 14:03 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 14:03 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 14:04 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 14:04 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 14:04 · alex** — waiting: fresh review of the fix (subagent) since 14:04
- **2026-12-28 14:07 · alex** — review: done at 7e5d2fc53
- **2026-12-28 14:07 · alex** — review: blocker: DoD 2 - core/inbox/trust.go:246, :276-280 und :602 (accept, confirmOwn, publishKey): ein Name, den dieser Klon als fremd ohne Schluessel kennt, muss das auch bleiben, wenn die Liste ihn mehrmals aendert; Test mit zwei Aenderungen nacheinander fehlt. Einzelheiten: ~/.cache/jaira-security/FKB2JE-review2.md (lokal)
- **2026-12-28 14:07 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 14:08 · alex** — waiting: affected tests after the second review fix, in the queue since 14:08
- **2026-12-28 14:17 · alex** — Zweite Runde nach dem Review: Regel jetzt an der einen Stelle, durch die jedes Merken geht (known.confirm): ein eigener Schluessel geht nie auf einen Namen, der als fremd ohne Schluessel gemerkt ist. Der eigene Schluessel wird auf fremder Zeile nicht mehr als neuer gemeldet. Beide Faelle in der Testtabelle. trust.go disown bleibt Notiz.
- **2026-12-28 14:17 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 14:18 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 14:18 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 14:19 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 14:19 · alex** — waiting: fresh review of the fix (subagent) since 14:19
- **2026-12-28 14:27 · alex** — review: done at cd9b27cf9
- **2026-12-28 14:27 · alex** — review: blocker: DoD 2 - core/inbox/trust.go (keysOf, Schleife ueber good): addMine vor accept aufrufen; Regressionstest mit drei eigenen Computern ergaenzen. Mit dieser Reihenfolge ist ./core/inbox gruen (probiert, nicht eingecheckt). Einzelheiten: ~/.cache/jaira-security/FKB2JE-review3.md (lokal)
- **2026-12-28 14:28 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 14:28 · alex** — decision (worker 2026-12-28): Ursache statt weiterer Regel: in keysOf wird zuerst festgehalten, wessen Schluessel es sind, dann werden sie gemerkt; damit gilt known.confirm fuer jeden Weg. Dazu ein Lauf ueber zufaellige Folgen von Aenderungen, damit die Klasse geprueft ist und nicht nur das Beispiel.
- **2026-12-28 14:30 · alex** — waiting: affected tests in the queue since 14:30
- **2026-12-28 14:37 · alex** — Dritte Runde nach dem Review: Reihenfolge in keysOf berichtigt; der Zufallslauf fand noch einen Weg derselben Klasse, geschlossen in known.addMine. TestNoOrderOfEditsMakesAForeignNameOwn prueft die Klasse (3000 Folgen einmal gelaufen, 300 im Repo). trust.go disown bleibt Notiz.
- **2026-12-28 14:37 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 14:37 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 14:38 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 14:38 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 14:38 · alex** — waiting: fresh review of the fix (subagent) since 14:38
- **2026-12-28 14:47 · alex** — review: done at 641e4b26c
- **2026-12-28 14:47 · alex** — review: blocker: DoD 2 - core/inbox/trust.go:311-326 (disown): Namen, die das Verzeichnis vor dem Aufruf als fremd kennt, auslassen; Regressionstest ergaenzen. In derselben Runde sinnvoll: addMine (:282-292) und der Zufallstest. Beide Aenderungen probiert, ./core/inbox gruen, nicht eingecheckt. Einzelheiten: ~/.cache/jaira-security/FKB2JE-review4.md (lokal)
- **2026-12-28 14:47 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 14:48 · alex** — Ansatz dieser Runde: wessen Name es ist, wird nicht mehr aus den Schluesseln abgeleitet, die jeder Befehl aendert, sondern einmal gemerkt (known.theirs) und nie wieder geaendert. Die Sonderregeln in addMine und disown fallen weg. Der Zufallstest nimmt publishKey, confirmOwn und disown dazu.
- **2026-12-28 14:49 · alex** — waiting: affected tests in the queue since 14:49
- **2026-12-28 14:56 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 14:56 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 14:56 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 14:56 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 14:56 · alex** — waiting: fresh review of the fix (subagent) since 14:56
- **2026-12-28 15:01 · alex** — review: done at 4a1414af1
- **2026-12-28 15:01 · alex** — review: blocker: core/inbox/trust.go:319-323 (disown): Namen auslassen, die das Verzeichnis als fremd kennt (k.others); Regressionstest ergaenzen, der danach auch die gemerkten Schluessel prueft. Probiert, ./core/inbox gruen, nicht eingecheckt. Einzelheiten: ~/.cache/jaira-security/FKB2JE-review5.md (lokal)
- **2026-12-28 15:02 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 15:02 · alex** — people distrust laesst die gemerkten Schluessel fremder Namen unveraendert (known.disown), der Zufallstest prueft beide Seiten. waiting: affected tests in the queue since 15:02
- **2026-12-28 15:06 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
