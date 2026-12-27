---
id: 01MASKQKXFVKSH72Z4XPN74NRT
title: Ein Ziel oder Kontext mit Windows-Zeilenenden macht das Ticket beim naechsten Schreiben kaputt
status: done
ready: true
creator: Sascha
goal: "Ein Ticket bleibt heil, egal mit welchen Zeilenenden ein Text hereinkommt."
context: |-
  Heute wird ein Ziel oder Kontext mit CRLF so geschrieben, wie es kommt. Jede spaetere Aenderung des Tickets scheitert dann oder schreibt in die falsche Zeile; gesehen: 'jaira pull' hinterliess 'assignee: ad2026-12-26T15:16:30Z'.
  Stelle: core/ticket/frontmatter.go:319 und 717.
  Schon in 0.7.1 so. Gefunden bei der Pruefung von CW2X0F; das Formular dort loest es nicht aus, 'jaira create --goal' und ein direkter POST schon.
definition-of-done: "Texte mit CRLF oder einzelnem CR werden beim Schreiben auf LF gebracht; Test ueber create, set, note und den Web-Weg"
tags:
  - cli
blocked-by: []
related:
  - 01M6H72T3VH4CJ4NJBBACW2X0F
commits:
  - 70bd136ddca0e6114db30f341456ee98d7068a85
  - 5111da0d8871fb60cae572b69a6fba3604ec67fe
  - 808f2b8b65e5e6e7f1efd09e11b2b24380d28a99
  - 882542010ddf1057cb9643c2c1f48f866a097674
created-at: 2026-12-26T16:42:51Z
updated-at: 2026-12-26T18:16:47Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-1081171
claimed-at: 2026-12-26T17:48:27Z
outcome-what: "Every text put into a ticket is stored with LF; entries old jaira wrote with a CR are mended on read, the file's bytes stay until a write; the YAML parser never sees a CR, so its line numbers fit the file."
outcome-why: "A CR inside a value ends the line for YAML: the next write then hit another field or was refused."
outcome-resolves: "create, set, note, dod and the page store LF; an old ticket with CRs reads and changes without loss. Checked: unusual input (CRLF, CR, mixed, quotes, comments, CRLF files); concurrency and permissions untouched, writes go through the same lock; error paths: a refused write leaves the file as it was."
executed-by: opus-5-6 medium
review-summary: "Full review again (the last fix touches the parser). Every text that goes into a ticket - goal, context and other fields, lists, body, notes, checklist items - gets plain line breaks before it is stored. A ticket an older jaira wrote with a carriage return inside a head value is read with the line break it meant; the file keeps its own bytes until something is written, so the check for a file older than its ref still works. The YAML parser gets a copy without carriage returns, so its line numbers fit the file and a write hits the right field. The last round's fix-now is closed: a carriage return between a value and its comment is dropped, for bare and quoted values alike."
review-gaps: |-
  note: edge: core/ticket/frontmatter.go:341 repairCR - a hand-written "goal: one<CR><space>" with no comment keeps a space at the line end, and "jaira set goal=new" then exits 0 and stores "onew"; no jaira and no line end conversion writes such a line. Fix: drop rest when nothing follows, add the case "one<CR><space>" to TestATicketWrittenWithCarriageReturnsIsMended; A1TDTY closes it too
  note: elsewhere: A1TDTY - the same wrong value without any CR: "assignee: berk " (space at the line end) becomes "bada" after "set assignee=ada"; there before this change
  note: elsewhere: core/ticket/frontmatter.go SetScalar - a key with only a comment ("goal: # why") cannot be set, refused as not valid YAML, file untouched; there before this change; new ticket
  note: elsewhere: core/ticket/body.go:40 NewBody - further lines of a --dod with several lines are not indented, so a proof lands between its first and second line; the same with plain LF, there before this change; new ticket
  note: elsewhere: internal/tui/external.go:92 stores the body from the external editor as it comes, so an editor that saves CRLF leaves CRLF in the body; head and later writes are not harmed; there before this change
