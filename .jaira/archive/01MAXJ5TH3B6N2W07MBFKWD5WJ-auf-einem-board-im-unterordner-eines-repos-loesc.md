---
id: 01MAXJ5TH3B6N2W07MBFKWD5WJ
title: Auf einem Board im Unterordner eines Repos loescht jaira create das neue Ticket
status: backlog
ready: true
creator: alex
goal: "Ein Ticket auf einem Board, das nicht im obersten Ordner des Repos liegt, bleibt nach jedem Befehl erhalten."
context: |-
  Datenverlust, auch im veroeffentlichten 0.8.1.
  Beispiel: Board in one/, 'jaira create' sagt 'On its ref, no file here' und Exit 0. Danach gibt es das Ticket nirgends: keine Datei, kein Ref hier, keiner auf dem Remote. GIT_TRACE zeigt 'push origin :refs/jaira/tickets/<id>'.
  Ursache: core/gitref/local.go IsDeletion ruft 'git ls-tree --name-only <sha>' ohne --full-tree. Git listet dann relativ zum Ordner, in dem es laeuft; im Unterordner ist die Liste leer, und jaira haelt jeden Stand fuer eine Loeschung.
  Derselbe Aufruf fuer Milestones: core/gitref/gitref.go um Zeile 337 und 426 (gelesen, nicht ausgefuehrt).
  Gefunden vom Bug-Hunt zu CFN1YW; aelter als dieses Ticket (Commit 92538c4fd1).
definition-of-done: "Test: jaira create, note und list auf einem Board im Unterordner; das Ticket steht danach auf dem Ref hier und auf dem Remote"
tags: []
blocked-by:
  - 01MAXTTQCNVRWZZJKMWQ2XBQ9C
related: []
follows: 01MASY0EJRATMDH2TF73CFN1YW
commits: []
created-at: 2026-12-28T05:32:37Z
updated-at: 2026-12-29T09:29:30Z
assignee: ""
assigned-by: alex
updated-by: Sascha
rejected-kind: obsolete
rejected-why: "Schon erledigt mit 2XBQ9C. Alex am 2026-12-29 im Chat: 'Тикеты можешь реджектен'."
rejected-by: Sascha
rejected-at: "2026-12-29T09:29:30Z"
---

# Auf einem Board im Unterordner eines Repos loescht jaira create das neue Ticket

## Definition of Done

- [ ] Test: jaira create, note und list auf einem Board im Unterordner; das Ticket steht danach auf dem Ref hier und auf dem Remote
- [ ] Alle ls-tree-Aufrufe in core/gitref lesen den ganzen Baum, auch die fuer Milestones; Test fuer einen Milestone im Unterordner

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 08:19 · alex** — Doppelt: derselbe Fehler wie 2XBQ9C, das ihn mitsamt den Milestones (gitref.go) behebt. Nicht bearbeiten; ist 2XBQ9C auf master, kann Alex dieses Ticket ablehnen.
