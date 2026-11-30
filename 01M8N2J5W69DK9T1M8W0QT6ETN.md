---
id: 01M8N2J5W69DK9T1M8W0QT6ETN
title: "jaira milestone rm nimmt keine ID heraus, deren Ticket es nicht mehr gibt"
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Ein Milestone laesst sich von einer Zeile befreien, deren Ticket weg ist; rm lehnt eine solche ID nicht ab, sondern nimmt die Zeile heraus und sagt, dass das Ticket fehlte."
context: |-
  Berk, 30.11.2026, Repo requirementsgenie: Ticket AK881R (01M4GMPVZQQHCG7HXEBXAK881R) gibt es nicht mehr - weder Datei noch Ref (am 29.10. abgelehnt, wiederhergestellt, Datei entfernt; Snapshot 01.11. 'removed').
  Die Milestones lastenheft-media und paket-import listen die ID noch, die TUI zeigt sie mit 'not on this board'.
  'jaira milestone rm lastenheft-media 01M4GMPVZQQHCG7HXEBXAK881R' lehnt ab: 'does not name a ticket here, so the link would point at nothing'. Der Satz passt zu add, nicht zu rm.
  Es gibt keinen Weg ohne Handedit, eine solche Zeile loszuwerden.
  Verwandt: PBDMS4 (signoff) zaehlt unbekannte IDs nicht mehr als offen, laesst die Zeile aber stehen.
definition-of-done: "jaira milestone rm <m> <id einer fehlenden Ticket> nimmt die Zeile heraus, exit 0, und meldet, dass das Ticket fehlte"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-11-30T01:54:25Z
updated-at: 2026-11-30T02:05:13Z
updated-by: Berk
claimed-by: worker-qt6etn
claimed-at: 2026-11-30T02:03:16Z
---

# jaira milestone rm nimmt keine ID heraus, deren Ticket es nicht mehr gibt

## Definition of Done

- [ ] jaira milestone rm <m> <id einer fehlenden Ticket> nimmt die Zeile heraus, exit 0, und meldet, dass das Ticket fehlte
- [ ] Test dafuer
- [ ] Release-Notiz in core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-30 02:05 · Berk** — Ursache: internal/cli/milestones.go:461 editMembers ruft resolveAll (milestones.go:792) fuer add UND rm; resolveRef (internal/cli/tickets.go:1919-1925) lehnt jede ID ohne Ticket ab. Fuer rm ist das falsch: dort ist die Zeile im Milestone das Ziel, nicht das Ticket. Entscheidungen (ohne Rueckfrage, Default): rm nimmt ein Argument, das kein Ticket nennt, als Zeile, wenn es eine Member-ID voll oder als Handle (Gross/klein egal) trifft; trifft es keine Zeile, bleibt die Ablehnung (Tippfehler). --json bekommt 'missing' mit den Handles, nur wenn nicht leer. add bleibt unveraendert.
