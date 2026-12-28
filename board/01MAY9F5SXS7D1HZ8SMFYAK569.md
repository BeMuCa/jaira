---
id: 01MAY9F5SXS7D1HZ8SMFYAK569
title: "Ein gruener Lauf gilt fuer seinen Commit: 'jaira queue run' schreibt ihn auf, der Naechste verlaesst sich darauf"
status: backlog
ready: true
creator: alex
assignee: alex
goal: Dieselbe Pruefung laeuft auf demselben Stand nur einmal.
context: |-
  Rueckmeldung eines anderen Teamleads vom 2026-12-28, auf Alex' Frage, was an jaira besser werden soll.
  Worker, Lane-Agenten und der Teamlead vor dem Landen fahren dieselben Pruefungen auf demselben Commit mehrmals; jeder Bau wartet dabei in der Schlange.
  Ein Agent, der 'gruen' nur schreibt, reicht als Beleg nicht: der Lauf selbst muss es festhalten.
definition-of-done: "'jaira queue run' haelt nach einem Lauf Befehl, Commit, Exitcode, Zeit und Rechner fest; bei ungespeicherten Aenderungen im Arbeitsbaum gilt der Eintrag nicht; Test"
tags:
  - gates
  - roles
blocked-by: []
related:
  - 01MAY96P52Z13MG9ZBH18TC0RA
commits: []
created-at: 2026-12-28T12:19:40Z
updated-at: 2026-12-28T12:19:40Z
---

# Ein gruener Lauf gilt fuer seinen Commit: 'jaira queue run' schreibt ihn auf, der Naechste verlaesst sich darauf

## Definition of Done

- [ ] 'jaira queue run' haelt nach einem Lauf Befehl, Commit, Exitcode, Zeit und Rechner fest; bei ungespeicherten Aenderungen im Arbeitsbaum gilt der Eintrag nicht; Test
- [ ] Laeuft derselbe Befehl auf demselben Commit noch einmal, sagt jaira, dass er schon gruen war, und startet ihn nicht; ein Schalter erzwingt ihn; Test
- [ ] Andere Umgebung (Rechner, Version von Go/Node, Umgebungsvariablen einer Liste) macht den Eintrag ungueltig; ein roter Lauf wird nie uebersprungen; Test
- [ ] Nur der Lauf selbst schreibt den Eintrag, kein Befehl fuer Agenten
- [ ] testing, review, Tester- und Teamlead-Rolle nehmen den Eintrag als Beleg; docs/COMMANDS.md und core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

