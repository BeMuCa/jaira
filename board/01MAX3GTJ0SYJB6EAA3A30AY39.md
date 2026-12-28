---
id: 01MAX3GTJ0SYJB6EAA3A30AY39
title: Schreibende Lanes auf Codex oder OpenCode im Herdr-Tab
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "in-progress läuft auf einem anderen Anbieter in einem eigenen, sichtbaren Tab."
context: |-
  `spawn.sh` wartet fest auf Claude. Codex sperrt `.git` und Netz.
  - Berk am 28.12.2026: Ueberall, wo man ein Modell waehlt, soll man auch den Anbieter waehlen koennen, auch pro parallelem Agenten und durch die Agenten-Session.
  - Bauweg im Bericht: ein Anbieter ist ein Eintrag auf dem Rechner (Tool, Modelle, Name des Schluessels). jaira startet das Tool und ruft selbst keine KI-API. Zuerst 'antworten' (Tool liest nur, jaira schreibt), spaeter 'arbeiten'.
  - Berk hat den Bauweg noch NICHT bestaetigt. Vor dem Bau seine Antwort abwarten.
  - Einzelheiten, Befehle je Tool und Quellen: ~/jaira-reports/jaira/2026-12-28/providers.md, Abschnitt "Ticket 8". Die Aufrufe fremder Tools stammen aus deren Doku und liefen hier noch nie.
  - Braucht Q9F9W4: als done abgelegt, aber der Code liegt nur auf dem lokalen Zweig feat/q9f9w4.
definition-of-done: "`spawn.sh` baut Befehl und erwarteten Agentennamen aus dem Anbieter. Für Claude ändert sich nichts, die vorhandenen Tests bleiben grün."
tags:
  - cli
blocked-by:
  - 01MAX3GF0ZR9GTRXJPKN5MJG50
  - 01MAX3GH7WNTKB7DJV4V3CZR4M
related: []
follows: 01M8P4BKHPQAX67KMHAV6VXHQ2
commits: []
created-at: 2026-12-28T01:16:29Z
updated-at: 2026-12-28T01:16:29Z
---

# Schreibende Lanes auf Codex oder OpenCode im Herdr-Tab

## Definition of Done

- [ ] `spawn.sh` baut Befehl und erwarteten Agentennamen aus dem Anbieter. Für Claude ändert sich nichts, die vorhandenen Tests bleiben grün.
- [ ] Der Auftrag nennt den Pfad der SKILL.md statt eines `/`-Befehls.
- [ ] jaira setzt `JAIRA_SESSION_ID`, damit es das Tool als Agenten erkennt. Test.
- [ ] Codex bekommt genau die nötigen Schreibrechte (Git-Verzeichnis, `~/.jaira`, Netz), nicht `danger-full-access`. Ein echter Lauf mit Commit und Ref steht als Beleg am Ticket.
- [ ] Fragen landen auf dem Ticket, ein Freigabe-Dialog wird gemeldet und nie beantwortet.
- [ ] Release-Notiz unter core/release/notes/

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

