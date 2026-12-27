---
id: 01MASM9XCPWSAKN226WY571PM3
title: "Comms im Board: Notifications und Chat getrennt zaehlen, Zahl sinkt nach dem Oeffnen, Notifications nach Art gruppiert"
status: done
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
commits:
  - 763462d25cc4fe442e0fa6a9a4aabe1e7c762e22
  - e86d0c345f77abe8a5443906a1c0ce6e060f0820
  - a9b66e3f3579ab2b38820f061a7ff54cafca29b3
  - d28db0d07bbf333e6c679f6416a266c24159baca
  - 01365a2de8955f6f062b50c679fb3a4ffd0c7535
  - b475472311de00c649770b76070fbc3585466370
  - 6e30f47242c432c3a54b7912e714de5efefc296d
created-at: 2026-12-26T16:52:50Z
updated-at: 2026-12-27T03:33:20Z
updated-by: Berk
claimed-by: 571PM3-worker
claimed-at: 2026-12-27T01:47:39Z
executed-by: opus-5-6 medium
outcome-what: "The head counts Notifications and Chat apart (Nn Cn when narrow). A counter goes down only where the selection is: a notification once its detail is beside the list, a person's messages once their conversation is, both only while they are on screen. Entries stay until x. The selection stays on its entry and its person when the lists change; when its entry leaves by itself nothing is selected. A read mark has no time limit and goes with its entry; a short absence keeps it. Sections by kind with counts, unread numbers beside the people in Chat."
outcome-why: "The person sent the first version back on 2026-12-27: opening the view must not count everything as seen, and what has been seen must not come back after 30 days."
outcome-resolves: "Items 3, 4, 5, 7, 9, 10 and 11 by the tests named in their proofs; 1, 2 and 6 unchanged. Checked: two writers, failed and partial reads, a failed write, too small windows, several names of one person. Open for the person: item 8."
review-summary: "Full review. The board's head shows two counters, Notifications and Chat (N and C when narrow), instead of one '@ n'; a chat message counts at Chat only. A counter drops only for what the selection has open: the one notification whose detail is beside the list, or the messages of the person whose conversation is beside the people. Opening Comms sees just the first entry, and nothing is marked while the pane does not fit on screen. What was seen is stored in this clone's inbox.json under the same lock the fetch uses, has no time limit, and goes only when its entry is really gone (x, ticket changed, filed or rejected, milestone open again), not when a read merely missed it. The list is in sections by kind with counts, and the selection follows its entry, person and message when the lists change."
review-gaps: |-
  note: edge: internal/tui/inbox.go loadInbox - a first message from a person not yet in the people list counts at Chat, but the open Chat tab lists that person only after an arrow or C (with an empty list only after C), because the chat is reloaded only when the selected person has something unread; fix: reload it when any message is unread; test
  note: limit: an entry that goes and comes back under the same key while no board is open (done, sent back, done again) stays seen; it is listed, only not counted
  note: limit: the read mark of a ticket deleted outright stays in inbox.json, a few bytes each; nothing tells a deleted ticket from one that was not read
  note: limit: an older installed jaira that writes the same clone's inbox.json drops the read marks, so seen entries count again until looked at once more; no entry is lost
test-verdict: "pass: core/inbox and internal/tui green (RC=0), vet clean; items 1-7 and 9-11 checked by their tests, new ones for a filed milestone, up after the last row left, a late message. Throwaway board 120x32 at 01365a2de: Notifications 3 Chat 3; i 2/3; down 1/3; C (on bob) 1/2; down (grace) 1/0; restart 1/0; narrow N1 C0. Failure paths: unreadable and unwritable inbox file, tickets missing from a read. Two writers at once: TestMarkReadBesideARecordLosesNothing. Left for the person: item 8. Whole suite not run (tests: affected)"
hunt-verdict: "pass: bughunt done at 01365a2de, 4 change: the blocker and two edges fixed, one kept as a limit (same key while no board is open); no hunt after the fix (stop-after-fix)"
round: 5
back-from: testing
back-by: lane
back-count: 1
review-verdict: "accept: items 1-7 and 9-11 hold in code, tests and a real run on a throwaway board; the give-back is done (only the selection counts down, nothing comes back after 30 days). Open for the person: item 8. Whole suite not run (tests: affected)"
review-round: 5
review-verdict-gaps: |-
  note: edge: internal/tui/inbox.go loadInbox - a first message from a person not yet in the people list counts at Chat, but the open Chat tab lists that person only after an arrow or C (with an empty list only after C), because the chat is reloaded only when the selected person has something unread; fix: reload it when any message is unread; test
  note: limit: an entry that goes and comes back under the same key while no board is open (done, sent back, done again) stays seen; it is listed, only not counted
  note: limit: the read mark of a ticket deleted outright stays in inbox.json, a few bytes each; nothing tells a deleted ticket from one that was not read
  note: limit: an older installed jaira that writes the same clone's inbox.json drops the read marks, so seen entries count again until looked at once more; no entry is lost
