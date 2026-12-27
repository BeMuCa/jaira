---
id: 01MASR24BCNJ27KF7T45BARPBZ
title: Ein leeres Feld mit Kommentar im Ticketkopf laesst sich nicht setzen
status: backlog
ready: false
creator: Sascha
goal: "Ein Feld ohne Wert, hinter dem ein Kommentar steht, laesst sich setzen wie jedes andere."
context: |-
  Steht im Kopf 'goal: # warum', bricht 'jaira set <id> goal=neu' mit 'not valid YAML' ab (exit 1). Die Datei bleibt unveraendert.
  Ursache: SetScalar in core/ticket/frontmatter.go setzt den Wert ohne Leerzeichen ein und baut 'goal:neu # warum'.
  Nur von Hand geschriebene Zeilen sind betroffen. War schon vor N74NRT so, dort bei der Fehlersuche gefunden. A1TDTY betrifft dieselbe Funktion (Leerzeichen hinter einem Wert); beide am besten zusammen.
definition-of-done: "SetScalar und SetRaw setzen ein Feld ohne Wert, mit und ohne Kommentar und Leerzeichen dahinter; der Kommentar bleibt; ein Test ueber diese Faelle"
tags:
  - cli
blocked-by: []
related: []
follows: 01MASKQKXFVKSH72Z4XPN74NRT
commits: []
created-at: 2026-12-26T17:58:29Z
updated-at: 2026-12-26T17:58:29Z
---

# Ein leeres Feld mit Kommentar im Ticketkopf laesst sich nicht setzen

## Definition of Done

- [ ] SetScalar und SetRaw setzen ein Feld ohne Wert, mit und ohne Kommentar und Leerzeichen dahinter; der Kommentar bleibt; ein Test ueber diese Faelle
- [ ] Release-Notiz unter core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

