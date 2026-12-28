---
id: 01MAX3GH7WNTKB7DJV4V3CZR4M
title: Vertrauliche Tickets laufen nur auf lokalen Modellen
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: Ein als lokal markiertes Ticket geht an kein Modell außerhalb des eigenen Netzes.
context: |-
  Ollama leitet `:cloud`-Modelle über `localhost` nach außen. Und die fahrende Claude-Session liest das Ticket mit.
  - Berk am 28.12.2026: Ueberall, wo man ein Modell waehlt, soll man auch den Anbieter waehlen koennen, auch pro parallelem Agenten und durch die Agenten-Session.
  - Bauweg im Bericht: ein Anbieter ist ein Eintrag auf dem Rechner (Tool, Modelle, Name des Schluessels). jaira startet das Tool und ruft selbst keine KI-API. Zuerst 'antworten' (Tool liest nur, jaira schreibt), spaeter 'arbeiten'.
  - Berk hat den Bauweg noch NICHT bestaetigt. Vor dem Bau seine Antwort abwarten.
  - Einzelheiten, Befehle je Tool und Quellen: ~/jaira-reports/jaira/2026-12-28/providers.md, Abschnitt "Ticket 4". Die Aufrufe fremder Tools stammen aus deren Doku und liefen hier noch nie.
definition-of-done: "`jaira set <id> data=local` und eine Board-Datei mit derselben Wirkung."
tags:
  - cli
blocked-by:
  - 01MAX3GF0ZR9GTRXJPKN5MJG50
related: []
follows: 01M8P4BKHPQAX67KMHAV6VXHQ2
commits: []
created-at: 2026-12-28T01:16:19Z
updated-at: 2026-12-28T01:16:19Z
---

# Vertrauliche Tickets laufen nur auf lokalen Modellen

## Definition of Done

- [ ] `jaira set <id> data=local` und eine Board-Datei mit derselben Wirkung.
- [ ] `ask`, `spawn.sh` und `worker start` verweigern jeden Anbieter ohne `local: true`. Ein Test je Weg.
- [ ] `:cloud` und `-cloud` werden auch bei `localhost` abgelehnt. Test.
- [ ] `show` und `show --for-lane` geben einem Agenten ohne lokalen Anbieter nur Titel und Grund. Test.
- [ ] Ein Agent kann die Markierung nicht entfernen. Test.
- [ ] Die Doku sagt klar, wovor das nicht schützt (Abschnitt 7).
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

