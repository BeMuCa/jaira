---
id: 01MAY9FFTE3N2BF49QGX5KQQRJ
title: "Warteschlange: leichte Befehle gehoeren nicht hinein, und langes Warten faellt auf"
status: backlog
ready: true
creator: alex
assignee: alex
goal: Ein Befehl von Sekunden wartet nicht hinter Laeufen von Minuten.
context: "Rueckmeldung eines anderen Teamleads vom 2026-12-28. Ob ein Befehl schwer oder leicht ist, raet heute der Worker. Ein Formatierer wartete einmal rund 50 Minuten als Art 'build' in 'jaira queue'."
definition-of-done: "Die Worker- und Tester-Rolle nennen, was nicht in die Schlange gehoert (z.B. Formatierer, Linter einer Datei, einzelne schnelle Tests)"
tags:
  - roles
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T12:19:51Z
updated-at: 2026-12-28T15:56:50Z
updated-by: alex
---

# Warteschlange: leichte Befehle gehoeren nicht hinein, und langes Warten faellt auf

## Definition of Done

- [ ] Die Worker- und Tester-Rolle nennen, was nicht in die Schlange gehoert (z.B. Formatierer, Linter einer Datei, einzelne schnelle Tests)
- [ ] 'jaira queue run' warnt, wenn ein Befehl viel laenger wartet, als er nach frueheren Laeufen dauert, und nennt den Weg ohne Schlange; Test
- [ ] docs/COMMANDS.md und core/release/notes/<ID>.md
- [ ] Ein grosser Lauf verhungert nicht: wartet er laenger als eine feste Zeit, starten keine kleinen Laeufe mehr vor ihm, bis er dran ist; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 15:56 · alex** — Gesehen am 2026-12-28 bei E38458: zwei Laeufe der Art 'cockpit' (mit 3 Kernen geplant) warteten seit 15:17 ueber 38 Minuten, waehrend mehrere kleine Go-Laeufe danach starteten.
