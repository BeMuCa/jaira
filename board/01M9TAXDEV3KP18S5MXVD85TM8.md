---
id: 01M9TAXDEV3KP18S5MXVD85TM8
title: "Milestone-Ansicht: abgelegte Tickets heißen 'not on this board', wenn der Checkout hinter origin liegt"
status: backlog
ready: true
creator: Berk
assignee: Berk
goal: "Ein Milestone zeigt jedes Ticket, das auf dem Standard-Branch von origin abgelegt ist, als 'logbook (auf origin/<branch>, pull)' oder 'archiviert (auf origin/<branch>, pull)' statt 'not on this board'"
context: |-
  Was falsch ist: Im Board eines anderen Repos zeigt Milestone bild-tabellen-3 (27 Tickets) 16 Tickets als 'not on this board'.
  Ursache (geprüft 14.12.2026): Die 16 wurden am 09.12. auf feat/bild-tabellen-3 mit jaira logbook abgelegt (12 ins Logbook, 4 ins Archiv). Der Branch ist in origin/main gemergt. Der lokale main liegt 91 Commits hinter origin/main.
  Logbook löscht den Ticket-Ref. Der Checkout hat die Datei noch nicht. Also findet linkIndex das Ticket nirgends.
  Code: internal/tui/layer.go memberRows, default-Zweig setzt r.where = 'not on this board'.
  Idee: im default-Zweig einmal 'git ls-tree -r --name-only origin/<default> -- .jaira/logbook .jaira/archive' lesen (nur lesen, kein Netz) und den Ort samt Hinweis 'pull' zeigen.
  Zusätzlich: Board-Kopf oder jaira list sagt 'Checkout liegt N Commits hinter origin/<default>', wenn Milestone-Tickets fehlen.
  Abhilfe heute: im Checkout dieses Repos main pullen.
definition-of-done: "Ein Milestone-Ticket, das nur auf origin/<default> im Logbook oder Archiv liegt, zeigt seinen Ort und 'pull' statt 'not on this board' (Test mit Fixture-Repo)"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-14T13:12:16Z
updated-at: 2026-12-22T19:58:20Z
updated-by: Sascha
---

# Milestone-Ansicht: abgelegte Tickets heißen 'not on this board', wenn der Checkout hinter origin liegt

## Definition of Done

- [ ] Ein Milestone-Ticket, das nur auf origin/<default> im Logbook oder Archiv liegt, zeigt 'logbook (<Datum>)' oder 'archiviert (<Datum>)' statt 'not on this board' - nur der Ort und in Klammern das Datum der Ablage, kein Branch, kein 'pull' (Test mit Fixture-Repo)
- [ ] 'not on this board' bleibt nur für ein Ticket, das weder lokal, noch auf einem Ref, noch auf origin/<default> existiert (Test)
- [ ] Kein Netzzugriff: nur bereits geholte Remote-Branches werden gelesen
- [ ] Release-Note in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-15 11:15 · Berk** — Berk 15.12.2026: 'nur logbook oder archiviert, nur datum in klammern wanns gemacht wurde.' DoD 1 entsprechend umformuliert.
- **2026-12-22 19:57 · Sascha** — Sascha took this ticket over from Berk
- **2026-12-22 19:58 · Sascha** — Sascha hat nur den Namen eines fremden Projekts aus dem Kontext entfernt (das Repo ist oeffentlich). Das Ticket gehoert weiter Berk, Lane und Inhalt sind unveraendert. Vor der naechsten Aenderung einmal: jaira pull D85TM8
