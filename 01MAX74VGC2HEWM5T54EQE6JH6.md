---
id: 01MAX74VGC2HEWM5T54EQE6JH6
title: "Software-Fabrik: welche Boards mit welchen Lanes wir neben dem Bau-Board brauchen"
status: ideas
ready: false
creator: Berk
goal: "Entschieden ist, welche Boards jaira fuer eine Software-Fabrik bekommt, mit welchen Lanes und Menschen-Toren, und jedes gewaehlte Board hat ein eigenes Ticket."
context: |-
  Heute gibt es in diesem Repo ein Board (default) fuer alles. Offen ist, welche weiteren Boards eine Software-Fabrik braucht und mit welchen Lanes.
  Ausloeser: Berks Auftrag vom 22.12.2026, Claude-Software-Fabriken zu recherchieren und daraus jaira-Boards abzuleiten. Die Recherche ist fertig und steht unten in den Notizen - nicht wiederholen.

  Software-Fabrik in fuenf Zeilen:
  1. Arbeit laeuft durch feste Stationen statt durch eine lange Chat-Session.
  2. Jede Station hat einen Agenten mit einer Aufgabe und liefert ein festes Ergebnis ab (Spec, Plan, Code, Pruefbericht).
  3. Wer gebaut hat, prueft nicht.
  4. Der Mensch sagt, was gebaut wird, und nimmt an wenigen Toren ab.
  5. Der Stand liegt ausserhalb der Agenten; ein Absturz kostet nichts.

  Was Berk am 28.12.2026 dazu gesagt hat:
  - Idee und Bau gefallen ihm, beide duerfen erweitert werden. Bug, Fabrik-Verbesserung, Spec/Produkt und Release gefallen ihm auch.
  - Spec/Produkt ist die SDD-Idee: Architektur, Stories und schon Milestones festlegen, damit ein Plan vor Augen steht. Vorbilder: get-shit-done, superpowers, brainstorming, SDD-Skills. Gehoert zusammen mit E3MBCB und Epic sdd, sonst entstehen zwei Loesungen.
  - Abnahme-Checks vor dem Bauen schreiben und einfrieren: macht Sinn. Kritiker auf den Plan ist G61A93.
  - Schnellspur fuer kleine Aufgaben: ein eigenes kleines Board, der Teamlead entscheidet, was dorthin geht (eigenes Ticket).
  - converge (Ergebnis gegen die Spec pruefen): ueber die testing-Lane loesen, kein eigenes Board.
  - PR/MR-Status: QFWRXH ist eine Nur-Lese-Spalte NACH done. Berk denkt an eine Stufe VOR dem finalen done - offen.
  - Uebergabe zwischen Boards (DEGZ5T, CDGJV3) baut Berk in einer anderen Session.

  Vorgeschlagene Boards (Skizze, nicht entschieden):
  - Idee: ideas, sharpen, research, value, cut, signoff (CEYMK1)
  - Bau: das heutige default-Board
  - Bug: melden, nachstellen (roter Test), fix, Regression, signoff
  - Fabrik-Verbesserung: Befund, Ursache, Aenderung an Lane oder Prompt, messen
  - Spec/Produkt: Brief, UX, Architektur, Stories, signoff
  - Release: Umfang, go/no-go, schneiden, pruefen

  Vorher lesen: ein Benchmark laeuft seit 28.12.2026 und misst, welche Lanes und Modelle sich lohnen. Ein frueherer Vergleich (ein Lauf je Zelle) fand 6- bis 8-fache Tokens mit jaira; sechs volle Boards ohne Messung waeren teuer.
definition-of-done: "Fuer jedes der sechs vorgeschlagenen Boards steht fest: bauen, spaeter oder nicht, mit Grund"
tags:
  - lanes
blocked-by: []
related:
  - 01M4VGHEWTGXVX3W5JR63347W4
  - 01M86NG5EY79JY4ERRXPE3MBCB
  - 01M98503M9EATYSCVYG0G61A93
  - 01M6HZQPZZFAF3MXY3AWQFWRXH
  - 01M67C1CS0YSRBA5PY8KCEYMK1
  - 01M67K7DQFD2HWNW90PECDGJV3
  - 01M8N517284M0V6Z1YY8DEGZ5T
commits: []
created-at: 2026-12-28T02:19:51Z
updated-at: 2026-12-28T02:20:14Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
---

