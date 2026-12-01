---
id: 01M8MV5SR4B8V8E1K47AZQEY79
title: "jaira fetch braucht 3 s CPU, auch wenn nichts Neues da ist; git fetch derselben Refs braucht 0,08 s"
status: backlog
ready: true
creator: Berk
goal: "Ein Fetch ohne Neuigkeiten kostet kaum mehr als der git-Aufruf selbst, damit Board und Chat die Refs oft (z.B. alle 30 s) holen koennen."
context: |-
  Gemessen 30.11 auf dem jaira-Repo (254 Refs unter refs/jaira, WSL2, 8 Kerne), je 3 Laeufe:
  - jaira fetch: 3,2 s Wandzeit, 2,1 s user + 1,2 s sys, 21 MB RSS
  - git fetch -q origin '+refs/jaira/*:...': 0,38 s Wandzeit, 0,08 s CPU
  - git ls-remote origin 'refs/jaira/*': 0,37 s, 0,03 s CPU
  Der Unterschied liegt also in jaira nach dem Netzwerk (vermutlich viele git-Unterprozesse oder ein Neu-Dekodieren aller Tickets; nicht untersucht).
  Anlass: berkc will die Refs oefter holen, damit der Chat (WQNRQN/VX6N7V) schneller ankommt; Board-Default ist 10 min (core/refsync/schedule.go DefaultFetchEvery, Einstellung fetch-every).
  Idee: erst ls-remote, nur bei geaenderten Hashes richtig fetchen und nur die geaenderten Refs verarbeiten.
definition-of-done: "Ein Profil (pprof oder strace -c) nennt, wofuer die 3 s draufgehen; Ergebnis als Note"
tags:
  - cli
  - concurrency
blocked-by: []
related: []
commits: []
created-at: 2026-11-29T23:45:20Z
updated-at: 2026-11-30T23:12:12Z
assignee: Berk
updated-by: Berk
---

# jaira fetch braucht 3 s CPU, auch wenn nichts Neues da ist; git fetch derselben Refs braucht 0,08 s

## Definition of Done

- [ ] Ein Profil (pprof oder strace -c) nennt, wofuer die 3 s draufgehen; Ergebnis als Note
- [ ] jaira fetch ohne neue Refs braucht hoechstens 0,5 s CPU auf demselben Repo (gemessen mit /usr/bin/time, Wert in der Note)
- [ ] Ein Fetch mit neuen Refs liefert weiter dieselben Ankuenfte (bestehende refsync-Tests gruen)
- [ ] Board und Chat pollen per ls-remote alle 30 s (einstellbar); ohne Aenderung kostet das hoechstens 0,1 % eines Kerns, gemessen ueber 10 Minuten

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 23:12 · Berk** — Entscheidung berkc 01.12: Budget hoechstens 0,1 % CPU (ein Kern) fuer das Pollen; mehr Arbeit nur, wenn sich etwas geaendert hat. Rechnung: git ls-remote kostet ~0,03 s CPU -> alle 30 s = 0,1 %; git fetch ~0,08 s -> erst ab 80 s im Budget. Plan: alle 30 s ls-remote auf refs/jaira/*, nur bei geaenderten Hashes gezielt git fetch dieser Refs, und jaira verarbeitet nur die geaenderten Tickets/Nachrichten. 'Alle paar Sekunden' passt nicht ins Budget (5 s = ~0,6 %).
