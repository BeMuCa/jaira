---
id: 01MAWXY73RWAJD8WH1M33RYR2E
title: "jaira web: Notifications und Chat wie im Terminal, mit den Fragen aus dem Cockpit"
status: critique
ready: true
creator: alex
assignee: alex
goal: Am Handy oder im Browser sieht man dieselben Notifications wie im Terminal und schreibt mit den Leuten des Projekts.
context: |-
  Alex am 2026-12-27: Berks Chat und Notifications aus dem Terminal samt unseren Fragen aus dem Cockpit auch ins Web.
  Im Terminal: Taste i, zwei Reiter, Notification und Chat; Daten aus core/inbox (Derive, Rows, Box.Chats), Senden wie 'jaira msg'.
  Im Web gibt es heute Waiting und Overview mit den Fragen des Cockpits (POST /api/asks, /api/asks/answers), aber weder Notifications noch Chat.
  @ in einer Nachricht zeigt auf ein Ticket oder einen Milestone (inbox.Mentions), nicht auf eine Person.
  Nachrichten sind verschluesselt (SA3BER); der Schluessel liegt auf dem Rechner, auf dem 'jaira web' laeuft. Wer die Seite ueber --allow-host oeffnet, darf darum erst nach dem Entsperren lesen und schreiben.
  PB664F (Berk) beantwortet Ticket-Fragen im Browser fuer Leute ohne registriertes Geraet; das bleibt dort.
definition-of-done: "Eine Seite 'Messages' hat die Reiter Notifications und Chat; die Notifications zeigen dieselben Eintraege in derselben Reihenfolge wie Comms, dazu die offenen Fragen des Cockpits; ein Eintrag oeffnet sein Ticket oder seine Frage, und er laesst sich erledigen; Test"
tags:
  - web
blocked-by:
  - 01MAWXMRRZ61XRW6A7V5R20N86
related:
  - 01M8MATJVWTNTWS8075FVX6N7V
  - 01MAS4JM1N0HVYHB4WJKSA3BER
  - 01M6H737KDSDZK78K4KRPB664F
commits: []
created-at: 2026-12-27T23:38:56Z
updated-at: 2026-12-28T03:22:38Z
updated-by: alex
claimed-by: NVV6MG-3123662
claimed-at: 2026-12-28T02:00:57Z
executed-by: opus-5-6 medium
outcome-what: "'jaira web' has a page Messages (/messages) with the tabs Notifications and Chat and the unread number in the bar. Notifications are Comms' own list (inbox.Look, now shared by both) with the cockpit's open questions on top; Chat sends through inbox.Box.Send like 'jaira msg'. Through --allow-host only an unlocked device reads or writes, signed; on Linux 127.0.0.1 answers only the same user. Drafts stay in the browser per person."
outcome-why: "Notifications, questions and chat could be seen only in the terminal, not on a phone or in the browser."
outcome-resolves: "One reads the same notifications as in the terminal and writes with the people of the project, on a phone and in the browser."
review-summary: "none"
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: "none (round 2 read only the fixes of the hunt; round 1 removed the unused type Drafts and a Marker branch nothing reached)"
test-verdict: "pass: affected tests green (RC=0): core/web, core/inbox and the web, msg, inbox and summary tests of internal/cli with -race, Comms and chat tests of internal/tui, 185 page tests, committed build matches; whole suite: not run yet. DoD 1-5 and 7 verified in the tree; DoD 6 in Chromium at computer and phone size with a virtual passkey, not on a physical phone. Function on a scratch board: send arrives, no key/unknown/remote gone refused with 409 and nothing kept as sent, four parallel sends each arrive once"
hunt-verdict: "fail: bughunt done at 3ddc731a1, 2 change: a message sent while the page asks for the name publishes the key under a guessed one (blocker); Messages reads the shared Repo while a rename writes it"
---

# jaira web: Notifications und Chat wie im Terminal, mit den Fragen aus dem Cockpit

## Definition of Done

