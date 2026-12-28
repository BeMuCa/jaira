---
id: 01MAXGX8FSEQN0QTJENYAEZAPJ
title: "jaira resolve --take-theirs verliert den Text der Gegenseite, meldet aber Erfolg"
status: backlog
ready: false
creator: Berk
goal: "Nach einem Merge, bei dem beide Seiten den Ticket-Text geaendert haben, ist der Text der Gegenseite im Ticket auffindbar, und jaira resolve --take-theirs uebernimmt ihn oder sagt, dass es das nicht kann."
context: |-
  'jaira resolve <id> --take-theirs' meldet Erfolg ('Resolved 1 field(s) in favour of theirs', Exit 0), waehrend die Datei unseren Text behaelt; der Text der Gegenseite ist aus der Datei weg.
  Er steht dann nur noch im anderen Git-Commit. Das trifft jede Notiz, auch die von 'jaira tell'.
  Nachstellen, in einem Wegwerf-Board, dessen .jaira/ in Git liegt:
  1. Ein Ticket anlegen und committen, dann einen Branch 'b' abzweigen.
  2. Auf master 'jaira note <id> "von master"', committen. Auf 'b' 'jaira note <id> "von b"', committen.
  3. Auf master 'git merge b': der Merge-Treiber endet mit Exit 1, merge-conflicts nennt 'body', ein conflict-theirs-body gibt es nicht.
  4. 'jaira resolve <id> --take-theirs': Erfolgsmeldung, Exit 0. In der Datei steht nur 'von master'.
  Stellen: core/merge/merge.go (die Schleife ueber res.Conflicts ueberspringt 'body'), internal/cli/mergedriver.go (resolve sagt nichts, wenn conflict-theirs-<feld> fehlt).
  Herkunft: Commits 8081e7daf und bf665b541, beide auf master. Gefunden bei der Bugsuche zu YA7KW7; dessen Branch aendert daran nichts.
  Dazu gehoert: --take-theirs bricht bei einem Feld ab, das eine Liste ist ('holds a collection', gleiche Funktion); --take-ours geht.
definition-of-done: "Test: zwei Branches mit je einer neuen Notiz werden gemergt; danach ist keine der beiden Notizen verloren"
tags: []
blocked-by: []
related: []
follows: 01M4X5KN18G4VMHQAT10YA7KW7
commits: []
created-at: 2026-12-28T05:10:28Z
updated-at: 2026-12-28T05:11:34Z
updated-by: Berk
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