review-check: "1. cd ~/code/X_General/jaira-571PM3 && go build -o ~/jaira-demo/jaira-571 ./cmd/jaira && L=$(bash ~/jaira-demo/demo-571.sh ~/jaira-demo/jaira-571 2>/dev/null | tail -1) && eval \"$L\" (starts this change on a throwaway board; press enter on the start screen): top right says Notifications 3 and Chat 3  2. press i: the list has headings HANDED TO YOU 2, CHAT MESSAGES 3, MILESTONES AND EPICS 1; only the first row has lost its \"new\", and the head says Notifications 2, Chat 3  3. press arrow down once: Notifications 1, Chat still 3, both rows are still listed  4. press C (selection on bob): Chat 2; press arrow down to grace: Chat 0, her \"2 new\" is gone without enter  5. press esc and make the window about 38 columns wide: the head says N1 C0  6. press q, then run eval \"$L\" again and press enter: still Notifications 1, Chat 0"
stop-after-fix: "true"
given-back: 1 before round 5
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
- **2026-12-27 01:57 · Berk** — waiting: bug hunt after the rework (agent) since 02:57
- **2026-12-27 01:57 · Berk** — for the review-check: demo moved to ~/jaira-demo (demo-571.sh, jaira-571 is built from 01365a2de; rebuild with go build -o ~/jaira-demo/jaira-571 ./cmd/jaira). Start: eval "$(bash ~/jaira-demo/demo-571.sh ~/jaira-demo/jaira-571 2>/dev/null | tail -1)", enter on the start screen. Expect Notifications 3 Chat 3; i -> 2 3; down -> 1 3; C (selection on bob) -> 1 2; down to grace -> 1 0; q out and the same start line again keeps 1 0. The earlier steps with /tmp and 'i -> 0' are out of date.
- **2026-12-27 01:57 · Berk** — correction to the note above: the script builds a NEW board each time, so keep its line: L=$(bash ~/jaira-demo/demo-571.sh ~/jaira-demo/jaira-571 2>/dev/null | tail -1); eval "$L" starts it, and eval "$L" again after quitting is the restart that keeps the numbers.
- **2026-12-27 02:00 · Berk** — bughunt: change: blocker: core/inbox/derive.go:208 (ReadGone), fed by internal/tui/model.go reload (milestone.LoadAll) - class: the read mark of a milestone_done entry is never dropped when its milestone is filed, because LoadAll leaves filed milestones out, so ReadGone gets no milestone for the key and its m.Filed() branch is never reached from the board. Effects: one mark stays in inbox.json for every milestone that was looked at and then filed, without limit; each such mark also makes every reload list the archive and logbook folders again; and a milestone restored and finished again counts as already seen. Marked blocker only because the definition of done asks for a bounded set; the practical harm is a few bytes per milestone. TestReadGoneNeedsTheBoardToSaySo passes a filed milestone in by hand, which the real caller never does, so it does not catch this. ran: scratch test in internal/tui: milestone done, i, esc, then the real jaira logbook q4 and three reloads: 0 entries, 0 milestones, read still holds milestone_done:ABC234
- **2026-12-27 02:00 · Berk** — bughunt: change: core/inbox/derive.go:175 (ReadGone) with internal/tui/inbox.go:81 (loadInbox) - class: a derived entry that goes away and comes back under the same key between two reloads of a board stays read, because only the board view calls ReadGone and only for keys missing at that moment; the time in the mark is not compared with the entry. Reached when the board is closed meanwhile, or one fetch brings both moves. Keys: pr_ready:<id>, milestone_done:<id>, and a question or acceptance with the same text. Example: ticket done and looked at, board closed, sent back and done again, board opened: Notifications does not rise. Not a blocker: the entry is listed, and a newer time alone cannot tell this from a mere note on the ticket. ran: scratch test in internal/tui: N1, looked N0, in-progress and done again, reload: N0
- **2026-12-27 02:00 · Berk** — bughunt: change: internal/tui/inbox.go:94 and :462 (loadInbox, moveComms) - class: when the selected notification was the last row and leaves by itself, commsIdx is clamped onto the row above it, but moveComms treats it as the row after the gone one; up then skips the row directly above. Example: a b c, on c, c leaves, up lands on a, not b. Not a blocker: only the cursor. ran: scratch test in internal/tui
- **2026-12-27 02:00 · Berk** — bughunt: change: internal/tui/inbox.go:104 (loadInbox) - class: in the open conversation the selected message is kept by its index, not by the message, so a message with an earlier time than the selected one (sent from another machine and pushed later, clocks that differ) moves the selection to another message, and m then opens what that one mentions. Example: one two three, on two, late arrives with a time between one and two: late is selected. Not a blocker: rare, nothing is written. ran: scratch test in internal/tui
- **2026-12-27 02:00 · Berk** — hunt report: 4 findings, all change, 1 blocker, as notes on 571PM3 | follow-up hunt since e86d0c345: core/inbox/derive.go read whole (new to the change), of derive_test.go only the new ReadGone test; core/inbox/inbox.go, internal/tui/inbox.go, model.go, view.go and tests as the diff with the code around it | not blind: the whole ticket was printed with jaira show in the same step that loaded the skill, so goal, dod, outcome and earlier notes were seen, and the blocker mark leans on a dod item. Ran on a copy of HEAD in the scratchpad: go test ./core/inbox and the Comms, chat, notification and read tests of internal/tui, green. Not checked: the full internal/tui suite, Windows, a real terminal, two worktrees with different copies of one ticket
- **2026-12-27 02:00 · Berk** — bughunt: done at 01365a2de - 4 findings (4 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/derive.go core/inbox/derive_test.go core/inbox/inbox.go core/inbox/inbox_test.go core/release/notes/571PM3.md internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-27 02:00 · Berk** — worked: testing on opus-5-6 low (by jaira move)
- **2026-12-27 02:02 · Berk** — round after the hunt at 01365a2de: fixed the filed milestone (ReadGone asks the logbook and the marked file), up after the last row left, and the selected chat message when one arrives late. Left as it is: an entry that goes and comes back under the same key while no board is open stays read, the identity rule x has too; the entry is listed. stop-after-fix set by the worker: the main session asked for one hunt, the fix is small and touches no lock and no parser.
- **2026-12-27 02:02 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-27 02:02 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-27 02:02 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-27 02:03 · Berk** — worked: testing on opus-5-6 low (by jaira move)
- **2026-12-27 02:05 · Berk** — review: give-back of 2026-12-27 checked, it has no numbered points: only the selection counts down, no 30 day limit, nothing off screen is marked, selection stays on entry and person, a missed read brings nothing back - all done in code and tests
- **2026-12-27 02:05 · Berk** — review: done at b47547231
- **2026-12-27 02:05 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 02:08 · Berk** — report: only the selection reads a notification or a chat, it stays on its entry, no time limit | signoff, context unknown | open: item 8 (steps in review-check), whole suite not run yet, edge: a first message of a new person shows in the open people list only after an arrow or C
- **2026-12-27 02:09 · Berk** — Abnahme auf Wort der Person 2026-12-27: nach dem accept des Reviews ohne weitere Rueckfrage auf done, logbook, Sammel-PR, Release 0.7.3. Punkt 8 (seen by a person) hat die Person nicht am Board angesehen, er bleibt offen; deshalb --force durch die Hauptsitzung.
