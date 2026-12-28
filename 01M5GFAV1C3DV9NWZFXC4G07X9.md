---
id: 01M5GFAV1C3DV9NWZFXC4G07X9
title: "Boards wie Lanes behandeln: von Hand anlegen, Lanes waehlen, beschreiben, teilen und global speichern"
status: critique
ready: true
creator: berkc
assignee: berkc
goal: "Boards wie Lanes: ein Board laesst sich im TUI und per CLI anlegen (Name, Pflicht-Beschreibung, Lanes aus Board und Katalog), landet im persoenlichen Katalog ~/.jaira/boards, aus dem jedes Repo Boards anlegen kann, und laesst sich mit dem Team teilen (publish) und uebernehmen (adopt)."
context: |-
  Wunsch von berkc am 22.10.2026: 'Regarding the Boards we need to handle them similar to the lanes, making it possible to create a board manually and pick lanes to include, write board description and also to share boards with the team or save shared boards. The boards are also saved globally, like for the tickets.'
  Heute: ein Board ist ein Ordner .jaira/boards/<name>/lanes/ mit description-Datei, nur im Repo (S0EG0M). Anlegen geht nur von Hand.
  Vorbild Lanes: persoenlicher Katalog ~/.jaira/lanes (lane.UserLanesDir, core/lane/lane.go:466), publish nach .jaira/shared/<du>/, adopt zurueck (internal/tui/lanes.go:484, :640). Fuer Boards gaebe es analog ~/.jaira/boards und .jaira/shared/<du>/boards/.
  Verwandt: Y2C9QN (Board aus Board-Typ mit einem Befehl, Beschreibung Pflicht), 57TDND (aktive Boards), 28C0QV (neue Lane auch in den Katalog), Ticket zum Board-Fenster auf b.
  Offen: 'saved globally, like for the tickets' - Tickets liegen auf Refs im Repo, nicht global; gemeint ist vermutlich der persoenliche Katalog wie bei Lanes. Bei berkc nachfragen.
definition-of-done: "Im TUI laesst sich ein Board anlegen: Name, Beschreibung (Pflicht), Lanes aus Katalog und Board ankreuzen; Test"
tags:
  - tui
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-10-22T00:14:19Z
updated-at: 2026-12-28T02:36:37Z
updated-by: Berk
claimed-by: merge-4g07x9
claimed-at: 2026-12-28T02:23:15Z
outcome-what: "Fix of the 3 findings at e6b5b21e7: a create removes nothing before the new files are complete and keeps foreign files (placeInto); colliding forced replaces retry, the last one stands (placeOver); only a bad lane choice is a usage error (ErrLanePick)."
outcome-why: "The first fix cleared leftovers of a deleted board before it knew it could write."
outcome-resolves: "DoD 1-9, proofs on the items; the rest as in the notes of the earlier rounds."
review-summary: "none"
review-gaps: "none: clearDst and newBoardDir folded into writeBoardDir/createBoardDir, no caller left behind"
test-verdict: "pass: affected tests green, parallel create tells the second one (exit 3), broken lane refused, form fits its window by test"
review-verdict: "Approve: all five DoD items are met by the diff, each with a test; go build, go vet and go test ./... pass; manual CLI run of create --lanes/types/publish/shared/adopt behaves as documented. No defects found; only minor notes."
review-round: 1
review-check: "1. cd into a scratch git repo, run 'git init' and 'jaira init', and 'export JAIRA_HOME=/tmp/jh' so your real ~/.jaira is untouched  2. jaira boards create video --lanes backlog,review,done --description \"Video work\"  -> says board created in .jaira/boards/video/lanes and 'Saved to your catalogue in /tmp/jh/boards/video'  3. jaira boards types -> a row 'video  catalogue  Video work' under 'code  shipped'  4. in a second scratch repo (same JAIRA_HOME): jaira boards create clips --type video --description Clips -> board with backlog → review → done  5. back in the first repo: jaira boards publish video -> path .jaira/shared/<you>/boards/video; run it again -> refused, exit 3  6. jaira boards shared -> lists video with its lanes and path  7. export JAIRA_HOME=/tmp/jh2; jaira boards adopt <that path> -> 'adopted /tmp/jh2/boards/video'  8. jaira (TUI) -> open the lane settings screen, press B -> 'New board' form; type a name, tab, a description, tab, space to untick a lane, enter -> message 'board <name> created with N lanes; saved to your catalogue, ...'  9. jaira boards -> the new board is listed with its description"
round: 4
back-from: testing
back-by: lane
back-count: 2
executed-by: opus-5-6
hunt-verdict: "fail: bughunt done at e6b5b21e7, 3 change, 1 blocker (create removes leftovers before it can write)"
---

