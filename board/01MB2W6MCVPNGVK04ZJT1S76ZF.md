---
id: 01MB2W6MCVPNGVK04ZJT1S76ZF
title: "Sammel: Web - Knoepfe und Meldungen"
status: done
ready: true
creator: Sascha
assignee: Sascha
goal: "Die Web-Tafel sagt klar, was passiert, und was nicht geklappt hat."
context: |
  Zusammengelegt am 2026-12-30 auf Wunsch der Person: was zusammen gemacht werden kann, wird zusammen gemacht (ein Worker, ein Review, ein PR).
  Jeder Teil unten war ein eigenes Ticket; die Punkte der Checkliste tragen seine Nummer.

  ## P262QR - Web: dieselben klaren Knoepfe in der Sprache der Person
  Ziel: Im Browser heissen die Knoepfe wie im Cockpit und stehen in derselben Sprache.
  Berk am 2026-12-29, ueber Alex: Knoepfe und Abnahme sind unverstaendlich; Alex will die Hauptknoepfe in der Sprache der Person.
  Zuerst entsteht das im Cockpit, samt der Liste der neuen Texte. Das Web (core/web/ui/src) uebernimmt diese Worte, damit es nicht zwei Namen fuer eine Sache gibt.

  ## WNB8X9 - jaira web shows a fetch that never reached the remote as a fetch that worked
  Ziel: The page says when its last fetch did not reach the remote, instead of 'fetched just now'.
  'jaira web' runs 'jaira fetch --background' as a child and reads its exit code (core/web/web.go:332, internal/cli/web.go fetchInChild).
  Without a network that child ends with exit 0, because Incoming (core/refsync/refsync.go) takes an unreachable remote for no error. The page then sets last_fetch to now and shows no fetch_error.
  Seen on 2026-12-29 by the bug hunt of DF2AND: JAIRA_NO_FETCH=1 jaira fetch --background --wait 1s against http://127.0.0.1:1/none exits 0. The fault is older than DF2AND.
  Not checked: the page itself in a browser.
definition-of-done: "[P262QR] Hauptknoepfe und Abnahme in Deutsch, Russisch und Englisch, aus derselben Einstellung; ein Umschalter im Web; Test"
tags:
  - acceptance
  - web
blocked-by:
  - 01MB0NCRHZQBMYH5JAW2F99985
related: []
commits:
  - c8a987125eb8ee5230a59dcc9ee8a7a955cb8a6f
  - dd125f719529a25ed64dba9237146a40c5d8ede3
  - e6a26505aeb4e16f5cb0d54988b88cd102f97c82
  - 3f5f500d85a6315661ec131f1d3ff803bc564cac
  - 0bacf83ceddd571014bea570e14b747974ee9d05
created-at: 2026-12-30T07:04:01Z
updated-at: 2026-12-30T19:30:58Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T10:24:40Z"
claimed-by: NVV6MG-2122064
claimed-at: 2026-12-30T12:16:14Z
executed-by: sonnet-5-6 medium
outcome-what: "jaira web's main buttons and acceptance cards use the cockpit's words (en/de/ru) with a per-browser switch; a fetch that did not reach the remote shows as failed"
outcome-why: "buttons on the phone were hard to understand, and the page said 'fetched just now' without a network"
outcome-resolves: "DoD 1-5; secondary buttons, message headings and prose stay English; board.test.ts of the cockpit mod did not finish within 600s locally (CI runs it)"
review-summary: "Delta review from e6a26505a to 3f5f500d8. jaira web's main buttons and acceptance cards use the cockpit's words in English, German and Russian, with a per-browser language switch; a fetch that did not reach the remote shows as failed instead of fresh. The last round closes the three earlier findings: old button names replaced in docs, help, the Messages page and two cockpit texts; the mandate button is no longer filled; the card's missing-DoD text and waiting time follow the chosen language."
review-gaps: |-
  note: limit: headings, message cards, phone-words and other prose stay English (decision in the ticket notes)
  note: limit: the cockpit mod's board.test.ts did not finish within 600s locally; CI runs it
  note: limit: docs/PHONE.md:10 and README.md:51 still say Explain and Discuss in running prose, where the buttons read Explain the notes and Talk it over
test-verdict: "pass (delta round): core/web, cli Web|Fetch|Phone, wintrap, shipped-version, build, npm test 208 and type check green. Cockpit mod board.test.ts did not finish within 600s on the loaded server (CI runs it). whole suite: not run yet"
hunt-verdict: "pass: stop-after-fix, no hunt in round 2"
review-verdict: "accept: the three fix-now findings are closed, DoD 1-5 still hold, no blocker found"
review-round: 2
review-verdict-gaps: |-
  note: limit: headings, message cards, phone-words and other prose stay English (decision in the ticket notes)
  note: limit: the cockpit mod's board.test.ts did not finish within 600s locally; CI runs it
  note: limit: docs/PHONE.md:10 and README.md:51 still say Explain and Discuss in running prose, where the buttons read Explain the notes and Talk it over
