---
id: 01MAZ0W76FQQP7KTD9BZY1ZRXJ
title: "'jaira people trust --own' mit dem Schluessel dieses Computers sagt 'counts now' statt 'das ist dieser Computer'"
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer den Befehl auf dem falschen Computer eingibt, erfaehrt es sofort."
context: |-
  Alex wollte am 2026-12-28 seinen zweiten Computer einrichten und hatte zwei Terminals offen, eines davon auf dem Server.
  Auf dem Computer, dem der Schluessel selbst gehoert, meldet 'jaira people trust --own <Name> <Fingerabdruck>' Erfolg: 'Confirming key ... as ANOTHER COMPUTER OF YOUR OWN', '... counts now'. Nachgestellt mit 0.8.5.
  Der naechste Befehl 'jaira worker allow <Fingerabdruck>' sagt dann 'no confirmed computer of yours has that name or fingerprint' und raet wieder zu trust --own: ein Kreis.
  Stelle: Confirm in core/inbox/trust.go; ErrThisComputer gibt es dort schon, aber nur ohne --own.
definition-of-done: "trust --own mit dem eigenen Schluessel aendert nichts, sagt 'das ist der Schluessel dieses Computers (<hostname>), gib den Befehl auf dem anderen ein' und endet mit Exit 3; Test"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T19:08:45Z
updated-at: 2026-12-28T19:08:45Z
---

# 'jaira people trust --own' mit dem Schluessel dieses Computers sagt 'counts now' statt 'das ist dieser Computer'

## Definition of Done

- [ ] trust --own mit dem eigenen Schluessel aendert nichts, sagt 'das ist der Schluessel dieses Computers (<hostname>), gib den Befehl auf dem anderen ein' und endet mit Exit 3; Test
- [ ] worker allow mit dem eigenen Schluessel sagt dasselbe; Test
- [ ] 'jaira people trust <Name>' und 'jaira worker allow' nennen beim eigenen Schluessel den Namen des Computers; Test
- [ ] docs/COMMANDS.md, core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

