---
id: 01MAVJY9KFK1KY9S9TA3ZX93X2
title: "Ein Postfach legt jede Person selbst an: jaira init fragt danach, der Chat-Tab bietet es an"
status: testing
ready: true
creator: Berk
assignee: Berk
goal: "Schreiben kann man nur Personen, die auf diesem Board selbst ein Postfach angelegt haben; wer keins hat, sieht im Chat-Tab, was es ist, und legt es dort an."
context: |-
  Seit 0.7.3 listet der Chat jeden, der in den letzten 30 Tagen zugewiesen, angelegt oder committet hat, auch Leute, die jaira nie benutzt haben oder doppelt vorkommen.
  Wunsch von Berk am 27.12.2026: jede Person legt ihr Postfach mit ihrem jaira selbst an, nicht erst ein Commit. Allein an einem Projekt braucht man keinen Chat, deshalb wird gefragt statt automatisch angelegt.
  SA3BER (Verschluesselung) legt je Rechner einen Schluessel an und traegt ihn beim ersten Start selbst in die Personenliste ein; ohne Schluessel des Empfaengers wird nicht gesendet. Dieser Eintrag ist praktisch das Postfach: hier wird aus dem automatischen Eintrag eine Entscheidung der Person.
  Wer ein Repo mit Board klont, fuehrt kein jaira init aus; fuer diese Personen ist der Chat-Tab der Weg.
definition-of-done: "jaira init fragt im Terminal, ob ein Postfach angelegt werden soll, mit einem Satz, wofuer es gut ist (mehrere Personen oder mehrere PCs), und der Antwort 'spaeter'; ohne Terminal, mit --json und bei Agenten wird nie gefragt und nichts angelegt; Test"
tags:
  - tui
blocked-by:
  - 01MAS4JM1N0HVYHB4WJKSA3BER
related: []
follows: 01MASMA07SK7MJ3G0NR74PGXHM
commits: []
created-at: 2026-12-27T11:07:30Z
updated-at: 2026-12-30T01:22:11Z
updated-by: Berk
claimed-by: ZX93X2-worker
claimed-at: 2026-12-27T23:48:38Z
executed-by: opus-5-6 medium
outcome-what: "A mailbox is created by its person: 'jaira init' asks at a terminal, the Chat tab (i, then C) explains it and o creates it, 'jaira mailbox on|off' does both. A fetch, 'jaira inbox', 'jaira msg', 'jaira answering on' and the page Messages of 'jaira web' no longer put a message key on the people list by themselves; only another computer of somebody with a mailbox still joins. Chat tab and page list people with a mailbox and people there are messages with. 'jaira msg' to somebody without one, or with it off, says so and sends nothing."
outcome-why: "The chat listed everybody who was active in 30 days, also people who never used jaira, and the key was published without asking. Alone on a project nobody needs a chat."
outcome-resolves: "All items but the one a person sees. Class: every path that wrote the key unasked goes through Box.PublishKey, which asks for a mailbox first. Checked: concurrency (off is read again on the newest list inside the leased write and once more before a message goes out; a kept yes never undoes an off), error paths (offline and unshared boards keep the yes, a refused push keeps it and is told, no git repository is an error), input (joined lines, token twice, two people in one clone, a name not linked yet), permissions (a key a stranger puts on a line can make that person's computer add its public key too; it is told)."
review-summary: "none"
review-gaps: "the second list of who can be chatted with (Chat tab and jaira web) is one function now, inbox.CircleOf; the reading of the recent authors in both went with its last caller, 'jaira people' still uses it. Left: identity.LinkEntry beside cli linkName, since one runs inside the leased write of the key and refuses a taken name, the other pushes on its own and is silent"
test-verdict: "fail: no git repository is taken for no remote yet"
hunt-verdict: "fail: bughunt done at 5d747f973, 6 change, 2 blockers (a mailbox under an unlinked name, a kept yes overrules a later off)"
round: 3
back-from: critique
back-by: lane
back-count: 1
---