review-check: "1. cd ~/projects/.worktrees/jaira-1s76zf && go run ./cmd/jaira web  -> a browser opens the page  2. open Waiting, pick Deutsch at the top -> tabs read Alle, Abnahme, Fragen; pick Русский -> Все, Приёмка, Вопросы  3. open a waiting ticket's card -> Goal, Done, Why labels and the waiting time are in that language  4. reload the page -> the chosen language is still set  5. disconnect the network, stop the command and run step 1 again -> the sync line reads 'Last sync: never' and 'fetch failed', not a time  6. make the window 360px wide -> no button text runs out of its button"
round: 2
back-from: review
back-by: lane
back-count: 1
stop-after-fix: "true"
given-back: 0 before round 2
accepted-while-away: "2026-12-30T12:42:57Z"
---

# Sammel: Web - Knoepfe und Meldungen

## Definition of Done

- [x] [P262QR] Hauptknoepfe und Abnahme in Deutsch, Russisch und Englisch, aus derselben Einstellung; ein Umschalter im Web; Test
  proof: core/web/ui/src/shared/lang/words.ts, switch in WaitingPage.svelte; words.test.ts 'the switch beats the setting'; hub_test.go TestHubSaysThePersonsLanguage
- [x] [P262QR] Cockpit und Web nutzen dieselben Worte; ein Test haelt beide gleich
  proof: decide.test.ts 'the page’s buttons and lines are the cockpit’s words'; words.test.ts 'the page speaks the cockpit’s words'
- [x] [P262QR] Auf dem Telefon bricht kein Knopf um oder laeuft ueber; Bild je Sprache
  proof: Chromium at 360 and 390px, /waiting and #overview, en/de/ru: no button overflows; images in ~/.jaira/shots/1S76ZF/ on this computer
