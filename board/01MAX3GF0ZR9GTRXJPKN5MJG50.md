---
id: 01MAX3GF0ZR9GTRXJPKN5MJG50
title: Board und Lane-Stufe waehlen neben dem Modell auch den Anbieter
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Wo man ein Modell wählt, wählt man auch den Anbieter, als Person oder als Agent über die CLI."
context: |-
  `.jaira/models` kennt nur Modell und Stufe. Ein Agent kann die Datei heute nur von Hand ändern.
  - Berk am 28.12.2026: Ueberall, wo man ein Modell waehlt, soll man auch den Anbieter waehlen koennen, auch pro parallelem Agenten und durch die Agenten-Session.
  - Bauweg im Bericht: ein Anbieter ist ein Eintrag auf dem Rechner (Tool, Modelle, Name des Schluessels). jaira startet das Tool und ruft selbst keine KI-API. Zuerst 'antworten' (Tool liest nur, jaira schreibt), spaeter 'arbeiten'.
  - Berk hat den Bauweg noch NICHT bestaetigt. Vor dem Bau seine Antwort abwarten.
  - Einzelheiten, Befehle je Tool und Quellen: ~/jaira-reports/jaira/2026-12-28/providers.md, Abschnitt "Ticket 3". Die Aufrufe fremder Tools stammen aus deren Doku und liefen hier noch nie.
definition-of-done: "`strong <modell> [stufe] on <anbieter>` wird gelesen, auch in `settings.json`. Zeilen ohne `on` verhalten sich wie vorher. Test."
tags:
  - lanes
blocked-by:
  - 01MAX3GCY40XZ0XNPWEDHD3J93
related: []
follows: 01M8P4BKHPQAX67KMHAV6VXHQ2
commits: []
created-at: 2026-12-28T01:16:17Z
updated-at: 2026-12-28T01:16:17Z
---

# Board und Lane-Stufe waehlen neben dem Modell auch den Anbieter

## Definition of Done

- [ ] `strong <modell> [stufe] on <anbieter>` wird gelesen, auch in `settings.json`. Zeilen ohne `on` verhalten sich wie vorher. Test.
- [ ] `jaira models set <art> <modell> [stufe] --on <anbieter>` schreibt sie, `--machine` für den Rechner.
- [ ] `show --for-lane` und `roles list` nennen den Anbieter in Text und JSON.
- [ ] Fehlt der Anbieter hier, verweigern `ask` und `spawn.sh` den Start. Kein Claude als Ersatz. Test.
- [ ] jaira-worker und jaira-role-lane rufen `jaira ask`, wenn die Lane einen anderen Anbieter nennt.
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

