---
id: 01MAX3GCY40XZ0XNPWEDHD3J93
title: Anbieter in den Einstellungen anlegen und prüfen (CLI)
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Ein Anbieter wird einmal eingetragen und ist danach überall beim Namen nutzbar, auch ein lokaler."
context: |-
  Nach Ticket 1 ist nur Codex fest eingebaut. Modellnamen mit `/` oder `:` verwirft jaira heute ohne Meldung beim Start.
  - Berk am 28.12.2026: Ueberall, wo man ein Modell waehlt, soll man auch den Anbieter waehlen koennen, auch pro parallelem Agenten und durch die Agenten-Session.
  - Bauweg im Bericht: ein Anbieter ist ein Eintrag auf dem Rechner (Tool, Modelle, Name des Schluessels). jaira startet das Tool und ruft selbst keine KI-API. Zuerst 'antworten' (Tool liest nur, jaira schreibt), spaeter 'arbeiten'.
  - Berk hat den Bauweg noch NICHT bestaetigt. Vor dem Bau seine Antwort abwarten.
  - Einzelheiten, Befehle je Tool und Quellen: ~/jaira-reports/jaira/2026-12-28/providers.md, Abschnitt "Ticket 2". Die Aufrufe fremder Tools stammen aus deren Doku und liefen hier noch nie.
definition-of-done: "`jaira provider ls, add, rm, check`, alle mit `--json`. Arten: codex, claude, opencode, agy, command."
tags:
  - cli
blocked-by:
  - 01M8P4BKHPQAX67KMHAV6VXHQ2
related: []
follows: 01M8P4BKHPQAX67KMHAV6VXHQ2
commits: []
created-at: 2026-12-28T01:16:15Z
updated-at: 2026-12-28T01:16:15Z
---

# Anbieter in den Einstellungen anlegen und prüfen (CLI)

## Definition of Done

- [ ] `jaira provider ls, add, rm, check`, alle mit `--json`. Arten: codex, claude, opencode, agy, command.
- [ ] `openrouter/a/b` und `qwen3:32b` werden angenommen. `;`, Leerzeichen und ein `-` am Anfang werden abgelehnt. Test.
- [ ] `check` ruft kein Modell auf. Test mit Ersatz-Programm.
- [ ] Ein Wert, der wie ein Schlüssel aussieht, wird in `auth` abgelehnt. Erlaubt sind nur `login` und `env:NAME`.
- [ ] Der Schlüssel steht weder in der Befehlszeile noch in Ausgabe oder Fehlertext. Test sucht danach.
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

