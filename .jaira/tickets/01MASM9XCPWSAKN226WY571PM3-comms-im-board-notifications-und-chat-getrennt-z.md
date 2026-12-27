---
id: 01MASM9XCPWSAKN226WY571PM3
title: "Comms im Board: Notifications und Chat getrennt zaehlen, Zahl sinkt nach dem Oeffnen, Notifications nach Art gruppiert"
status: testing
ready: true
creator: Berk
assignee: Berk
goal: "Im Kopf des Boards sieht man auf einen Blick, ob eine Notification oder ein Chat gekommen ist, die Zahl sinkt nach dem Ansehen, und die Liste sagt sofort, welche Art von Meldung wo steht."
context: |-
  Heute steht oben rechts nur '@ N' (commsBlock in internal/tui/inbox.go). Man sieht nicht, ob es Notifications oder Chat ist.
  Die Zahl bleibt gleich, auch nachdem man mit 'i' alles angesehen hat: sie zaehlt alle Eintraege, und nur 'x' nimmt einen weg.
  Die Liste hat nur zwei Bloecke, YOUR MOVE und FYI; alle Arten stehen darin gemischt.
  Ausloeser: Wunsch der Person am 26.12.2026, soll in den naechsten Sammel-PR.
  Bekannt: SA3BER (Kollege, in testing, Branch noch nicht gepusht) aendert dieselbe Datei und core/inbox. Aenderungen klein halten, damit das Zusammenfuehren leicht bleibt.
definition-of-done: "Der Kopf des Boards zeigt statt '@ N' zwei getrennte Zaehler mit Namen, Notifications und Chat, jeder mit seiner Zahl; bei wenig Platz eine Kurzform, die beide noch unterscheidet; Test"
tags:
  - tui
blocked-by: []
related: []
follows: 01M8MATJVWTNTWS8075FVX6N7V
commits: []
created-at: 2026-12-26T16:52:50Z
updated-at: 2026-12-27T01:56:59Z
updated-by: Berk
claimed-by: 571PM3-worker
claimed-at: 2026-12-27T01:47:39Z
executed-by: opus-5-6 low
outcome-what: "The head counts Notifications and Chat apart (Nn Cn when narrow). A counter goes down only where the selection is: a notification once its detail is beside the list, a person's messages once their conversation is, both only while they are on screen. Entries stay until x. The selection stays on its entry and its person when the lists change; when its entry leaves by itself nothing is selected. A read mark has no time limit and goes with its entry; a short absence keeps it. Sections by kind with counts, unread numbers beside the people in Chat."
outcome-why: "The person sent the first version back on 2026-12-27: opening the view must not count everything as seen, and what has been seen must not come back after 30 days."
outcome-resolves: "Items 3, 4, 5, 7, 9, 10 and 11 by the tests named in their proofs; 1, 2 and 6 unchanged. Checked: two writers, failed and partial reads, a failed write, too small windows, several names of one person. Open for the person: item 8."
review-summary: "none"
review-gaps: "inboxFresh and the 30 day rule removed, one readShown for every place; list and people widths shared by drawing and the on-screen check; nothing else to remove"
test-verdict: "pass: round 3: core/inbox and internal/tui green (RC=0), vet clean; a failed mark is tried once and again after a reload (TestAFailedReadMarkIsNotRetriedOnEveryKey). Items 1-7 and 9 hold as in round 2. Left for the person: item 8. Whole suite not run (tests: affected)"
hunt-verdict: "pass: stop-after-fix, no hunt in round 3; last hunt at e86d0c345, no blocker"
round: 4
back-from: signoff
back-by: person
back-count: 1
review-verdict: "accept: the fix-now edge is closed (one warning, no retry until the next reload, tested); items 1-7 and 9 hold, counters checked in a real run on a throwaway board. Open for the person: item 8. Whole suite not run (tests: affected)"
review-round: 3
review-verdict-gaps: |-
  note: limit: a question or acceptance still open 30 days after it was looked at counts as new once more; decided on the ticket, it keeps the read marks bounded
  note: elsewhere: internal/tui/inbox.go commsIdx - the notification cursor is a list index, so an entry that arrives above it while Comms is open moves the selection, and x or enter then act on another row; there before this ticket, new ticket
  note: limit: an older installed jaira that writes the same clone's inbox.json does not know the read marks and drops them, so looked-at entries count again until looked at once more; no entry is lost
