---
id: 01MB2W5XW33A1TP6K822JK3WXB
title: "Sammel: Personenliste und Antworten"
status: in-progress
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
commits: []
created-at: 2026-12-30T07:03:38Z
updated-at: 2026-12-30T13:17:38Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T12:36:27Z"
claimed-by: NVV6MG-2792299
claimed-at: 2026-12-30T12:36:44Z
executed-by: sonnet-5-6 medium
outcome-what: "Hints and refusals about own computers' keys corrected; this computer's own key refused by trust --own and worker allow; whoami --here names count as held; distrust names keys the dropped one signed; a deleted answer still answers its question"
outcome-why: "Open edges of FKB2JE, a self-confirm that reported success, and a second answer possible after deleting the first"
outcome-resolves: "all 10 items, a test each; commit d8df6a30b"
review-summary: none
review-gaps: "none: repliedTo replaces the inline map, renameName is the one place that forgets the --here name; nothing orphaned"
test-verdict: "pass: core/inbox, identity, remote, people, wintrap, release and role check green; internal/cli touched tests green"
hunt-verdict: "fail: hint of trust --own names a remedy that cannot work; names unquoted in pasted commands"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
