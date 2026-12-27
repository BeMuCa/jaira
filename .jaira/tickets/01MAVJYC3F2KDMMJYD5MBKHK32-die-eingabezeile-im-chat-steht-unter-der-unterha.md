---
id: 01MAVJYC3F2KDMMJYD5MBKHK32
title: "Die Eingabezeile im Chat steht unter der Unterhaltung, nicht unter der Personenliste"
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Man sieht an der Stelle der Eingabezeile, dass man in diese Unterhaltung schreibt."
context: |-
  Heute beginnt die Zeile '> Text_' ganz links unter der Personenliste und geht ueber die ganze Breite (chatComposer in internal/tui/inbox.go).
  Wunsch von Berk am 27.12.2026 mit Bildschirmfoto: sie soll dort anfangen, wo die Unterhaltung anfaengt. Im Foto ist zwischen Personen und Unterhaltung ein senkrechter Strich eingezeichnet, der die Spalten markiert.
  JAS3WT (eigener Entwurf je Person) aendert dieselbe Zeile; am besten zusammen bauen.
definition-of-done: Eingabezeile und ihre Statusmeldung beginnen in der Spalte der Unterhaltung und nutzen nur deren Breite; langer Text zeigt sein Ende; Test
tags:
  - tui
blocked-by: []
related: []
follows: 01MASMA07SK7MJ3G0NR74PGXHM
commits: []
created-at: 2026-12-27T11:07:32Z
updated-at: 2026-12-27T23:37:43Z
updated-by: Berk
claimed-by: CN3SY9-worker
claimed-at: 2026-12-27T22:58:15Z
outcome-what: "The composer and its status stand in the conversation's column behind a dividing line; own messages right, the other's left, times at the far right"
outcome-why: "The line one types in started under the people list, so it did not show who one writes to"
outcome-resolves: each item has its test; the look is left for the person
review-summary: "In the chat a line divides the people from the conversation over the whole height. The line you type in and the word about the last send stand under the conversation and are as wide as it. Your own messages stand at the right, the other person's at the left, and the time is at the far right: the time alone today, else with the date. A window too narrow for the times leaves them out. The last commit lets you read a message taller than the window: arrow up goes through it page by page and then to the message before."
executed-by: opus-5-6
review-gaps: |-
  note: edge: fix-now: after scrolling up in a tall message, esc back to the people keeps the scroll position; the newest message then shows from its middle or start, not its end, also one that arrives later (keyComms esc and renderChat, internal/tui/inbox.go:410 and 1356; ran). Fix: set chatUp to 0 on that esc, with a test
  note: limit: in a tall message only the way up is marked; no line says that more follows below
blocked-reason: "review: small edges to fix now"
round: 3
back-from: review
back-by: lane
back-count: 1
test-verdict: "pass: go test ./internal/tui ./core/inbox ./core/release, internal/cli -run Inbox|Msg|Message, the two board-wide checks; by hand in tmux at 150 and 60 columns. whole suite: not run"
hunt-verdict: "pass: one hunt over the branch, 9 findings, all fixed with tests; no second hunt after the fix"
review-verdict: "accept: position, dividing line, sides and times hold in the tests and on the demo board at 150 and 60 columns; no blocker, one small edge to fix now"
review-round: 2
review-check: "1. run ~/jaira-demo/demo-cn3.sh, wait for the line 'enter opens the board', press enter  2. press i, then C, then arrow down to grace: a line runs from top to bottom between the people and the chat  3. look at the chat: your messages are at the right, those of grace at the left, the times at the far right; older ones have a date  4. press enter twice and type a long sentence: it stands under the chat, right of the line, and its end stays in view  5. make the window about 60 columns wide: nothing runs out of the box  6. press esc twice, then q until the board is closed, and delete the temp folder the script named"
review-verdict-gaps: |-
  note: edge: fix-now: after scrolling up in a tall message, esc back to the people keeps the scroll position; the newest message then shows from its middle or start, not its end, also one that arrives later (keyComms esc and renderChat, internal/tui/inbox.go:410 and 1356; ran). Fix: set chatUp to 0 on that esc, with a test
  note: limit: in a tall message only the way up is marked; no line says that more follows below
stop-after-fix: "true"
---

# Die Eingabezeile im Chat steht unter der Unterhaltung, nicht unter der Personenliste

## Definition of Done

- [x] Eingabezeile und ihre Statusmeldung beginnen in der Spalte der Unterhaltung und nutzen nur deren Breite; langer Text zeigt sein Ende; Test
  proof: chatComposer, chatWidth; TestTheComposerIsUnderTheConversation
- [x] Eine senkrechte Linie trennt Personenliste und Unterhaltung ueber die ganze Hoehe; Test
  proof: chatBesideLine; TestTheComposerIsUnderTheConversation (height and one column)
- [x] Bei schmalem Fenster laeuft nichts aus dem Rahmen; Test
  proof: TestTheComposerIsUnderTheConversation at 45, 60 and 150 columns; TestALongNameDoesNotPushTheConversationOut
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/BKHK32.md
- [ ] seen by a person: Eingabe im Chat ansehen
- [x] Eigene Nachrichten stehen rechtsbuendig, die der anderen Person linksbuendig, auch mehrzeilig; Test
  proof: chatMessages; TestOwnMessagesAreOnTheRightWithTheirTimes
- [x] Ganz rechts steht je Nachricht der Zeitstempel in einer eigenen Spalte (heute Uhrzeit, sonst Datum und Uhrzeit); Test
  proof: chatStamp, chatMessages; TestOwnMessagesAreOnTheRightWithTheirTimes, TestChatStampNamesTheDayWhenItIsNotToday

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] left column with the line beside it over the full height, right column with conversation, status and composer
- [x] own messages right, the other's left, a time column at the far right
- [x] narrow window: nothing past the frame
- [x] tests, release note

## Progress
- **2026-12-27 22:51 · Berk** — Berk 2026-12-27: eigene Nachrichten rechts, die des anderen links, ganz rechts Zeitstempel.
- **2026-12-27 23:00 · Berk** — Decisions: status line above the line one types in, each the full width of the conversation column (sharing one line left a refusal unreadable at 60 columns). The leading '> ' of own messages goes: the side says it, and it looked like the composer. The time column goes away when fewer than 10 columns would be left for the text. A date of another year names the year. Long messages take four fifths of the width, so that the sides stay visible.
- **2026-12-27 23:08 · Berk** — worked: critique on opus-5-6 (by jaira move)
- **2026-12-27 23:08 · Berk** — worked: optimize on opus-5-6 (by jaira move)
- **2026-12-27 23:08 · Berk** — waiting: one bug hunt over feat/cn3sy9 for CN3SY9, BKHK32 and JAS3WT together (background agent) since 00:08
- **2026-12-27 23:24 · Berk** — worked: testing on opus-5-6 (by jaira move)
- **2026-12-27 23:25 · Berk** — waiting: fresh review of feat/cn3sy9 for CN3SY9, BKHK32 and JAS3WT (background agent) since 00:25
- **2026-12-27 23:33 · Berk** — review: fix-now: esc from a scrolled tall message keeps the scroll position for the newest one
- **2026-12-27 23:33 · Berk** — review: done at 413c724e3
- **2026-12-27 23:37 · Berk** — Esc from the conversation to the people drops the place in a tall message, so its end is in view again (TestAMessageBelowTheWindowStaysUnread). stop-after-fix set, see CN3SY9.
