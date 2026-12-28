---
id: 01MAYB9FG55D7A5TD7SFC8XD38
title: "jaira worker start --on verlangt einen Push, obwohl nur der andere Rechner weiter ist"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "'jaira worker start --on' nennt nur dann fehlende Commits, wenn hier wirklich welche liegen, die origin nicht hat."
context: |-
  'jaira worker start <id> --on <Rechner>' weigert sich mit 'has commits here that origin does not have: push it first', obwohl hier nichts fehlt. Der Rat hilft nicht: ein Push wuerde abgelehnt, weil origin weiter ist.
  Es passiert, wenn der Worker auf dem anderen Rechner neue Commits gepusht hat und hier noch der aeltere Zweig liegt. Ausweg heute: 'git fetch' von Hand, danach geht der Start.
  Nachgestellt am 2026-12-28 mit einem Scratch-Test im Paket internal/cli (zwei Klone, ein gemeinsames Remote): vor 'git fetch' die Weigerung, danach wird der Start gesendet.
  Ursache: internal/cli/workers_remote.go Zeile 154 mit isAncestor (Zeile 50). 'git merge-base --is-ancestor' scheitert, weil der neue Commit hier unbekannt ist, und jeder git-Fehler wird als 'kein Vorfahr' gelesen. takeBranch in derselben Datei holt den Zweig vorher.
  Gefunden von einem Bughunt-Agenten bei der Probe zu ESGK5H.
definition-of-done: "Ist origin nur weiter, wird der Start gesendet; liegen hier wirklich eigene Commits, bleibt die Weigerung; Test fuer beides und fuer auseinandergelaufene Zweige"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T12:51:31Z
updated-at: 2026-12-28T12:51:31Z
---

# jaira worker start --on verlangt einen Push, obwohl nur der andere Rechner weiter ist

## Definition of Done

- [ ] Ist origin nur weiter, wird der Start gesendet; liegen hier wirklich eigene Commits, bleibt die Weigerung; Test fuer beides und fuer auseinandergelaufene Zweige
- [ ] Ein git-Fehler wird als Fehler genannt und nicht als fehlender Push
- [ ] Release Note in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