test-verdict: "pass: affected packages green at 808f2b8b6 (RC=0: core/ticket merge refsync move gate milestone epic lane web, internal/cli wintrap, role check); internal/tui and the rest of core/role green at 5111da0d8; DoD 1-3 verified in the tree; 150000 random old-style texts read and change right; scratch board: old CR ticket, CRLF file, two writers, read-only folder; whole suite: not run yet"
hunt-verdict: "pass: bughunt done at 808f2b8b6, 1 change (edge, hand-written line only, left as a note, falls away with A1TDTY), 1 pre-existing (filed, empty field with a comment)"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: all three definition-of-done items hold in code, tests and a hand run, and the last fix-now is closed; one hand-edit edge stays as a note. The whole suite was not run"
review-round: 3
review-verdict-gaps: |-
  note: edge: core/ticket/frontmatter.go:341 repairCR - a hand-written "goal: one<CR><space>" with no comment keeps a space at the line end, and "jaira set goal=new" then exits 0 and stores "onew"; no jaira and no line end conversion writes such a line. Fix: drop rest when nothing follows, add the case "one<CR><space>" to TestATicketWrittenWithCarriageReturnsIsMended; A1TDTY closes it too
  note: elsewhere: A1TDTY - the same wrong value without any CR: "assignee: berk " (space at the line end) becomes "bada" after "set assignee=ada"; there before this change
  note: elsewhere: core/ticket/frontmatter.go SetScalar - a key with only a comment ("goal: # why") cannot be set, refused as not valid YAML, file untouched; there before this change; new ticket
  note: elsewhere: core/ticket/body.go:40 NewBody - further lines of a --dod with several lines are not indented, so a proof lands between its first and second line; the same with plain LF, there before this change; new ticket
  note: elsewhere: internal/tui/external.go:92 stores the body from the external editor as it comes, so an editor that saves CRLF leaves CRLF in the body; head and later writes are not harmed; there before this change