review-check: "1. cd ~/code/X_General/jaira-571PM3 && go build -o /tmp/jaira-571 ./cmd/jaira && eval \"$(bash /tmp/claude-1000/s/072678183298/scratchpad/demo-571.sh /tmp/jaira-571 2>/dev/null | tail -1)\" (builds this change and starts it on a throwaway board; press enter on the start screen)  2. look top right: Notifications 3 and Chat 3, both highlighted  3. press i: headings HANDED TO YOU 2, CHAT MESSAGES 3, MILESTONES AND EPICS 1, each row says new; Notifications is now 0, Chat still 3  4. press C, arrow down to grace, enter: '2 new' beside her name goes and Chat is 1  5. press esc twice, then i: all entries are still listed, none of the notifications says new  6. press esc, make the window narrow (about 35 columns): the head shows N0 C1"
stop-after-fix: ""
given-back: 0 before round 3
---

# Comms im Board: Notifications und Chat getrennt zaehlen, Zahl sinkt nach dem Oeffnen, Notifications nach Art gruppiert

## Definition of Done

- [x] Der Kopf des Boards zeigt statt '@ N' zwei getrennte Zaehler mit Namen, Notifications und Chat, jeder mit seiner Zahl; bei wenig Platz eine Kurzform, die beide noch unterscheidet; Test
  proof: TestTheHeadCountsNotificationsAndChatApart, TestTheCommsBlockShrinksToItsShortFormWhenTheHeadIsFull (internal/tui/inbox_test.go)
- [x] Eine Chat-Nachricht zaehlt nur beim Chat, nicht auch bei den Notifications; Test
  proof: TestTheHeadCountsNotificationsAndChatApart
- [x] Eine Notification gilt erst als gesehen, wenn die Auswahl auf ihr steht und ihr Detail zu sehen ist; das Oeffnen des Tabs markiert nur die, auf der die Auswahl startet; der Zaehler sinkt einzeln, die Eintraege bleiben bis x; Test
  proof: TestTheSelectionReadsOneNotificationAtATime, TestTheSelectionReadsAMessageInTheNotifications (internal/tui/inbox_test.go)
- [x] Die Nachrichten einer Person gelten als gelesen, wenn die Auswahl auf ihr steht und ihre Unterhaltung zu sehen ist, auch in der Personenliste ohne Enter; andere Personen bleiben ungelesen; Test
  proof: TestTheSelectionOnAPersonReadsTheirMessages, TestAMessageForTheOpenConversationAppearsAndIsRead
- [x] Gesehen und gelesen bleibt nach einem Neustart erhalten, lokal in diesem Klon, ohne Zeitgrenze: die Marke geht nur mit ihrem Eintrag, eine kurze Abwesenheit des Eintrags macht ihn nicht wieder neu, die Menge bleibt durch die vorhandenen Eintraege begrenzt; ein geaenderter Schluessel zaehlt neu; Test
  proof: TestTheSelectionReadsOneNotificationAtATime (restart), TestAReadQuestionStaysReadUntilItIsAnswered, TestReadGoneNeedsTheBoardToSaySo, TestReadMarksGoWithTheirEntry
- [x] Die Notifications sind nach Art in Abschnitte mit Ueberschrift und Anzahl geteilt (was eine Handlung braucht zuerst), Ungesehenes ist erkennbar; Test
  proof: TestTheNotificationListIsInSectionsByKind
