---
id: 01MB271G1ZVNEK8SQC88MFVY5G
title: Der Diff neben einem Ticket findet auch Commits auf einem Sammel-Branch
status: testing
ready: true
creator: Berk
goal: "Wer ein Ticket oeffnet, das auf Abnahme wartet, sieht rechts immer dessen Code-Aenderungen, oder liest dort den wahren Grund, warum es keine gibt."
context: |-
  Berk am 30.12.2026: der Diff im Ticket klappt nicht immer, rechts steht 'No diff yet'.
  Ursache 1 (gemessen am 30.12.): ticketDiff in internal/tui/diffpane.go sucht einen Branch, der nach dem Ticket heisst, sonst nur Commits auf dem ausgecheckten Branch. Liegen mehrere Tickets auf einem Branch, findet es nichts, obwohl die Commits das Ticket nennen. Betroffen: R68J0X, 3ADC5S, BKHK32, JAS3WT.
  Ursache 2: bei 21 weiteren Tickets in human und signoff gibt es auf diesem Rechner gar keinen Commit. Entweder wurde der Code nie gepusht, oder das Ticket hat keinen Code (1BMR37 ist eine reine Pruefaufgabe). Die Meldung raet trotzdem, einen Branch zu pushen.
definition-of-done: "Nennt ein Commit auf irgendeinem lokalen oder Remote-Branch das Ticket, zeigt der Diff diese Commits, auch wenn der Branch anders heisst und nicht ausgecheckt ist; die Zeile darueber nennt den Branch; Test"
tags:
  - tui
blocked-by: []
related: []
commits:
  - 1807b625a7631c7614686bfd6a03c8c23a105712
  - 6102b25ac04099a1a6a0115a075c78970db3c853
  - 8d8891b716acb010086808ad43c26a4d61507c7e
  - cf5a3b239d069069e03b1b7766b9e2896f41ea4d
  - ba6c5d38fca9f7ca029a81521b84dd2f26e3e301
  - c8649a014177e82a4c65a33cb05550a3819f9584
created-at: 2026-12-30T00:54:13Z
updated-at: 2026-12-30T01:37:45Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
claimed-by: MFVY5G-worker
claimed-at: 2026-12-30T00:56:46Z
outcome-what: "Der Diff neben einem Ticket sucht dessen Commits auf HEAD und allen lokalen und Remote-Branches (core/gitrepo CommitsOnAnyBranch), zeigt nur die dieses Tickets, jede Kopie einmal, und nennt den Branch. Ohne Commit steht dort: Code auf einem anderen Rechner oder Ticket ohne Code."
outcome-why: "Gesucht wurde nur ein Branch mit dem Ticketnamen, sonst HEAD. Lagen mehrere Tickets auf einem Branch, fand der Diff nichts und riet zum Pushen."
outcome-resolves: "R68J0X, 3ADC5S, BKHK32 und JAS3WT zeigen im echten Repo ihren Code. Geprueft: gleichzeitige Aenderung (nur lesend), Fehlerwege (git-Fehler erscheint als rote Meldung), ungewoehnliche Eingaben (HEAD ohne Commit, kaputte ID, fehlende und abgekuerzte Commits, Kopien), Rechte (nur gepruefte IDs gehen an git). Offen fuer die Person: der Punkt 'seen by a person'."
executed-by: opus-5-6 medium
review-summary: none
round: 5
back-from: testing
back-by: lane
back-count: "0"
review-gaps: "Entfernt: eine unnoetige Listenkopie in CommitsOnAnyBranch. Gelassen: CommitsForTicket als eigene erste Suche, damit das Stempeln auf Tickets unberuehrt bleibt; BranchesNamingTicket als eigene Funktion, sie nennt alle Branches fuer eine Ablehnung und keine Commits."
test-verdict: "pass: core/gitrepo, internal/tui, core/release, internal/wintrap und der Manifest-Test gruen (RC=0) auf 8d8891b71, vet fuer Windows und macOS sauber; whole suite: not run yet. DoD 1-6 im Baum geprueft, 7 bleibt fuer die Person. Auf dem Demo-Board im Terminal (180 breit) gesehen: Code vom fremden Branch mit Branchname, eigener Branch wie bisher, 'No code found' ohne Commit. Fehlerweg: kaputte Branch-Refs und flacher Klon stoeren die Suche nicht; jaira move nach done stempelt keine Commits fremder Branches (exit 3). Schreibt nichts, daher keine zwei Schreiber."
hunt-verdict: "fail: bughunt done at ba6c5d38f, 1 Blocker (sameLines)"
---

