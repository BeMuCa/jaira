---
id: 01M9RRXY1J5XZW26QZZZM10VQG
title: Teamlead-Stil-Datei mit dem ersten Stat Schnitt; ohne Datei bleibt der Teamlead genau wie heute
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Ein Nutzer kann den Arbeitsstil des Teamleads per Stil-Datei anpassen, beginnend mit der Ticket-Schnittgroesse, waehrend ohne Datei alles exakt wie heute bleibt."
context: |-
  Was heute fehlt: Der Teamlead arbeitet fuer alle gleich. Manche wollen kleinste Tickets (kleine PRs), andere buendeln.
  Ausloeser: Berks Idee 13.12.2026, Teamlead-Einstellungen wie ein Rollenspiel-Charakter mit Stats; Modi Standard, KI-angepasst, selbst gewaehlt. Ein Brainstorm (Fable) dazu; Berk 13.12.: gefaellt mir.
  Feste Vorgabe von Berk: Das heutige Verhalten ist der Standard und bleibt unveraendert.
  Erster Schnitt (Brainstorm-Empfehlung):
  - Stil-Datei: .jaira/teamlead.md (Board) und ~/.jaira/teamlead.md (Rechner), Muster wie .jaira/summary.md.
  - Genau ein neuer Absatz in core/role/builtin/jaira-teamlead/SKILL.md: keine Datei -> nichts aendert sich; sonst gilt die Datei.
  - Beispiel-Karte teamlead.example.md mit genau einem Stat: Schnitt (klein / wie heute / gebuendelt). 'wie heute' hat keinen Satz, es ist das Fehlen einer Zeile.
  - Stufen statt Zahlen 1-5 (ein Modell trennt 2 und 3 nicht verlaesslich).
  Nicht in diesem Ticket: weitere Stats (Parallel, Bericht, Rueckblick, Selbststart), 'Merken?' nach einer Korrektur, Stats im TUI-Einstellungsbildschirm, Lernen aus Claude-Transkripten (Privatsphaere, 4.6 GB, nur Claude Code: nicht bauen), Prompt aus Bausteinen (nicht bauen).
  Offene Frage, vor dem Bau zu klaeren: HJF0QC (Teamlead teilt zu grosse Tickets) - wird das der neue Standard oder nur die Stufe 'klein' dieses Stats? Mit Berks Vorgabe 'Standard bleibt' waere es die Stufe 'klein'.
definition-of-done: Ohne Stil-Datei ist das Teamlead-SKILL.md abzueglich des markierten Stil-Absatzes byte-gleich zur zuletzt ausgelieferten Fassung; Test in core/role
tags:
  - lanes
blocked-by: []
related:
  - 01M9DDWGDKQY7FSEXYAFHJF0QC
commits: []
created-at: 2026-12-13T22:38:44Z
updated-at: 2026-12-13T22:38:44Z
---

# Teamlead-Stil-Datei mit dem ersten Stat Schnitt; ohne Datei bleibt der Teamlead genau wie heute

## Definition of Done

- [ ] Ohne Stil-Datei ist das Teamlead-SKILL.md abzueglich des markierten Stil-Absatzes byte-gleich zur zuletzt ausgelieferten Fassung; Test in core/role
- [ ] Eine Stil-Datei in .jaira/teamlead.md oder ~/.jaira/teamlead.md wird vom Teamlead gelesen; Board-Datei geht vor Rechner-Datei
- [ ] teamlead.example.md beschreibt den Stat Schnitt mit drei Stufen, 'wie heute' ohne eigenen Satz; Test
- [ ] Release-Notiz in core/release/notes/<HANDLE>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

