---
id: 01MB2W5XW33A1TP6K822JK3WXB
title: "Sammel: Personenliste und Antworten"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "Namen, Schluessel und Antworten werden richtig behandelt."
context: |
  Zusammengelegt am 2026-12-30 auf Wunsch der Person: was zusammen gemacht werden kann, wird zusammen gemacht (ein Worker, ein Review, ein PR).
  Jeder Teil unten war ein eigenes Ticket; die Punkte der Checkliste tragen seine Nummer.

  ## B0PEF7 - people trust und distrust: Hinweise und Randfaelle aus dem Review von FKB2JE
  Ziel: Die Hinweise zu eigenen Computern stimmen in jeder Lage und nennen den Weg, der hilft.
  Offene Punkte aus dem Review von FKB2JE (2026-12-28); keiner hielt es auf. Sie stehen woertlich in dessen 'review gaps'.
  Code: core/inbox/trust.go (keysOf, confirm, confirmOwn, disown, unheldText), core/inbox/box.go (over, Settle), internal/cli/people.go.

  ## Y1ZRXJ - 'jaira people trust --own' mit dem Schluessel dieses Computers sagt 'counts now' statt 'das ist dieser Computer'
  Ziel: Wer den Befehl auf dem falschen Computer eingibt, erfaehrt es sofort.
  Alex wollte am 2026-12-28 seinen zweiten Computer einrichten und hatte zwei Terminals offen, eines davon auf dem Server.
  Auf dem Computer, dem der Schluessel selbst gehoert, meldet 'jaira people trust --own <Name> <Fingerabdruck>' Erfolg: 'Confirming key ... as ANOTHER COMPUTER OF YOUR OWN', '... counts now'. Nachgestellt mit 0.8.5.
  Der naechste Befehl 'jaira worker allow <Fingerabdruck>' sagt dann 'no confirmed computer of yours has that name or fingerprint' und raet wieder zu trust --own: ein Kreis.
  Stelle: Confirm in core/inbox/trust.go; ErrThisComputer gibt es dort schon, aber nur ohne --own.

  ## WKXMTD - Eine geloeschte Antwort erlaubt keine zweite auf dieselbe Frage
  Ziel: Eine Frage bekommt hoechstens eine Antwort, auch wenn der Nutzer die erste aus 'jaira messages' geloescht hat.
  Aus dem Bughunt von 9JBXPG, schon vorher da.
  Die Pruefung 'schon beantwortet' liest Re aus der gespeicherten Kopie; Forget loescht die ganze Mail samt Re.
  Beispiel: Antwort des Agenten in 'jaira messages' loeschen, dann 'jaira answering reply <key>' -> der Kollege bekommt eine zweite.
  Stellen: core/inbox/answering.go (Reply, Take), core/inbox/archive.go:462.
definition-of-done: "[B0PEF7] Der Hinweis own_line bleibt stehen, wenn ein Agent mit JAIRA_USER im selben Klon die Post holt; Test"
tags:
  - cli
  - core
blocked-by: []
related: []
commits:
  - d8df6a30bc3fa45f7d4f320362589a64300b63f8
  - a51f3a1d9161f9a9b3c94e3525f4138c2e905e91
  - 168c318ea7479cc3c0ab3e34cecd594c0e8a097c
  - 3d736477a7f400de3e08dc92fdd3c01ecc580364
  - 8107012bf31e3e80674a528b3984314f5fb9cde4
created-at: 2026-12-30T07:03:38Z
updated-at: 2026-12-30T19:31:03Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T12:36:27Z"
claimed-by: NVV6MG-2779921
claimed-at: 2026-12-30T14:47:27Z
executed-by: sonnet-5-6 medium
outcome-what: "Hints and refusals about own computers' keys corrected; this computer's own key refused by trust --own and worker allow; whoami --here names count as held; distrust names keys the dropped one signed; a deleted answer still answers its question"
outcome-why: "Open edges of FKB2JE, a self-confirm that reported success, and a second answer possible after deleting the first"
outcome-resolves: "all 10 items, a test each; commit d8df6a30b"
review-summary: "Ten fixes around the people list and answers. trust --own and worker allow with this computer's own key are refused (exit 3) and name the computer; the listings show its name. A name set with 'whoami --here' now counts as held. An agent with JAIRA_USER no longer removes the person's own_line notice. A line carrying this computer's key lets no other key count just for being seen first. Refusals of trust/distrust name a next command, and distrust lists keys the dropped one had signed. A deleted answer still counts as answered. This was a delta review from 168c318ea: the worker allow advice now names the right computer, the unknown-line hints also offer --here, the release note covers the computer name. core/inbox, wintrap, role-file and people/trust/worker/name cli tests and go vet pass at 3d736477a; the whole suite has not run."
review-gaps: |-
  note: edge: internal/cli/people.go:315 - where the name standing against the key is the line's own jaira name, the advised 'jaira people unalias' is refused (exit 3); name a way that works there ('people rename' first)
  note: elsewhere: core/inbox/box.go quote() - printed commands quote names from the shared list for POSIX shells only, not PowerShell/cmd; BKXBXJ
  note: elsewhere: core/inbox/trust.go keysOf - a fetch under JAIRA_USER treats the person's own line as somebody else's and takes their new_key notice out of the inbox; there before this change, new ticket
