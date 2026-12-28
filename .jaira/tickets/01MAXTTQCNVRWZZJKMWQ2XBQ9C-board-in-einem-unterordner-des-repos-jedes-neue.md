---
id: 01MAXTTQCNVRWZZJKMWQ2XBQ9C
title: "Board in einem Unterordner des Repos: jedes neue oder geaenderte Ticket wird als geloescht gelesen und auf dem Remote geloescht"
status: critique
ready: true
creator: alex
assignee: alex
goal: "Auf einem Board, das nicht im obersten Ordner des Repositorys liegt, geht kein Ticket verloren."
context: |-
  DATENVERLUST in 0.8.1 und 0.8.2 (seit MHERA9, 92538c4fd). Boards im obersten Ordner sind nicht betroffen.
  Nachgestellt am 2026-12-28 mit der veroeffentlichten 0.8.1: Repo mit Remote, Board in sub/, 'jaira create' meldet 'Created ... On its ref' mit Exit 0. Danach ist das Ticket auf keinem Ref, weder hier noch auf dem Remote, und 'jaira list' ist leer.
  Ursache: IsDeletion in core/gitref/local.go ruft 'git ls-tree --name-only <commit>' ohne --full-tree. In einem Unterordner zeigt git nur Pfade darunter, also nichts; jeder Stand gilt als Loeschung, und beim Senden wird der Ref auf dem Remote geloescht.
  Derselbe Aufruf ohne --full-tree steht in core/gitref/gitref.go bei etwa 337 und 426 (Milestones, Epics). core/gitrepo/git.go:575 macht es richtig.
  Gefunden vom Bughunt von CFN1YW.
definition-of-done: "Auf einem Board in einem Unterordner ueberleben create, note, set, move, claim und fetch: das Ticket ist danach auf dem Ref hier und auf dem Remote; Test je Weg, ohne die Aenderung rot"
tags:
  - refs
  - core
blocked-by: []
related:
  - 01MASY0EJRATMDH2TF73CFN1YW
  - 01MASY05X6P152ZGE0N8MHERA9
commits: []
created-at: 2026-12-28T08:03:50Z
updated-at: 2026-12-28T08:20:00Z
updated-by: alex
claimed-by: NVV6MG-1817859
claimed-at: 2026-12-28T08:04:43Z
outcome-what: "IsDeletion (core/gitref/local.go) verlangt einen leeren Baum als Beleg (cat-file -s <commit>^{tree} == 0); ReadMilestone, ReadMilestoneFileAt und LsTree lesen mit --full-tree."
outcome-why: "git ls-tree zeigt in einem Unterordner nur Pfade darunter, also nichts; jeder Stand galt als Loeschung und der Ref wurde auf dem Remote geloescht."
outcome-resolves: "DoD 1-6: Tests je Weg, rot ohne die Aenderung; Milestones und Epics; Durchsicht als Notiz; Unlesbares ist keine Loeschung; Wiederherstellung ausprobiert und in der Release-Notiz. Geprueft: Nebenlaeufigkeit (nichts geaendert), Fehlerwege (Lesefehler = keine Loeschung), ungewoehnliche Eingaben (fehlender Baum/Commit), Rechte (nichts geaendert)."
executed-by: opus-5-6 medium
---

# Board in einem Unterordner des Repos: jedes neue oder geaenderte Ticket wird als geloescht gelesen und auf dem Remote geloescht

## Definition of Done

- [x] Auf einem Board in einem Unterordner ueberleben create, note, set, move, claim und fetch: das Ticket ist danach auf dem Ref hier und auf dem Remote; Test je Weg, ohne die Aenderung rot
  proof: internal/cli/subfolder_test.go: TestATicketCreatedInASubfolderIsThere, TestAWriteInASubfolderKeepsTheTicket (note, set, move, claim, je auch offline + fetch); alle rot mit dem alten core/gitref
- [x] Milestones und Epics auf so einem Board ebenso; Test
  proof: TestMilestonesAndEpicsInASubfolderAreKept (internal/cli), TestAMilestoneIsReadFromASubfolder (core/gitref)
- [x] Alle git-Aufrufe in core/gitref und core/refsync, die relativ zum Ordner antworten, sind durchgesehen; die Liste steht als Notiz am Ticket
  proof: Notiz 'Durchsicht der git-Aufrufe (DoD 3)' am Ticket
- [x] Ein Stand, der sich nicht lesen laesst, gilt nie als Loeschung; Test
  proof: core/gitref/subfolder_test.go TestOnlyAnEmptyTreeIsADeletion: fehlender Baum, fehlender Commit, leerer Name
- [x] Wie ein so verlorenes Ticket zurueckzuholen ist (unerreichbare Commits im Klon), ist ausprobiert und steht in der Release-Notiz
  proof: Notiz 'Wiederherstellen ausprobiert mit 0.8.1'; core/release/notes/2XBQ9C.md zweite Zeile
- [x] core/release/notes/<ID>.md als Zeile mit '- ! '
  proof: core/release/notes/2XBQ9C.md, zwei Zeilen mit '- ! '

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 08:04 · alex** — Teamlead 2026-12-28: eilig, Datenverlust in einer veroeffentlichten Version. Klein halten, nur dieser Fehler; das Ticket geht vor allen anderen Laeufen. Nachstellen nur in einem Wegwerf-Repo mit eigenem JAIRA_HOME.
- **2026-12-28 08:04 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 08:09 · alex** — Durchsicht der git-Aufrufe (DoD 3). Relativ zum Ordner antwortet nur 'git ls-tree <commit>' ohne --full-tree: IsDeletion (local.go), ReadMilestone, ReadMilestoneFileAt, LsTree (gitref.go) - alle vier behoben; LsTree liest nur core/snapshot, dort wurden im Unterordner alle Tickets bei jedem Lauf als neu gemeldet.
Absichtlich relativ und richtig: Landed (rev-list -- .jaira/logbook/..., .jaira/archive/...): Repo.Dir ist der Ordner des Boards, die Pfade liegen darunter.
Nicht relativ: '<rev>:<datei>' in show, cat-file --batch/--batch-check, rev-parse (relativ nur mit ./ oder ../ am Anfang); for-each-ref, update-ref, rev-list/merge-base/log ohne Pfad, hash-object --stdin, mktree, commit-tree, push, fetch, ls-remote, remote, config --local, symbolic-ref.
core/refsync ruft git nie selbst, alles geht ueber gitref.Repo.
- **2026-12-28 08:09 · alex** — IsDeletion fragt 'cat-file -s <commit>^{tree}' == 0 statt --full-tree an ls-tree zu haengen: das verlangt einen Beleg fuer die Loeschung, eine leere Ausgabe reicht nicht mehr. Wiederherstellen ausprobiert mit 0.8.1 im Wegwerf-Repo: neues Ticket und bestehendes, gepulltes Ticket nach 'note' waren weg; git fsck --unreachable + git push <commit>:refs/jaira/tickets/<id> + jaira fetch brachte beide zurueck, samt letzter Notiz, und spaetere Schreibvorgaenge gehen durch.
- **2026-12-28 08:11 · alex** — waiting: neue Tests in der heavy-Warteschlange (go test Subfolder|EmptyTree, gruen und mit altem Code rot) since 08:11
- **2026-12-28 08:17 · alex** — Teamlead 2026-12-28: kleine Laeufe dieses Tickets (auch Bughunt und Review) direkt ohne heavy, GOMAXPROCS=2 go test -p 1, einer nach dem anderen, kein -race; die ganze Suite laeuft in der CI des Pull Requests.
- **2026-12-28 08:20 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
