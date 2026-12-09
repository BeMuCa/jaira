---
id: 01M9816FXTEQRH5NQT0DTGZQRJ
title: "Benchmark fuer Lane-Aenderungen: dieselben alten Tickets mit und ohne Aenderung laufen lassen und Kosten pro bestandenem Ticket vergleichen"
status: ideas
ready: true
creator: Berk
assignee: Berk
goal: "Vor jeder Aenderung an den Lanes (z. B. Kritiker und Optimizer pruefen schon den Plan) mit Zahlen sagen koennen, ob sie Tokens oder Zeit spart, ohne die Qualitaet zu senken."
context: |-
  Berk 07.12.: 'Wir brauchen auch so eine Benchmark fuer jaira!' Anlass: Idee, den Plan vor der Umsetzung von critique und optimize pruefen zu lassen, damit nach dem Implementieren weniger umgeschrieben wird.
  Was es schon gibt: docs/LANE-EVAL.md mit dem Workflow .claude/workflows/lane-eval.js. Er laesst dieselben Logbuch-Tickets in zwei Armen laufen (Lane pro Agent gegen ein Worker), n=3, blinder Judge mit X/Y-Tausch, Tokens aus den Transkripten.
  Was LANE-EVAL laut Recherche 07.12. fehlt (Agent-Recherche; Code des Workflows nicht gelesen):
  - kein harter Erfolgsmassstab: die Tests aus dem angenommenen Commit zurueckhalten und auf jedem Ergebnis laufen lassen
  - keine Statistik: gepaarte Differenz pro Ticket mit 95%-Konfidenzintervall statt Siege zaehlen
  - keine Kosten pro geloestem Ticket; fehlgeschlagene Laeufe stecken in den Summen
  - Arme sind fest 'lane-per-agent' gegen 'worker'; fuer einen Lane-Vergleich muss ein Arm eine Lane-Liste nehmen
  - keine Nacharbeits-Zahl: Tokens nach der ersten Umsetzung, Ruecklaeufe nach in-progress
  - pruefen, dass ein Arm die angenommenen Commits nicht in der git-Historie findet
  Empfehlung der Recherche: 20-30 abgelegte Tickets mit Tests, nach Groesse geschichtet; n=3 pro Ticket und Arm (erst Pilot mit 3 Tickets, n=1); Hauptzahl = Kosten pro bestandenem Ticket, daneben Bestehensquote; Judge nur als Zweitmass; Entscheidungsregel vor dem Lauf festlegen.
  Quellen: Anthropic 'Demystifying evals for AI agents' (anthropic.com/engineering/demystifying-evals-for-ai-agents), 'A statistical approach to model evals' (anthropic.com/engineering/statistical-approach-to-model-evals), HAL-Leaderboard Kosten gegen Genauigkeit (hal.cs.princeton.edu), 'AI Agents That Matter' (arxiv.org/abs/2407.01502), Manager-Worker-Studie auf SWE-bench Lite: starker Planer + schwacher Umsetzer 62% gegen stark allein 60% mit einem Bruchteil der starken Tokens (arxiv.org/abs/2603.26458; nur Abstract gelesen).
definition-of-done: "docs/LANE-EVAL.md oder ein Nachfolger kann zwei Arme vergleichen, die sich nur in der Lane-Liste unterscheiden"
tags:
  - lanes
blocked-by: []
related:
  - 01M67K7JAF6R9N2VSPEW3CBCN6
  - 01M803BW9Q21K6F982HTHT600Q
  - 01M801787RYHKA0RC91M5N5T89
commits: []
created-at: 2026-12-07T10:36:08Z
updated-at: 2026-12-09T12:48:11Z
updated-by: Berk
---

# Benchmark fuer Lane-Aenderungen: dieselben alten Tickets mit und ohne Aenderung laufen lassen und Kosten pro bestandenem Ticket vergleichen

## Definition of Done

- [ ] docs/LANE-EVAL.md oder ein Nachfolger kann zwei Arme vergleichen, die sich nur in der Lane-Liste unterscheiden
- [ ] Jeder Lauf meldet bestanden/nicht bestanden ueber die zurueckgehaltenen Tests des angenommenen Commits
- [ ] Die Auswertung zeigt pro Arm Kosten pro bestandenem Ticket und die gepaarte Differenz mit 95%-Konfidenzintervall
- [ ] Ein Pilot mit 3 Tickets ist gelaufen und sein Ergebnis steht als Notiz auf dem Ticket

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

