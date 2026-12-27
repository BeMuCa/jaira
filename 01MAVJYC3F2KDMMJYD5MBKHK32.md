---
id: 01MAVJYC3F2KDMMJYD5MBKHK32
title: "Die Eingabezeile im Chat steht unter der Unterhaltung, nicht unter der Personenliste"
status: review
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
updated-at: 2026-12-27T23:25:19Z
updated-by: Berk
claimed-by: CN3SY9-worker
claimed-at: 2026-12-27T22:58:15Z
outcome-what: "The composer and its status stand in the conversation's column behind a dividing line; own messages right, the other's left, times at the far right"
outcome-why: "The line one types in started under the people list, so it did not show who one writes to"
outcome-resolves: each item has its test; the look is left for the person
review-summary: "Critique by the worker: shape stands. One list of rows is laid out once per reload and per fold; the chat draws one left and one right column. No simpler shape found that keeps the selection on its entry when sections move."
executed-by: opus-5-6
review-gaps: "Optimize by the worker: enter-on-a-message path, its helper openChatWith and the message row went with the section; Derive's Now went with its last use. Nothing else to remove."
blocked-reason: bug hunt findings
round: 2
back-from: testing
back-by: lane
back-count: 1
test-verdict: "pass: go test ./internal/tui ./core/inbox ./core/release, internal/cli -run Inbox|Msg|Message, the two board-wide checks; by hand in tmux at 150 and 60 columns. whole suite: not run"
hunt-verdict: "pass: one hunt over the branch, 9 findings, all fixed with tests; no second hunt after the fix"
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
