---
id: 01MAX35E4D7WT1JRSD9G8NH49S
title: "Der Projektname steht einmal fest im Repo, statt aus dem Ordnernamen geraten zu werden"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Jede Session, jeder Agent und jeder Worktree eines Repos nennt das Projekt gleich, damit Ergebnisse immer unter ~/jaira-reports/<projekt>/<datum>/ landen."
context: |-
  Heute gibt es keinen festen Projektnamen. jaira nimmt den Ordnernamen des Checkouts.
  - Jeder Worktree heisst anders (fix-T00F1K, jAIra-1z6mry), also gaebe es pro Worktree einen eigenen Berichtsordner.
  - ~/.jaira/projects.json fuehrt Worktrees deshalb als eigene Projekte (z.B. ir-2b4kc9-board neben jAIra).
  - Berk am 28.12.2026: Ergebnisse liegen unter jaira-reports/<projekt>/<datum>/, und der Name soll fest in einer Datei unter .jaira/ stehen.
  - Nicht verwechseln: den festen Namen der Person gibt es schon (jaira whoami, Personenliste auf einem Ref). Hier geht es um das Projekt.
definition-of-done: Der Name steht in einer committeten Datei unter .jaira/; ein Kommando liest und setzt ihn (auch --json); Test
tags:
  - core
blocked-by: []
related: []
follows: 01M5MNX64Z9DZE1KTFZ9SZFTQD
commits: []
created-at: 2026-12-28T01:10:15Z
updated-at: 2026-12-28T01:10:15Z
---

# Der Projektname steht einmal fest im Repo, statt aus dem Ordnernamen geraten zu werden

## Definition of Done

- [ ] Der Name steht in einer committeten Datei unter .jaira/; ein Kommando liest und setzt ihn (auch --json); Test
- [ ] Ohne Datei gilt der Name des Haupt-Checkouts, auch wenn das Kommando in einem Worktree laeuft; Test mit zwei Worktrees
- [ ] Ein Name mit / oder .. wird abgelehnt, weil er zum Ordnernamen wird; Test
- [ ] Die Rollen, die Ergebnisse fuer eine Person ablegen (siehe SZFTQD), nehmen ~/jaira-reports/<projekt>/<datum>/ mit diesem Namen
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