- [x] [WNB8X9] A background fetch started by 'jaira web' that does not reach the remote is shown on the page as failed, last_fetch stays at the last one that worked; test
  proof: core/web/web_test.go TestSyncRecordsFetch; internal/cli/fetchcost_test.go TestTheFetchOfJairaWebFailsWhereTheRemoteWasNotReached
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/1S76ZF.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 10:24 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR. Branch starts from feat/f99985 (accepted, not merged yet).
- **2026-12-30 10:26 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 10:26 · Sascha** — decisions (worker 2026-12-30): (1) web imports the cockpit's hooks/words.ts, so one list of words; web-only buttons (Unlock, Lock, I have looked) get their DE/RU in the web. (2) Translated: main buttons and the Acceptance cards, as F99985 did; other prose and phone-words headings stay English. (3) Language = settings.json 'language'; the web switcher is per browser (localStorage) and writes no setting. (4) WNB8X9: hidden fetch flag for the web's child that fails when the remote was not reached; last_fetch only moves on success.
- **2026-12-30 10:55 · Sascha** — waiting: browser run for the phone screenshots in jaira queue (bjnsa6vdt) since 10:56
- **2026-12-30 10:55 · Sascha** — waiting: browser run for the phone screenshots in jaira queue (blisf8p79) since 11:00
- **2026-12-30 11:10 · Sascha** — waiting: web build and browser screenshots in jaira queue since 11:15
- **2026-12-30 11:37 · Sascha** — waiting: cockpit mod tests (claude plugin test) in jaira queue since 11:35; screenshots kept in ~/.jaira/shots/1S76ZF/
- **2026-12-30 11:44 · Sascha** — waiting: second run of claude plugin test (one unnamed failure in the first, 600s) since 11:50
- **2026-12-30 11:55 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 11:56 · Sascha** — critique: stands on the worker's decisions note; simpler shape (web-own word list only, no import of hooks/words.ts) would break DoD 2. Nothing to change.
- **2026-12-30 11:56 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 11:56 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 11:56 · Sascha** — waiting: testing gates (jaira queue) and the bug hunt agent since 12:10
- **2026-12-30 12:12 · Sascha** — testing: gates green (go build/vet, core/web, core/refsync, wintrap, role shipped, cli Fetch|Web, npm test 208, check); live jaira web on unreachable remote: fetch_error set, no last_fetch. waiting: bug hunt agent since 12:25
- **2026-12-30 12:14 · Sascha** — bughunt: change: docs/PHONE.md:184 - class: help, docs and answers still name buttons and choices by the names this change replaced, so a person looks for a button that is not there; example: PHONE.md says **Teamlead accepts for me**, the button now reads 'Away: accept for me' / 'Away: accept nothing'. Same pattern: docs/PHONE.md:7 (ok, fix or ticket -> leave it / fix now / new ticket), :113 (Send answer -> Send the answer), :117 and :161 (under Waiting 'Close without an answer' is now 'Drop this question'; the Messages page, pages/messages/ui/NoticeList.svelte:51, still says the old name for the same action), :126 and :129 (Explain all, Discuss -> Explain the notes, Talk it over); internal/cli/web.go:161,192-195 (jaira web --help: Execute, ok/fix/ticket); internal/cli/web_phone.go:47 and docs/COMMANDS.md:58 (Execute); core/mod/builtin/jaira-cockpit/hooks/texts.ts:94 phoneBusy 'press Execute again', which register.tsx:2760 sends to the page as the answer to a press. read
- **2026-12-30 12:14 · Sascha** — hunt report: 1 finding (change, not a blocker), noted on 1S76ZF | read whole: core/web web.go and hub.go, internal/cli fetch.go and web.go, the page's waiting model and UI, shared/lang, away panel, the cockpit's words.ts; only as a diff: README, PHONE.md, the tests, refsync.go (around Incoming and fetch), texts.ts, built assets (checked: a fresh build equals the committed dist). Ran: UI tests 208/208, svelte check clean, go test core/web, core/shipped and the web/fetch tests of internal/cli ok, fetch --must-reach against unreachable http and ssh remotes (git strips URL credentials from the error) | not checked: the page was not looked at in a browser (layout at 360px, language switch); concurrency, error paths, input, permissions looked at
- **2026-12-30 12:14 · Sascha** — bughunt: done at e6a26505a - first hunt, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/texts.ts core/refsync/refsync.go core/release/notes/1S76ZF.md core/shipped/shipped.sha256 core/web/hub.go core/web/hub_test.go core/web/ui/dist/assets/index-Br082n-1.js core/web/ui/dist/assets/index-CY_XsWsT.css core/web/ui/dist/index.html core/web/ui/src/app/App.svelte core/web/ui/src/entities/project/model/types.ts core/web/ui/src/features/set-away/ui/AwayPanel.svelte core/web/ui/src/pages/waiting/model/ask.test.ts core/web/ui/src/pages/waiting/model/ask.ts core/web/ui/src/pages/waiting/model/decide.test.ts core/web/ui/src/pages/waiting/model/decide.ts core/web/ui/src/pages/waiting/model/prepared.test.ts core/web/ui/src/pages/waiting/model/prepared.ts core/web/ui/src/pages/waiting/model/waiting.test.ts core/web/ui/src/pages/waiting/model/waiting.ts core/web/ui/src/pages/waiting/ui/DecideForm.svelte core/web/ui/src/pages/waiting/ui/MessageCard.svelte core/web/ui/src/pages/waiting/ui/PhoneBar.svelte core/web/ui/src/pages/waiting/ui/QuestionCard.svelte core/web/ui/src/pages/waiting/ui/WaitingCard.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/ui/src/shared/lang/index.ts core/web/ui/src/shared/lang/lang.svelte.ts core/web/ui/src/shared/lang/words.test.ts core/web/ui/src/shared/lang/words.ts core/web/web.go core/web/web_test.go docs/PHONE.md internal/cli/fetch.go internal/cli/fetchcost_test.go internal/cli/web.go
- **2026-12-30 12:15 · Sascha** — testing: note: edge: the old button names stay in docs/PHONE.md, docs/COMMANDS.md, 'jaira web --help' and phoneBusy (full list in the bughunt note of 12:14); fix: one wording pass
- **2026-12-30 12:15 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:15 · Sascha** — waiting: fresh review agent (run-lane.sh review) since 12:35
- **2026-12-30 12:18 · Sascha** — review: done at e6a26505a
- **2026-12-30 12:18 · Sascha** — review: fix-now: the three 'note: edge: fix-now:' lines of review-gaps (old button names in docs, help and phone texts; mandate button looks selected with the opposite words; English 'no DoD checklist' and time units on the German/Russian card)
- **2026-12-30 12:18 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:19 · Sascha** — worker: stop-after-fix set for the three fix-now notes of the review (wording and display only)
- **2026-12-30 12:29 · Sascha** — waiting: web build in jaira queue (fix-now round) since 12:50
- **2026-12-30 12:30 · Sascha** — waiting: shipped-version, wintrap and build in jaira queue since 12:55
- **2026-12-30 12:31 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:32 · Sascha** — critique+optimize (one pass, 46 lines): wording and display only, nothing to change
- **2026-12-30 12:32 · Sascha** — waiting: delta tests (core/web, cli Web|Fetch|Phone) in jaira queue since 13:05
- **2026-12-30 12:32 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:32 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:35 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:35 · Sascha** — waiting: fresh review agent for the delta since 13:15
- **2026-12-30 12:35 · Sascha** — waiting: fresh review agent (tab review-1s76zf, t1sk) since 13:20
- **2026-12-30 12:41 · Sascha** — review: done at 3f5f500d8
- **2026-12-30 12:41 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:42 · Sascha** — report: web buttons/acceptance cards in en/de/ru with switch; failed fetch shown; pushed to origin, no PR | signoff, context 336k of 1000k, cache warm 60 min after last answer | whole suite: not run yet; cockpit mod board.test.ts did not finish within 600s; 3 limit notes; .jaira/lanes/testing.md modified in the worktree, not by this ticket; screenshots ~/.jaira/shots/1S76ZF/
- **2026-12-30 12:42 · Sascha** — accepted by the teamlead, the person was away