- [x] Eine Seite 'Messages' hat die Reiter Notifications und Chat; die Notifications zeigen dieselben Eintraege in derselben Reihenfolge wie Comms, dazu die offenen Fragen des Cockpits; ein Eintrag oeffnet sein Ticket oder seine Frage, und er laesst sich erledigen; Test
  proof: TestTheNoticesAreThoseOfCommsAndTheQuestions (internal/cli/web_messages_test.go); opening and done also seen in Chromium
- [x] Der Chat zeigt Personen mit Zahl ungelesener Nachrichten und den Verlauf; Senden geht denselben Weg wie 'jaira msg'; hat jemand keinen Schluessel, sagt die Seite, was diese Person tun muss; Test
  proof: TestAMessageGoesThereAndBackThroughThePage, TestThePageSaysWhatSomebodyWithoutAKeyHasToDo (internal/cli/web_messages_test.go)
- [x] Ein Entwurf bleibt bei seiner Unterhaltung, auch nach Neuladen, und geht nie an jemand anderen; Test
  proof: 'a draft stays with its person, over a reload and in another project' (core/web/ui/src/pages/messages/model/messages.test.ts)
- [x] Ueber --allow-host kommt kein Text einer Nachricht oder Frage ohne entsperrtes Geraet aus der API, und Senden ist unterschrieben wie Execute; Test
  proof: TestTheProxyGetsNoTextUnsigned (internal/cli), TestMessagesAreForThePersonAlone, TestAnUnlockedDeviceReadsTheMessages (core/web/messages_test.go)
- [x] @Ticket und @Milestone in einer Nachricht sind anklickbar; Text wird nie als HTML ausgefuehrt; Test
  proof: TestAMessageNamesTicketsAndMilestones (internal/cli); 'a message is cut at what it names, and nothing of it is lost' (messages.test.ts)
- [x] An einem Handy und am Rechner mit Bildschirmfotos geprueft; die Zahl des Ungelesenen steht an der Leiste
  proof: Chromium at 1280x860 and emulated phone 390x844 with virtual passkey, see note of 2026-12-28; no physical phone; screenshots shown in the worker session only
- [x] core/release/notes/<ID>.md und 'jaira web --help'
  proof: core/release/notes/3RYR2E.md; internal/cli/web.go, paragraph 'Messages, at /messages'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 02:01 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 02:03 · alex** — decisions (worker 2026-12-28), nobody asked for them, all from code and ticket: (1) 'Frage' in the --allow-host item = the cockpit's questions; a ticket's own question is board data and is on GET /api/waiting already. (2) On 127.0.0.1 no unlocking, as the context says; but any account on the machine reaches the port (reason given at handleSummary), so on Linux messages and sending answer only to a connection of the same user or root. (3) 'Erledigen' = inbox.Ack as x in Comms; for a cockpit question it hides the entry here, the question stays open under Waiting until answered. (4) Opening an entry or a conversation marks it read, as the selection in Comms does. (5) The bar shows the number for a locked device too: a number is no text. (6) The page publishes this computer's message key as the board does, else nobody could write to a web-only user.
