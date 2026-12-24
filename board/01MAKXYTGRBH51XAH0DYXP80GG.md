---
id: 01MAKXYTGRBH51XAH0DYXP80GG
title: Eine umbenannte Test-Binary startet sich selbst immer wieder und ueberlastet den Rechner
status: backlog
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Go-Test-Binary startet nie einen Hintergrundlauf von jaira, egal wie sie heisst."
context: |-
  Am 2026-12-24 brachten ueber 100 verwaiste Prozesse einen Server mit 4 Kernen auf Last 142 und 5 GB Speicher.
  Ursache: core/bgrun/bgrun.go und core/selfupdate/cache.go erkennen eine Test-Binary nur am Namen '*.test' (isTestBinary). Ein Agent baute internal/cli mit 'go test -c -race -o cli.race3'. Der Schutz griff nicht: jeder Hintergrundstart ('fetch --background', 'snapshot', 'self upgrade --check') fuehrte die ganze Suite noch einmal aus, und die startete die naechsten.
  JAIRA_NO_FETCH=1 und Geschwister halten das nicht auf, jeder Schalter stoppt nur seine eigene Art.
  Gestoppt von Hand mit pkill.
definition-of-done: "Ein Test baut eine Test-Binary mit anderem Namen (go test -c -o x) und zeigt, dass kein Hintergrundlauf startet; vor der Aenderung rot"
tags:
  - cli
  - concurrency
blocked-by: []
related: []
commits: []
created-at: 2026-12-24T11:46:06Z
updated-at: 2026-12-24T11:46:06Z
---

# Eine umbenannte Test-Binary startet sich selbst immer wieder und ueberlastet den Rechner

## Definition of Done

- [ ] Ein Test baut eine Test-Binary mit anderem Namen (go test -c -o x) und zeigt, dass kein Hintergrundlauf startet; vor der Aenderung rot
- [ ] bgrun und selfupdate benutzen dieselbe eine Pruefung; die fertige jaira-Binary startet ihre Hintergrundlaeufe weiter; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

