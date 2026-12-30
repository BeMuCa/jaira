---
id: 01MAX3GWRCA15WGTCW8WXX3ZN7
title: "Schreibende Lanes ohne Herdr, auch unter Windows"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Ein Agent mit einem anderen KI-Tool als Claude Code (z. B. Codex oder OpenCode) kann ein Ticket im Hintergrund bearbeiten und Code schreiben, ohne dass das Terminal-Programm Herdr installiert ist, auch unter Windows."
context: |-
  Ohne Herdr gibt es heute nur Claude Code im Hintergrund.
  - Berk am 28.12.2026: Ueberall, wo man ein Modell waehlt, soll man auch den Anbieter waehlen koennen, auch pro parallelem Agenten und durch die Agenten-Session.
  - Bauweg im Bericht: ein Anbieter ist ein Eintrag auf dem Rechner (Tool, Modelle, Name des Schluessels). jaira startet das Tool und ruft selbst keine KI-API. Zuerst 'antworten' (Tool liest nur, jaira schreibt), spaeter 'arbeiten'.
  - Berk hat den Bauweg noch NICHT bestaetigt. Vor dem Bau seine Antwort abwarten.
  - Einzelheiten, Befehle je Tool und Quellen: ~/jaira-reports/jaira/2026-12-28/providers.md, Abschnitt "Ticket 9". Die Aufrufe fremder Tools stammen aus deren Doku und liefen hier noch nie.
definition-of-done: "Die Session-ID des Tools steht im Worker-Eintrag, `jaira worker ls, logs, stop` gehen damit."
tags:
  - cli
blocked-by:
  - 01MAX3GTJ0SYJB6EAA3A30AY39
related: []
follows: 01M8P4BKHPQAX67KMHAV6VXHQ2
commits: []
created-at: 2026-12-28T01:16:31Z
updated-at: 2026-12-30T00:54:32Z
updated-by: Berk
---

# Schreibende Lanes ohne Herdr, auch unter Windows

## Definition of Done

- [ ] Die Session-ID des Tools steht im Worker-Eintrag, `jaira worker ls, logs, stop` gehen damit.
- [ ] Nach einer Antwort auf dem Ticket geht es mit `resume <ID>` weiter.
- [ ] Ein Lauf unter nativem Windows ist belegt.
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