test-verdict: "pass: internal/cli trust/distrust/worker/msg tests green after the three fix-now lines; whole suite not run (tests: affected)"
hunt-verdict: "pass: stop-after-fix, no hunt in round 2"
round: 5
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: all 10 definition-of-done items hold, no blocker; the three fix-now notes are closed. The whole suite still has to run before the last ticket is accepted."
review-round: 5
review-verdict-gaps: |-
  note: edge: internal/cli/people.go:315 - where the name standing against the key is the line's own jaira name, the advised 'jaira people unalias' is refused (exit 3); name a way that works there ('people rename' first)
  note: elsewhere: core/inbox/box.go quote() - printed commands quote names from the shared list for POSIX shells only, not PowerShell/cmd; BKXBXJ
  note: elsewhere: core/inbox/trust.go keysOf - a fetch under JAIRA_USER treats the person's own line as somebody else's and takes their new_key notice out of the inbox; there before this change, new ticket
review-check: "1. cd ~/projects/.worktrees/jaira-jk3wxb && go run ./cmd/jaira people trust <your name> - the line of this computer ends in 'this computer (<hostname>)'  2. go run ./cmd/jaira people trust --own <your name> <that fingerprint> - refused, names this computer, nothing says 'counts now'  3. go run ./cmd/jaira worker allow <that fingerprint> - refused the same way, asks for the other computer's fingerprint  4. go test ./core/inbox -run TestADeletedAnswer -v - PASS (a deleted answer stays answered; no quick hand path)"
stop-after-fix: "true"
given-back: 0 before round 5
accepted-while-away: "2026-12-30T14:48:59Z"
---

# Sammel: Personenliste und Antworten

## Definition of Done

- [x] [B0PEF7] Der Hinweis own_line bleibt stehen, wenn ein Agent mit JAIRA_USER im selben Klon die Post holt; Test
  proof: core/inbox/edges_test.go TestAnAgentLeavesTheOwnLineNotice
- [x] [B0PEF7] Auf einer Zeile mit dem Schluessel dieses Computers warten weitere Schluessel auch dann auf eine Bestaetigung, wenn die Zeile anders heisst als hier bekannt; Test
  proof: core/inbox/edges_test.go TestAKeyBesideThisComputersOwnWaits
- [x] [B0PEF7] Lehnt 'people trust --own' oder 'people distrust' ab, nennt die Antwort den Befehl, der hilft; Test je Fall
  proof: internal/cli/workers_remote_test.go TestARefusedTrustOrDistrustSaysWhatHelps
- [x] [B0PEF7] 'people distrust' nennt die Schluessel, die ueber den zurueckgenommenen dazukamen, und sagt, wo einer neu zu bestaetigen ist; Test
  proof: core/inbox/edges_test.go TestADisownedKeyNamesWhatItSigned; internal/cli/people.go distrust output
- [x] [B0PEF7] Ein Name aus 'jaira whoami --here' zaehlt als auf diesem Computer gehalten, wie der aus --set; der Hinweis own_line nennt fuer ein einzelnes Board --here; Test
  proof: internal/cli/name_test.go TestANameOfSomebodyElseGivesAnotherOneHere; core/inbox/ownline_test.go TestALineUnderANameNotHeldIsSaid
- [x] [Y1ZRXJ] trust --own mit dem eigenen Schluessel aendert nichts, sagt 'das ist der Schluessel dieses Computers (<hostname>), gib den Befehl auf dem anderen ein' und endet mit Exit 3; Test
  proof: core/inbox/edges_test.go TestTrustOwnWithThisComputersKeyChangesNothing; internal/cli TestTheOwnKeyIsSaidToBeThisComputers
- [x] [Y1ZRXJ] worker allow mit dem eigenen Schluessel sagt dasselbe; Test
  proof: internal/cli/workers_remote_test.go TestTheOwnKeyIsSaidToBeThisComputers