- [x] Release-Notiz in core/release/notes/<HANDLE>.md; Hilfe (?) stimmt
  proof: core/release/notes/571PM3.md; internal/tui/view.go renderHelp, TestHelpListsTheCommsKey, TestHelpExplainsEveryCardMark; README.md
- [ ] seen by a person: Kopf, Zaehler vor und nach dem Oeffnen, Abschnitte im Board ansehen
- [x] Zwei Schreiber gleichzeitig (Fetch schreibt neue Eintraege, Board markiert gelesen) verlieren nichts; gelesene Schluessel wachsen nicht unbegrenzt; jede Art steht in genau einem Abschnitt, eine unbekannte auch; Test
  proof: TestMarkReadBesideARecordLosesNothing, TestReadMarksGoWithTheirEntry, TestReadGoneNeedsTheBoardToSaySo, TestEveryKindHasOneSection
- [x] Was nicht auf dem Schirm ist (anderer Tab, Fenster zu klein), wird nicht markiert; Test
  proof: TestWhatIsNotOnScreenIsNotRead
- [x] Die Auswahl bleibt auf ihrem Eintrag und ihrer Person, wenn sich die Liste bei offenem Comms aendert; x, Enter und die Marke treffen nie eine andere Zeile; Test
  proof: TestTheSelectionStaysOnItsEntry, TestTheChatSelectionStaysOnItsPerson, TestAFailedReadKeepsTheListAndItsMarks

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/inbox: Read keys in the state file, MarkRead under the lock, pruned with their entry; test
- [x] core/inbox: one section per kind, those that need an action first; test over all kinds
- [x] tui: unread counts for notifications and per chat person, marked on showing the tab and on opening the conversation; tests
- [x] tui: head with two counters and a short form; sections and 'new' in the list, count beside the person in Chat; tests
- [x] help, README, docs, release note
- [x] look at it on a throwaway board

