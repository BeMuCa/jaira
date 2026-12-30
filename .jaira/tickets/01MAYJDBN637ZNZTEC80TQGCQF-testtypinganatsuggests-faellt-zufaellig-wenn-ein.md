---
id: 01MAYJDBN637ZNZTEC80TQGCQF
title: "TestTypingAnAtSuggests faellt zufaellig, wenn eine Ticket-ID mit BE anfaengt"
status: in-progress
ready: true
creator: alex
assignee: Sascha
goal: Der Test haengt nicht von zufaelligen IDs ab.
context: |-
  Gesehen am 2026-12-28 in PR 393 auf Linux: internal/tui/chatmention_test.go:150, '"@be" suggests "Berk Can,Berk Cansu,BESBC6", want "Berk Can,Berk Cansu"'.
  Der Test tippt '@be'; das zufaellig erzeugte Ticket hiess BESBC6 und wurde zu Recht mit vorgeschlagen. Das Programm ist richtig, der Test nicht.
definition-of-done: "Der Test gibt seinen Tickets feste IDs, die zu keinem getippten Anfang passen; andere Tests in internal/tui mit demselben Muster sind durchgesehen"
tags:
  - ci
blocked-by: []
related:
  - 01MAWY4WK88Y5STWGG9KT81WNT
commits: []
created-at: 2026-12-28T14:55:58Z
updated-at: 2026-12-30T00:11:08Z
updated-by: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-459131
claimed-at: 2026-12-29T23:12:53Z
outcome-what: "newTestStore gibt seinen Tickets feste Handles; TestTypingAnAtSuggests belegt, dass ein Ticket mit BE-ID vorgeschlagen wird"
outcome-why: "Zufaellige IDs, die mit BE anfingen, liessen den Test fallen"
outcome-resolves: "DoD 1: Fixture ohne Zufall im Handle, andere Tests durchgesehen. DoD 2: BESBC6-Fall im Test"
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none
test-verdict: "pass: internal/tui gruen"
hunt-verdict: "fail: die Milestone-ID in TestTypingAnAtSuggests ist zufaellig und wird per Praefix getroffen (@be, @gr)"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# TestTypingAnAtSuggests faellt zufaellig, wenn eine Ticket-ID mit BE anfaengt

## Definition of Done

- [x] Der Test gibt seinen Tickets feste IDs, die zu keinem getippten Anfang passen; andere Tests in internal/tui mit demselben Muster sind durchgesehen
  proof: internal/tui/render_test.go newTestStore: feste Handles 7nXQZZ; ganzes Paket internal/tui gruen; Filtertexte anderer Tests koennen keine ID treffen (Notiz)
- [x] Mit einer ID, die mit BE anfaengt, ist belegt, dass sie vorgeschlagen wird
  proof: TestTypingAnAtSuggests, Ende: Ticket ...BESBC6 wird bei '@be' vorgeschlagen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 23:12 · Sascha** — Teamlead 2026-12-29 (Alex away, usage limit short): Subagents on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes. Only touched tests, through 'heavy'; the whole suite runs once in the batch PR. Push your branch to origin, open no PR.
- **2026-12-29 23:13 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 23:28 · Sascha** — Feste Handles (71XQZZ..) stehen in newTestStore (internal/tui/render_test.go), nicht nur im einen Test: jeder Test des Pakets teilt die Fixture. Durchgesehen: Filtertexte anderer Tests (auth, Refactor, Epic, milestone:...) enthalten I/O/U oder Bindestrich und koennen keine ID treffen. waiting: internal/tui Testlauf (jaira queue) seit 23:28
- **2026-12-29 23:30 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-29 23:31 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-29 23:31 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-29 23:31 · Sascha** — waiting: bug hunt (subagent, sonnet) since 23:31
- **2026-12-29 23:36 · Sascha** — bughunt: change: blocker: internal/tui/chatmention_test.go:195 (same at :150, :155-159, :179-180) - class: a test types letters after @ while the fixture still holds a randomly rolled ID that suggestions() matches by prefix: the milestone "q4-release" gets 6 random characters from milestone.NewID (core/milestone/id.go:20, matched in internal/tui/chatmention.go suggestions), so the flake the fixed ticket handles were meant to end is still there; example: milestone ID starting "BE" adds q4-release to "@be" (chance about 1/1024), "GR" breaks the "@gr" check likewise; the new assertion at :195 is from this change, the older lines carry the same pattern since 9e189bcbfa; ran: go test -overlay (milestone.NewID returns BEAAAA) ./internal/tui -run TestTypingAnAtSuggests$ (fails at :150 and :196)
- **2026-12-30 00:10 · Sascha** — hunt report: 1 finding (change, blocker), as a note on TQGCQF | internal/tui: chatmention_test.go, render_test.go, chatmention.go read whole, plus the helpers they use and milestone/ticket NewID; the rest of the package was not read whole, only searched and run (go test ./internal/tui -count=1: ok) | not checked: other packages; I saw the commit subject and the ticket file name (git status at start, git show --stat) though not the ticket or its body
- **2026-12-30 00:10 · Sascha** — bughunt: done at 6d5262faa - first hunt, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: internal/tui/chatmention_test.go internal/tui/render_test.go
- **2026-12-30 00:11 · Sascha** — testing: class: eine zufaellige ID, die suggestions() per Praefix trifft; example: Milestone-ID BEAAAA laesst @be q4-release liefern; fix: auch die Milestone-ID im Test fest
