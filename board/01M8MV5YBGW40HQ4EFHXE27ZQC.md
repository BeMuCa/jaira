---
id: 01M8MV5YBGW40HQ4EFHXE27ZQC
title: "~/.jaira/metrics.csv ordnet Kosten nicht zu: Spalte ticket leer, lane immer teamlead, kein Modell"
status: backlog
ready: true
creator: Berk
goal: "Aus metrics.csv laesst sich ablesen, was ein Ticket und eine Lane an Tokens und Geld gekostet hat, damit wir beurteilen koennen, ob Arbeiten mit jaira sich lohnt."
context: |-
  Stand 30.11: ~/.jaira/metrics.csv hat 189 Zeilen, alle mit lane=teamlead, keine einzige mit ticket. Geschrieben vom Cockpit-Mod bei session.end (core/mod/builtin/jaira-cockpit/hooks/register.tsx, writeMetrics). Spalten wie scripts/lane-eval/metrics.sh; cost_eq ist in Input-Token-Einheiten (input + cache_write*1,25 + cache_read*0,1), ohne Modell also nicht in Dollar umrechenbar. Summe aller Zeilen: rund 69 Mio. cost_eq.
  Anlass: berkc fragt, ob jaira token-effizient ist und was Arbeiten damit kostet.
  Vorhanden: scripts/lane-eval (A/B-Vergleich zweier Arbeitsweisen am selben Ticket, docs/LANE-EVAL.md), erster Lauf 11.10. im Logbook (QTHD8H).
definition-of-done: "Jede Zeile traegt Ticket-ID (aus JAIRA_SESSION_ID w-<id>, Branch oder claim), Lane und Modell, wenn die Sitzung sie kennt"
tags:
  - cockpit
blocked-by: []
related: []
commits: []
created-at: 2026-11-29T23:45:24Z
updated-at: 2026-11-30T23:12:15Z
assignee: Berk
updated-by: Berk
---

# ~/.jaira/metrics.csv ordnet Kosten nicht zu: Spalte ticket leer, lane immer teamlead, kein Modell

## Definition of Done

- [ ] Jede Zeile traegt Ticket-ID (aus JAIRA_SESSION_ID w-<id>, Branch oder claim), Lane und Modell, wenn die Sitzung sie kennt
- [ ] Ein Befehl oder Skript fasst metrics.csv pro Ticket und pro Lane zusammen, in Tokens und mit Preisen pro Modell in Dollar
- [ ] Eine Note auf diesem Ticket nennt fuer 3 fertige Tickets die Kosten und vergleicht sie mit einem Lauf ohne jaira (lane-eval oder Schaetzung, als solche markiert)
- [ ] Pro Zeile wird gespeichert, mit welchem Prompt gearbeitet wurde: Lane-Prompt-Version (Hash der Lane-Datei) und Hash plus Pfad des Start-Prompts, damit Laeufe mit unterschiedlichen Prompts verglichen werden koennen; keine Klartext-Prompts mit Geheimnissen in der CSV

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