## Progress
- **2026-12-26 16:55 · Berk** — decision (main session 2026-12-26): 'opened' for notifications means the Notifications tab was shown with them in it; for chat, the conversation with that person was opened. Seen is separate from deleted: entries stay listed until x. i lands on the Notification tab, so that must not mark chat messages read.
- **2026-12-26 16:55 · Berk** — decisions (worker): (1) messages stay listed in the Notifications tab as a section of their own, because x lives there and an unreadable message is visible nowhere else; they count only at Chat. (2) Conversation opened = enter on the person or enter on their message; the preview beside the people list does not count. (3) Read keys live in inbox.json (new field read) next to acked: same lock, shared by the worktrees of the clone. (4) An entry seen while Comms is open keeps its 'new' until Comms is opened again, or nobody could see what was new. (5) The 'new' on a card stays as it is: it goes when the ticket is opened.
- **2026-12-26 17:07 · Berk** — per-person unread for 4PGXHM: Model.unreadFrom(slug) in internal/tui/inbox.go. An entry belongs to a person by the slug of the name it was sent under (sentBy), not by the canonical name: a person with two names has two refs, and opening one must not read the other's.
- **2026-12-26 17:07 · Berk** — found, not changed: the notification cursor is an index, so an entry that arrives above it while Comms is open moves the selection to another row (as before this ticket).
- **2026-12-26 17:07 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-26 17:08 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-26 17:10 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-26 17:11 · Berk** — waiting: bug hunt (agent) since 18:11
- **2026-12-26 17:17 · Berk** — bughunt: change: blocker: core/inbox/inbox.go:357 (pruneRead) - class: a read key of a derived entry (question:, acceptance:, pr_ready:, milestone_done:) is dropped only by x, never when the entry itself goes away. Two effects: read keys in inbox.json grow with every question or acceptance looked at, without limit; and an entry that returns under the same key is silently already read, so the counter does not rise. Example: 5 questions asked, looked at and answered leave 5 read keys and 0 entries; question 0 asked again shows N0 with 1 entry in the list. Same by construction for pr_ready:<id> (done, sent back, done again) and milestone_done:<id>. TestReadKeysGoWithTheirEntry asserts the keeping, so it does not catch this. ran: scratch test in internal/tui (move ticket to human with a question, i, esc, clear it, five times)
- **2026-12-26 17:17 · Berk** — bughunt: change: blocker: internal/tui/inbox.go:480 (loadChat; people list from core/inbox/chat.go:54 Partners) - class: a message is read only by opening the conversation with its sender, but messages exist whose sender has no conversation, so Chat n never drops except by x. That is every message sent under one of the reader own names: Partners leaves out pairs where both sides are mine, refsync messageEntries records them. Example: jaira msg <ticket assigned to me> (msg.go sends to the assignee, also when that is the sender); Chat 1, enter on the message lands on the people list, which does not have it, still Chat 1. ran: scratch test with inbox.Send ada to ada, Syncer.Incoming, i, enter: N0 C1 before and after, partners []
- **2026-12-26 17:17 · Berk** — bughunt: change: internal/tui/inbox.go:73 (loadInbox) and internal/tui/model.go:1816 - class: the Notification tab comes back on screen without readNotifications, which runs only on i, on N, and on a reload while Comms is the mode. Example: enter on a notification opens the ticket, a new entry arrives while the detail is open (mode is modeDetail, so not marked), esc shows the list with it, esc again: the board still says N1 for an entry that was shown. Heals on the next i. Not a blocker. model.go:1816 is old, unclear only in that; the rule that showing means read is new. ran: scratch test, N1 C0 in the list and on the board
- **2026-12-26 17:17 · Berk** — bughunt: change: internal/tui/inbox.go:510 (loadChat markRead) - class: the conversation is read from the git refs, markRead goes over m.inboxEntries from the last reload; a message on the ref and not yet recorded in inbox.json is shown but not marked, and nothing marks it when it is recorded later with the conversation still open. Example: a send from the Chat tab fetches (inbox.Send), so the reply of the other person appears in the open conversation; the next fetch records it and the head goes to Chat 1 for a message on screen, also after leaving. Heals when the conversation is opened again. Not a blocker. ran: scratch test with two clones: 3 lines shown at C0, then C1 after Syncer.Incoming and loadInbox
- **2026-12-26 17:17 · Berk** — bughunt: pre-existing: internal/tui/inbox.go:407 (selectedEntry) and :73 - class: the notification cursor is a list index, so an entry sorted in above it moves the selection to another row, and x or enter then act on that one. Example: cursor on a, reload brings newer b, x deletes b and a stays; an acked key never comes back, so b is lost. The chat cursor was given a stay-on-its-person fix, this one not. blame: eb0febd3b2 (before the ticket). ran: scratch test
- **2026-12-26 17:17 · Berk** — hunt report: 5 findings, 4 change (2 blockers) and 1 pre-existing, all as notes on 571PM3 | read whole: core/inbox (all non-test files), internal/tui/inbox.go; internal/tui/model.go and view.go NOT whole, only the hunks, reload, detail and Comms paths and header; inbox_test.go files as the diff; no earlier hunt | not fully blind: jaira show of the whole ticket ran before the skill was loaded, so goal, dod, outcome and notes were seen, and the blocker mark on the first finding leans on the dod item about read keys; not checked: Windows, the look in a real terminal, a full internal/tui test run (still running after 3 min when the hunt ended)
- **2026-12-26 17:17 · Berk** — bughunt: done at 763462d25 - 5 findings (4 change, 1 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/inbox.go core/inbox/inbox_test.go core/release/notes/571PM3.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-26 17:18 · Berk** — hunt report, line numbers corrected: read keys of derived entries is core/inbox/inbox.go:368 (not 357); message without a conversation is internal/tui/inbox.go:474 (not 480); message shown before it is recorded is internal/tui/inbox.go:495 (not 510). The full internal/tui test run was stopped unfinished; its result is unknown
- **2026-12-26 17:18 · Berk** — bughunt: done at 763462d25 - 5 findings (4 change, 1 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/inbox.go core/inbox/inbox_test.go core/release/notes/571PM3.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-26 17:19 · Berk** — worked: testing on opus-5-6 low (by jaira move)
- **2026-12-26 17:19 · Berk** — decision (worker): a read key of a derived entry is forgotten 30 days after it was read (as acks of recorded entries are). Not dropped as soon as the entry is gone: worktrees of one clone share the file and see different board states, so one would undo what was read in the other. An entry that returns under the same key (the same question asked again) therefore stays read, the same identity rule x already has.
- **2026-12-26 17:24 · Berk** — round 2: all four change findings fixed. Read keys carry a time and derived ones go after 30 days; enter on a message reads it even without a conversation; any key in Comms marks what is on screen (covers every way back into it); a message shown in the open conversation is read when it is recorded later. The index cursor (pre-existing) stays for the person.
- **2026-12-26 17:25 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-26 17:25 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-26 17:25 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-26 17:25 · Berk** — waiting: bug hunt round 2 (agent) since 18:25
- **2026-12-26 17:27 · Berk** — bughunt: change: core/inbox/inbox.go:375 (pruneRead) - class: the read key of a derived entry (question:, acceptance:, pr_ready:, milestone_done:) is dropped 30 days after it was read even while the entry still waits, and nothing renews its time; the next write of inbox.json (any fetch) drops it. Example: a question looked at on day 0 and still open on day 31 counts at Notifications again and shows 'new' although nothing came in; one look heals it for 30 more days. Acked derived keys are kept past pruneAfter for exactly this reason (derive.go:198). Not marked a blocker: rare, and a look heals it. ran: scratch test in core/inbox, read time set back 30 days and 1 hour: Read is empty after the write; that the entry then counts as unread is read in commsCounters
- **2026-12-26 17:27 · Berk** — bughunt: change: internal/tui/inbox.go:204 (keyComms calls readShown on every key) - class: when marking read fails, the entries stay unread, so every key in Comms tries the write again, on the UI thread; before e86d0c345 it was tried on i, on N and on a reload only. Two effects: with inbox.lock held or left behind by a killed process, each key freezes the board for the 5 s lock timeout until the lock is 30 s old (stale), arrows and typing in a conversation included; with a state directory that cannot be written, each key adds one more identical warning to the count in the footer. Example: leftover inbox.lock, then i, down, up: 5.0 s each. Not a blocker: needs a failing write, no data lost. ran: scratch tests in internal/tui (fresh lock file: 5.02 s, 5.01 s, 5.02 s, and 2, 3, 4 warnings; directory 0555: 2 to 6 warnings over five keys)
- **2026-12-26 17:27 · Berk** — hunt report: 2 findings, both change, no blocker, as notes on 571PM3 | follow-up hunt: read as the diff 763462d25..e86d0c345 with the functions around it (core/inbox/inbox.go, internal/tui/inbox.go and their tests); README, release note, model.go, view.go unchanged since; nothing new to read whole | not blind: the whole ticket was printed with jaira show in the same step that loaded the skill, so goal, dod, outcome and earlier notes, the 30-day decision included, were seen. Not a finding, but to know: Read changed from bool to time, so an inbox.json written by a build of 763462d25 no longer parses and is set aside as inbox.json.corrupt with its entries and acks (ran); no release wrote that format and no inbox.json under ~/.jaira/repo here has it. Ran: go test ./core/inbox and the Comms, chat and notification tests of internal/tui, green; the full internal/tui suite was not run, nor Windows or a real terminal
- **2026-12-26 17:27 · Berk** — bughunt: done at e86d0c345 - 2 findings (2 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/inbox.go core/inbox/inbox_test.go core/release/notes/571PM3.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-26 17:28 · Berk** — testing: note: edge: both findings of round 2 stay as they are, neither is a blocker. A question still open 30 days after it was looked at counts once more: the price of the bound, and it acts as a reminder. A held or unwritable inbox file is tried again on each key in Comms: needs a stale lock (cleared after 30 s) or a read-only state directory.
- **2026-12-26 17:28 · Berk** — worked: testing on opus-5-6 low (by jaira move)
- **2026-12-26 17:34 · Berk** — review: done at e86d0c345
- **2026-12-26 17:34 · Berk** — review: fix-now: internal/tui/inbox.go markRead - a failed MarkRead is tried again on every key in Comms, on the UI thread: 5 s freeze per key with a leftover inbox.lock, one more identical warning each. Do not try again until the next loadInbox (one flag, reset there); test
- **2026-12-26 17:34 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-26 17:38 · Berk** — fix-now closed: after a failed MarkRead nothing is written again until the next loadInbox (Model.inboxStuck); TestAFailedReadMarkIsNotRetriedOnEveryKey. stop-after-fix set by the worker: under 50 lines, no lock and no parser touched.
- **2026-12-26 17:38 · Berk** — for the review-check: the person must try this on a throwaway board, never on this repository's own (public remote, real messages, and an older installed jaira that fetches there drops the read marks). Script that builds one with 2 assignments, a milestone, 2 messages from grace and 1 from bob, and prints the line that starts it: bash /tmp/claude-1000/s/072678183298/scratchpad/demo-571.sh /tmp/claude-1000/s/072678183298/scratchpad/jaira-571 (binary: go build -o /tmp/claude-1000/s/072678183298/scratchpad/jaira-571 ./cmd/jaira). Start that line, enter on the launcher; expect Notifications 3, Chat 3; i -> 0 and 3; C, down to grace, enter -> Chat 1; quit and start again -> 0 and 1.
- **2026-12-26 17:38 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-26 17:38 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-26 17:38 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-26 17:39 · Berk** — worked: testing on opus-5-6 low (by jaira move)
- **2026-12-26 17:41 · Berk** — review: done at a9b66e3f3
- **2026-12-26 17:41 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-26 17:45 · Berk** — report: head counts Notifications and Chat apart, counts drop once looked at, list in sections by kind | signoff, context unknown | open: item 8 (seen by a person, steps in review-check), whole suite not run yet, pre-existing index cursor
- **2026-12-27 01:47 · Berk** — Given back from signoff: beheben (person, 2026-12-27, passed on by the main session): the counter goes down only when the selection goes onto a new notification or a new chat, not simply by opening the view; putting the selection on it opens it, so then it has been seen. After it has been seen it is finished: nothing comes back after 30 days. dazu: only what is on screen; the selection stays on its entry and its person when the list changes; a short absence of an entry (failed or partial read of the board state) does not bring it back as new; a changed key is new as today.
- **2026-12-27 01:47 · Berk** — This replaces the decisions of 2026-12-26 on what 'opened' means, on the preview not reading, on 'new' staying until Comms is reopened, and on the 30 days.
- **2026-12-27 01:55 · Berk** — decisions (worker, 2026-12-27): (1) i puts the selection on the first entry each time, so what needs you first is what opening sees. (2) A chat message under the selection in the Notifications tab is read there: its text is beside the list. (3) When the selected entry leaves by itself, nothing is selected until an arrow; x goes on to the next row, which is then on screen and seen. (4) 'Too small' = no room for 3 lines, a 20 column detail or a 10 column conversation. (5) A message for the conversation on screen is loaded into it by the reload; before, it showed as '1 new' beside a stale conversation.
- **2026-12-27 01:55 · Berk** — read marks of board-derived entries: a mark holds the time of the entry when it was read. It goes when the ticket changed after that and implies the entry no more, when a ticket of the done milestone is open again, or when ticket or milestone is filed or rejected (inbox.ReadGone). Missing alone is not enough: partial read, older copy in another worktree, unreadable lanes, an open pull request. Left over: the mark of a ticket deleted outright stays, a few bytes, because nothing tells a deleted ticket from one that was not read. Ticket times are in seconds: answered within the second it was read keeps the mark.
- **2026-12-27 01:56 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-27 01:56 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-27 01:56 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
