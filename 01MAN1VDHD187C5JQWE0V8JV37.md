---
id: 01MAN1VDHD187C5JQWE0V8JV37
title: jaira queue run gibt jedem Lauf einen eigenen temporaeren Ordner auf der Platte
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Viele Testlaeufe auf einem Rechner fuellen /tmp nicht mehr, und kein Lauf scheitert, weil ein anderer den Platz verbraucht hat."
context: |-
  Am 2026-12-24 um 21:09 war /tmp auf dem Server voll (tmpfs im RAM, 7,9 GB): Tests aller Sessions und eine Landung brachen mit 'No space left on device' ab, die Ursache sah aus wie ein Fehler im Code.
  Auf dem Server macht es seitdem das Hilfsskript 'heavy' so: je Lauf ein neuer Ordner unter /var/tmp als TMPDIR, am Ende geloescht, auch bei TERM. 'jaira queue run' ersetzt dieses Skript und kann es noch nicht.
  Falle: TMPDIR war dort ueberall schon auf /tmp gesetzt; 'gesetzt gewinnt' allein haette nichts geaendert.
definition-of-done: "jaira queue run setzt TMPDIR (Windows: TMP und TEMP) auf einen neuen Ordner je Lauf ausserhalb eines RAM-Dateisystems; ein eigener Wert ausser dem Standardordner bleibt; Test"
tags:
  - cli
  - concurrency
blocked-by: []
related: []
follows: 01MAM0435MXT5C8GD8KZWCTRBP
commits: []
created-at: 2026-12-24T22:13:23Z
updated-at: 2026-12-24T22:13:23Z
---

# jaira queue run gibt jedem Lauf einen eigenen temporaeren Ordner auf der Platte

## Definition of Done

- [ ] jaira queue run setzt TMPDIR (Windows: TMP und TEMP) auf einen neuen Ordner je Lauf ausserhalb eines RAM-Dateisystems; ein eigener Wert ausser dem Standardordner bleibt; Test
- [ ] Der Ordner ist nach dem Ende weg, auch nach Ctrl-C, TERM und mit schreibgeschuetzten Dateien darin; Reste eines gekillten Laufs raeumt der naechste weg; Test
- [ ] docs/COMMANDS.md und core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