# Der Diff neben einem Ticket findet auch Commits auf einem Sammel-Branch

## Definition of Done

- [x] Nennt ein Commit auf irgendeinem lokalen oder Remote-Branch das Ticket, zeigt der Diff diese Commits, auch wenn der Branch anders heisst und nicht ausgecheckt ist; die Zeile darueber nennt den Branch; Test
  proof: TestCommitsOnAnyBranch und TestCommitsOnAnyBranchKeepsTheOrderOfOneSecond (core/gitrepo), TestTicketDiffFindsCommitsOnABranchOfAnotherName (internal/tui)
- [x] Auf einem Sammel-Branch zeigt der Diff nur die Commits dieses Tickets, nicht die der anderen; Test
  proof: TestTicketDiffFindsCommitsOnABranchOfAnotherName: other.go eines anderen Tickets fehlt; TestCommitsOnAnyBranch/named_in_passing und /theirs_by_full_id...
- [x] Gibt es keinen Commit, sagt die Meldung verstaendlich beides: der Code liegt noch auf einem anderen Rechner, oder das Ticket hat keinen Code; Test
  proof: TestTicketDiffSaysWhyThereAreNoRows; nicht vorhandene notierte Commits: TestUnshowableCommitIsDiffUnavailableNotNoChanges
- [x] Ein Ticket mit eigenem Branch verhaelt sich wie bisher; Test
  proof: TestTicketDiffFindsCommitsOnABranchOfAnotherName, letzter Teil: eigener Branch gegen master, auch Commits ohne Ticketnamen
