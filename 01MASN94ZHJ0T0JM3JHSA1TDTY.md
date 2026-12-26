---
id: 01MASN94ZHJ0T0JM3JHSA1TDTY
title: Ein Leerzeichen am Zeilenende im Ticketkopf laesst das naechste Schreiben ein Zeichen stehen
status: backlog
ready: false
creator: Sascha
goal: "Ein Leerzeichen hinter einem Wert im Kopf eines Tickets aendert nichts daran, was das naechste Schreiben ersetzt."
context: |-
  Steht im Kopf 'assignee: al ' (mit Leerzeichen am Ende, ohne Anfuehrungszeichen), schreibt 'jaira set <id> assignee=berk' den Wert 'aberk'. Kein Fehler, der falsche Wert steht im Ticket.
  Ebenso mit Kommentar: 'assignee: al  # c' mit zwei Leerzeichen.
  Ursache: der YAML-Parser goccy/go-yaml meldet die Spalte eines Werts um die Leerzeichen dahinter verschoben; SetScalar und SetRaw in core/ticket/frontmatter.go schneiden an dieser Spalte.
  jaira selbst schreibt solche Zeilen nicht, ein Editor schon. War schon vor N74NRT so; dort beim Testen gefunden (die Zeilenenden sind dort behoben).
definition-of-done: "SetScalar und SetRaw ersetzen den ganzen Wert, auch mit einem oder mehreren Leerzeichen oder Tabs dahinter, mit und ohne Kommentar, mit und ohne Anfuehrungszeichen; ein Test ueber diese Faelle"
tags:
  - cli
blocked-by: []
related: []
follows: 01MASKQKXFVKSH72Z4XPN74NRT
commits: []
created-at: 2026-12-26T17:09:54Z
updated-at: 2026-12-26T17:09:54Z
---

# Ein Leerzeichen am Zeilenende im Ticketkopf laesst das naechste Schreiben ein Zeichen stehen

## Definition of Done

- [ ] SetScalar und SetRaw ersetzen den ganzen Wert, auch mit einem oder mehreren Leerzeichen oder Tabs dahinter, mit und ohne Kommentar, mit und ohne Anfuehrungszeichen; ein Test ueber diese Faelle
- [ ] Release-Notiz unter core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