# Ein Postfach legt jede Person selbst an: jaira init fragt danach, der Chat-Tab bietet es an

## Definition of Done

- [x] jaira init fragt im Terminal, ob ein Postfach angelegt werden soll, mit einem Satz, wofuer es gut ist (mehrere Personen oder mehrere PCs), und der Antwort 'spaeter'; ohne Terminal, mit --json und bei Agenten wird nie gefragt und nichts angelegt; Test
  proof: internal/cli/mailbox.go offerMailbox; TestInitOffersAMailbox, TestNobodyElseIsOfferedAMailbox
- [x] Ohne Postfach zeigt i > C statt der Personen eine Erklaerung, was ein Postfach ist und was man damit kann, und eine Taste, die es anlegt; Test
  proof: internal/tui/inbox.go mailboxText, openMailbox; TestTheChatTabOffersAMailbox
- [x] Der Chat listet nur Personen mit Postfach und solche, mit denen es schon Nachrichten gibt; jaira msg an jemanden ohne Postfach sagt das und sendet nicht; Test
  proof: core/inbox/look.go CircleOf, core/inbox/box.go Send; TestTheChatListsWhoHasAMailboxOnce, TestMsgToAPersonWithoutAKeyIsRefused, TestMailboxOnAndOff, TestThePageCreatesNoMailbox
- [x] Notifications (Zuweisungen, Fragen, Abnahmen) funktionieren auch ohne Postfach; Test
  proof: TestNotificationsNeedNoMailbox, TestAnAssignmentArrivesWithoutAMailbox
- [x] Ein Befehl legt das Postfach an und schaltet es wieder ab, auch fuer Agenten auf Anweisung der Person; Test
  proof: internal/cli/mailbox.go newMailboxCmd; TestMailboxOnAndOff, TestAMailboxSwitchedOffLosesNoMessage
