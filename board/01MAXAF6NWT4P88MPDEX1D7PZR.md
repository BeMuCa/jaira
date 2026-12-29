---
id: 01MAXAF6NWT4P88MPDEX1D7PZR
title: Eine umbenannte Ticketdatei wird unter einer falschen ID gesperrt und gemeldet
status: backlog
ready: false
creator: alex
goal: "Sperre und Meldung an den Abgleich benutzen immer die ID des Tickets, auch wenn die Datei anders heisst."
context: |-
  Heisst eine Ticketdatei nicht nach ihrer ID, etwa my-note.md, geht eine Aenderung unter der ID 'my' an den Abgleich statt unter der des Tickets.
  Store.Mutate nimmt die ID fuer Sperre und Meldung aus dem Dateinamen (core/ticket/store.go:1931 und 2009), ebenso filedCopies (1367). resolve findet eine solche Datei aber ueber die ID im Frontmatter.
  Nachgestellt im Bug-Hunt von TJS93Y am 2026-12-28: Meldung 'write:my'. Was refsync daraus macht, wurde nur gelesen.
definition-of-done: "Ein Test mit einer umbenannten Ticketdatei, ohne die Aenderung rot: Sperre und Meldung tragen die ID aus dem Frontmatter"
tags:
  - concurrency
blocked-by: []
related: []
follows: 01MAX302MYZ6T24CN2C2TJS93Y
commits: []
created-at: 2026-12-28T03:17:56Z
updated-at: 2026-12-29T09:29:55Z
rejected-kind: obsolete
rejected-why: "Schon erledigt mit 3VFAH9. Alex am 2026-12-29 im Chat: 'Тикеты можешь реджектен'."
rejected-by: Sascha
rejected-at: "2026-12-29T09:29:55Z"
assignee: ""
updated-by: Sascha
---

# Eine umbenannte Ticketdatei wird unter einer falschen ID gesperrt und gemeldet

## Definition of Done

- [ ] Ein Test mit einer umbenannten Ticketdatei, ohne die Aenderung rot: Sperre und Meldung tragen die ID aus dem Frontmatter

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

