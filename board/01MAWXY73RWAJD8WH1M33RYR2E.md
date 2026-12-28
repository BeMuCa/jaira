---
id: 01MAWXY73RWAJD8WH1M33RYR2E
title: "jaira web: Notifications und Chat wie im Terminal, mit den Fragen aus dem Cockpit"
status: testing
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
updated-at: 2026-12-28T02:46:32Z
updated-by: alex
claimed-by: NVV6MG-3123662
claimed-at: 2026-12-28T02:00:57Z
executed-by: opus-5-6 medium
outcome-what: "'jaira web' has a page Messages (/messages) with the tabs Notifications and Chat and the unread number in the bar. Notifications are Comms' own list (inbox.Look, now shared by both) with the cockpit's open questions on top; Chat sends through inbox.Box.Send like 'jaira msg'. Through --allow-host only an unlocked device reads or writes, signed; on Linux 127.0.0.1 answers only the same user. Drafts stay in the browser per person."
outcome-why: "Notifications, questions and chat could be seen only in the terminal, not on a phone or in the browser."
outcome-resolves: "One reads the same notifications as in the terminal and writes with the people of the project, on a phone and in the browser."
review-summary: "none"
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "removed the unused type Drafts and the Marker branch for ChatQuestion, which only the terminal asks for and never gets; left cleanLines beside inbox.Clean, which joins lines on purpose; left askedQuestions as the one reader Summary and Messages share"
test-verdict: "pass: affected tests green (RC=0): core/web, core/inbox and the web, msg, inbox and summary tests of internal/cli with -race, Comms and chat tests of internal/tui, 185 page tests, committed build matches; whole suite: not run yet. DoD 1-5 and 7 verified in the tree; DoD 6 in Chromium at computer and phone size with a virtual passkey, not on a physical phone. Function on a scratch board: send arrives, no key/unknown/remote gone refused with 409 and nothing kept as sent, four parallel sends each arrive once"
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
