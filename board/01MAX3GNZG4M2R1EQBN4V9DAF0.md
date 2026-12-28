---
id: 01MAX3GNZG4M2R1EQBN4V9DAF0
title: Settings-Seite „Providers“ und Anbieter in jeder Modell-Auswahl
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Eine Person legt Anbieter an und wählt sie, ohne eine Datei zu öffnen."
context: |-
  Die Modell-Zeilen in S springen heute nur durch opus, sonnet und haiku.
  - Berk am 28.12.2026: Ueberall, wo man ein Modell waehlt, soll man auch den Anbieter waehlen koennen, auch pro parallelem Agenten und durch die Agenten-Session.
  - Bauweg im Bericht: ein Anbieter ist ein Eintrag auf dem Rechner (Tool, Modelle, Name des Schluessels). jaira startet das Tool und ruft selbst keine KI-API. Zuerst 'antworten' (Tool liest nur, jaira schreibt), spaeter 'arbeiten'.
  - Berk hat den Bauweg noch NICHT bestaetigt. Vor dem Bau seine Antwort abwarten.
  - Einzelheiten, Befehle je Tool und Quellen: ~/jaira-reports/jaira/2026-12-28/providers.md, Abschnitt "Ticket 6". Die Aufrufe fremder Tools stammen aus deren Doku und liefen hier noch nie.
  - Der Graph-Teil baut auf JV6Q8C auf. Beide speichern ein Modell je Lane und muessen dafuer denselben Schluessel (runs-on) nehmen.
definition-of-done: "Liste mit Version, Login-Stand und „nur lokal“. Tasten für neu, test und löschen. Test bei 80×24."
tags:
  - tui
blocked-by:
  - 01MAX3GF0ZR9GTRXJPKN5MJG50
  - 01MAX3GKJPDW8VMKN29T8RDZBQ
  - 01M9WPNK7AFFJ021WMNCJV6Q8C
related: []
follows: 01M8P4BKHPQAX67KMHAV6VXHQ2
commits: []
created-at: 2026-12-28T01:16:24Z
updated-at: 2026-12-28T01:16:24Z
---

# Settings-Seite „Providers“ und Anbieter in jeder Modell-Auswahl

## Definition of Done

- [ ] Liste mit Version, Login-Stand und „nur lokal“. Tasten für neu, test und löschen. Test bei 80×24.
- [ ] Die vier Modell-Zeilen wählen erst Anbieter, dann Modell, dann Stufe.
- [ ] Im Graph lässt sich der Anbieter je Lane und je Agent wählen und landet in `runs-on`.
- [ ] Kein Schlüssel ist je auf dem Bildschirm, nur „gesetzt“ oder „fehlt“.
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