# Boards wie Lanes behandeln: von Hand anlegen, Lanes waehlen, beschreiben, teilen und global speichern

## Definition of Done

- [x] Im TUI laesst sich ein Board anlegen: Name, Beschreibung (Pflicht), Lanes aus Katalog und Board ankreuzen; Test
  proof: internal/tui/newboard.go formKey/createBoard; TestLaneScreenCreatesABoardFromTheForm
- [x] Ein Board landet auch im persoenlichen Katalog und ist in jedem Repo waehlbar; Test mit JAIRA_HOME
  proof: core/lane/boardshare.go SaveToCatalogue, boardtypes.go BoardTypes/typeLanes read UserBoardsDir; TestBoardInTheCatalogueIsATypeInEveryRepository (JAIRA_HOME)
- [x] publish/adopt fuer Boards wie fuer Lanes; Test
  proof: core/lane/boardshare.go PublishBoard/SharedBoards/AdoptBoard; TestPublishAndAdoptBoard
- [x] Release-Note-Zeile in core/release/notes/<ID>.md
  proof: core/release/notes/4G07X9.md
- [x] Per CLI ohne TUI: 'jaira boards create --lanes a,b' waehlt Lanes, 'boards publish|shared|adopt' teilen und uebernehmen, alles mit --json; Test
  proof: internal/cli/boards.go create --lanes, publish/shared/adopt; TestBoardsPickSaveShareAndAdoptFromTheCLI
- [x] A board keeps its rule for new tickets (the file new-tickets) on every way it is copied: publish, adopt, saving to the catalogue, create --type; a board without the file gets none; Test
  proof: core/lane/boardtypes.go writeBoardDir/boardType, core/lane/boardshare.go SaveBoard; TestABoardKeepsItsRuleForNewTicketsOnEveryCopy
- [x] When the board was created but could not be saved to the catalogue, 'jaira boards create' succeeds (exit 0) and names the failed save on stderr and in --json; Test
  proof: internal/cli/boards.go newBoardsCreateCmd; TestBoardsCreateSurvivesACatalogueItCannotWrite
- [x] Creating, saving, publishing and adopting a board is all or nothing: of two at once one wins whole and the other is told, a failed write leaves what was there, a lane file that does not load is refused by name; Test
  proof: core/lane/boardtypes.go createBoardDir/writeBoardDir/placeNew/placeOver/placeInto, core/lane/boardshare.go allLanesLoaded; TestOneOfManyParallelBoardsWins, TestAFailedWriteLeavesTheBoardThatWasThere, TestABoardWithABrokenLaneIsNotCopied, TestANewBoardInADirectoryThatHoldsNoBoard
- [x] The create form offers every lane where 'jaira lanes add' would place it (never behind the terminal lane) and keeps cursor, refusal and key hints on screen at any window size; Test
  proof: core/lane/boardtypes.go PickableLanes, internal/tui/newboard.go renderBoardForm; TestPickableLanesStandWhereTicketsReachThem, TestBoardFormFitsItsWindow

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/lane/boardtypes.go: UserBoardsDir (~/.jaira/boards), BoardTypes/typeLanes read shipped types then the catalogue; CreateBoardWithLanes picks lanes from today's board + Installable; SaveBoard copies a repo board into a board-type dir
- [x] core/lane: PublishBoard -> .jaira/shared/<you>/boards/<name>/, SharedBoards lists, AdoptBoard validates then copies into the catalogue
- [x] internal/cli/boards.go: create --lanes, create saves to catalogue, publish/shared/adopt, all --json
- [x] TUI: B in the lane settings screen opens a create-board form (name, description, lane checklist)
- [x] tests + release note + docs/COMMANDS.md

