---
id: 01MB2VJFTKQBVGHW7MFTXVEA6R
title: "Eigener Text in CLAUDE.md und AGENTS.md bleibt stehen, auch wenn er die Marker von jaira zitiert"
status: backlog
ready: false
creator: Berk
goal: "Wer in CLAUDE.md oder AGENTS.md eigene Regeln schreibt und dabei die Marker von jaira erwaehnt, verliert bei 'jaira update' keinen Text."
context: |-
  'jaira update' loescht eigenen Text in CLAUDE.md oder AGENTS.md, wenn darin der Start-Marker des jaira-Blocks woertlich zitiert ist.
  Beispiel: eine Zeile 'jaira schreibt zwischen <!-- jaira:start --> und dem Ende-Marker', darunter eigene Regeln, darunter der echte Block. Nach 'jaira update' (Exit 0) sind die eigenen Regeln weg.
  Ursache: core/agentfile/agentfile.go (Bounds) und removeBlock in core/board/announce.go nehmen die erste Fundstelle des Markers, auch mitten im Satz.
  Dasselbe passiert mit 'jaira update --agent-file claude' an AGENTS.md. Am 30.12.2026 in der Fehlersuche zu 0PME2J auf einem Wegwerf-Board nachgestellt; der Fehler ist aelter als 0PME2J.
definition-of-done: "Ein Marker zaehlt nur, wenn er allein auf seiner Zeile steht; zitiert im Text bleibt alles stehen; Test mit beiden Dateien und beiden Befehlen"
tags:
  - cli
blocked-by: []
related: []
follows: 01MB271RZZA239P2Y1DS0PME2J
commits: []
created-at: 2026-12-30T06:53:01Z
updated-at: 2026-12-30T19:15:01Z
updated-by: Sascha
---

# Eigener Text in CLAUDE.md und AGENTS.md bleibt stehen, auch wenn er die Marker von jaira zitiert

## Definition of Done

- [ ] Ein Marker zaehlt nur, wenn er allein auf seiner Zeile steht; zitiert im Text bleibt alles stehen; Test mit beiden Dateien und beiden Befehlen
- [ ] Bestehende Bloecke werden weiter gefunden und erneuert, auch mit CRLF und mit jaira:local; Test
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 19:15 · Sascha** — bughunt FPR3Z9 (pre-existing, 2026-12-30): core/board/announce.go:732-760 - Start-Marker ohne Ende-Marker (oder Marker im Text darueber zitiert): zweiter 'jaira update' loescht den Text des Nutzers dazwischen (im Wegwerf-Repo nachgestellt). Auch announce.go:627-672 nimmt nur LF an (CRLF: Import bleibt stehen).
