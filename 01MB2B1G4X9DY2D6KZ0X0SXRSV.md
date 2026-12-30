---
id: 01MB2B1G4X9DY2D6KZ0X0SXRSV
title: Im Chat sieht man einen angefangenen Entwurf und schreibt mit einem Enter daran weiter
status: review
ready: true
creator: Berk
assignee: Berk
goal: "Wer eine angefangene Nachricht verlaesst und zurueckkommt, sieht den Text sofort und kann mit einem Enter weiterschreiben."
context: |-
  Berk am 30.12.2026 nach der Demo zu JAS3WT: man kann den Entwurf mit Enter nicht weiter ausfuehren.
  Nachgestellt auf dem Demo-Board: der Entwurf bleibt erhalten, ist aber unsichtbar, solange man nicht schreibt. Von der Personenliste braucht es zweimal Enter: das erste geht in die Unterhaltung und zeigt keinen Entwurf, erst das zweite oeffnet die Zeile mit dem Text.
definition-of-done: "Der Entwurf steht grau unter der Unterhaltung, sobald die Person ausgewaehlt ist; Test"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T02:04:07Z
updated-at: 2026-12-30T07:02:42Z
updated-by: Berk
claimed-by: 0SXRSV-worker
claimed-at: 2026-12-30T06:57:10Z
outcome-what: "A message begun and not sent stands dimmed under the conversation as soon as the person is selected, the people list marks who has one, and one enter on the person goes on writing at its end."
outcome-why: "The draft was kept but invisible until the second enter, so it looked lost."
outcome-resolves: "draftTo, keyComms, chatComposer and chatLabel in internal/tui/inbox.go. Checked: a double enter does not send; input: blanks only, control characters cleaned for the screen; nothing is written to disk, permissions unchanged."
executed-by: opus-5-6 medium
review-summary: "A message begun in the Chat tab and not sent is now visible: it stands dimmed as 'draft: ...' under the conversation as soon as its person is selected, and the people list says 'draft' beside everybody who has one, where the column has room. Enter on such a person opens the line at the end of the text; the enter right after it only says 'press enter again to send this', so the old habit of two enters sends nothing. Whoever has a draft stays in the list, sorted like the others (core/inbox/look.go, Around.Kept), also after a send that failed. truncate in view.go no longer slows down on a long text. Full review: the last round is 59 changed lines. The three edges of the previous review are closed as asked, each with a test; two narrow leftovers are in the gaps."
review-gaps: |-
  note: edge: internal/tui/inbox.go:518 - draftTo cleans the text in pieces of 2000 bytes, so what lies across a cut is read wrongly: 666 zero-width spaces and one Japanese letter count as no draft, an invisible escape sequence across the cut counts as one (reproduced); 300000 zero-width spaces draw in 0.8 s. Only pasted invisible text gets there and the text itself is kept. Fix: clean the whole text once when the draft is set and keep the result; add the two cases to TestADraftIsMarkedWhereverItCameFrom
  note: edge: internal/tui/inbox.go:651 - a send that fails while a ticket opened from the chat is on the screen does not reload the people list, so back in the chat somebody listed only for that text is missing until the next reload or arrow key (reproduced); the text is kept. Fix: reload whenever the Chat tab is the one Comms returns to; add a test
  note: limit: a draft lives only while the board is open, as before; in a very narrow window the word draft is left out of the list, the text under the conversation still shows it