## Progress
- **2026-10-30 01:56 · berkc** — berkc 30.10.2026 (Frage 3/13): Boards und Default-Lanes sollen an einer Stelle global liegen, damit ein 'jaira update' sie fuer alle Sessions und Repos auf einmal aktualisiert und Repo-eigene Lanes nicht ueberschrieben werden. 'global wie Tickets' meint den persoenlichen Katalog ~/.jaira, nicht die Refs. Baut auf Y2C9QN auf (boards create/types, Branch feat/Y2C9QN-boards-create, noch nicht gemergt).
- **2026-10-30 01:59 · berkc** — Blocked-by Y2C9QN (reasoning): this work is built on branch feat/Y2C9QN-boards-create (jaira boards create/types, core/lane/boardtypes.go), not yet on master. Branch feat/4G07X9-boards-catalogue is based on origin/feat/Y2C9QN-boards-create; its PR must land after Y2C9QN's. Not set as blocked_by field so the ticket can run its lanes now.
- **2026-10-30 01:59 · berkc** — Brainstorm. What the code shows: a board is .jaira/boards/<name>/lanes/ (description, order, <id>.md) in one repo only (core/lane/boards.go). Y2C9QN adds board types: embedded dirs core/lane/boardtypes/<type>/ of the same shape, 'jaira boards create --type'. Lanes have a personal catalogue ~/.jaira/lanes (lane.UserLanesDir, honours JAIRA_HOME), 'jaira lanes publish' -> .jaira/shared/<you>/<id>.md, 'jaira lanes adopt <path>' -> catalogue (core/lane/share.go). Nothing for boards. Options: (A) catalogue board = a board-type-shaped dir ~/.jaira/boards/<name>/ with full lane copies; 'boards types' and 'boards create --type' read shipped types plus the catalogue; create also saves into the catalogue; publish/adopt via .jaira/shared/<you>/boards/<name>/. Reuses typeLanes/CreateBoard; repo boards stay copies, never overwritten. (B) repo boards reference the catalogue live (no copy): one edit reaches every repo, but a clone without the person's ~/.jaira shows no lanes - breaks 'teammate clones and sees same state'. (C) jaira update syncs catalogue boards into every repo board: needs shipped-version tracking (master's core/shipped, not on this base) and overwrites repo-owned lanes - against the 30.10 note. Choose A.
- **2026-10-30 01:59 · berkc** — Decisions settled (disagree at review): 1) 'global/jaira update for all repos' per 30.10 note = one place, ~/.jaira/boards: every repo's 'boards types' and 'boards create --type' read it live, and shipped types live in the binary, so updating the binary or the catalogue reaches every repo at once; repo boards are copies and are never rewritten. 2) A shipped type's name wins over a catalogue board of the same name (create does not save a catalogue copy under it), so a binary update is never shadowed. 3) CLI picks lanes with 'boards create --lanes a,b' (resolved: today's board's file, then catalogue, then built-in). 4) TUI: a create-board form opened with B from the lane settings screen (free key there), not from the b board window - that window and board switching belong to KVMG0K, which can open the same form later. 5) publish/adopt for boards are CLI only (boards publish/shared/adopt, all with --json); the TUI lane screen's p/a stay lane-only to keep the change small.
- **2026-10-30 02:00 · berkc** — Moved ideas -> brainstorm with --force: the ideas lane exists on master (.jaira/lanes/ideas.md) but not on the Y2C9QN base this worktree is on, so jaira here reads the ticket as in an unknown lane. No gate other than that was overridden.
- **2026-10-30 02:04 · berkc** — Found out: lane.Shared globs .jaira/shared/*/*.md, so published boards go one level deeper (shared/<who>/boards/<name>/) and are never read as shared lanes (asserted in TestPublishAndAdoptBoard). Catalogue boards hold every lane file (built-ins materialised), so a published/adopted board needs nothing else. Installable lists built-ins before catalogue lanes, so for a picked id the built-in wins over a catalogue lane of the same id - same as 'jaira lanes add'.
- **2026-10-30 02:13 · berkc** — critique pass 1: read whole diff. Let stand: catalogue save on every create (DoD 2 asks for it; a board built from catalogue type X under name Y adds Y - accepted, it is a copy the person named); clearDst in boardshare.go is the directory counterpart of copyLane's file-level overwrite refusal in share.go, not a duplicate; I/O errors from CreateBoardWithLanes reported as exit 2 - accepted, minor.
- **2026-10-30 02:29 · berkc** — review (fresh context): approve, no blockers. go build/vet/test ./... green; manual CLI run of boards create --lanes, types, publish/shared/adopt in a scratch repo with JAIRA_HOME matched the docs. Notes in review-gaps (CLI exit 1 when catalogue save fails after the board was written; unknown_lane code covers non-lane errors; adoptable catalogue type named default; no reorder in TUI form; PR must land after Y2C9QN).
- **2026-10-30 21:39 · berkc** — berkc 30.10.2026: Die Taste B auf der Lane-Seite ist nicht gewuenscht - Boards bekommen eine eigene Settings-Seite unter 'Lanes' (Ticket 1Z6MRY). CLI-Teil (boards create mit Katalog, publish/shared/adopt) bleibt wie gebaut; der B-Form-Teil wird von 1Z6MRY ersetzt.
- **2026-12-28 02:23 · Berk** — Merged origin/master (745dbba29), sent back to in-progress. Y2C9QN is on master with identical code; its ticket file and release note were dropped from this branch. Everything else of this ticket is still missing on master and stays. New on master since the old review: a board has a file new-tickets (ZTP6AP: which lanes take new tickets). SaveBoard, publish, adopt and create --type write only lanes, order and description, so a shared board silently loses that rule. Fixing that here.
- **2026-12-28 02:25 · Berk** — worked: in-progress on opus-5-6 (by jaira move)
- **2026-12-28 02:25 · Berk** — critique round after the merge (merge-4g07x9): read the merge resolution and 1f9e4ae9f. Rejected as findings: a lock on the catalogue (lanes have none either); core/lane/defaultboard.go does not save boards, it only names lanes for init, so SaveBoard duplicates nothing on master.
- **2026-12-28 02:28 · Berk** — bughunt: change: blocker: core/lane/boardshare.go:87 (SaveToCatalogue) - class: cleanup deletes a directory this call did not write; os.RemoveAll(dst) runs on every SaveBoard error, also when SaveBoard refused with ErrBoardExists because another process created dst after the os.Stat above. Example: two parallel "jaira boards create r1 --description x" in two repositories with the same JAIRA_HOME: one prints "Saved to your catalogue", the other deletes that copy, both exit 0. ran: 60 parallel pairs, catalogue copy gone in 30, "not saved" warning in 38
- **2026-12-28 02:28 · Berk** — bughunt: change: blocker: core/lane/boardshare.go:31 (SaveBoard, through PublishBoard) - class: LoadBoard drops a lane it cannot read or parse and only puts it in set.Warnings; SaveBoard ignores set.Warnings and copies the shortened board as a success. Example: .jaira/boards/pub/lanes/review.md is broken, "jaira boards publish pub --force" exits 0 without a warning and replaces the good earlier publish with one that has no review lane. ran: publish, break review.md, publish --force, boards shared shows backlog, todo, done
- **2026-12-28 02:28 · Berk** — bughunt: change: blocker: internal/tui/newboard.go:154 (createBoard; list order from core/lane/boardtypes.go PickableLanes) - class: a lane ticked in the B form that is not on the current board is always appended at the end, after the terminal lane, and the form cannot reorder, so no ticket reaches it. Example: tick Critique: order becomes ... signoff done blocked critique, and next_lane of a ticket in in-progress is review, so critique never runs. "jaira lanes add critique" places the same lane after in-progress. ran: form in tmux, then create/move/show --json on the new board
- **2026-12-28 02:28 · Berk** — bughunt: change: core/lane/boardshare.go:44 and :176 (SaveBoard, AdoptBoard; clearDst + writeBoardDir) - class: a replace that removes the old directory before the new one is written, and no cleanup when the write fails. Examples: publish --force or adopt --force with a failing write: the old copy is gone, a truncated one without order is left, exit 2; a first publish that fails leaves a partial directory, and the retry is refused as already exists (exit 3) until --force. ran: the commands under ulimit -f 2 with a 10 KB lane file. Not marked blocker because it needs a failing disk write; with --force it does lose the old copy
- **2026-12-28 02:28 · Berk** — bughunt: change: internal/tui/newboard.go:160 (renderBoardForm), internal/tui/lanes.go:912 - class: the form is drawn below the full lane board and never scrolls or uses the height, so whatever does not fit is cut off. Example: 80x24 with the shipped lanes shows only the first checklist row; the cursor, the error line and the key hints are off screen, so enter with a bad name looks like nothing happened. ran: tmux 80x24, 14 x j, then enter
- **2026-12-28 02:28 · Berk** — bughunt: change: core/lane/boardtypes.go:293 (writeBoardDir) with newBoardDir:276 - class: files left in a lanes directory that has no *.md are taken over by the new board; nil newTickets writes nothing and does not remove an old new-tickets file. Example: .jaira/boards/st/lanes/ holds only new-tickets "todo: goal"; "boards create st --lanes backlog,done" exits 0 and keeps that rule, for a lane the board does not have. ran: exactly that
- **2026-12-28 02:28 · Berk** — bughunt: change: internal/cli/boards.go:302 (boards adopt) - class: every ErrBoardExists gets the hint "use --force to overwrite", also the refusal of a shipped type name, which --force never lifts. Example: adopt of a published board named code says use --force; with --force the same message, exit 3. ran: both
- **2026-12-28 02:28 · Berk** — bughunt: change: internal/cli/boards.go:132 - class: --lanes is tested by its value, not by whether it was given, so an empty value counts as absent. Example: boards create em --lanes "" (an unset shell variable) builds the full code board and exits 0 instead of refusing. ran: exactly that
- **2026-12-28 02:28 · Berk** — hunt report: 8 findings, all change, 3 of them blockers, 0 pre-existing, all notes on 4G07X9 | read whole: core/lane/boardshare.go, core/lane/boardtypes.go, core/lane/boards.go, internal/cli/boards.go, internal/tui/newboard.go; read only as a diff plus the called functions: internal/tui/lanes.go, internal/tui/model.go; test files not read | not checked: Windows; the two large TUI files as a whole and the tests, so they are left out of the files list below and a next hunt reads them. The hunter saw the ticket story (jaira show ran before the role text was read), so this was not a fully blind hunt; every finding was reproduced by running it
- **2026-12-28 02:28 · Berk** — bughunt: done at 1f9e4ae9f - 8 findings (8 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/lane/boardshare.go core/lane/boardtypes.go core/release/notes/4G07X9.md docs/COMMANDS.md internal/cli/boards.go internal/tui/newboard.go
- **2026-12-28 02:29 · Berk** — testing: class: two creates of one board name at the same time both report success (newBoardDir checks, then writes, without a lock) - same cause as the hunt's first blocker; example: two parallel 'boards create p --lanes backlog,done' with descriptions A and B in one repo: both exit 0, B stays. fix: create under the store lock, put the finished directory in place with one rename.
- **2026-12-28 02:31 · Berk** — worked: in-progress on opus-5-6 (by jaira move)
- **2026-12-28 02:32 · Berk** — critique round 2: the 8 hunt findings and the parallel create are answered at their cause in e6b5b21e7 (one write path, writeBoardDir, for create/save/publish/adopt). Left: a plain rename and no fsync, as elsewhere for directories.
- **2026-12-28 02:34 · Berk** — bughunt: change: blocker: core/lane/boardtypes.go:300 (with :346-351) - class: a lanes directory that holds no lane file but anything else (.gitkeep, .DS_Store, an editor backup; by reading also a lanes directory that is a symlink) can never become a board, and create deletes files before it knows it can write; example: .jaira/boards/docs/lanes/ with .gitkeep, description and order: 'boards create docs' answers 'board already exists' with exit 3 although 'jaira boards' does not list docs, and description and order are gone afterwards. Same loss on any other failed write: with .jaira/boards/ww not writable, create exits 1 and the description in ww/lanes is deleted; ran: jaira boards create docs --description d (exit 3, only .gitkeep left)
- **2026-12-28 02:34 · Berk** — bughunt: change: core/lane/boardtypes.go:357-364 - class: replacing a board directory (overwrite) takes no lock, unlike createBoardDir, so of several forced writes to one destination some fail with a raw rename error; reached by boards publish --force and, by reading, boards adopt --force; example: two 'boards publish p1 --force' at once, one exits 2 with 'rename ... directory not empty' although --force was given; the published board stayed whole; ran: 8 parallel 'jaira boards publish p1 --force', 12 rounds (7 of 96 exit 2)
- **2026-12-28 02:34 · Berk** — bughunt: change: internal/cli/boards.go:150 - class: every error of CreateBoardWithLanes other than ErrBoardExists is reported as a wrong lane, also a failed write and, by reading, a lock timeout; example: .jaira/boards/ro not writable: 'boards create ro --lanes backlog,done --json' gives reason unknown_lane, exit 2, for 'permission denied', while the same create without --lanes gives reason error, exit 1; ran: both commands
- **2026-12-28 02:34 · Berk** — hunt report: 3 findings, all change (1 blocker), as notes on 4G07X9 | read whole: internal/tui/lanes.go; read as a diff since 1f9e4ae9f: core/lane/boardshare.go, core/lane/boardtypes.go, internal/cli/boards.go, internal/tui/newboard.go, docs/COMMANDS.md | not read whole although new to the list: internal/tui/model.go (2883 lines; only the ticket's lines and the key dispatch down to the lane screen); of the changed test files only the test names; the TUI form was read, not run; no Windows or macOS run
- **2026-12-28 02:34 · Berk** — bughunt: done at e6b5b21e7 - 3 findings (3 change, 0 pre-existing) in 6 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/lane/boardshare.go core/lane/boardshare_test.go core/lane/boardtypes.go core/release/notes/4G07X9.md docs/COMMANDS.md internal/cli/boards.go internal/cli/boards_test.go internal/tui/lanes.go internal/tui/model.go internal/tui/newboard.go internal/tui/newboard_test.go
- **2026-12-28 02:36 · Berk** — worked: in-progress on opus-5-6 (by jaira move)
- **2026-12-28 02:36 · Berk** — critique round 3: the three findings at e6b5b21e7 are answered; three small place functions instead of one with flags, because create, save and replace differ in what may be there already.
