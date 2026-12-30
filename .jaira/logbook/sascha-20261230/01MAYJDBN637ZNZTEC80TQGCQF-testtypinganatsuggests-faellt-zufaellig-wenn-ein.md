---
id: 01MAYJDBN637ZNZTEC80TQGCQF
title: "TestTypingAnAtSuggests faellt zufaellig, wenn eine Ticket-ID mit BE anfaengt"
status: done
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
commits:
  - 6d5262faa2aa92328c228c439127e4aff0ec58b2
  - b2aca753c013df39532d622e0c0d5a18f1de4c03
  - be008aa064dbe40aee7f081036a6a8de32c00975
created-at: 2026-12-28T14:55:58Z
updated-at: 2026-12-30T03:04:00Z
updated-by: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-2655643
claimed-at: 2026-12-30T00:46:11Z
outcome-what: "newTestStore gibt seinen Tickets feste Handles; TestTypingAnAtSuggests belegt, dass ein Ticket mit BE-ID vorgeschlagen wird"
outcome-why: "Zufaellige IDs, die mit BE anfingen, liessen den Test fallen"
outcome-resolves: "DoD 1: Fixture ohne Zufall im Handle, andere Tests durchgesehen. DoD 2: BESBC6-Fall im Test"
executed-by: sonnet-5-6 medium
review-summary: "Test-only change in internal/tui. The shared fixture newTestStore gives its tickets fixed handles (71XQZZ to 76XQZZ) instead of random ones, TestTypingAnAtSuggests creates its milestone with the fixed ID 7MXQZZ, and the test now also shows that a ticket with handle BESBC6 is suggested on '@be'. No random ticket or milestone ID in that test can match a typed text any more. Program code is unchanged. Full review of both commits."
review-gaps: none
test-verdict: "pass: go test ./internal/tui (ganz, b2aca753c) gruen, TypingAnAt -count=10, mit milestone.NewID=BEAAAA gruen, wintrap, role-Versionstest, go vet; DoD 1+2 im Baum geprueft. Reine Testaenderung: kein Schreib- oder Fehlerpfad im Produkt"
hunt-verdict: "pass: closing hunt done at b2aca753c, 0 findings; the blocker of the first hunt (milestone id) is fixed"
round: 3
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: both criteria are met by the diff; no defects found"
review-round: 3
review-verdict-gaps: none
review-check: "1. cd ~/projects/.worktrees/jaira-tqgcqf && jaira queue run -- go test ./internal/tui -run 'TestTypingAnAtSuggests|TestANameInAMessage' -count=20 -v  2. The output ends with ok and shows no FAIL line. There is no screen to check: only tests changed."
given-back: 0 before round 3
question: ""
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
- **2026-12-30 00:22 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:22 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:22 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:22 · Sascha** — waiting: bug hunt fix-Runde (subagent, sonnet) since 00:22
- **2026-12-30 00:23 · Sascha** — hunt report: 0 findings | read as a diff: internal/tui/chatmention_test.go, with suggestions(), createMilestone and milestone.Create around it; ran: jaira queue run -- go test ./internal/tui -run 'TestTypingAnAtSuggests|TestEnterOnAMention|TestANameInAMessage' -count=30 (ok) | full suite not run
- **2026-12-30 00:23 · Sascha** — bughunt: done at b2aca753c - fix check, 0 findings (0 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: internal/tui/chatmention_test.go internal/tui/render_test.go
- **2026-12-30 00:23 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:24 · Sascha** — moved to review too early: jaira hunt said closing; back in testing until it ran. waiting: closing bug hunt (subagent, sonnet) since 00:24
- **2026-12-30 00:42 · Sascha** — hunt report: 0 findings; ran: go test ./internal/tui/ -count=1 -shuffle=on (ok) and -run 'Mention|TypingAnAt|AMessageGoes|ANameInAMessage' -count=150 (ok) | read whole: internal/tui/chatmention_test.go, internal/tui/render_test.go, plus chatmention.go and core/ticket/id.go they exercise; nothing read as diff only | not checked: random ids in other internal/tui test files (outside the change). Seen before the hunt: the session's git status showed the subject lines of the two commits
- **2026-12-30 00:42 · Sascha** — bughunt: done at b2aca753c - closing hunt, 0 findings (0 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: internal/tui/chatmention_test.go internal/tui/render_test.go
- **2026-12-30 00:43 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:43 · Sascha** — waiting: fresh review (jaira-role-lane) since 00:43
- **2026-12-30 00:46 · Sascha** — review: done at b2aca753c
- **2026-12-30 00:46 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:47 · Sascha** — report: feste Ticket- und Milestone-IDs in den internal/tui-Tests, BE-Fall belegt, nur Testcode | signoff, context 140k of 1000k, cache warm 60 min | Abnahme durch eine Person; ganze Suite laeuft noch nicht (einmal im Batch-PR)
- **2026-12-30 00:47 · Sascha** — Accepted from signoff: Alex 2026-12-29 'можешь все принять'. Done by the teamlead with --force; batch 2.
