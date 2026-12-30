---
id: 01MAXTTQCNVRWZZJKMWQ2XBQ9C
title: "Board in einem Unterordner des Repos: jedes neue oder geaenderte Ticket wird als geloescht gelesen und auf dem Remote geloescht"
status: done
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
commits:
  - 5d30b3aebdfce649fa0f41b26067664727de295e
  - 920e0004dd59af3ed47ecbeb8eb380858fadc8d8
  - 33b308310c6572da9e878d20af890a088237624b
created-at: 2026-12-28T08:03:50Z
updated-at: 2026-12-28T08:38:54Z
updated-by: alex
claimed-by: NVV6MG-1817859
claimed-at: 2026-12-28T08:04:43Z
outcome-what: "IsDeletion (core/gitref/local.go) verlangt einen leeren Baum als Beleg (cat-file -s <commit>^{tree} == 0); ReadMilestone, ReadMilestoneFileAt und LsTree lesen mit --full-tree. Runde 2: das Rezept der Release-Notiz nimmt den Remote, den jaira whoami nennt."
outcome-why: "git ls-tree zeigt in einem Unterordner nur Pfade darunter, also nichts; jeder Stand galt als Loeschung und der Ref wurde auf dem Remote geloescht."
outcome-resolves: "DoD 1-6, siehe Belege; Bughunt-Fund zum Remote im Rezept behoben."
executed-by: opus-5-6 medium
review-summary: "A board in a subfolder of the repository no longer loses tickets. Before sending, jaira asks git whether a ticket's state is a deletion. It did so with 'git ls-tree', which in a subfolder lists only that subfolder's paths, so every ticket looked empty and its ref was deleted on the remote. IsDeletion now asks for the size of the commit's tree and calls it a deletion only when git answers 0; a state git cannot read is no deletion. The other three ls-tree calls in core/gitref (two milestone readers, the listing the snapshot uses) now read from the top of the tree. New tests cover create, note, set, move, claim (online, and offline then fetch), delete, milestones, epics and the snapshot from a subfolder. The release note tells users to update and how to get lost tickets back. Checked in this review: the new tests pass, and with the old core/gitref each of them fails; a ticket lost with a 0.8.2 build came back with the recipe; a ticket 0.8.2 created offline was sent by the new build."
review-gaps: |-
  note: limit: a teammate still on 0.8.1 or 0.8.2 goes on deleting refs for everybody; this change cannot stop that build, the release note says to update every computer at once
  note: limit: lost tickets come back only in the clone that wrote them and only until git gc clears the commits; the release note says so
  note: elsewhere: core/gitref/gitref.go:1179 Landed counts a restored ticket as filed away, so a snapshot deletes its ref; there before this change, ticket CPBWXE
  note: elsewhere: core/snapshot/snapshot.go:152 a snapshot branch deleted on the remote makes every later snapshot fail; there before this change, ticket NHE8HV
stop-after-fix: "true"
hunt-verdict: "pass: bughunt done at 5d30b3aeb, 1 change (Rezept nannte origin) behoben, 2 pre-existing als CPBWXE und NHE8HV abgelegt; stop-after-fix, no hunt in round 2"
round: 2
back-from: testing
back-by: lane
back-count: 1
test-verdict: "pass: go build/vet, core/gitref, core/snapshot, core/refsync, core/release, wintrap, role-Pruefsumme und internal/cli (Subfolder, NoTicketFile, Milestone, Epic, Snapshot, Delete, Fetch) gruen (RC 0), neue Tests rot mit altem core/gitref; Binary im Board sub/deep: create auf dem Remote, zwei parallele note beide da, offline + fetch da, unlesbarer Baum gibt Exit 5 und laesst den Ref stehen; whole suite: not run yet (CI des PR)"
review-verdict: "accept: all six criteria are met, each new test fails without the fix, and the recovery recipe brought back a ticket lost with 0.8.2; no blocker found"
review-round: 2
review-check: "1. cd ~/projects/.worktrees/jaira-2xbq9c && T=$(mktemp -d) && export JAIRA_HOME=$T/home JAIRA_USER=probe && go build -o $T/jaira ./cmd/jaira && git init -q --bare $T/r.git && git clone -q $T/r.git $T/c && mkdir $T/c/sub && cd $T/c/sub && $T/jaira init  - it builds this change and makes a throwaway board in a subfolder; stay in this shell  2. $T/jaira create \"in a subfolder\" && $T/jaira fetch  - it says Created and then lists the ticket  3. git ls-remote origin \"refs/jaira/tickets/*\"  - one line with the ticket id; 0.8.2 left this empty  4. $T/jaira note <the six characters from step 2> \"still here\" && $T/jaira fetch  - the ticket is listed again  5. $T/jaira show <the six characters> | grep \"still here\"  - your note is printed  6. git ls-remote origin \"refs/jaira/tickets/*\"  - still one line, with another commit in front than in step 3"
review-verdict-gaps: |-
  note: limit: a teammate still on 0.8.1 or 0.8.2 goes on deleting refs for everybody; this change cannot stop that build, the release note says to update every computer at once
  note: limit: lost tickets come back only in the clone that wrote them and only until git gc clears the commits; the release note says so
  note: elsewhere: core/gitref/gitref.go:1179 Landed counts a restored ticket as filed away, so a snapshot deletes its ref; there before this change, ticket CPBWXE
  note: elsewhere: core/snapshot/snapshot.go:152 a snapshot branch deleted on the remote makes every later snapshot fail; there before this change, ticket NHE8HV