test-verdict: "pass: after the third correction go test ./internal/tui -run 'Chat|Draft|Mention|Suggest|Comms|Inbox|Conversation|EveryScreen|Everybody|Resumed|List' green; earlier rounds as noted, real board in tmux included. Item 5 left for the person; whole suite: not run (tests: affected)"
hunt-verdict: "pass: bughunt done at 61b8aa116 (reading 5, no blocker, 2 small ones as notes); closing hunt done at 9b7672942; 2 blockers found and fixed in all"
round: 4
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: DoD 1-4 are met by code and tests, no blocker; three small edges marked fix-now go back once. DoD 5 is the person's and open"
review-round: 3
review-verdict-gaps: |-
  note: edge: fix-now: internal/tui/inbox.go:518 - draftTo cuts to 2000 bytes before Clean drops what is invisible, so a paste that begins with an escape sequence and 2100 blanks counts as no draft: no mark, one enter opens the conversation, somebody listed only for the draft leaves the list (reproduced). Fix: when the cut start cleans to nothing and the text is longer, clean the whole text; add that case to a test
  note: edge: fix-now: internal/tui/inbox.go:1244 - the draft mark is added even where the column has no room: with 12 unread messages and a draft, at 34 to 38 columns, the lines run 2 to 5 columns past the box and selecting the person leaves all 12 unread, without a draft they are read (reproduced). Fix: leave the word draft out where name, count and mark do not fit the two fifths; add a test at 36 columns
  note: edge: fix-now: internal/tui/inbox.go:632 - after a failed send chatSent puts the text back as a draft but does not reload the list, so somebody listed only for the draft is missing until the next key that moves, while the line says the text waits in the chat with them (reproduced: list [bob], after a reload [bob zed]). Fix: reload the people there too, keeping the selected message; add a test
  note: limit: a draft lives only while the board is open, as before; the third enter in a row sends it, as the release note says
review-check: "1. cd ~/code/X_General/jaira-GZ9QM1 && PATH=$HOME/.local/go/bin:$PATH go build -o ~/jaira-demo/jaira-0sx ./cmd/jaira && sed s/jaira-tui6/jaira-0sx/ ~/jaira-demo/demo-tui6.sh > ~/jaira-demo/demo-0sx.sh && bash ~/jaira-demo/demo-0sx.sh  (a throwaway board; wait for 'enter opens the board', press enter)  2. press i, then C (capital), enter, enter, type: half a thou - it stands in the line under the conversation with bob  3. press esc twice - under the conversation stands dimmed 'draft: half a thou', and the list says 'bob  draft'  4. press arrow down, then arrow up - on grace no draft is shown, back on bob it is there again  5. press enter once - the line is open with '> half a thou_', the cursor at its end  6. press enter - nothing is sent, above the line stands 'press enter again to send this'; type: ght and press enter - 'half a thought' stands in the conversation and the word draft is gone"
---

# Im Chat sieht man einen angefangenen Entwurf und schreibt mit einem Enter daran weiter

## Definition of Done

- [x] Der Entwurf steht grau unter der Unterhaltung, sobald die Person ausgewaehlt ist; Test
  proof: internal/tui/inbox_test.go TestADraftIsSeenAndWrittenOnWithOneEnter
- [x] Gibt es einen Entwurf, oeffnet ein Enter auf der Person direkt die Schreibzeile mit dem Cursor am Ende; Test
  proof: internal/tui/inbox_test.go TestADraftIsSeenAndWrittenOnWithOneEnter; TestEachConversationKeepsItsOwnDraft
- [x] In der Personenliste ist erkennbar, bei wem ein Entwurf liegt; Test
  proof: internal/tui/inbox_test.go TestADraftIsSeenAndWrittenOnWithOneEnter
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/0SXRSV.md
- [ ] seen by a person: a draft in the Chat tab on the demo board, and going on with it

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] show the draft dimmed under the conversation and mark its person in the list
- [x] one enter from the person into the draft, without a second one sending it
- [x] tests and release note

