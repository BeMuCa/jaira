---
id: 01MAWY4WK88Y5STWGG9KT81WNT
title: "@Name in einer Ticket-Notiz oder Nachricht benachrichtigt die Person"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Wer jemanden mit @Name nennt, erreicht die Person: sie sieht es in ihren Notifications und springt von dort an die Stelle."
context: |-
  Alex am 2026-12-27/28: '@Name' soll dazukommen, damit die Person eine Benachrichtigung bekommt.
  Heute zeigt @ in einer Nachricht nur auf ein Ticket oder einen Milestone (inbox.Mentions in core/inbox/chat.go, chatMentions in internal/tui/inbox.go); Taste m oeffnet es. In Ticket-Notizen bedeutet @ nichts.
  Eine Nachricht geht an genau eine Person; wer darin genannt wird, bekommt den verschluesselten Text nicht zu sehen und darf ihn auch nicht bekommen.
  Der Chat ist von Berk; Berk aendert gerade internal/tui/inbox.go (CN3SY9, BKHK32), darum erst danach.
  Der Repo-Text ist oeffentlich, wo das Repo es ist: auf GitHub loest '@name' in Commits und PRs eine Mail an fremde Konten aus.
definition-of-done: "'@Name' in einer Ticket-Notiz, mit dem jaira-Namen oder einem Alias der Person, gibt ihr nach dem naechsten Fetch genau einen Eintrag in Comms und 'jaira inbox', der das Ticket oeffnet; Test"
tags:
  - tui
  - cli
blocked-by:
  - 01MAWXXZJE43GEMB8F5XBDA5BZ
related:
  - 01M8MATJVWTNTWS8075FVX6N7V
  - 01MAWXXZJE43GEMB8F5XBDA5BZ
  - 01MAWXY73RWAJD8WH1M33RYR2E
commits: []
created-at: 2026-12-27T23:42:35Z
updated-at: 2026-12-27T23:45:20Z
updated-by: alex
---

# @Name in einer Ticket-Notiz oder Nachricht benachrichtigt die Person

## Definition of Done

- [ ] '@Name' in einer Ticket-Notiz, mit dem jaira-Namen oder einem Alias der Person, gibt ihr nach dem naechsten Fetch genau einen Eintrag in Comms und 'jaira inbox', der das Ticket oeffnet; Test
- [ ] Wer sich selbst nennt, ein unbekannter Name, eine E-Mail-Adresse und ein @ in einem Code-Block loesen nichts aus; Test
- [ ] In einer Nachricht ist @Name hervorgehoben und oeffnet die Unterhaltung mit der Person; der Text der Nachricht geht an niemand anderen; Test
- [ ] Beim Schreiben schlaegt der Chat nach @ die Personen, Tickets und Milestones vor; Test
- [ ] Eine alte Notiz, die schon vor dem Update dastand, meldet sich nicht nachtraeglich; Test
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 23:45 · alex** — Alex 2026-12-28: nicht auf Berk warten. Ist Berk mit CN3SY9/BKHK32/JAS3WT zuerst auf master, mischen wir ein, sonst Berk. Darum: Aenderungen an internal/tui/inbox.go klein halten, Neues in eigene Dateien.
