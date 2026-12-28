---
id: 01MAX3GRBC019AW7J7XF2R58ZB
title: Schlüssel in ~/.jaira/secrets.json
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Wer keine Umgebungsvariablen pflegen will, hinterlegt den Schlüssel einmal bei jaira."
context: |-
  Unter Windows und in Herdr-Tabs kommen Umgebungsvariablen oft nicht an.
  - Berk am 28.12.2026: Ueberall, wo man ein Modell waehlt, soll man auch den Anbieter waehlen koennen, auch pro parallelem Agenten und durch die Agenten-Session.
  - Bauweg im Bericht: ein Anbieter ist ein Eintrag auf dem Rechner (Tool, Modelle, Name des Schluessels). jaira startet das Tool und ruft selbst keine KI-API. Zuerst 'antworten' (Tool liest nur, jaira schreibt), spaeter 'arbeiten'.
  - Berk hat den Bauweg noch NICHT bestaetigt. Vor dem Bau seine Antwort abwarten.
  - Einzelheiten, Befehle je Tool und Quellen: ~/jaira-reports/jaira/2026-12-28/providers.md, Abschnitt "Ticket 7". Die Aufrufe fremder Tools stammen aus deren Doku und liefen hier noch nie.
  - 3Q92JY legt dieselbe Datei fuer Jira-Tokens an und bekommt die Web-Seite dafuer. Rechte (0600) und Anzeige von dort uebernehmen, keine zweite Datei erfinden.
definition-of-done: "`jaira provider key <name>` liest verdeckt vom Terminal, nie als Argument."
tags:
  - cli
blocked-by:
  - 01MAX3GCY40XZ0XNPWEDHD3J93
related:
  - 01M6H73DR7R7BTZXV2AA3Q92JY
follows: 01M8P4BKHPQAX67KMHAV6VXHQ2
commits: []
created-at: 2026-12-28T01:16:26Z
updated-at: 2026-12-28T01:16:26Z
---

# Schlüssel in ~/.jaira/secrets.json

## Definition of Done

- [ ] `jaira provider key <name>` liest verdeckt vom Terminal, nie als Argument.
- [ ] `auth: secret:<name>` gibt den Wert nur an den gestarteten Prozess.
- [ ] `note`, `set` und `move` verweigern Text, der einen gespeicherten Schlüssel enthält. Test.
- [ ] Alles aus 3Q92JY zu Rechten und Anzeige gilt weiter.

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

