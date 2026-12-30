---
id: 01MATS3K9TMVQ96JM15AJAS3WT
title: Im Chat hat jede Unterhaltung ihren eigenen Entwurf; Text fuer A steht nicht in der Zeile von B
status: done
ready: true
creator: Berk
assignee: Berk
goal: "Was man an eine Person tippt und noch nicht gesendet hat, bleibt bei dieser Person und geht nie an eine andere."
context: |-
  Alle Unterhaltungen im Chat-Tab teilen sich eine Eingabezeile (Model.chatInput in internal/tui/inbox.go).
  Tippt man etwas an A, wechselt zu B und drueckt Enter, geht der Text an B.
  Gefunden am 27.12.2026 bei 4PGXHM; der Fehler ist aelter (VX6N7V). Er faellt jetzt oefter auf, weil der Chat alle aktiven Personen listet.
definition-of-done: "Ein Entwurf gehoert zu seiner Person: wechselt man zu B, ist die Zeile dort leer oder zeigt den Entwurf fuer B; zurueck bei A steht der alte Text wieder; Test"
tags:
  - tui
blocked-by: []
related: []
follows: 01MASMA07SK7MJ3G0NR74PGXHM
commits:
  - cf419e9fbf60149f696c288517b5a18e338582d8
  - 413c724e3a3b2a3f4e82b5f1863d173fdf6b6203
  - f5212aab59a86888adc6bb3100029a5349d49691
  - c2964600c9a96bb4fbae3127c1e93ec1db9fc073
created-at: 2026-12-27T03:36:01Z
updated-at: 2026-12-30T02:17:27Z
updated-by: Berk
claimed-by: CN3SY9-worker
claimed-at: 2026-12-27T22:58:17Z
outcome-what: "A test that each conversation keeps its own draft; no code, SA3BER in 0.8.0 had fixed it"
outcome-why: The fault was filed before SA3BER was merged
outcome-resolves: "both behaviours are proven by TestEachConversationKeepsItsOwnDraft, the note shipped with 0.8.0"
review-summary: "Nothing was built for this ticket. Each person already has their own draft since SA3BER in 0.8.0. This branch adds a test that types to two people, switches between them and lets a send come back late. Each line keeps its own text."
executed-by: opus-5-6
review-gaps: "note: limit: there is no release note file with this ticket's id; the last line of core/release/notes/0.8.0/SA3BER.md already tells it, and this branch changes nothing a user sees for it"
test-verdict: "pass: go test ./internal/tui ./core/inbox ./core/release, internal/cli -run Inbox|Msg|Message, the two board-wide checks; by hand in tmux at 150 and 60 columns. whole suite: not run"
hunt-verdict: "pass: one hunt over the branch, 9 findings, all fixed with tests; no second hunt after the fix"
review-verdict: "accept: drafts stay with their person, in the test and on the demo board; no defects found"
review-round: 1
review-check: "1. run ~/jaira-demo/demo-cn3.sh, wait for the line 'enter opens the board', press enter  2. press i, then C, arrow down to grace, enter twice, type 'for grace' and do not send it  3. press esc twice, arrow up to bob, enter twice: the line is empty  4. type 'hello bob' and press enter: it says sent and the line is empty  5. press esc twice, arrow down to grace, enter twice: the line still says 'for grace'  6. press esc three times to close the chat, then q to close the board, and delete the temp folder the script named"
review-verdict-gaps: "note: limit: there is no release note file with this ticket's id; the last line of core/release/notes/0.8.0/SA3BER.md already tells it, and this branch changes nothing a user sees for it"
given-back: 0 before round 1
---

# Im Chat hat jede Unterhaltung ihren eigenen Entwurf; Text fuer A steht nicht in der Zeile von B

## Definition of Done

- [x] Ein Entwurf gehoert zu seiner Person: wechselt man zu B, ist die Zeile dort leer oder zeigt den Entwurf fuer B; zurueck bei A steht der alte Text wieder; Test
  proof: chatDrafts per chatKey, shipped with SA3BER in 0.8.0; TestEachConversationKeepsItsOwnDraft
- [x] Ein Senden, das noch laeuft, leert nur die Zeile der Person, an die es ging; Test
  proof: sendChat empties the line of the person at the key press, chatSent touches only that person's; TestEachConversationKeepsItsOwnDraft, TestAnUnsentTextStaysWithItsPerson
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: told already with 0.8.0: core/release/notes/0.8.0/SA3BER.md, last line; this branch changes nothing a user sees for it

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] check each item against SA3BER's drafts with a test
- [x] build only what is missing

## Progress
- **2026-12-27 23:07 · Berk** — Solved by SA3BER in 0.8.0 (drafts per board and person). Checked with a key-driven test against both items; nothing built, no second release note.
- **2026-12-27 23:08 · Berk** — worked: critique on opus-5-6 (by jaira move)
- **2026-12-27 23:08 · Berk** — worked: optimize on opus-5-6 (by jaira move)
- **2026-12-27 23:08 · Berk** — waiting: one bug hunt over feat/cn3sy9 for CN3SY9, BKHK32 and JAS3WT together (background agent) since 00:08
- **2026-12-27 23:24 · Berk** — worked: testing on opus-5-6 (by jaira move)
- **2026-12-27 23:25 · Berk** — waiting: fresh review of feat/cn3sy9 for CN3SY9, BKHK32 and JAS3WT (background agent) since 00:25
- **2026-12-27 23:33 · Berk** — review: done at 413c724e3
- **2026-12-27 23:45 · Berk** — bughunt: done at cf419e9fb - 9 findings (9 change, 2 of them blockers, 0 pre-existing) over feat/cn3sy9 (CN3SY9, BKHK32, JAS3WT), first hunt; concurrency, error paths, input, permissions checked; files: README.md core/inbox/derive.go core/inbox/derive_test.go core/inbox/inbox.go core/inbox/inbox_test.go core/release/notes/BKHK32.md core/release/notes/CN3SY9.md internal/cli/inbox.go internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go (the one hunt over the branch, copied from CN3SY9 where its findings are; none was about the drafts)
- **2026-12-30 02:15 · Berk** — Berk am 30.12.2026: 'JAS3WT annehmen', nach der Demo ('hab ich gesehen'). Den unsichtbaren Entwurf loest 0SXRSV.
- **2026-12-30 02:17 · Berk** — answer: Nimmst du JAS3WT an, wenn der Rest über 0SXRSV kommt? -> JAS3WT annehmen