- [x] Wer den Chat schon benutzt, verliert beim Aktualisieren keine Nachricht; Test
  proof: TestAnOldKeyIsAMailbox, TestAMailboxSwitchedOffLosesNoMessage; by hand from a built v0.8.1: the unread message was there after the update
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/ZX93X2.md
- [ ] seen by a person: i, then C on a board without a mailbox (the explanation, the key o), and the question of jaira init in a terminal
- [x] Ein zweiter Rechner derselben Person wird nicht gefragt und bekommt seinen Schluessel wie bisher; abgeschaltet bleibt abgeschaltet, auf jedem Rechner; Test
  proof: core/inbox/mailbox.go PublishKey, core/people/people.go MailboxOff; TestAnotherComputerJoinsTheMailbox, TestAMailboxSwitchedOffLosesNoMessage

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 22:58 · Berk** — Berk 2026-12-27: bauen. SA3BER ist fertig und in 0.8.0. Startet nach CN3SY9/BKHK32/JAS3WT auf deren Branch feat/cn3sy9, weil beide internal/tui/inbox.go aendern. Der Schluessel auf der Personenliste ist das Postfach: heute traegt ihn das Board beim Start selbst ein (SA3BER), kuenftig erst nach dem Ja der Person. Wer schon einen Schluessel hat, hat schon ein Postfach und wird nicht gefragt.
- **2026-12-27 22:59 · Berk** — answer: Soll ich CN3SY9, BKHK32 und JAS3WT (eigener Entwurf pro Person) jetzt zusammen von einem Agenten bauen lassen, bis zur Human-Lane? -> also ja bauen
- **2026-12-27 23:50 · Berk** — decisions taken before the plan (nobody asked, all from the code and the start prompt; disagree at review):
1. The mailbox belongs to the person, not to the computer: it is on when their line of the people list has a message key and is not switched off. A second computer of the same person is therefore not asked: it adds its own key as in 0.8.0, the first computer names that key in the inbox, and 'jaira people trust' confirms it as before. No message is lost: until then they are readable on the first computer.
2. Off keeps the keys on the list and adds the token 'mailbox=off' to the line. Taking the keys off would make every message the person sent and nobody fetched yet look forged, since the recipient checks the signature with the key on the list, and an old 0.8.0 on another computer would switch it on again by itself. 0.7.2 and later keep unknown tokens.
3. A yes that cannot be carried out now (no remote yet, offline, a board nothing of which was ever sent) is remembered in this clone and done with the next fetch.
4. Writing needs a mailbox of one's own too: the recipient checks the signature with it. Without one nothing is sent.
5. While off, messages that arrived stay readable in the chat; the explanation takes the place of the people where there are no messages.
6. The commands between one's own computers (jaira worker listen, --on) use the same key, so they ask for the mailbox instead of publishing the key.
- **2026-12-28 00:08 · Berk** — checked by hand with a built v0.8.1 beside this build: 0.8.1 keeps the token mailbox=off, still sends to a mailbox that is off (the message arrives and can be read, the help says so), and its own key joining the line does not switch the mailbox on. The Chat tab no longer reads the git history: who only commits is not listed. The names of people who are not on the list come from their messages now.
- **2026-12-28 00:14 · Berk** — waiting: go test internal/cli, refsync, remote (own background run) since 01:14
- **2026-12-28 00:15 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 00:15 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 00:15 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 00:16 · Berk** — testing: class: ErrNoGitRepo wraps ErrNoRepo, so 'no git repository at all' is taken for 'no remote yet'; example: 'jaira mailbox on' in a directory without git answers pending, exit 0, and jaira init asks there; fix: ask for ErrNoGitRepo first in inbox.later and in cli offerMailbox, with a test. Everything else tried by hand held: private board sends nothing, three parallel 'on' all land, on and off at once ends in one state both computers show, off with the remote gone changes nothing.
- **2026-12-28 00:16 · Berk** — waiting: bug hunt (own subagent) and go test internal/cli since 01:16
- **2026-12-28 00:21 · Berk** — bughunt: change: blocker: core/inbox/mailbox.go:184 (publishKey, AddKey) - class: a mailbox is opened under a jaira name that is not linked on the people list yet, so the line gets a key and no id, and identity.currentIn then takes the person's own name for somebody else's and falls back to git's; every way in: 'jaira mailbox on' before the first 'jaira fetch' of a clone, a kept yes done by 'jaira inbox' after 'whoami --set' offline, by reading also o in the Chat tab where the name was not linked; example: jaira name igor, git name igorgit, fresh clone, first command 'jaira mailbox on' says on; the next 'jaira mailbox' says none, 'jaira msg' is refused with no_mailbox, 'jaira mailbox off' does nothing while others still send to igor, and their messages do not show in 'jaira inbox', also after 'jaira init' without a terminal and 'jaira fetch'. Only 'jaira whoami --join' repairs it. With 'jaira fetch' first it is right (line has the id). The same AddKey without an id was there before for 'jaira inbox' (base build does it too); marked change because the new command and the kept yes reach it, and now the mailbox hangs on it; ran: both builds on a throwaway board
- **2026-12-28 00:21 · Berk** — bughunt: change: blocker: core/inbox/mailbox.go:152 with :63 - class: a yes kept in a clone (mailbox-wanted) has no age and is not dropped when the mailbox is switched off elsewhere, so it overrules a later off; example 1: computer 1 'mailbox on' offline, computer 2 'mailbox on' then 'mailbox off', computer 1 online 'jaira inbox': mailbox=off is gone from the list and the mailbox is on for all computers, nobody asked; example 2: the mailbox is on already, 'mailbox on' again while offline answers 'is on' and still leaves the file, then off on computer 2 is undone by the next 'jaira inbox' on computer 1. Two clones on one computer share the fault. The help says off holds on all your computers; ran: two clones with two homes on a throwaway board, both examples
- **2026-12-28 00:21 · Berk** — bughunt: change: core/refsync/refsync.go:1635 with core/inbox/mailbox.go:157 - class: the error of a kept yes is dropped: any error that is not offline, no repo or busy deletes the yes, and Syncer.PublishKey returns only a bool, so neither 'jaira inbox' nor the board says it; example: 'mailbox on' offline answers 'is created with the first fetch that can', the remote then refuses the push (pre-receive hook), 'jaira inbox' exits 0 without a word, the mailbox is none, and stays none once the remote accepts again; ran: throwaway board with such a hook
- **2026-12-28 00:21 · Berk** — bughunt: change: core/inbox/mailbox.go:33 (MailboxLater), internal/cli/fetch.go:131, internal/cli/mailbox.go:67 - class: 'the first fetch that can' creates the mailbox only where PublishKey is called, which is the board, 'jaira inbox' and the worker commands for another computer ('jaira msg' does it itself); example: a yes given offline, then online 'jaira fetch', 'jaira list' and 'jaira mailbox': still pending, and 'jaira mailbox' has just fetched and repeats the sentence; 'jaira inbox' creates it; ran: throwaway board
- **2026-12-28 00:21 · Berk** — bughunt: change: internal/cli/mailbox.go:114 with core/inbox/mailbox.go:85 - class: ErrNoGitRepo wraps ErrNoRepo, so a check for ErrNoRepo alone takes 'no git repository' for 'no remote yet'; example: 'jaira init' at a terminal in a directory without git offers a mailbox (the comment there says it returns), and yes, like 'jaira mailbox on', answers with exit 0 that it comes with the first fetch, which cannot happen there; ran: script -qec 'jaira init' in a directory without git
- **2026-12-28 00:21 · Berk** — bughunt: change: internal/tui/inbox.go:388 - class: mailboxBusy is one flag for all boards and switchBoard does not clear it; example: o on board A with a slow remote, switch to board B, o there does nothing and says nothing until A has answered; read
- **2026-12-28 00:21 · Berk** — hunt report: 6 findings, all change, 2 of them blockers, 0 pre-existing, as notes here | read whole: core/inbox mailbox.go, trust.go, box.go, control.go, chat.go, core/people people.go and store.go, internal/cli mailbox, msg, inbox, name, people, home, board, workers_remote, internal/tui/inbox.go; in part, around the change and its callers: refsync.go, tickets.go (init), tui/model.go, view.go, refs.go, root.go, the rest of core/inbox, core/identity, core/gitref; test files and docs not hunted, except mailbox_test.go of internal/cli | not confirmed: a mailbox switched off between the two fetches of one Send (publishKey returns no error and Send goes on), read only, not run. No Go tests were run. The hunter saw the ticket's story before reading the skill, so the eyes were not fully fresh
- **2026-12-28 00:21 · Berk** — bughunt: done at 5d747f973 - 6 findings (6 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/box.go core/inbox/box_test.go core/inbox/control.go core/inbox/mailbox.go core/inbox/mailbox_test.go core/inbox/trust.go core/inbox/trustmodel_test.go core/people/people.go core/people/people_test.go core/refsync/mail_test.go core/refsync/refsync.go core/release/notes/ZX93X2.md core/remote/remote_test.go docs/COMMANDS.md docs/adr/0080-sync-messages-are-encrypted-and-signed.md internal/cli/board.go internal/cli/home.go internal/cli/inbox.go internal/cli/mailbox.go internal/cli/mailbox_test.go internal/cli/msg.go internal/cli/msg_test.go internal/cli/name.go internal/cli/name_test.go internal/cli/people.go internal/cli/root.go internal/cli/tickets.go internal/cli/workers_remote.go internal/cli/workers_remote_test.go internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/mailbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-28 00:22 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 01:12 · Berk** — merged origin/master (0.8.10). Where CN3SY9 or BKHK32 met master both behaviours stay: the Notification tab keeps CN3SY9's folded sections and leaves messages out, jaira web still lists messages under CHAT MESSAGES; MENTIONS, OWED AFTER DONE and the chats' questions are sections of the tab too. The chat shows waiting messages this computer's copy lacks (CN3SY9) and colours names with @ (T81WNT). New on master and touched by this ticket: the page Messages created a mailbox on opening, it does not any more and lists only mailbox owners; it has no button to create one, it names the command. A name only on commits of the last 30 days is no longer suggested after @. The two-day hang of the test run was TestAKeptYesIsCarriedOut: its second board was set up with the fake terminal still on, so jaira init waited on the real stdin; fixed
- **2026-12-30 01:12 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 01:15 · Berk** — critique: the help of 'jaira web' still said that opening the page publishes the message key; corrected. Else the shape stands: one rule in inbox.CircleOf and Box.PublishKey, read by the board, the page and the commands
- **2026-12-30 01:15 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 01:15 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 01:15 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 01:15 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 01:22 · Berk** — bughunt: change: blocker: core/inbox/mailbox.go:221-232 (publishKey), also :49 Mailbox and :160 CloseMailbox (read) - class: b.me() is the name from before the fetch, but Link works on the list that came with it. Where that list ties this computer to a line of another name (one under its git name, without an id), LinkEntry puts the id on that line and AddKey(me) opens a second line under the chosen name with the key and no id; after that the person acts as the first line. Example: jaira name igor, git name igorgit; the name was chosen while offline, meanwhile the list got a line igorgit (another computer's 'mailbox on', or 'jaira people alias'). 'jaira mailbox on' says on, the list has 'igor: key' and 'igorgit: id'; the next 'jaira mailbox' says none. With a mailbox on at the other computer, 'jaira msg igor' of somebody else says 'Sent to igor' and the message never shows in the reader's 'jaira inbox'. The same comes from a kept yes through 'jaira fetch' (internal/cli/fetch.go:208-212: linkName first, then PublishKey with the refs.Me from before) and 'jaira inbox'. It is the rest of the first blocker of the earlier hunt; ran: this build on a throwaway board, three homes, all three ways
- **2026-12-30 01:22 · Berk** — bughunt: change: core/inbox/mailbox.go:66-78 (Wanted, want) - class: a kept yes is found again only by the name the person had then, and the chosen name is not among a person's names once the list has them under another; so it is dropped without a word and the file mailbox-wanted stays. Example 1: yes given offline as igor, a line igorgit without id arrives, the background fetch links it: 'jaira mailbox' says none, 'jaira fetch' creates nothing. Example 2: igor belongs to somebody else: 'jaira fetch' says 'could not be created yet' once, the next 'jaira mailbox' says none instead of pending. Not marked a blocker: 'jaira mailbox' does tell that there is none, and asking again works; ran: throwaway board, both examples
- **2026-12-30 01:22 · Berk** — bughunt: change: internal/tui/inboxanswer.go:148 (giveAnswer) - class: the cursor counts rows of noteRows since the merge (headings and shown entries), but is still held in bounds by len(inboxEntries), which has no headings and does have messages and folded entries; ackEntry was adapted (nearestNote), this was not. Example 1: four questions of chats, the last one answered: the cursor jumps to the middle one. Example 2: the same with five waiting messages: the cursor stands below the last row, nothing is selected and the pane says 'The selected entry is gone.' No data is lost; blame names the line as older, the row model it now meets came with the merge 85c658bd3; ran: a scratch test through go test -overlay
- **2026-12-30 01:22 · Berk** — hunt report: 3 findings, all change, 1 a blocker, as notes here | read whole: core/identity/name.go, internal/cli/fetch.go, core/inbox/mailbox.go, internal/tui/inboxanswer.go; read as a diff with callers: core/inbox box, trust, look, chat, derive, core/people, core/refsync, internal/cli mailbox, msg, name, people, answering, workers_remote, web, web_messages, internal/tui inbox, refs, model, the page's sources; tests of core/inbox (all), internal/tui and internal/cli (mailbox, chat, inbox, page patterns) pass | not checked: the built page bundle, the page in a browser, the board in a real terminal, docs only skimmed; the board (tui) with a stale name read only. The hunter had read the ticket with 'jaira show' before the skill, so the eyes were not fresh