given-back: 0 before round 2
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
- **2026-12-28 08:20 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 08:20 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 08:21 · alex** — waiting: Tests der Pakete und Bughunt (Agent) since 08:21
- **2026-12-28 08:23 · alex** — bughunt: change: core/release/notes/2XBQ9C.md:2 - class: boards whose refs live on a remote other than origin (git config jaira.remote or the machine setting), the recovery line pushes to "origin" by name; example: jaira.remote=upstream, origin is the fork: "git push origin <commit>:refs/jaira/tickets/<id>" succeeds, "jaira fetch" then says "no tickets on refs yet" and the ticket stays lost until the same push goes to upstream; an edge, not a blocker: the commit is still there; ran: the recipe on a scratch repo with origin+upstream, push origin (exit 0, list empty), push upstream (ticket back)
- **2026-12-28 08:23 · alex** — bughunt: pre-existing: core/gitref/gitref.go:1179 - class: Landed takes any commit that ever touched the logbook or archive path for "is filed there", also the one that took the file out again, so a restored ticket counts as landed for good and core/snapshot/snapshot.go reap deletes its ref here and on the remote at every snapshot; example: logbook, push to master, jaira restore, push to master, jaira snapshot -> "landed and cleared from the refs: 9Z696E" while the ticket is on the board, git ls-remote shows no ref; from then on writes are not shared until somebody writes the ref again; blame: fe864ec705 (before the ticket), at the top of a repository too; ran: that sequence in a scratch repo
- **2026-12-28 08:23 · alex** — bughunt: pre-existing: core/snapshot/snapshot.go:152 - class: the snapshot branch is gone on the remote but still local: "couldn't find remote ref" is let through and the stale local branch is used as the lease, so the push is refused every time and nothing repairs it; example: git push origin :refs/heads/jaira/board, a ticket changes, jaira snapshot -> "the ticket moved since it was read: ... (stale info)" exit 1, again on every run, so no backup and no clearing of refs from this clone, unseen in the background run; blame: fe864ec705 (before the ticket); ran: jaira snapshot twice (exit 1, exit 1)
- **2026-12-28 08:23 · alex** — hunt report: 3 findings (1 change, an edge; 2 pre-existing), all notes on 2XBQ9C | read whole: core/gitref/gitref.go, core/gitref/local.go, core/snapshot/snapshot.go, the two new subfolder tests and the release note; core/refsync only at the callers of IsDeletion and the milestone readers; internal/cli only its new test file, not the package; the other tests of core/gitref and core/snapshot were run, not read | not checked: Windows, partial or SHA-256 clones, two writers in parallel (read only, not run). The hunter saw the ticket story by mistake (jaira show ran before the role was loaded), so this hunt was not blind
- **2026-12-28 08:23 · alex** — bughunt: done at 5d30b3aeb - 3 findings (1 change, 2 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/gitref/gitref.go core/gitref/local.go core/gitref/subfolder_test.go core/release/notes/2XBQ9C.md core/snapshot/snapshot_test.go internal/cli/subfolder_test.go
- **2026-12-28 08:24 · alex** — testing: aeltere Funde des Bughunts als CPBWXE (Landed/reap) und NHE8HV (Snapshot-Branch weg) abgelegt. Der change-Fund (Rezept nennt origin) ist kein Blocker, geht aber sofort zurueck: mit dem falschen Remote bliebe das Ticket verloren. stop-after-fix=true von mir gesetzt: eine Zeile Release-Notiz, kein Code.
- **2026-12-28 08:25 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 08:25 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 08:25 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 08:25 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 08:25 · alex** — waiting: go test ./core/refsync und die passenden Tests aus ./internal/cli since 08:25
- **2026-12-28 08:30 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 08:30 · alex** — waiting: review (eigener Tab, run-lane.sh) since 08:30
- **2026-12-28 08:36 · alex** — review: done at 33b308310
- **2026-12-28 08:36 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 08:37 · alex** — report: Board im Unterordner verliert keine Tickets mehr (IsDeletion verlangt einen leeren Baum, ls-tree mit --full-tree), Tests je Weg, Release-Notiz mit erprobtem Rezept | signoff, context 198k of 1000k, cache warm 60 min | offen: Abnahme durch eine Person (review-check, 6 Befehle), PR; whole suite: not run yet (CI des PR); CPBWXE (Snapshot loescht Ref eines zurueckgeholten Tickets) und NHE8HV neu im backlog; jaira 0.8.2 ist verfuegbar, hier laeuft 0.8.1, nichts aktualisiert
- **2026-12-28 08:37 · alex** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
