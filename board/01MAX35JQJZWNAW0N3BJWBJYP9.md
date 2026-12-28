---
id: 01MAX35JQJZWNAW0N3BJWBJYP9
title: "Lanes-Seite: der Prompt nutzt die ganze Breite und laesst sich mit enter ganz lesen"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Auf der Lanes-Seite in den Settings liest man den ganzen Prompt einer Lane, ohne dass rechts die halbe Seite leer bleibt."
context: |-
  Heute endet der Prompt auf der Lanes-Seite nach etwa 80 Zeichen, rechts bleibt fast die Haelfte leer, und unten steht nur '+140 more line(s)'.
  - Berk am 28.12.2026 mit Screenshot: enter auf der Lane hilft nicht, die restlichen Zeilen sind nicht lesbar.
  - Das Scrollen ist schon gebaut (2B4KC9, Branch feat/2b4kc9, Pfeile und bild auf/ab), aber der Code ist NICHT auf master. Nur das Ticket ist dort abgelegt. internal/tui/lanes.go auf master schneidet weiter ab. Diesen Branch zuerst mergen, nicht neu bauen.
  - Grund fuer den leeren Rand: die Prompt-Dateien sind im Markdown bei etwa 80 Zeichen hart umgebrochen, und die Seite uebernimmt diese Umbrueche.
  - Vorschlag: ab etwa 150 Spalten zwei Textspalten nebeneinander. Zeilen ueber die volle Breite waeren schwer zu lesen.
definition-of-done: Der Code von 2B4KC9 (Scrollen der Vorschau) ist auf master
tags:
  - tui
blocked-by: []
related: []
follows: 01M58G28438KJJD3YDGM2B4KC9
commits: []
created-at: 2026-12-28T01:10:20Z
updated-at: 2026-12-28T01:10:20Z
---

# Lanes-Seite: der Prompt nutzt die ganze Breite und laesst sich mit enter ganz lesen

## Definition of Done

- [ ] Der Code von 2B4KC9 (Scrollen der Vorschau) ist auf master
- [ ] Bei 158x42 ist der Bereich unter den Lanes ueber die ganze Breite genutzt; bei 80 Spalten bleibt es eine Spalte; Test
- [ ] enter auf einer Lane oeffnet den Prompt ueber die ganze Seite, scrollbar bis zur letzten Zeile, esc zurueck; Test mit einem Prompt laenger als der Bildschirm
- [ ] seen by a person: die Implementing-Lane bei 158x42
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

