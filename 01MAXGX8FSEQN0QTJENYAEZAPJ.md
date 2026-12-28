---
id: 01MAXGX8FSEQN0QTJENYAEZAPJ
title: "jaira resolve --take-theirs verliert den Text der Gegenseite, meldet aber Erfolg"
status: backlog
ready: false
creator: Berk
goal: "Nach einem Merge, bei dem beide Seiten den Ticket-Text geaendert haben, ist der Text der Gegenseite im Ticket auffindbar, und jaira resolve --take-theirs uebernimmt ihn oder sagt, dass es das nicht kann."
context: |-
  Aendern zwei Branches den Text eines Tickets (z. B. je eine Notiz), behaelt der Merge-Treiber unsere Seite und legt die andere nirgends ab.
  Danach meldet 'jaira resolve <id> --take-theirs' 'Resolved 1 field(s) in favour of theirs' mit Exit 0. In der Datei steht weiter unser Text.
  Die Notiz der Gegenseite steht dann nur noch im anderen Git-Commit.
  Stellen: core/merge/merge.go (Schleife ueber res.Conflicts ueberspringt 'body'), internal/cli/mergedriver.go (resolve: fehlt conflict-theirs-body, wird nichts gesagt).
  Gefunden bei der Bugsuche zu YA7KW7, mit einem Build von dessen Branch in einem Wegwerf-Board nachgestellt. Der Code ist aelter (8081e7daf, bf665b541) und liegt auf master.
  Dazu gehoert: --take-theirs bricht bei einem Feld ab, das eine Liste ist ('holds a collection', gleiche Funktion); --take-ours geht.
definition-of-done: "Test: zwei Branches mit je einer neuen Notiz werden gemergt; danach ist keine der beiden Notizen verloren"
tags: []
blocked-by: []
related: []
follows: 01M4X5KN18G4VMHQAT10YA7KW7
commits: []
created-at: 2026-12-28T05:10:28Z
updated-at: 2026-12-28T05:10:28Z
---

# jaira resolve --take-theirs verliert den Text der Gegenseite, meldet aber Erfolg

## Definition of Done

- [ ] Test: zwei Branches mit je einer neuen Notiz werden gemergt; danach ist keine der beiden Notizen verloren
- [ ] Test: resolve --take-theirs meldet nur Felder als geloest, die es wirklich uebernommen hat, auch bei Listen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