## Progress
- **2026-12-30 06:19 · Berk** — decision (worker 2026-12-30): the enter right after the one that opened a draft from the people list does not send, the footer says 'press enter again to send this'. Until now two enters led into the line, so the old habit would send half a message, which cannot be taken back.
- **2026-12-30 06:19 · Berk** — decision (worker 2026-12-30): the person being written to right now has no 'draft' mark, or the column would change its width with the first letter. A draft of blanks only is none. Drafts still live only while the board is open.
- **2026-12-30 06:20 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 06:20 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 06:20 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 06:21 · Berk** — waiting: bug hunt (subagent) since 07:21
- **2026-12-30 06:24 · Berk** — bughunt: change: blocker: internal/tui/inbox.go:1186 - class: a draft of unbounded length is handed whole to truncate (view.go:2112), which drops one rune at a time and measures the rest again each time, so the cost is quadratic and is paid on every frame while the person is selected and not being typed to; example: paste a log of 30000 characters into the chat line and press esc: one render takes 37 s (10000: 3.6 s, 3000: 0.3 s; the same text while typing 0.03 s, because the typing branch below cuts the runes to w first). The board hangs on every redraw and drafts are only in memory, so killing it loses them. A message over MaxText (4000) that was refused goes back into the draft and lands on the same line. Counted as a blocker because the hang is as good as a crash. ran: scratch test in internal/tui, tea.PasteMsg into the chat line, press esc, time m.render()
- **2026-12-30 06:24 · Berk** — bughunt: change: internal/tui/inbox.go:559 - class: chatResumed and its status line do not match what the enter meant, because only keys that reach keyChatTyping reset the flag; it never sends wrongly, it only asks or answers wrongly. Examples: (1) open a draft with enter, paste text, press enter: "press enter again to send this" though something was added since (the comment at model.go:404 says "nothing typed since"; tea.PasteMsg goes to insertText, model.go:1556); by reading, taking an @ suggestion does the same, keySuggest returns before the reset; (2) while another send is on its way, enter on a person with a draft, enter, enter: the line keeps saying "press enter again to send this", but sendChat returns without a word at line 592 and nothing is sent. ran: scratch test for the paste and for chatSending=true (status and draft unchanged after the third enter)
- **2026-12-30 06:24 · Berk** — bughunt: change: internal/tui/inbox.go:1225 - class: a draft to somebody who is not in chatPartners is marked nowhere, though the release note says the list marks everybody you have a draft to; the list is built from talks, mailboxes and waiting messages (core/inbox/look.go CircleOf), never from chatDrafts. Example: open a person without messages through an @ mention (openChatPartner), write, esc, esc, move the cursor: the person leaves the list and the draft with them; the text is still in chatDrafts and shows again only through the mention. That the person leaves the list is older than the change, the promise to mark every draft is new. Not marked a blocker because the text is not lost. ran: scratch test with openChatPartner("zed"), draft, cursor up: partners bob and grace, no "draft" on the screen, chatDrafts still holds the text
- **2026-12-30 06:24 · Berk** — hunt report: 3 findings, all 3 change, 1 of them a blocker, as notes on 0SXRSV | read whole: internal/tui/inbox.go, internal/tui/model.go, core/release/notes/0SXRSV.md, internal/tui/chatmention.go; of inbox_test.go the part of the change and the helpers, the rest only by function name; of the rest of package tui only what these call (modal.go, view.go, paste.go in part) | not checked: a real terminal (all runs were scratch tests on the model). The hunter was started with quoted user messages about other tickets, nothing of them described this change
- **2026-12-30 06:24 · Berk** — bughunt: done at 9133c7b34 - first hunt, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/0SXRSV.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go
- **2026-12-30 06:25 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 06:26 · Berk** — fixed: truncate no longer measures a long text from its end (all callers gain), chatResumed goes with every change of the line and not while a send is under way, and whoever a draft waits for stays in the people list
- **2026-12-30 06:27 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 06:27 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 06:27 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 06:33 · Berk** — bughunt: change: blocker: internal/tui/inbox.go:903 - class: the order of the people list depends on where the cursor is, so moving the cursor reorders the rows it moves through. Whoever is listed only for a draft is appended at the end, but while the cursor is on them CircleOf (core/inbox/look.go:200-212) sorts them in by name. Example 1, one draft: amy, bob, xen, zoe have a mailbox, dan has none and has a draft: down goes xen, zoe, dan, xen, zoe, dan ... and never reaches amy or bob again; up goes bob, amy, dan, bob ... and never reaches xen or zoe. Example 2, three such drafts (dan, eve, fay): eve stands in the list with her draft but no arrow key ever selects her (0 of 4000 random up/down presses), so that draft can be neither continued nor cleared. ran: scratch test in internal/tui with pressKey up/down over loadChatPeople
- **2026-12-30 06:33 · Berk** — bughunt: change: internal/tui/inbox.go:474 - class: the guard against a second enter sending the draft is decided once, when the draft is opened, from chatSending, which can end before the next key. Example: a message to amy is on its way, a new half line to her is a draft, enter on amy opens it with chatResumed=false; the send comes back (chatSent), and the second enter sends the half line without 'press enter again to send this'. Not marked a blocker because the first send must end between the two enters. ran: scratch test (enter, chatSent, enter: chatSending true, a send command returned), same with a send that failed
- **2026-12-30 06:33 · Berk** — bughunt: change: internal/tui/inbox.go:1226 - class: work on the whole draft repeated per person and per screen row: chatBesideLine calls chatPeopleWidth for each row, that calls chatLabel for each partner, and that runs inbox.Clean over the whole draft; the truncate fix does not cover this. Example, 4 people, 120x35, focus on the people list: a draft of 1 KB draws in 37 ms, 64 KB in 129 ms, 500 KB in 1.1 s per frame (while typing the same 500 KB: 136 ms). ran: scratch test timing renderComms
- **2026-12-30 06:36 · Berk** — hunt report: 3 findings, all change, 1 a blocker, as notes on 0SXRSV; the render-cost finding names inbox.go:1226, the right line is internal/tui/inbox.go:1243 | read whole: internal/tui/view.go; read as a diff with callers: inbox.go (330-1488), inbox_test.go, and chatmention.go, core/inbox/look.go around it; the new truncate equals the old one on 30000 random inputs, go test ./internal/tui passes | not checked: a real send over a remote (chatSent was fed by hand)
- **2026-12-30 06:36 · Berk** — bughunt: done at fd2ae7ba8 - fix check, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/release/notes/0SXRSV.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-30 06:37 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 06:38 · Berk** — fixed: whoever has a draft is given to inbox.CircleOf (Around.Kept) before it sorts, so the list has one order wherever the cursor is; the guard against the second enter outlasts a send under way; draftTo reads only the start of a long text
- **2026-12-30 06:38 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 06:39 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 06:39 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 06:42 · Berk** — bughunt: change: internal/tui/inbox.go:518 - class: draftTo cuts the draft to 2000 bytes before inbox.Clean drops what is invisible, so a draft whose first 2000 bytes are only escape sequences, control or format characters counts as no draft in all its callers (keyComms enter, loadChatPeople Kept, chatHints, chatComposer, chatLabel); example: pasting "\x1b[0m" + 2100 spaces + "real words" (a copied terminal screen) gives draftTo "" while the line holds "real words": no draft mark, enter skips the "press enter again" guard, and a partner listed only for the draft drops out of the list, the text staying in memory unseen; not a blocker: needs such a paste, nothing is deleted; ran: scratch test through tea.PasteMsg + loadChat in internal/tui (3 of 3 such inputs, plain text is fine)
- **2026-12-30 06:42 · Berk** — hunt report: 1 finding, 1 change, as a note on 0SXRSV | read whole: core/inbox/look.go; as a diff since fd2ae7ba8 with the functions around it and their callers: internal/tui/inbox.go, internal/tui/inbox_test.go (also chatmention.go, web_messages.go circle/Messages, insertText) ; internal/tui chat tests with -race and core/inbox tests pass | not checked: a real terminal, the full suite. Not fully blind: the session context I was started with quoted messages of the person to the coordinator, one of them about enter on a chat draft; nothing of the ticket itself was read
- **2026-12-30 06:42 · Berk** — bughunt: done at 9b7672942 - fix check, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/inbox/look.go core/release/notes/0SXRSV.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-30 06:48 · Berk** — bughunt: change: internal/tui/inbox.go:1244 - class: a fixed suffix on a people row that the two-fifths limit of the column does not cover (max(1, ...) on the next line keeps one letter and adds the suffix whole); example: a person with 12 unread messages and a draft, terminal 34 to 38 columns wide: the column is 18 instead of 11-12 wide, the Chat tab's lines run 2 to 6 columns past the box, and selecting that person leaves all 12 messages unread, because readShown finds the conversation too narrow; without the draft they are read and at 36 and 38 columns nothing runs over. From 40 columns on it is fine, so not a blocker; ran: go test with an overlay probe over widths 34-50, with and without a draft
- **2026-12-30 06:49 · Berk** — bughunt: change: internal/tui/inbox.go:897 (missing reload at :635-646) - class: a draft set outside loadChatPeople puts nobody into the people list, which only loadChatPeople builds; example: write to somebody who is listed only because a mention led to them, enter, go back to the people and move away while it is sent, and the send fails: the line says 'the text waits in the chat with them', but they are not in the list and no 'draft' mark is shown until the next key that moves or the next reload. The text is not lost, so not a blocker. Marked change although chatSent is older and did not reload before either: that whoever has a draft stays in the list is what these commits brought in; ran: overlay probe, list after the failure [bob], after one arrow key [bob zed]
- **2026-12-30 06:49 · Berk** — hunt report: 2 findings, both change, none a blocker, both notes on 0SXRSV | read whole: core/inbox/look.go, internal/tui/inbox.go, internal/tui/chatmention.go, the release note; in internal/tui/model.go, internal/tui/view.go and inbox_test.go only the changed parts and the functions they meet (paste, board switch, send result, truncate); truncate compared with its old form on 60000 random strings, no difference; Chat, Draft, Comms and Circle tests of internal/tui and core/inbox pass | not checked: a send over a real remote, a real terminal; the rest of model.go, view.go and core/inbox was not read. The starting prompt carried messages of the user that name other tickets and a draft that enter does not go on with
- **2026-12-30 06:49 · Berk** — bughunt: done at 9b7672942 - closing hunt, 2 findings (2 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/inbox/look.go core/release/notes/0SXRSV.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-30 06:49 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 06:54 · Berk** — review: done at 9b7672942
- **2026-12-30 06:54 · Berk** — review: fix-now: (1) inbox.go:518 draftTo: a draft that begins with 2000 invisible bytes counts as none; (2) inbox.go:1244 chatLabel: the draft mark overruns a narrow column (34-38 columns, 12 unread) and the messages stay unread; (3) inbox.go:632 chatSent: after a failed send the people list is not reloaded. Fixes stand in review-gaps, each with a test
- **2026-12-30 06:55 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-30 06:57 · Berk** — claim taken back from GFSJHW-3618458, the session of the finished review agent of this ticket
- **2026-12-30 06:57 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 06:57 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 06:57 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 06:59 · Berk** — bughunt: change: internal/tui/inbox.go:651 - class: the chat list is read again after a failed send only while the Chat tab is on the screen, so coming back to it by a way that loads nothing shows the old list; example: send to zed (listed only for that text), move to bob, open a ticket from bob's message with m, the send fails: the board says "the text waits in the chat with them", esc goes back to Comms on the Chat tab and zed is not in the list until the next reload or arrow among the people. The text is kept, nothing is lost: an edge, no blocker; ran: scratch test (showDetailWithoutAck, chatSentMsg with err for zed, esc -> chatPartners=[bob], zed listed=false)
- **2026-12-30 06:59 · Berk** — bughunt: change: internal/tui/inbox.go:518 - class: draftTo cleans the text in pieces cut at byte 2000, so what lies across a cut is read wrongly; examples: 666 zero-width spaces + "日" gives "" (the draft is not marked, the whole text cleans to "日"); 666 zero-width spaces + ESC[0m gives "[" and an OSC title of 3000 letters gives its letters, though the whole text cleans to "" (a draft mark on a text with nothing to see). Going on over invisible pieces also makes drawing grow with the text again: 300000 zero-width spaces + "x" draw in 0.77s, 30000 in 75ms. Only pasted invisible text of about 2000 bytes and more gets there, and the text itself stays whole: an edge, no blocker; ran: scratch test comparing draftTo with inbox.Clean of the whole text
- **2026-12-30 06:59 · Berk** — hunt report: 2 findings, both change, no blocker, as notes on 0SXRSV | read whole: core/inbox/look.go; read as a diff with the functions around it, their callers and the other writers of the drafts: internal/tui/inbox.go, internal/tui/inbox_test.go, parts of internal/tui/chatmention.go and model.go | not checked: a paste with escape sequences from a real terminal (the drafts were set directly); the full suite was not run, only the draft tests, which pass
- **2026-12-30 06:59 · Berk** — bughunt: done at 61b8aa116 - fix check, 2 findings (2 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/inbox/look.go core/release/notes/0SXRSV.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-30 06:59 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
