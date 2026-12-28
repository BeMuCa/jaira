---
id: 01MAX3GKJPDW8VMKN29T8RDZBQ
title: "Mehrere Agenten einer Lane, jeder mit eigenem Modell und Anbieter"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "critique läuft zum Beispiel gleichzeitig auf Codex, Claude und lokal."
context: |-
  `agents: 3` startet heute dreimal dasselbe Modell. Der Nutzen liegt aber darin, dass verschiedene Hersteller verschiedene Fehler sehen.
  - Berk am 28.12.2026: Ueberall, wo man ein Modell waehlt, soll man auch den Anbieter waehlen koennen, auch pro parallelem Agenten und durch die Agenten-Session.
  - Bauweg im Bericht: ein Anbieter ist ein Eintrag auf dem Rechner (Tool, Modelle, Name des Schluessels). jaira startet das Tool und ruft selbst keine KI-API. Zuerst 'antworten' (Tool liest nur, jaira schreibt), spaeter 'arbeiten'.
  - Berk hat den Bauweg noch NICHT bestaetigt. Vor dem Bau seine Antwort abwarten.
  - Einzelheiten, Befehle je Tool und Quellen: ~/jaira-reports/jaira/2026-12-28/providers.md, Abschnitt "Ticket 5". Die Aufrufe fremder Tools stammen aus deren Doku und liefen hier noch nie.
definition-of-done: "`runs-on` wird gelesen. Passt die Länge nicht zu `agents`, nennt die Meldung Datei und Schlüssel. Test."
tags:
  - lanes
blocked-by:
  - 01MAX3GF0ZR9GTRXJPKN5MJG50
  - 01MAX3GH7WNTKB7DJV4V3CZR4M
related: []
follows: 01M8P4BKHPQAX67KMHAV6VXHQ2
commits: []
created-at: 2026-12-28T01:16:21Z
updated-at: 2026-12-28T01:16:21Z
---

# Mehrere Agenten einer Lane, jeder mit eigenem Modell und Anbieter

## Definition of Done

- [ ] `runs-on` wird gelesen. Passt die Länge nicht zu `agents`, nennt die Meldung Datei und Schlüssel. Test.
- [ ] `jaira ask <id> <lane>` ohne `--on` startet alle Einträge, höchstens 4 gleichzeitig, und gibt jede Antwort einzeln aus.
- [ ] Fällt einer aus, bleiben die anderen Antworten. Der Ausfall steht am Ticket.
- [ ] Bei `data: local` wird ein gemischter Satz ganz verweigert.
- [ ] jaira-worker beschreibt das Zusammenführen: jeden Befund am Code prüfen, ein Urteil.
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

