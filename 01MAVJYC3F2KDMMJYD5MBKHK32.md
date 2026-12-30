---
id: 01MAVJYC3F2KDMMJYD5MBKHK32
title: "Die Eingabezeile im Chat steht unter der Unterhaltung, nicht unter der Personenliste"
status: done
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
commits:
  - aeaa2c3ed45c97314008a0308245205e661e39f2
  - 15861994e56d6129e03d614bf0e0929d046579a0
  - 413c724e3a3b2a3f4e82b5f1863d173fdf6b6203
  - f5212aab59a86888adc6bb3100029a5349d49691
  - c2964600c9a96bb4fbae3127c1e93ec1db9fc073
created-at: 2026-12-27T11:07:32Z
updated-at: 2026-12-30T02:05:39Z
updated-by: Berk
claimed-by: CN3SY9-worker
claimed-at: 2026-12-27T22:58:15Z
outcome-what: "The composer and its status stand in the conversation's column behind a dividing line; own messages right, the other's left, times at the far right"
outcome-why: "The line one types in started under the people list, so it did not show who one writes to"
outcome-resolves: each item has its test; the look is left for the person
review-summary: "In the chat a line divides the people from the conversation over the whole height. The line you type in and the word about the last send stand under the conversation and are as wide as it. Your own messages stand at the right, the other person's at the left, and the time is at the far right: the time alone today, else with the date. A window too narrow for the times leaves them out. A message taller than the window is read page by page with the arrow keys; esc back to the people shows the end of the newest message again. This was a delta review from 413c724e3 to f5212aab5: the edge of the last review is closed."
executed-by: opus-5-6
review-gaps: "note: limit: in a tall message only the way up is marked; no line says that more follows below, but a new message from this person is counted beside the name"
blocked-reason: "review: small edges to fix now"
round: 3
back-from: review
back-by: lane
back-count: 1
test-verdict: "pass: go test ./internal/tui whole package after the last fix. whole suite: not run"
hunt-verdict: "pass: stop-after-fix, no hunt in this round"
review-verdict: "accept: the edge of the last review is closed, with a test that fails without the fix; no defect of this ticket found in the delta. The whole suite and the look by a person are open"
review-round: 3
review-check: "1. run: cd ~/code/X_General/jaira-CN3SY9 && PATH=$HOME/.local/go/bin:$PATH go build -o ~/jaira-demo/jaira-cn3 ./cmd/jaira && ~/jaira-demo/demo-cn3.sh - wait for the line 'enter opens the board', press enter  2. press i, then C, then arrow down to grace: a line runs from top to bottom between the people and the chat  3. look at the chat: your messages are at the right, those of grace at the left, the times at the far right; older ones have a date  4. press enter twice and type a long sentence: it stands under the chat, right of the line, and its end stays in view  5. make the window about 60 columns wide: nothing runs out of the box  6. press esc until the board shows, q to close it, then delete the temp folder the script named"
review-verdict-gaps: "note: limit: in a tall message only the way up is marked; no line says that more follows below, but a new message from this person is counted beside the name"
stop-after-fix: "true"
given-back: 0 before round 3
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
- [x] seen by a person: Eingabe im Chat ansehen
  proof: Berk am 30.12.2026 nach der Demo demo-cn3.sh: 'ich mag den neuen chat layout'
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
- **2026-12-27 23:43 · Berk** — review: done at f5212aab5
- **2026-12-28 00:37 · Berk** — Whole test suite at c2964600c: go vet clean, every package green. core/refsync hung in the normal run (master hangs the same: this machine never refuses 127.0.0.1:1); all its tests pass in an own network namespace, and those that need a normal user pass outside it. The look by a person is still open.
- **2026-12-30 02:04 · Berk** — Berk am 30.12.2026 nach der Demo: 'ich mag den neuen chat layout'. Damit angenommen.
- **2026-12-30 02:05 · Berk** — answer: BKHK32 (Chat-Layout) und JAS3WT (eigener Entwurf pro Person) hast du in der Demo vermutlich auch gesehen: annehmen? -> ich mag den neuen chat layout.