# Software-Fabrik: welche Boards mit welchen Lanes wir neben dem Bau-Board brauchen

## Definition of Done

- [ ] Fuer jedes der sechs vorgeschlagenen Boards steht fest: bauen, spaeter oder nicht, mit Grund
- [ ] Jedes Board, das gebaut wird, hat ein eigenes Ticket mit Lanes und Menschen-Toren

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 02:20 · Berk** — Recherche 22.12.2026, Teil 1: Fabrik-Repos. Von Lese-Agenten gelesen, * = vom Hauptagenten in der Quelldatei nachgelesen. Keines wurde ausgefuehrt; ob eines im Alltag laeuft, ist unbekannt. Sterne sagen das nicht.
- https://github.com/genai-jerry/claude-software-factory (1 Stern) - vollstaendigste Kette: Release-Plan, Intake, Planer, Testplaner, Architekt, Implementierer, Reviewer, QA, Release, Ops. Gates* G0 Release, G1 Spec, G2 Design, GS Staging, G3 Produktion; nur GS und G3 fest beim Menschen. Schnellspur per Label. Nennt sich selbst jung.
- https://github.com/RachidChabane/agent-factory (0) - Abnahme-Checks vor dem Bauen, muessen auf dem alten Stand fehlschlagen, per Hash eingefroren*; 2 Korrekturen, 1 Neustart, dann needs-human*; frischer Reviewer; Vorher/Nachher-Belege am PR.
- https://github.com/strongdm/attractor (1.383) und https://factory.strongdm.ai - Szenarien ausserhalb des Codes wie ein Holdout-Set, nachgebaute Fremddienste (Digital Twin), Goal Gate.
- https://github.com/kenryu42/factory (0) - Verbesserungs-Schleife: Review-Befunde und Messwerte fuettern einen Agenten, der die Fabrik aendert; Mensch oeffnet den PR; Bench-Aufgaben mit versteckten Checks.
- https://github.com/owainlewis/software-factory (11) - Triage zuerst; Reviewer getrennt fuer Code, Sicherheit, UX im Browser; hoechstens 3 Fix-Runden; Evals mit versteckten Tests.
- https://github.com/damiansandler/agentic-software-factory (0) - Gates: Spec, Ausprobieren, Deploy; roter Test je Kriterium; Widerleger-Agent; Stop-Hook bei roten Tests; /debug mit Regressionstest.
- https://github.com/zxkane/autonomous-dev-team (40) - Issues bis Merge ohne Menschen, ausser Label no-auto-close; Doku-Schritt nach dem Merge.
- https://github.com/dynamous-community/archon-software-factory (45) - Nachfolger von Archons sdlc-Paket. UNGELESEN, naechster Kandidat.
- Weitere kleine, nur Kurzbeschreibung gesehen: https://github.com/spencerQuantro/agent-factory, https://github.com/vikrantbains123/spec-to-pr-factory, https://github.com/bmirlico/software-factory, https://github.com/saibhaskerraju/software-factory, https://github.com/ChristopherBull/agentic-software-factory
Orchestratoren und Agenten-Boards:
- https://github.com/gastownhall/gastown (19.169) + https://github.com/gastownhall/beads (29.763) - feste Rollen: mayor (Koordinator), deacon und witness (Waechter), refinery (Merge-Queue), polecat (Worker). Braucht einen Dauerlaeufer, das hat jaira bewusst nicht.
- https://github.com/saltbo/agent-kanban (510) - Todo, In Progress, In Review, Done; wer baut, nimmt nicht ab.
- https://github.com/cline/kanban (1.403), https://github.com/smtg-ai/claude-squad (9.009) - nur Worktree-Verwalter. https://github.com/BloopAI/vibe-kanban (29.068) - wird laut README eingestellt*. https://github.com/ruvnet/ruflo (84.891) - Schwarm-Topologien, Rollen nicht verifiziert.
- **2026-12-28 02:20 · Berk** — Recherche 22.12.2026, Teil 2: Methoden und Frameworks (* = in der Quelldatei nachgelesen).
- https://github.com/bmad-code-org/BMAD-METHOD (57.147) - Analyst, PM, PO, UX, Architekt, Dev; Retrospektive; kurzer Weg bis etwa 100 Zeilen. Nur Docs gelesen.
- https://github.com/github/spec-kit (156.485) - constitution, specify, clarify, plan, tasks, analyze (Abgleich, schreibt nichts), implement, converge (was fehlt noch, Schleife).
- https://github.com/Fission-AI/OpenSpec (77.550) - explore, propose, apply, archive; Aenderung = Delta, wird in eine Gesamt-Spec gemischt.
- https://github.com/buildermethods/agent-os (5.707) - Mission, Roadmap, Tech-Stack, Standards aus bestehendem Code ziehen. Kein Bauen.
- https://github.com/obra/superpowers (341.850) - brainstorming, writing-plans, worktrees, executing, TDD, review, finish. Haeufigste Klagen: zu viele Fragen, langsam, teuer.
- https://github.com/EveryInc/compound-engineering-plugin (26.537) - brainstorm, plan, work, compound: nach jeder Arbeit die billigste Form festhalten, die eine Wiederholung verhindert (Test/Lint, dann Regel, dann Notiz). Vorbild fuer Fabrik-Verbesserung.
- https://github.com/coleam00/Archon (24.177) - am aehnlichsten zu jaira: Workflow als Graph aus Agent, Schleife mit Check, Warten auf Mensch, Unter-Workflow. Stufen: intake, triage, plan, investigate, implement, review, simplify, ship, pr, merge-queue, discoveries, split, metrics. sdlc-Paket abgekuendigt*.
- https://github.com/automazeio/ccpm (8.519) - PRD, Epic, Aufgaben mit depends_on/parallel, GitHub-Unter-Issues; Fortschrittsbalken je Epic*.
- https://github.com/eyaltoledano/claude-task-master (28.642) - PRD einlesen, Komplexitaet bewerten, zu grosse Aufgaben teilen, naechste nach Abhaengigkeit.
- https://github.com/humanlayer/humanlayer (13.069) - research, prd, structure-outline, plan, implement, je mit iterate-Gegenstueck.
- https://github.com/FoundationAgents/MetaGPT (71.834) - Uebergabe nach Dokumenttyp: PRD, Design, Aufgaben, Code, Test.
- get-shit-done: https://github.com/gsd-build/get-shit-done (64.020, archiviert), Nachfolger https://github.com/gsd-build/gsd-2 und https://github.com/open-gsd/gsd-pi. Nicht im Quelltext gelesen, lokal als gsd-* Skills installiert.
- Ungelesen: https://github.com/OpenHands/OpenHands, https://github.com/OpenBMB/ChatDev, https://github.com/SuperClaude-Org/SuperClaude_Framework, https://github.com/garrytan/gstack und https://github.com/wshobson/agents (die beiden letzten am 13.10. gelesen, siehe 3347W4).
Quer gelesen: fast alle lassen einen frischen Agenten pruefen; vier Fabriken schreiben Checks vor dem Code; drei messen die Fabrik selbst; Release-Planung und Ops hat nur genai-jerry.
Suchbegriffe, die trugen: spec-driven development, agent harness, compound engineering, software factory. Unergiebig: ai software engineer agent, multi-agent software development.
Volle Berichte nur auf Berks Rechner: ~/jaira-reports/jaira/2026-12-28/factory-research/factories-A.md bis -D.md. Fruehere Sammlung: Ticket 3347W4.
- **2026-12-28 02:20 · Berk** — Am 28.12.2026 mit jaira 0.8.1 in einem Wegwerf-Repo nachgestellt, wichtig fuer jedes neue Board:
- Nach dem Zurueckgeben bleiben review-summary und review-gaps gefuellt; Runde 2 laeuft durch critique, optimize und testing, ohne dass etwas neu geschrieben wird.
- jaira move <id> --to testing aus in-progress ueberspringt critique und optimize ohne Hinweis (dazu D28H7V).
- jaira show <id> --for-lane review --json liefert im Haupt-Checkout 0 commits und leeren diff, wenn der Code im Worktree liegt; kein Fehler.
- jaira claim nimmt in einer Session zwei Tickets an.
- Ein frisches Board hat critique, optimize und testing nicht; jaira lanes add bringt sie.
Offene Fragen: bestehende Repos weiterentwickeln oder neue Produkte von null? Wie viele Menschen-Tore je Durchlauf? Soll die Fabrik sich selbst messen?