- [x] [Y1ZRXJ] 'jaira people trust <Name>' und 'jaira worker allow' nennen beim eigenen Schluessel den Namen des Computers; Test
  proof: internal/cli/workers_remote_test.go TestTheOwnKeyIsSaidToBeThisComputers
- [x] [WKXMTD] Nach dem Loeschen der Antwort wird eine zweite Antwort auf denselben Key abgelehnt; Test
  proof: core/inbox/edges_test.go TestADeletedAnswerStillAnswersTheQuestion
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/JK3WXB.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 12:36 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 12:36 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 13:06 · Sascha** — waiting: heavy queue (go vet, then commit) since 13:06
- **2026-12-30 13:13 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:13 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:13 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:14 · Sascha** — waiting: bug hunt agent since 13:14
- **2026-12-30 13:16 · Sascha** — bughunt: change: blocker: internal/cli/people.go:314 - class: a new hint names a remedy that cannot work for the state that printed it; example: 'trust --own ada <fp>' while the line also has the name countess with somebody else's key prints 'If that name is yours, add it to ~/.jaira/identity and run this again' - with countess held, the rerun answers the same Against:[countess], because confirmOwn skips every name that has a non-own key (core/inbox/trust.go:290) and against() still counts it; only a name that is doubtful with no keys is helped. The reader is left with a foreign name in their identity file; ran: scratch Go test in core/inbox (Confirm own=true before and after adding countess to Held: Against:[countess] both times)
- **2026-12-30 13:16 · Sascha** — bughunt: change: internal/cli/people.go:314 - class: a name or typed fingerprint put unquoted into a command to paste, though TrustCommand/quote() exist for that; also the fingerprint passed to TrustCommand at people.go:384 and :291; example: 'jaira people unalias Alex Sacharov <name>' takes 'Alex' as the person and 'Sacharov' as a name to drop; a fingerprint typed as 'ab12 cd34 ...' (accepted by sameFingerprint) is pasted back as several arguments to 'people trust'; read
- **2026-12-30 13:16 · Sascha** — hunt report: 2 findings, both change (1 blocker), notes on JK3WXB | read whole: core/identity identity.go name.go, core/inbox answering.go archive.go box.go trust.go edges_test.go, internal/cli name.go people.go; read as diff only: ownline_test.go and the four internal/cli test files, workers_remote.go (diff and the worker allow command), docs/COMMANDS.md, release note; concurrency, error paths, input, permissions checked | not checked: the test suite was not run (only two scratch tests in a copy, since removed)
- **2026-12-30 13:16 · Sascha** — bughunt: done at d8df6a30b - first hunt, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/identity/identity.go core/identity/name.go core/inbox/answering.go core/inbox/archive.go core/inbox/box.go core/inbox/edges_test.go core/inbox/ownline_test.go core/inbox/trust.go core/release/notes/JK3WXB.md docs/COMMANDS.md internal/cli/msg_test.go internal/cli/name.go internal/cli/name_test.go internal/cli/people.go internal/cli/web_messages_test.go internal/cli/workers_remote.go internal/cli/workers_remote_test.go
- **2026-12-30 13:17 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:17 · Sascha** — testing: note: edge: internal/cli/people.go (against) - where the name standing against is the line's own jaira name, the unalias command is refused (exit 3); fix: name 'people rename' there
- **2026-12-30 13:17 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:17 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:17 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:18 · Sascha** — waiting: bug hunt agent since 13:18
- **2026-12-30 13:19 · Sascha** — bughunt: change: internal/cli/people.go:307 (with core/inbox/box.go:543-550) - class: the ready unalias command is built from the name as shown or typed, not as stored, so it does not take the name off; example: a "trust --own" whose against name has a zero-width space ("e\u200bve") prints unalias -- 'ada' 'eve', which exits with "ada does not go by eve" (and would remove a real alias eve if the line had one); same class: person argument is args[0], so when args[0] is itself one of several against names, every command after the first no longer finds the person, and so does "run this again" (use the line's own name). Not marked blocker: it fails without writing in the plain case, the key stays not counted, and it takes an odd or planted name; ran: go test -overlay probe on core/inbox (hidden alias: Unalias of the printed name refused); the args[0] part: read (people.go:190-204 Find)
- **2026-12-30 13:19 · Sascha** — hunt report: 1 finding (change, not a blocker), as a note on JK3WXB | read as a diff since d8df6a30b: core/inbox/box.go, core/inbox/edges_test.go, internal/cli/people.go, with their callers, Confirm/against and people Find/Unalias | not run: the existing test suite and the CLI end to end; a suspected refusal when the line's own name stands against the key did not reproduce and is not reported
- **2026-12-30 13:19 · Sascha** — bughunt: done at a51f3a1d9 - fix check, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/identity/identity.go core/identity/name.go core/inbox/answering.go core/inbox/archive.go core/inbox/box.go core/inbox/edges_test.go core/inbox/ownline_test.go core/inbox/trust.go core/release/notes/JK3WXB.md docs/COMMANDS.md internal/cli/msg_test.go internal/cli/name.go internal/cli/name_test.go internal/cli/people.go internal/cli/web_messages_test.go internal/cli/workers_remote.go internal/cli/workers_remote_test.go
- **2026-12-30 13:20 · Sascha** — testing: note: edge: internal/cli/people.go (against) - the unalias command is built from the shown/typed names, not the stored ones: a name with hidden characters, or args[0] itself among the against names, makes it fail without writing; fix: build from the line's own stored names
- **2026-12-30 13:20 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:20 · Sascha** — waiting: secrets hunter, then closing hunt since 13:20
- **2026-12-30 13:22 · Sascha** — bughunt: change: blocker: internal/cli/people.go (the 'take the name off your line' line after trust --own) with core/inbox/trust.go:919ff / core/inbox/box.go UnaliasCommand and quote - class: a command printed for pasting carries a name from the shared people list, quoted for POSIX shells only (Windows is supported: scripts/install.ps1); in PowerShell ' and the curly quotes end the string, in cmd.exe single quotes quote nothing, and people.Check allows ; & $ and quotes. Also in: TrustCommand(name, ..) in distrust's 'still on' line and the second quote(p.Name) in unheldText (both new); older same pattern: quote() in TrustCommand/newKeyText, shellWord in nudgeForName. example: a pusher adds the alias x’; calc; ’☺ to your line, 'jaira people trust --own' prints jaira people unalias -- 'Bob' 'x’; calc; ’☺', pasted into PowerShell it runs calc. ran: go test -overlay probe (Check=nil, hidden=true so it lands in Against, command printed as above); PowerShell/cmd quoting itself is read, no pwsh here. bash is safe.
- **2026-12-30 13:22 · Sascha** — bughunt: change: internal/cli/people.go (distrust, the loop over 'left') - class: advice that makes a key count on the word of the people list alone; example: 'jaira people distrust <fp of a lost laptop>' while that key also stands on a line this computer does not know prints 'if not, it is theirs: confirm it there again with jaira people trust -- NAME <fp>', a ready command without 'ask them another way first'; pasted, the just-distrusted key counts for NAME (Confirm does not look at known.refused without --own) and messages to NAME are encrypted to it. read
- **2026-12-30 13:22 · Sascha** — hunt report: 2 findings, both change (1 blocker), as notes here | secrets only: the files of jaira hunt read for the 12 questions, the two commits read as a diff, box/trust/identity/archive/name/people also whole; tests and docs only as far as they are in the diff | not checked: PowerShell and cmd.exe behaviour was not run (none on this host)
- **2026-12-30 13:22 · Sascha** — secrets hunt: done at a51f3a1d9 - 2 findings (2 change, 1 of them a blocker); all 12 questions answered
- **2026-12-30 13:27 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:27 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:27 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:27 · Sascha** — waiting: bug hunt fix check since 13:27
- **2026-12-30 13:27 · Sascha** — testing: secrets hunt 2nd finding (distrust advice to re-confirm) fixed with the blocker: the line now says confirm only after they told you another way, no ready command
- **2026-12-30 13:57 · Sascha** — hunt report: 0 findings from this fix check | read as a diff since a51f3a1d9: core/inbox box.go, trust.go, edges_test.go, ownline_test.go, internal/cli/people.go, with the callers in Confirm/Disown; core/inbox tests and the people/msg/name cli tests pass | not checked: PowerShell (none here) - quote() is POSIX quoting (older than the ticket), so a printed command with a name carrying ' and ; may not be safe to paste there; the whole internal/cli run timed out after 600s in TestQueueWarnsOfALongWait under an outer 'jaira queue run'
- **2026-12-30 13:57 · Sascha** — bughunt: done at 168c318ea - fix check, 0 findings (0 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/identity/identity.go core/identity/name.go core/inbox/answering.go core/inbox/archive.go core/inbox/box.go core/inbox/edges_test.go core/inbox/ownline_test.go core/inbox/trust.go core/release/notes/JK3WXB.md docs/COMMANDS.md internal/cli/msg_test.go internal/cli/name.go internal/cli/name_test.go internal/cli/people.go internal/cli/web_messages_test.go internal/cli/workers_remote.go internal/cli/workers_remote_test.go
- **2026-12-30 13:58 · Sascha** — decision (worker 2026-12-30): hunt: the 13:22 blocker (shared name in a printed command) was written after the a51f3 done line and counted to the 168c318 reading; it is corrected in 168c318ea, which that reading covered with 0 findings. The older quoting in TrustCommand is BKXBXJ.
- **2026-12-30 13:58 · Sascha** — waiting: closing bug hunt since 13:58
- **2026-12-30 14:02 · Sascha** — bughunt: change: internal/cli/people.go:373 - class: a hint for a line this computer does not know by name offers only the computer-wide command, not '--here'; also the 'left' lines at people.go:386 through tellName() (people.go:332, older text); example: the line is named by a board-only name, 'people distrust <fp>' says 'jaira whoami --set <name>', which changes the name of this computer for every board, while unheldText (core/inbox/trust.go:464) offers '--here' for one board; read. Edge, not a blocker.
- **2026-12-30 14:02 · Sascha** — bughunt: pre-existing: core/inbox/trust.go:228 with core/inbox/box.go:575 - class: a run under JAIRA_USER treats the person's own line as somebody else's: a key this clone has not recorded counts there as first seen, and the person's new_key notice is taken out of the inbox (the change keeps only the own_line notice from that); example: line 'ada' carries a stranger's key, the person's fetch shows new_key, an agent's fetch in the same clone empties it; ran: scratch test in core/inbox on HEAD and on e2a94686b (before the ticket), inbox empty after the agent's receive both times. That the agent's next send then encrypts to that key is read, not run.
- **2026-12-30 14:03 · Sascha** — hunt report: 2 findings as bughunt notes on JK3WXB (1 change, not a blocker; 1 pre-existing) | read whole: core/inbox/{trust,answering,archive,box}.go, core/identity/{identity,name}.go, internal/cli/{name,people,workers_remote}.go, edges_test.go, release note; only as diff: the other changed test files, ownline_test.go, docs/COMMANDS.md | not checked: the test suite was not run (only scratch probes), no real two-computer remote run
- **2026-12-30 14:03 · Sascha** — bughunt: done at 168c318ea - closing hunt, 2 findings (1 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/identity/identity.go core/identity/name.go core/inbox/answering.go core/inbox/archive.go core/inbox/box.go core/inbox/edges_test.go core/inbox/ownline_test.go core/inbox/trust.go core/release/notes/JK3WXB.md docs/COMMANDS.md internal/cli/msg_test.go internal/cli/name.go internal/cli/name_test.go internal/cli/people.go internal/cli/web_messages_test.go internal/cli/workers_remote.go internal/cli/workers_remote_test.go
- **2026-12-30 14:03 · Sascha** — testing: note: edge: internal/cli/people.go (distrust, not_own hints) - the hint offers 'whoami --set' only, not '--here' for one board
- **2026-12-30 14:03 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:03 · Sascha** — waiting: fresh review agent (run-lane) since 14:03
- **2026-12-30 14:24 · Sascha** — review: done at 168c318ea
- **2026-12-30 14:24 · Sascha** — review: fix-now: (1) workers_remote.go worker allow own-key advice names the wrong computer; (2) people.go distrust/tellName hints add 'whoami --here'; (3) release note line for the computer name in the trust and worker allow lists. Text only, see review gaps.
- **2026-12-30 14:24 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:24 · Sascha** — set stop-after-fix=true: round closes the three fix-now notes only, under 50 lines, no lock or parser
- **2026-12-30 14:26 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:26 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:26 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:26 · Sascha** — waiting: second review agent since 14:26
- **2026-12-30 14:27 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:47 · Sascha** — review: done at 3d736477a
- **2026-12-30 14:47 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:48 · Sascha** — report: ten people/answer fixes on feat/jk3wxb (5 commits area d8df6a30b..3d736477a), pushed to origin, no PR | signoff, context unknown | open: whole suite not run yet; 1 note edge (unalias of the jaira name), BKXBXJ (PowerShell quoting), keysOf under JAIRA_USER (older, no ticket); acceptance by a person
- **2026-12-30 14:48 · Sascha** — report: ten people/answer fixes on feat/jk3wxb (4 commits d8df6a30b..3d736477a), pushed to origin, no PR | signoff, context 259k of 1000k, cache warm 60 min | open: whole suite not run; 1 edge note (unalias of the jaira name), BKXBXJ (PowerShell quoting), keysOf under JAIRA_USER (older, no ticket); acceptance by a person or the teamlead's mandate
- **2026-12-30 14:48 · Sascha** — accepted by the teamlead, the person was away
