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
updated-at: 2026-12-30T13:06:24Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T12:36:27Z"
claimed-by: NVV6MG-2792299
claimed-at: 2026-12-30T12:36:44Z
executed-by: sonnet-5-6 medium
---

# Sammel: Personenliste und Antworten

## Definition of Done

- [ ] [B0PEF7] Der Hinweis own_line bleibt stehen, wenn ein Agent mit JAIRA_USER im selben Klon die Post holt; Test
- [ ] [B0PEF7] Auf einer Zeile mit dem Schluessel dieses Computers warten weitere Schluessel auch dann auf eine Bestaetigung, wenn die Zeile anders heisst als hier bekannt; Test
- [ ] [B0PEF7] Lehnt 'people trust --own' oder 'people distrust' ab, nennt die Antwort den Befehl, der hilft; Test je Fall
- [ ] [B0PEF7] 'people distrust' nennt die Schluessel, die ueber den zurueckgenommenen dazukamen, und sagt, wo einer neu zu bestaetigen ist; Test
- [ ] [B0PEF7] Ein Name aus 'jaira whoami --here' zaehlt als auf diesem Computer gehalten, wie der aus --set; der Hinweis own_line nennt fuer ein einzelnes Board --here; Test
- [ ] [Y1ZRXJ] trust --own mit dem eigenen Schluessel aendert nichts, sagt 'das ist der Schluessel dieses Computers (<hostname>), gib den Befehl auf dem anderen ein' und endet mit Exit 3; Test
- [ ] [Y1ZRXJ] worker allow mit dem eigenen Schluessel sagt dasselbe; Test
- [ ] [Y1ZRXJ] 'jaira people trust <Name>' und 'jaira worker allow' nennen beim eigenen Schluessel den Namen des Computers; Test
- [ ] [WKXMTD] Nach dem Loeschen der Antwort wird eine zweite Antwort auf denselben Key abgelehnt; Test
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 12:36 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 12:36 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 13:06 · Sascha** — waiting: heavy queue (go vet, then commit) since 13:06
