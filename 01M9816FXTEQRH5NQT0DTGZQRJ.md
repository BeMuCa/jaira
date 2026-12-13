---
id: 01M9816FXTEQRH5NQT0DTGZQRJ
title: "Benchmark fuer Lane-Aenderungen: dieselben alten Tickets mit und ohne Aenderung laufen lassen und Kosten pro bestandenem Ticket vergleichen"
status: todo
ready: true
creator: Berk
assignee: Berk
goal: "Der Lane-Benchmark kann zwei Arme vergleichen, die sich nur in den Lane-Dateien unterscheiden, misst bestanden/nicht bestanden ueber zurueckgehaltene Tests und meldet Kosten pro bestandenem Ticket - genug, um XKS048 (critique/optimize im frischen Agenten) mit Zahlen zu beurteilen."
context: |-
  Was falsch ist: Ob eine Lane-Aenderung das Board besser oder nur teurer macht, kann heute niemand mit Zahlen sagen. Erster Fall: XKS048 (signoff) gibt critique und optimize je einem frischen Agenten; Berk nimmt es erst an, wenn gemessen ist, ob das besser ist.
  Was es schon gibt: docs/LANE-EVAL.md, .claude/workflows/lane-eval.js, scripts/lane-eval/{clone,judge-prep,metrics}.sh. Dieselben Logbuch-Tickets laufen in zwei Armen, n=3, blinder Judge mit X/Y-Tausch, Tokens aus den Transkripten (cost_eq), Ruecklaeufe (loops).
  Warum das fuer XKS048 nicht reicht (am 09.12. im Code gelesen):
  - Die Arme sind fest: lane-eval.js:28 KNOWN_ARMS = lane-per-agent, worker. Ein Arm 'dieselben Lanes, aber critique/optimize frisch' laesst sich nicht angeben.
  - Der worker-Arm hat einen eigenen Prompt (lane-eval.js:148), der alle Lanes selbst faehrt. Er liest 'context: fresh' nicht. XKS048 aendert an ihm also nichts.
  - Es gibt kein bestanden/nicht bestanden. Nur der Judge urteilt. metrics.sh und clone.sh fuehren keine Tests aus.
  - clone.sh:57-59 klont das ganze Repo und entfernt nur den Remote. Der angenommene Commit bleibt im Klon auffindbar (git log --all --grep). Ein Arm kann die Loesung abschreiben.
  - Summen enthalten fehlgeschlagene Laeufe; es gibt keine Kosten pro bestandenem Ticket und keine Streuung.
  Was dieses Ticket baut: den ersten Schnitt. Ein Arm ist ein Name plus ein Satz Lane-Dateien, die in den Klon gelegt werden. Beide Arme faehrt derselbe Treiber; er fragt pro Lane 'jaira show <id> --for-lane <lane> --json' und startet bei context fresh einen neuen Agenten. So unterscheiden sich zwei Arme nur in den Lane-Dateien - Lane-Liste, context, tier oder Prompt.
  Die zwei Arme fuer XKS048: Lanes von master (critique/optimize ohne context) gegen die Lanes vom Branch feat/XKS048-fresh-critique (core/lane/builtin/25-critique.md, 26-optimize.md, 40-review.md mit context: fresh).
  Bestanden heisst: die Testdateien des angenommenen Commits fehlen im Klon und laufen nach dem Lauf auf dem Ergebnis. Achtung: Tests, die interne Funktionsnamen der Referenzloesung nutzen, kompilieren gegen eine andere Loesung nicht. Solche Tickets taugen nicht als goldenes Ticket; darum die Vorpruefung im zweiten Punkt der Definition of Done.
  Bekannte Falle: rund 16 Go-Tests scheitern auf diesem Rechner ohne leeres HOME/JAIRA_HOME (docs/LANE-EVAL.md, 'Known trap'). Der Testlauf des Benchmarks muss das genauso setzen.
  Nicht in diesem Ticket: der grosse XKS048-Lauf, der feste Bench fuer Modellwechsel, die Auslieferung an Nutzer. Dafuer gibt es Folgetickets (follows TGZQRJ).
  Empfehlung der Recherche vom 07.12. (Agent-Recherche): 20-30 abgelegte Tickets mit Tests, nach Groesse geschichtet; n=3; erst Pilot mit 3 Tickets, n=1; Hauptzahl Kosten pro bestandenem Ticket, daneben Bestehensquote; Judge nur als Zweitmass; Entscheidungsregel vor dem Lauf festlegen.
  Quellen: Anthropic 'Demystifying evals for AI agents' (anthropic.com/engineering/demystifying-evals-for-ai-agents), 'A statistical approach to model evals' (anthropic.com/engineering/statistical-approach-to-model-evals), HAL-Leaderboard (hal.cs.princeton.edu), 'AI Agents That Matter' (arxiv.org/abs/2407.01502), Manager-Worker-Studie auf SWE-bench Lite (arxiv.org/abs/2603.26458; nur Abstract gelesen).
  Ausloeser: Berk 07.12.: 'Wir brauchen auch so eine Benchmark fuer jaira!'
definition-of-done: "docs/LANE-EVAL.md oder ein Nachfolger kann zwei Arme vergleichen, die sich nur in der Lane-Liste unterscheiden"
tags:
  - lanes
blocked-by:
  - 01M9RPDZSKFPSC9ZCMJASESS6P
related:
  - 01M67K7JAF6R9N2VSPEW3CBCN6
  - 01M803BW9Q21K6F982HTHT600Q
  - 01M801787RYHKA0RC91M5N5T89
commits: []
created-at: 2026-12-07T10:36:08Z
updated-at: 2026-12-13T21:55:12Z
updated-by: Berk
---

# Benchmark fuer Lane-Aenderungen: dieselben alten Tickets mit und ohne Aenderung laufen lassen und Kosten pro bestandenem Ticket vergleichen

## Definition of Done

- [ ] Ein Arm ist ein Name plus ein Satz Lane-Dateien; der Workflow nimmt zwei beliebige Arme und faehrt beide mit demselben Treiber, der context: fresh aus 'jaira show --for-lane --json' befolgt (frische Lane = neuer Agent)
- [ ] Jeder Lauf meldet bestanden/nicht bestanden: die Testdateien des angenommenen Commits fehlen im Klon und laufen nach dem Lauf auf dem Ergebnis; pro goldenem Ticket ist vorab geprueft, dass sie auf der Basis scheitern und auf dem angenommenen Stand bestehen
- [ ] Die Auswertung zeigt pro Arm Bestehensquote, Kosten pro bestandenem Ticket, Ruecklaeufe und Tokens nach der ersten Umsetzung, dazu die gepaarte Differenz pro Ticket mit 95%-Konfidenzintervall; die Modell-IDs der Agenten stehen im Ergebnis
- [ ] Ein Pilot mit 3 Tickets, n=1, master-Lanes gegen XKS048-Lanes ist gelaufen; Ergebnis und gemessene Kosten pro Lauf stehen als Notiz auf dem Ticket
- [ ] Im Klon findet 'git log --all' keinen Commit, der das goldene Ticket nennt
- [ ] docs/LANE-EVAL.md beschreibt Arme, Testmass und Auswertung so, dass ein Lauf ohne Rueckfrage gestartet werden kann

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

