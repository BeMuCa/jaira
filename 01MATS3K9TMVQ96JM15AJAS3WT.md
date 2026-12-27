---
id: 01MATS3K9TMVQ96JM15AJAS3WT
title: Im Chat hat jede Unterhaltung ihren eigenen Entwurf; Text fuer A steht nicht in der Zeile von B
status: review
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
commits: []
created-at: 2026-12-27T03:36:01Z
updated-at: 2026-12-27T23:25:21Z
updated-by: Berk
claimed-by: CN3SY9-worker
claimed-at: 2026-12-27T22:58:17Z
outcome-what: "A test that each conversation keeps its own draft; no code, SA3BER in 0.8.0 had fixed it"
outcome-why: The fault was filed before SA3BER was merged
outcome-resolves: "both behaviours are proven by TestEachConversationKeepsItsOwnDraft, the note shipped with 0.8.0"
review-summary: "Critique by the worker: shape stands. One list of rows is laid out once per reload and per fold; the chat draws one left and one right column. No simpler shape found that keeps the selection on its entry when sections move."
executed-by: opus-5-6
review-gaps: "Optimize by the worker: enter-on-a-message path, its helper openChatWith and the message row went with the section; Derive's Now went with its last use. Nothing else to remove."
test-verdict: "pass: go test ./internal/tui ./core/inbox ./core/release, internal/cli -run Inbox|Msg|Message, the two board-wide checks; by hand in tmux at 150 and 60 columns. whole suite: not run"
hunt-verdict: "pass: one hunt over the branch, 9 findings, all fixed with tests; no second hunt after the fix"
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