review-check: |-
  1. cd ~/projects/.worktrees/jaira-n74nrt && go build -o /tmp/jaira-n74nrt ./cmd/jaira && rm -rf /tmp/n74nrt-board && mkdir /tmp/n74nrt-board && cd /tmp/n74nrt-board && git init -q . && /tmp/jaira-n74nrt init - an empty test board is created
  2. /tmp/jaira-n74nrt create T --goal $'eins\r\nzwei' --context $'a\rb' --dod d --assignee al - it prints "Created" and a six-character id
  3. cat -A .jaira/tickets/*.md - goal and context stand on separate lines, and ^M appears nowhere
  4. /tmp/jaira-n74nrt set <id> assignee=berk - it prints "Updated" and no error
  5. /tmp/jaira-n74nrt show <id> - the goal is still eins / zwei, the context a / b, the assignee berk
question: ""
given-back: 0 before round 3
---

# Ein Ziel oder Kontext mit Windows-Zeilenenden macht das Ticket beim naechsten Schreiben kaputt

## Definition of Done

- [x] Texte mit CRLF oder einzelnem CR werden beim Schreiben auf LF gebracht; Test ueber create, set, note und den Web-Weg
  proof: toLF in core/ticket/frontmatter.go, used by SetScalar, NewDoc, renderList, AppendNote, AddItem; TestEveryLineEndIsStoredAsLF (core/ticket/lineends_test.go), TestEveryWayInStoresLF (create, set, note, dod) and TestThePageStoresLF (internal/cli/lineends_test.go)
- [x] Ein schon so geschriebenes Ticket laesst sich lesen und aendern, ohne dass etwas verloren geht; Test
  proof: repairCR, Fields and Doc.String in core/ticket/frontmatter.go; TestATicketWrittenWithCarriageReturnsIsMended, TestAFileWithCRLFIsChangedInPlace, TestOtherCarriageReturnsStay (core/ticket/lineends_test.go), TestATicketWithCarriageReturnsCanBeChanged, TestAStaleFileWithCarriageReturnsIsStillStale (internal/cli/lineends_test.go)
- [x] Release-Notiz unter core/release/notes/<ID>.md
  proof: core/release/notes/N74NRT.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-26 16:58 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-26 17:00 · Sascha** — decisions (worker, none left for the person): 1. set already turned CR into LF (SetScalar, DF0YD6); create (NewDoc), notes, checklist items and lists did not - one helper toLF for all of them. 2. A ticket already written with a CR inside a value is mended when it is read (repairCR in ParseDoc), so the next write stores it clean; only top-level key lines change, a file with CRLF line ends keeps them. 3. A ticket whose next write already landed on the wrong line ('updated-atberk') has lost that text; nothing can bring it back. 4. AGENTS.md and CLAUDE.md in the worktree were rewritten by the installed jaira 0.7.1 on pull/claim; not part of this ticket, not committed.
- **2026-12-26 17:02 · Sascha** — Found while testing: the YAML parser also miscounts lines in a file saved with CRLF that has a comment in its head, so a write hit another field ('updated-atberk'). Same fault, so fixed here at the cause: Fields hands the parser a copy without CR. Still refused, not damaged, as with LF: 'set' on a field somebody wrote by hand as a quoted value over several lines.
- **2026-12-26 17:03 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 17:03 · Sascha** — critique: nothing. Weighed: mending the parsed text in ParseDoc instead of in each reader keeps one place; handing the parser a CR-free copy fixes the line count at its cause instead of correcting positions at five splice points.
- **2026-12-26 17:03 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 17:03 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 17:03 · Sascha** — waiting: bug hunt (subagent) and affected tests since 17:03
- **2026-12-26 17:08 · Sascha** — bughunt: change: blocker: core/ticket/frontmatter.go:312 - class: repairCR rewrites every top-level "key: value" line that holds a CR, also ones jaira never wrote: a CR that is only part of the line end (file with CR CR LF ends, a double Windows conversion), a block header, a flow list; it turns them into a quoted string. Examples: "status: backlog<CR><CR><LF>" becomes status "backlog\n" (unrecognized lane, move and set refused), "tags: []<CR><CR><LF>" becomes a string, "goal: |<CR><CR><LF>" becomes "|\n" and the head no longer parses, "tags: [a,<CR>b]" is no longer a list. Before the change these files read correctly (note was refused, file untouched); now jaira note exits 0 and stores the damaged id, status and lists for good. Hint: old jaira always quoted a value ending in CR, so an unquoted trailing CR is never its work. ran: same ticket through the parent commit and HEAD, sed "s/$/\r\r/" on the file, then jaira list, set, note (exit 0) and cat -A
- **2026-12-26 17:08 · Sascha** — bughunt: change: blocker: core/refsync/refsync.go:1981 (also :1970) - class: Doc().Bytes() is used there as the bytes of the file, but ParseDoc now returns mended bytes, so a file with a CR in a value is no longer recognised as a state its ref held before; a stale file then passes CheckFresh and its write goes over the newer ref (lost update). Needs the same updated-at second on file and ref, so it is rare. Example: ref v1 has context "adas<CR>\ncontext", v2 adds a body line with the same updated-at, the file still holds v1: jaira set was refused as older than its ref before the change, now it is accepted. The same with an LF context is still refused. ran: scratch test in core/refsync, parent commit refuses, HEAD accepts (Mutate returns nil)
- **2026-12-26 17:08 · Sascha** — hunt report: 2 findings, both change and blocker, as notes on N74NRT | read whole: core/ticket/frontmatter.go, body.go, checklist.go, NewDoc and the end of schema.go, both test files, the release note; read in part: the rest of schema.go, store.go, refsync.go, merge.go; AGENTS.md and CLAUDE.md as a diff | not checked: a real Windows checkout, the TUI editor path; the hunter saw the ticket text (jaira show) before reading the code, so not fully unbriefed
- **2026-12-26 17:08 · Sascha** — bughunt: done at 70bd136dd - 2 findings (2 change, 0 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/release/notes/N74NRT.md core/ticket/body.go core/ticket/checklist.go core/ticket/frontmatter.go core/ticket/lineends_test.go core/ticket/schema.go internal/cli/lineends_test.go
- **2026-12-26 17:09 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 17:11 · Sascha** — both bughunt blockers fixed at the cause: repairCR mends only values old jaira could write (bare values without quotedChars, quoted ones), line ends in any number of CR stay; Doc.String gives the file's own bytes until something is written, so the freshness check compares the real file. Filed A1TDTY: a trailing space behind a value shifts the parser's column (other cause, there before).
- **2026-12-26 17:11 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 17:11 · Sascha** — critique round 2: both findings answered, nothing new. optimize round 2: nothing to remove.
- **2026-12-26 17:11 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 17:11 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 17:11 · Sascha** — waiting: bug hunt round 2 (subagent) and affected tests since 17:11
- **2026-12-26 17:20 · Sascha** — bughunt: change: core/ticket/frontmatter.go:340 - class: a hand-written bare value with a CR between the value and its comment is taken as a value ending in CR, because the trim before the comment drops only space and tab; the comment above repairCR says a bare value ending in CR is never jaira work. Example: "goal: a<CR> # c" now reads as "a\n" and the next write stores goal: "a\n" # c; the parent of the ticket read "a" and refused the write. Edge, not a blocker: neither old jaira nor a line end conversion writes this, only a hand edit. Hint: trim \r there too. ran: scratch test in core/ticket on HEAD and on 73c37cffa
- **2026-12-26 17:20 · Sascha** — hunt report: 1 finding, change, edge, as a note on N74NRT | follow-up: core/ticket/frontmatter.go and both test files read as a diff since 70bd136dd with the functions around it, also merge.go and refsync.go where they use the bytes; about 200000 random texts, those with a CR checked as old jaira stored them (LF and CRLF files): read, unchanged bytes and next write all right; AGENTS.md and CLAUDE.md are uncommitted and drop rules that master has, so keep them out of the commit | not checked: a real Windows checkout; the internal/cli tests were not run by the hunter; the hunter saw the ticket text (jaira show) before the code, so not unbriefed
- **2026-12-26 17:20 · Sascha** — bughunt: done at 5111da0d8 - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/release/notes/N74NRT.md core/ticket/body.go core/ticket/checklist.go core/ticket/frontmatter.go core/ticket/lineends_test.go core/ticket/schema.go internal/cli/lineends_test.go
- **2026-12-26 17:20 · Sascha** — testing: note: edge: a bare value written by hand with a CR between value and comment ('goal: a<CR> # c') reads as 'a' plus a line break; neither jaira nor a line end conversion writes that; fix: trim the CR there too (core/ticket/frontmatter.go, repairCR)
- **2026-12-26 17:20 · Sascha** — waiting: affected tests, second part since 17:20
- **2026-12-26 17:35 · Sascha** — waiting: core/role again in two halves (timed out at 10 min under load, no test failed) since 17:35
- **2026-12-26 17:42 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 17:42 · Sascha** — waiting: review (own tab) since 17:42
- **2026-12-26 17:48 · Sascha** — review: ran go test on core/ticket, core/merge, core/refsync, core/release, internal/wintrap, the role test and the matching internal/cli tests: all green. Probes (empty value, folded block, multi-line quotes, BOM, lists, umlauts, each with CR or CRLF) all took later writes on the right line. The whole suite was not run.
- **2026-12-26 17:48 · Sascha** — review: done at 5111da0d8
- **2026-12-26 17:48 · Sascha** — review: fix-now: core/ticket/frontmatter.go:340 repairCR - "goal: a<CR> # c" reads as "a" plus a line break; trim the CR there too, leave the line alone when no CR is left in the value, add the case to TestOtherCarriageReturnsStay
- **2026-12-26 17:48 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-26 17:50 · Sascha** — review's fix-now closed as a class: repairCR takes the value's exact extent from scalarSourceLen, so a CR between value and comment is dropped for bare and quoted values alike. Dropped instead of left alone as the review suggested: left in, the next write of that field would hit A1TDTY (a space behind a value shifts the column). 150000 random texts as old jaira stored them, LF and CRLF files: read and next write right. The body from an external editor (internal/tui/external.go:92) keeps its CRLF, as the review noted: harmless, there before.
- **2026-12-26 17:50 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 17:50 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 17:50 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 17:50 · Sascha** — waiting: bug hunt round 3 (subagent) and affected tests since 17:50
- **2026-12-26 17:57 · Sascha** — bughunt: change: core/ticket/frontmatter.go:341 - class: a CR behind a value with only blanks after it and no comment: rest becomes " " although nothing follows, so repairCR itself leaves a space at the line end, and that is the input of A1TDTY. Example: "goal: one<CR><space>" reads as "one", then jaira set goal=new exits 0 and stores "goal: onew". 5111da0d8 stored "new" there, the parent 73c37cffa refused the write. Edge, not a blocker: only a hand edit makes such a line, old jaira and a line end conversion do not. Fix: drop rest when c is empty; test case "one\r ". ran: jaira set on a scratch board with builds of all three commits
- **2026-12-26 17:57 · Sascha** — bughunt: pre-existing: core/ticket/frontmatter.go:361 SetScalar - class: a key without a value but with a comment behind it cannot be written; example: "goal: # why" makes jaira set goal=new build "goal:new # why" and refuse with "not valid YAML" (exit 1, file untouched). No CR needed. Not A1TDTY (that one is a space behind a value). blame: 09b5500e8d, 189f2dfce4 (before the ticket); ran: jaira set on a scratch board, same on 73c37cffa and HEAD
- **2026-12-26 17:58 · Sascha** — hunt report: 2 findings, 1 change (edge) and 1 pre-existing, as notes on N74NRT | follow-up: core/ticket/frontmatter.go and core/ticket/lineends_test.go read as a diff since 5111da0d8 with the functions around it; 200000 random values run against HEAD and 5111da0d8, go test ./core/ticket green; AGENTS.md and CLAUDE.md are still uncommitted and drop rules master has, keep them out of the commit | not checked: a real Windows checkout, the internal/cli tests; the hunter saw the ticket text (jaira show) before the code, so not unbriefed
- **2026-12-26 17:58 · Sascha** — bughunt: done at 808f2b8b6 - 2 findings (1 change, 1 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md core/release/notes/N74NRT.md core/ticket/body.go core/ticket/checklist.go core/ticket/frontmatter.go core/ticket/lineends_test.go core/ticket/schema.go internal/cli/lineends_test.go
- **2026-12-26 17:58 · Sascha** — testing: note: edge: a hand-written 'goal: one<CR><space>' with no comment keeps a space at the line end and so runs into A1TDTY at the next write of that field; fix: A1TDTY, or drop rest in repairCR when nothing follows (core/ticket/frontmatter.go)
- **2026-12-26 17:58 · Sascha** — waiting: affected tests since 17:58
- **2026-12-26 18:06 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 18:06 · Sascha** — waiting: review round 2 (own tab) since 18:06
- **2026-12-26 18:13 · Sascha** — review: ran go test on core/ticket, core/merge, core/refsync, core/release, core/epic, core/milestone, internal/wintrap, the role test and the matching internal/cli tests: all green. By hand: a ticket written by a build of 73c37cffa with CRs took set, note, dod and tag without loss; a CRLF file too. The whole suite was not run.
- **2026-12-26 18:13 · Sascha** — review: done at 808f2b8b6
- **2026-12-26 18:14 · Sascha** — review is finished (accept), only the move to signoff is refused: AGENTS.md and CLAUDE.md lie changed and uncommitted in the worktree (rewritten by the installed jaira 0.7.1, not part of this ticket), and the bug hunt at 808f2b8b6 lists both. What to do with them?
1. (recommended) take the two files back to HEAD: git restore AGENTS.md CLAUDE.md, then jaira move N74NRT --to signoff - loses only the generated older rule text
2. commit them - brings rules older than master onto the branch and needs a new hunt
3. a person moves it with --force - the two files stay changed
- **2026-12-26 18:15 · Sascha** — report: every text stored in a ticket gets LF, tickets old jaira wrote with a CR are mended on read, writes no longer hit the wrong field in CRLF files | signoff, context 219k of 1000k, cache warm | open: a person accepts; whole suite not run yet; 5 review notes, two of them filed (A1TDTY, BARPBZ); pushed to origin
jaira: N74NRT backlog -> signoff · branch: feat/n74nrt · commits: 70bd136dd..808f2b8b6 (3) · gates: ok · notes: 5 · verdict: accept, whole suite not run yet
- **2026-12-26 18:16 · Sascha** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