- [x] Das Oeffnen eines Tickets wird im jaira-Repo nicht spuerbar langsamer; Messung als Notiz
  proof: Notiz 'Messung im jaira-Repo': 4 bis 52 ms mehr je Oeffnen
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/MFVY5G.md
- [ ] seen by a person: ~/jaira-demo/demo-mfv.sh: beim Ticket mit Commits auf einem fremden Branch steht rechts der Code samt Branchname, beim Ticket ohne Code die Meldung 'No code found'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 00:57 · Berk** — Entscheidungen vor dem Bau: (1) CommitsForTicket bleibt unveraendert, weil damit Commits auf Tickets gestempelt werden; der Diff bekommt eine eigene Suche in core/gitrepo ueber HEAD plus alle lokalen und Remote-Branches. (2) Ein Commit, dessen Betreff nur andere Tickets im Klammerteil nennt, gehoert diesen und wird nicht gezeigt; ohne Ticket im Betreff zaehlt die Nennung im Text. Gemessen: von allen wartenden Tickets faellt so genau ein Commit weg (e7716c03b bei CXH98W). (3) Kopien (rebase, cherry-pick) erkennt man an Autor, Autorzeit und Betreff; gezeigt wird die auf dem ausgecheckten Branch, sonst die neueste. Patch-IDs waeren nach einem geloesten Konflikt verschieden. (4) Ein Ticket mit eigenem Branch geht den alten Weg, auch wenn der Branch schon gemerged ist.
- **2026-12-30 01:05 · Berk** — Messung im jaira-Repo (4479 Commits, 145 Branches), bestes von 5 Laeufen, alle wartenden Tickets ohne eigenen Branch: vorher 59-99 ms, jetzt 74-119 ms, also 4 bis 52 ms mehr je Oeffnen. Tickets mit eigenem Branch gehen den alten Weg. Von Hand geprueft, nur lesend: R68J0X und 3ADC5S zeigen Code von origin/feat/wfhpzt, JAS3WT und BKHK32 von feat/cn3sy9.
- **2026-12-30 01:05 · Berk** — Falle: jairas Sicherungsbranch jaira/board nennt in seinen Commits jedes Ticket mit der langen ID. Eine Suche nach der langen ID auf allen Branches zeigte darum bei fast jedem Ticket rund 50 fremde Dateien. Auf anderen Branches wird deshalb nur nach dem Kuerzel gesucht; ein Code-Commit mit nur der langen ID kommt in diesem Repo ausserhalb von HEAD nicht vor.
- **2026-12-30 01:05 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 01:06 · Berk** — critique: core/gitrepo/derive.go BranchesNamingTicket sucht auf fremden Branches noch nach der langen ID und nennt darum jaira/board als Ort der Arbeit (gemessen mit 01MAYSJ2YDZT2GK7RWE45AVTFV); wie CommitsOnAnyBranch nur das Kuerzel suchen
- **2026-12-30 01:06 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 01:09 · Berk** — Vorbestehend, nicht geaendert: CommitsForTicket gibt Commits derselben Sekunde auf HEAD in zufaelliger Reihenfolge zurueck (Go-Map vor rev-list). Der Diff kann dort nach einem Neuladen die Dateien anders ordnen.
- **2026-12-30 01:09 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 01:09 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 01:10 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 01:13 · Berk** — bughunt: change: blocker: core/gitrepo/anybranch.go:109-117 - class: two different commits of one branch that share author, author second and subject are taken for a rebased copy, and one is dropped; the switch keeps both only when both are on HEAD (rank 2), not when both lie on one other branch (rank 1), nor when one is an ancestor of the other. Example: feat/round holds one.go as 'feat(X): a' and two.go committed with 'git commit -C HEAD' (reuses message and author date), or two scripted 'fix(X): review findings' in one second: the pane shows two.go alone and says nothing, so a person accepts code they never saw. ran: scratch test through ticketDiff (files=[two.go]) and CommitsOnAnyBranch (1 of 2 on a branch, 2 of 2 on HEAD). No such pair is in this repository's own history today.
- **2026-12-30 01:13 · Berk** — bughunt: change: blocker: core/gitrepo/anybranch.go:104 with named.go:177 - class: the owner filter takes any six capitals or digits in a scope for a ticket handle, and does not see a handle written in small letters, while the search that found the commit ignores case; so a commit that does name the ticket is dropped, on HEAD too, where the pane showed it before this change. Examples: 'docs(README): a' with the handle in the body gives 'No code found ... no commit on any branch here belongs to X' for a commit on HEAD (same for SCHEMA, CONFIG, DOCKER); 'fix(ZZZZZ9, a3k9qp): both' is dropped for A3K9QP. The Commits block of the sign-off screen (internal/tui/signoff.go:133) uses CommitsForTicket and still lists it, so the two halves of one screen disagree. ran: scratch test through ticketDiff (README) and CommitsOnAnyBranch (small letters): 0 commits.
- **2026-12-30 01:13 · Berk** — bughunt: change: core/gitrepo/derive.go:149 and anybranch.go:47 - class: a commit on another branch that names the ticket by its full id only is no longer found, because the handle inside the id is no bounded reference; done on purpose to keep jaira/board out, but it drops real commits as well. Example: 'feat(01KZTT3XZ2YQBX93TTSR7BVRCT): a' on feat/other: BranchesNamingTicket returns none (before this change it named feat/other), and the pane says 'no commit on any branch here belongs to X'. Leaving out the snapshot branch by its ref would not lose them. Not a blocker: commits here are written with the handle. ran: scratch test of both functions.
- **2026-12-30 01:13 · Berk** — bughunt: change: core/gitrepo/anybranch.go:109-117 - class: work that reached HEAD in another shape than a one-to-one copy is shown twice, since a copy is known only by author, second and subject. Example: feat/other with 'feat(X): a' and 'fix(X): b' is squash-merged as 'feat(X): a (#12)' and the branch is kept, locally or on the remote: all 3 commits are returned, so every line stands in the pane twice and the +/- counts double; before this change only the squash commit was shown. Not a blocker: nothing is hidden, and the title names both places. ran: scratch test of CommitsOnAnyBranch (3 commits, here=true, branches=[feat/other]).
- **2026-12-30 01:14 · Berk** — bughunt: pre-existing: core/gitrepo/derive.go:82-104 - class: commits of one second on HEAD come back in a random order, because the shas are fed to rev-list out of a Go map and git keeps the given order on a tie. Example: four commits of one second (what a rebase makes) gave 3 different orders in 15 calls; each reload can reorder the files in the diff pane, and an open file, kept by its index (diffOpen), then becomes another one. The new anybranch.go passes this order on for commits on HEAD; its own test covers only commits on another branch. blame: 35d964511 (before the ticket); ran: scratch test. The jump of the open file: read.
- **2026-12-30 01:14 · Berk** — bughunt: pre-existing: core/gitrepo/branchdiff.go:85 and git.go Repo.Diff - class: the patch the pane parses follows the person's git config, so a setting that changes its form empties the pane with a false reason. Examples: diff.external set (as for difftastic) or color.ui=always: a ticket with its own unmerged branch reads 'No changes - merged already?'; color.ui=always also empties the commit fallback ('change no code'). TextDiff in the same package already passes --no-ext-diff --no-textconv --no-color. blame: f24323499 (before the ticket) for BranchDiff; Repo.Diff is not touched by the change; ran: scratch test through ticketDiff with each setting.
- **2026-12-30 01:14 · Berk** — bughunt: pre-existing: internal/tui/diffpane.go parseDiff - class: what a merge commit itself wrote is never shown, because git show heads it 'diff --cc <path>' and the parser starts a file only at 'diff --git '. Example: a merge on HEAD named 'fix(X): merge side, conflict settled' that settles a conflict in f gives 'No changes ... change no code'. blame: parseDiff is not touched by the change, and a merge on HEAD reached it before; ran: scratch test through ticketDiff.
- **2026-12-30 01:14 · Berk** — hunt report: 7 findings, 4 of them change (2 blockers), 3 pre-existing, all as notes on MFVY5G | read whole: core/gitrepo (all non-test files) with anybranch_test.go, internal/tui/diffpane.go; read as a diff: derive_test.go, diffpane_test.go; of internal/tui beyond diffpane.go only the places that call it | not checked: the rest of internal/tui as a unit, Windows (argument length limit with several hundred commits), git older than 2.43. The new and touched tests of both packages pass; the whole suites were not run
- **2026-12-30 01:14 · Berk** — waiting: Bug-Hunt (frischer Agent) since 02:14
- **2026-12-30 01:14 · Berk** — bughunt: done at 8d8891b71 - first hunt, 7 findings (4 change, 2 of them blockers, 3 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitrepo/anybranch.go core/gitrepo/anybranch_test.go core/gitrepo/derive.go core/gitrepo/derive_test.go core/release/notes/MFVY5G.md internal/tui/diffpane.go internal/tui/diffpane_test.go
- **2026-12-30 01:15 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 01:19 · Berk** — Nach dem Bug-Hunt geaendert, ersetzt die Entscheidungen (2) und (3) und die Notiz 'Falle': Fremd ist ein Commit nur, wenn sein Betreff andere Tickets nennt, die dieses Board kennt (Ref oder Datei); docs(README) oder fix(SHA256) zaehlt nicht. Kopie ist er nur, wenn keiner der beiden auf dem anderen aufbaut. Auf anderen Branches gilt wieder auch die lange ID; jairas Sicherungs-Commits fallen ueber ihren festen Betreff 'board: N ticket(s)' heraus. Neue Messung: 3 bis 49 ms mehr je Oeffnen.
- **2026-12-30 01:19 · Berk** — Kante, bleibt: Wurde ein Branch als ein Squash-Commit nach master gebracht und lebt er unter fremdem Namen weiter, zeigt der Diff den Code zweimal. Nichts fehlt, die Zeile darueber nennt beide Orte.
- **2026-12-30 01:20 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 01:20 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 01:20 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 01:20 · Berk** — waiting: Bug-Hunt der Korrektur (frischer Agent) since 02:20
- **2026-12-30 01:23 · Berk** — bughunt: change: blocker: core/gitrepo/anybranch.go:196 (isTicket, called from claimedByOthers:191) - class: another ticket's commit counts as this one's when this checkout does not know that other ticket: isTicket asks only refs/jaira/tickets and the files on disk, not the branch the commit sits on. Hits every board without a usable remote (no ticket refs) whose other ticket was filed on its own branch, and a clone that has not fetched the ticket refs. Example: no remote; ticket E4FER9 created and committed on feat/other together with 'feat(E4FER9): other', body 'follows Y6MXM0'; on master the diff of Y6MXM0 shows that commit as its own, on feat/other. New in cf5a3b239: before it, the scope alone excluded the commit. ran: jaira init/share/create in a repository without remote, then CommitsOnAnyBranch in a scratch test: 1 commit returned; control with the ticket file of E4FER9 on disk: 0 returned
- **2026-12-30 01:23 · Berk** — bughunt: change: blocker: core/gitrepo/anybranch.go:105 (twin matching, to 114) - class: two different commits with the same author, second and subject lose one when only one of them was copied elsewhere: the copy counts as twin of BOTH, because the test is only 'neither is an ancestor of the other'. Example: feat/x holds 'wip' (file a) and 'wip' (file b) of one second; cherry-pick either one to master or to feat/y; the result is that copy alone, and the other commit, which exists nowhere but on feat/x, is missing from the diff without a word. The new test covers only the case where both were copied. Same loss before cf5a3b239, still in lines of this change. Rare: no commits on the branches of this repository share author, second and subject today; blocker by the rule (wrong result), not by frequency. ran: scratch test, 4 variants (master/feat/y, first/second picked), 1 commit instead of 2 in all 4
- **2026-12-30 01:23 · Berk** — bughunt: change: blocker: core/gitrepo/anybranch.go:191 - class: a scope that names another ticket by its full id claims nothing: line 188 accepts this ticket's full id, line 191 looks only at six-character words (handleShape). Example: 'fix(01KZTT3XZ2YQBX93TTSRZZZZZ9): theirs', body 'like 7BVRCT', is shown as a commit of 7BVRCT although ZZZZZ9 is a known ticket; the same subject with the handle ZZZZZ9 is left out. Rare: no subject in this repository has a full id in its scope today; blocker by the rule (wrong result), not by frequency. ran: scratch test with both commits on one branch, only the full-id one returned
- **2026-12-30 01:23 · Berk** — hunt report: 3 findings, all change and blockers by the rule, as notes on MFVY5G; the first is the one a normal board can meet, the other two are rare | read as a diff since 8d8891b71: anybranch.go, anybranch_test.go, derive.go, diffpane_test.go, with their callers and helpers (ticketDiff, MergeBase, BranchSegments, HandlesInSubjects, the snapshot message); CommitsOnAnyBranch run over all 382 ticket refs of this repository: no error, 76 ms on average, 168 ms at most; the core/gitrepo tests pass | not checked: the internal/tui tests were not run; Windows not tried. Probe files left in the scratchpad folder hunt2-mfv, as told by whoever started me
- **2026-12-30 01:23 · Berk** — bughunt: done at cf5a3b239 - fix check, 3 findings (3 change, 3 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitrepo/anybranch.go core/gitrepo/anybranch_test.go core/gitrepo/derive.go core/gitrepo/derive_test.go core/release/notes/MFVY5G.md internal/tui/diffpane.go internal/tui/diffpane_test.go
- **2026-12-30 01:24 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 01:27 · Berk** — Endgueltige Regeln nach dem zweiten Bug-Hunt: Kopie nur bei gleichem Autor, gleicher Sekunde, gleichem Betreff UND denselben geaenderten Zeilen; so kann das Weglassen nie Code verstecken. Preis: eine Kopie, deren Zeilen sich durch einen Konflikt geaendert haben, steht zweimal da. Fremd ist ein Commit auch, wenn die Datei des anderen Tickets nur in ihm selbst liegt (Board ohne Remote) oder der Betreff die lange ID nennt. Im Zweifel wird gezeigt, nicht versteckt.
- **2026-12-30 01:27 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 01:27 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 01:27 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 01:27 · Berk** — waiting: Bug-Hunt der zweiten Korrektur (frischer Agent) since 02:27
- **2026-12-30 01:30 · Berk** — bughunt: change: blocker: core/gitrepo/anybranch.go:106 - class: two different commits of one ticket with the same author, second and subject that add or remove the same lines at different places of the same file pass for copies (sameLines drops the @@ positions), and one is left out, so its code is missing from the diff; also where one is the parent of the other and where both are on HEAD. ba6c5d38f brought it in: it replaced the check that a commit which builds on its twin is a second one (MergeBase) instead of adding sameLines to it. Example: on one branch, commit 1 adds "check()" to func a in f.go, commit 2 with the same subject and second adds "check()" to func b in f.go: 1 commit returned instead of 2, the added line shown once instead of twice; on HEAD CommitsForTicket gives 2 and CommitsOnAnyBranch 1. ran: scratch test through go test -overlay (new code 1 commit, cf5a3b239 2 commits)
- **2026-12-30 01:30 · Berk** — bughunt: change: core/gitrepo/anybranch.go:224 - class: another ticket's commit is taken for this one's when that ticket is known only by a file that is not in the commit itself (no ref, not on this disk): isTicket looks in the tree of the commit, not of the branch that holds it. Example: no remote; on branch work, commit 1 "fix(YYYYY8): x" mentions this ticket in its text, commit 2 adds .jaira/tickets/...YYYYY8-t.md; seen from master, commit 1 is shown as this ticket's code. An edge, not a blocker: it needs the code committed before the ticket file, and it shows too much, not too little. ran: scratch test through go test -overlay (1 commit returned, 0 expected; the same at cf5a3b239)
- **2026-12-30 01:30 · Berk** — hunt report: 2 findings, both change, 1 blocker, as notes on MFVY5G | read as a diff: anybranch.go and anybranch_test.go since cf5a3b239, with the functions they call in derive.go, named.go, git.go, branchdiff.go and the caller ticketDiff in diffpane.go; no module read whole (fix check) | not checked: the tui tests were not run, git other than the installed version was not tried
- **2026-12-30 01:30 · Berk** — bughunt: done at ba6c5d38f - fix check, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/gitrepo/anybranch.go core/gitrepo/anybranch_test.go core/gitrepo/derive.go core/gitrepo/derive_test.go core/release/notes/MFVY5G.md internal/tui/diffpane.go internal/tui/diffpane_test.go
- **2026-12-30 01:30 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 01:35 · Berk** — decision (worker 2026-12-30): Die Ursache aller Blocker war das Weglassen auf Verdacht. Das faellt weg: ein Commit fehlt im Diff nur noch, wenn derselbe Patch samt Umgebungszeilen schon dasteht und keiner auf dem anderen aufbaut, oder wenn der Betreff ein anderes Ticket nennt, das dieses Board nachweislich kennt. Im Zweifel wird gezeigt. Damit enden die Funde: was uebrig bleiben kann, zeigt zu viel und versteckt nichts; das ist eine Kante, kein Blocker.
- **2026-12-30 01:35 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 01:35 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 01:35 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 01:35 · Berk** — waiting: Bug-Hunt der dritten Korrektur (frischer Agent) since 02:35
- **2026-12-30 01:37 · Berk** — bughunt: change: blocker: core/gitrepo/anybranch.go:106 - class: copies are not matched one to one: one kept commit can stand in for several commits of another branch, and those are never compared with each other, so real code is left out; example: file with two identical blocks, feat/x adds the same line to block 1 and then to block 2 in two commits with the same author second and subject, only the first is cherry-picked to HEAD: both branch commits count as copies of the picked one, result is 1 commit, branches=[], and the change to block 2 is neither shown nor named. Reach: needs same second, same subject and same 3 context lines (scripted commits), but it is the class this correction set out to close; ran: go test -overlay probe TestHunt4/P4 (n=1, expected 2)
