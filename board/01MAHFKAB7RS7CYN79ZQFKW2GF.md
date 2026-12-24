---
id: 01MAHFKAB7RS7CYN79ZQFKW2GF
title: Eine umbenannte Ticket-Datei schreibt auf einen fremden Ref
status: backlog
ready: false
creator: Sascha
goal: "Die id eines Tickets kommt ueberall aus dem Kopf der Datei, nie aus ihrem Namen."
context: |-
  Was falsch ist: heisst eine Ticket-Datei anders als ihre id (etwa foo.md), schreibt 'jaira note' auf den neuen Ref refs/jaira/tickets/foo. Der eigene Ref bekommt die Notiz nicht, Exit ist 0, und 'jaira fetch' zeigt das Ticket zweimal.
  Ursache: core/ticket/store.go Mutate nimmt die id mit IDFromFilename; ebenso localPath und localIDs in core/refsync/refsync.go. resolve dagegen liest sie aus dem Kopf. Auch die Sperre liegt dann unter dem falschen Namen.
  Gefunden vom bughunt zu 6XM7R2, mit mv, note, fetch nachgestellt; der Fehler war vorher da (29a6fbb83a, d66fcad478).
definition-of-done: "note, move und fetch auf eine umbenannte Ticket-Datei treffen den Ref der id im Kopf, kein zweiter Ref entsteht; Test"
tags:
  - concurrency
blocked-by: []
related: []
follows: 01MAHEHMA3AYESF3Y59T6XM7R2
commits: []
created-at: 2026-12-23T12:56:40Z
updated-at: 2026-12-23T12:56:40Z
---

# Eine umbenannte Ticket-Datei schreibt auf einen fremden Ref

## Definition of Done

- [ ] note, move und fetch auf eine umbenannte Ticket-Datei treffen den Ref der id im Kopf, kein zweiter Ref entsteht; Test

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