- **2026-12-28 02:27 · alex** — Cockpit questions are notices with key 'asked:<file name>', a section of their own on top, and count as unread until answered or done: looking at one is no answer. They are answered under Waiting, not in Messages, because only there is the answer signed against the question as shown.
- **2026-12-28 02:27 · alex** — Seen in Chromium against a throwaway board (ada, grace, linus), 2026-12-28, at 1280x860 on 127.0.0.1 and at 390x844 through an HTTPS proxy with a virtual passkey: list, question, ticket, milestone, send, no-key text, draft after reload and after Lock, number on the bar locked and unlocked, no sideways scrolling, <img onerror> stays text. A real phone was not used.
- **2026-12-28 02:27 · alex** — Changing an assignee in jaira web has failed since R20N86 (GET /api/form?board=undefined, 400). Not from this ticket, filed as BT6ECP.
- **2026-12-28 02:27 · alex** — waiting: go test ./internal/cli (message tests), ./core/inbox, ./internal/tui (heavy queue on this machine, other projects run first) since 02:27
- **2026-12-28 02:31 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 02:32 · alex** — critique: core/web/ui/src/pages/messages/model/draft.ts: hasArrived/sentAlready and tried.before guess from equal texts whether a lost send arrived. Drop them: the press number already keeps a signed send from going out twice, and on the computer the error says to look above. The guess also throws away a draft when the same words were sent from the terminal. Let stand: polling reads the list twice (unread, then messages), 0.2 s each on a copy of this board with 298 tickets.
- **2026-12-28 02:32 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 02:34 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 02:34 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 02:35 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 02:37 · alex** — waiting: bug hunt (subagent) and go test -race of core/web, core/inbox, internal/cli, internal/tui, affected parts, since 02:37. Function pass done on a throwaway board: send 200; no key and unknown person 409, empty 400, foreign origin 403, remote gone 409 and nothing kept as sent; 3 page sends and 1 'jaira msg' in parallel each arrived once; 4 parallel done marks all kept
- **2026-12-28 02:50 · alex** — bughunt: change: blocker: internal/cli/web_messages.go:214 - class: a write of the page Messages uses who the person was when the project was opened, not who they are now; publishKey checks today's names (b.me) but refs.PublishKey builds its box from refs.Me, set once in newSyncer (refs.go:59) and never refreshed; also :248, SendMessage never calls actAsNow, so the ref commit has the old author although the comment says it is settled. Example: git has no user.name, 'jaira web' is open, the person answers the name question with 'Ada Lovelace', then opens Messages: the key goes on the shared people list under a second person 'alexander.sacharov' (the account name), Ada Lovelace has no key and nobody can write to her, while the page says the key is published. With a git name that the list links as alias the key lands right. After 'people rename ada -> Ada Lovelace' the inbox ref commit still says author ada. ran: scratch tests on openWebProject + answerFromPage + Messages, and on SendMessage (go test -overlay ./internal/cli)
- **2026-12-28 02:50 · alex** — bughunt: change: internal/cli/web_messages.go:208 - class: the once-in-this-process mark (keyAsked) is set before the publishing and stays when it did nothing: remote offline, people list busy, or no jaira ref on the clone yet; the result is dropped. Example: Messages is opened while the remote is unreachable, the remote comes back, Messages is opened three times more: no key on the list, and nobody can write to this person until they send something themselves or 'jaira web' restarts. The board tries again with each fetch (internal/tui/refs.go:173). ran: scratch test with the bare remote moved away and back; a direct PublishKey afterwards wrote the key
- **2026-12-28 02:51 · alex** — bughunt: change: internal/cli/web_messages.go:47 - class: a key of an entry computed on each read that is not in derivedKeyPrefixes (core/inbox/derive.go:274) loses its ack after 30 days (core/inbox/inbox.go:463); 'asked:' is the only such key. Example: a cockpit question marked done and still open comes back as unread 31 days later. ran: scratch test, ack set back by 31 days, then any inbox write
- **2026-12-28 02:51 · alex** — bughunt: change: internal/cli/web_messages.go:175 - class: a text of several lines loses the indentation of every line, since inbox.Clean trims each; holds for chat lines, notices and options. Example: 'steps:\n  - a\n    b: 1' is shown as 'steps:\n- a\nb: 1', so YAML or code sent in a message reads wrong, though the page keeps white space (whitespace-pre-wrap); the sent message itself is intact. ran: scratch test on cleanLines
- **2026-12-28 02:51 · alex** — hunt report: 4 findings, all change, 1 blocker, as notes on 3RYR2E | read whole: internal/cli/web_messages.go, web_source.go, web_summary.go, core/web (hub, messages, peer, phone, web, write), core/inbox (inbox, look, derive, box, chat, rows), ui pages/messages, entities/message, entities/phone, Frame, App; read as a diff only: internal/tui/inbox.go, internal/tui/model.go; only skimmed or in part: internal/cli/web.go, web_write.go; not read: the ticket form components, web_test.go, hub_test.go, core/web/messages_test.go, README and docs, the built dist | not checked: no browser and no phone was used, the UI was read only; peer.go on macOS/WSL not run; the hunter saw the ticket's story (jaira show ran before the skill was loaded), so the eyes were not fully fresh
- **2026-12-28 02:51 · alex** — bughunt: done at f5e3ec87f - 4 findings (4 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/inbox.go core/inbox/look.go core/release/notes/3RYR2E.md core/web/hub.go core/web/hub_test.go core/web/messages.go core/web/messages_test.go core/web/peer.go core/web/phone.go core/web/ui/dist/assets/index-4H8I5SWj.js core/web/ui/dist/assets/index-B_nFzAMj.css core/web/ui/dist/assets/index-CyFApHkQ.css core/web/ui/dist/assets/index-Dl-FVyQf.js core/web/ui/dist/assets/index-DrqEh5Wr.js core/web/ui/dist/index.html core/web/ui/src/app/App.svelte core/web/ui/src/entities/message/api/messages.ts core/web/ui/src/entities/message/index.ts core/web/ui/src/entities/message/model/types.ts core/web/ui/src/entities/phone/api/change.ts core/web/ui/src/entities/phone/index.ts core/web/ui/src/entities/phone/model/writer.svelte.ts core/web/ui/src/entities/phone/ui/UnlockButton.svelte core/web/ui/src/features/write-ticket/api/write.ts core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte core/web/ui/src/pages/messages/index.ts core/web/ui/src/pages/messages/model/draft.ts core/web/ui/src/pages/messages/model/messages.test.ts core/web/ui/src/pages/messages/model/place.ts core/web/ui/src/pages/messages/model/text.ts core/web/ui/src/pages/messages/ui/ChatView.svelte core/web/ui/src/pages/messages/ui/MessagesPage.svelte core/web/ui/src/pages/messages/ui/MilestoneView.svelte core/web/ui/src/pages/messages/ui/NoticeList.svelte core/web/ui/src/widgets/frame/model/pages.test.ts core/web/ui/src/widgets/frame/model/pages.ts core/web/ui/src/widgets/frame/ui/Frame.svelte core/web/web.go core/web/web_test.go docs/COMMANDS.md docs/PHONE.md internal/cli/web.go internal/cli/web_messages.go internal/cli/web_messages_test.go internal/cli/web_source.go internal/cli/web_summary.go internal/tui/inbox.go internal/tui/model.go
- **2026-12-28 02:51 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 02:53 · alex** — waiting: go test of the fixes for the four hunt findings (key under today's name, retry, ack kept, indentation) since 02:53
- **2026-12-28 03:08 · alex** — worked: all four hunt findings fixed at their cause: actAsNow now settles every name of the person and runs before a key or a message goes out; the key is tried at each look until it is there, never while the page asks for the name; 'asked:' acks are kept like the other derived ones; lines keep their indentation
- **2026-12-28 03:08 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 03:08 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 03:08 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 03:09 · alex** — waiting: second bug hunt (subagent, since f5e3ec87f) and go test -race of internal/cli web tests, core/inbox, core/web since 03:09
- **2026-12-28 03:18 · alex** — bughunt: change: blocker: internal/cli/web_messages.go:262 - class: the message key goes out while the page still asks for the name; publishKey (:218) now waits for openQuestion, but SendMessage does not, and box.Send publishes the key itself (core/inbox/box.go:133). Example: no git user.name and no jaira name, the name question is open, the person sends a message to grace from the page: the shared people list gets "alexander.sacharov" (the account name) with the key; after they answer "Ada Lovelace" the list has both, two people with one key, and nothing takes the first away. With a git user.name the line is linked to the person later and only one stays. "jaira msg" runs the same Send without a check of its own (read, not run). ran: scratch test in internal/cli: SendMessage, then answerFromPage set, then Messages; 3 people on the list instead of 2
- **2026-12-28 03:18 · alex** — bughunt: change: internal/cli/web_messages.go:217 - class: git calls through the shared refs.Repo outside w.mu and w.pushing, while actAsNow (internal/cli/web_source.go:78) writes Repo.AuthorName under them; every git run reads AuthorName (core/gitref/gitref.go:225). Places: box.Keys in publishKey, and by the same path Circle and blocked in Messages and SendMessage. Example: one tab loads Messages while a write from another follows a rename: an unsynchronised read of a string that is being replaced; rare, only at the moment of a name change. ran: go test -race with Messages in three goroutines beside actAsNow, refs.Me reset by the test each time so that it writes: WARNING: DATA RACE gitref.go:225 / web_source.go:78; not reported in one run with a single real rename
- **2026-12-28 03:18 · alex** — hunt report: 2 findings, both change, 1 blocker, as notes on 3RYR2E | read whole: core/inbox/derive.go, core/inbox/inbox_test.go (new to the change); read as a diff since f5e3ec87f with the functions around it: internal/cli/web_messages.go, internal/cli/web_messages_test.go, internal/cli/web_source.go; the other listed files did not change since | not checked: a remote that hangs instead of refusing (publishKey holds pushing for that long and is tried again with each look), reasoned about only; the start of the ticket text (goal, context, part of the done list) was seen before the hunt rules were loaded, so this hunt was not fully blind
- **2026-12-28 03:18 · alex** — bughunt: done at 3ddc731a1 - 2 findings (2 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/derive.go core/inbox/inbox.go core/inbox/inbox_test.go core/inbox/look.go core/release/notes/3RYR2E.md core/web/hub.go core/web/hub_test.go core/web/messages.go core/web/messages_test.go core/web/peer.go core/web/phone.go core/web/ui/dist/assets/index-4H8I5SWj.js core/web/ui/dist/assets/index-B_nFzAMj.css core/web/ui/dist/assets/index-CyFApHkQ.css core/web/ui/dist/assets/index-Dl-FVyQf.js core/web/ui/dist/assets/index-DrqEh5Wr.js core/web/ui/dist/index.html core/web/ui/src/app/App.svelte core/web/ui/src/entities/message/api/messages.ts core/web/ui/src/entities/message/index.ts core/web/ui/src/entities/message/model/types.ts core/web/ui/src/entities/phone/api/change.ts core/web/ui/src/entities/phone/index.ts core/web/ui/src/entities/phone/model/writer.svelte.ts core/web/ui/src/entities/phone/ui/UnlockButton.svelte core/web/ui/src/features/write-ticket/api/write.ts core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte core/web/ui/src/pages/messages/index.ts core/web/ui/src/pages/messages/model/draft.ts core/web/ui/src/pages/messages/model/messages.test.ts core/web/ui/src/pages/messages/model/place.ts core/web/ui/src/pages/messages/model/text.ts core/web/ui/src/pages/messages/ui/ChatView.svelte core/web/ui/src/pages/messages/ui/MessagesPage.svelte core/web/ui/src/pages/messages/ui/MilestoneView.svelte core/web/ui/src/pages/messages/ui/NoticeList.svelte core/web/ui/src/widgets/frame/model/pages.test.ts core/web/ui/src/widgets/frame/model/pages.ts core/web/ui/src/widgets/frame/ui/Frame.svelte core/web/web.go core/web/web_test.go docs/COMMANDS.md docs/PHONE.md internal/cli/web.go internal/cli/web_messages.go internal/cli/web_messages_test.go internal/cli/web_source.go internal/cli/web_summary.go internal/tui/inbox.go internal/tui/model.go
- **2026-12-28 03:19 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 03:19 · alex** — worked: the page's message box is a copy of its own (names, commit author), so a rename does not reach into it and sending needs no lock; sending is refused while the page asks for the name, by the same rule as publishing the key. 'jaira msg' without a name publishes under a guessed one as before: not from this ticket
- **2026-12-28 03:19 · alex** — waiting: go test -race of the message tests since 03:19
- **2026-12-28 03:22 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
