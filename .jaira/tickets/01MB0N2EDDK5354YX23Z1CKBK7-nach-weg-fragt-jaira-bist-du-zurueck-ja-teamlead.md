---
id: 01MB0N2EDDK5354YX23Z1CKBK7
title: "Nach 'weg' fragt jaira: Bist du zurueck? Ja / Teamlead bleibt am Steuer"
status: in-progress
ready: true
creator: Sascha
goal: "Wer 'weg' war und wiederkommt, wird in klaren Worten gefragt und muss keine Knoepfe deuten."
context: |-
  Alex am 2026-12-29 vor der Zeile 'Where you are: away [ Back ] [ Back everywhere ]': 'путает что нажать?'
  'Back' liest sich wie 'zurueck zur vorigen Seite'. Dass der eine Knopf nur dieses Projekt meint und der andere alle, steht nirgends.
  Texte: core/mod/builtin/jaira-cockpit/hooks/texts.ts (setBack, setBackAll), dasselbe im Web unter features/set-away. 3YBZEQ aendert dieselben Dateien, darum erst danach.
definition-of-done: "Die Knoepfe heissen nach dem, was sie tun, zum Beispiel 'I am here' und 'I am here, all projects'; Cockpit und Web gleich, in allen Sprachen; Test"
tags:
  - cockpit
  - web
blocked-by: []
related: []
follows: 01MAY9KGR6AYHJGYPK123YBZEQ
commits: []
created-at: 2026-12-29T10:20:55Z
updated-at: 2026-12-29T20:51:12Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-948211
claimed-at: 2026-12-29T20:24:49Z
outcome-what: "Cockpit and web ask 'Are you back?' with Yes and No in EN, DE and RU and name the projects; 'jaira back --answer yes|no' carries it out; No is kept with the absence (away.json 'kept'), so writing does not end it; the cockpit asks the same in a dialog when the person writes while away."
outcome-why: "'Back' and 'Back everywhere' did not say what they do."
outcome-resolves: "One question with two answers replaces the buttons (DoD 1), Yes ends every named absence (2), No holds and touches neither the mandate nor who set away (4). Checked: two answers at once and an absence over meanwhile (change under the lock, no-op), a failed answer (told; Yes falls back to this project), damaged file, agents (No is refused to them). Not run: whole cockpit suite, CI does."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "help text of 'jaira away' and one comment brought up to date; nothing to remove: the words stand once for cockpit and web, setBack/setBackAll stay in use by the phone row"
test-verdict: "fail: DoD 2: after 'away --all' the question does not name every project Yes ends"
hunt-verdict: "fail: 4 change findings at db6fd1a2c, one of them against DoD 2"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Knoepfe 'Back' und 'Back everywhere' sagen, was sie tun

## Definition of Done

- [x] Statt 'Where you are: away [ Back ] [ Back everywhere ]' steht eine Frage mit zwei Antworten: 'Bist du zurueck?' - 'Ja, ich bin da' / 'Nein, der Teamlead bleibt am Steuer'; Cockpit und Web gleich, in allen Sprachen; Test (decision Alex 2026-12-29)
  proof: register.tsx backQuestion, return-words.ts; board.test.ts 'the question on the band and in the Overview, two answers and after No the way back' (EN, DE, RU); web: AwayPanel.svelte, away.test.ts 'the question names where they are away...'
- [x] 'Ja' gilt fuer alle Projekte, in denen man weg ist, und die Frage nennt sie; einen zweiten Knopf dafuer gibt es nicht; Test
  proof: core/away/away.go Answer; TestAnswerIsForEveryProjectThePersonIsAwayIn, TestTheAnswerNamesAndEndsEveryAbsence, TestThePageShowsAndSetsWhereThePersonIsForAllProjects
- [x] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md
  proof: scripts/shipped-history.sh --check passes, TestEveryInstalledFileIsAShippedVersion; core/release/notes/1CKBK7.md
- [x] Schreibt die Person, waehrend sie weg ist, erscheint dieselbe Frage. 'Nein' laesst 'weg' und die Vollmacht aus 3YBZEQ, falls eingeschaltet, bestehen, auch wenn sie weiter schreibt; es schaltet die Vollmacht nie neu ein. Ohne Antwort bleibt es wie heute: die Nachricht beendet 'weg'; Test
  proof: board.test.ts 'writing while away asks; No holds for every later message, with or without the mandate'; TestNoHoldsForThatAbsenceAlone, TestOnlyThePersonSaysThatTheyStayAway; unanswered: board.test.ts 'the person writing (...) ends away here'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 10:26 · Sascha** — Alex 2026-12-29 im Chat: 'не понятно. наверно спросить ты вернулcя? да или оставить тимлида за главным'. Der alte Vorschlag mit neuen Knopfnamen ist damit verworfen.
- **2026-12-29 20:24 · Sascha** — Teamlead 2026-12-29: branched from feat/3ybzeq, which holds XX4FK3 too (both accepted; pull requests 418 and the next). Watch what the mandate adds to the same line: the question must stay two answers, and 'Nein' never switches the mandate on. Words first: put the exact texts in DE, EN and RU onto the ticket before you build; short, a person on a phone reads them. F99985 (all buttons) follows this one, so leave other buttons alone. The whole cockpit suite runs in CI; here only the touched blocks, through 'heavy'.
- **2026-12-29 20:25 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 20:27 · Sascha** — texts, before the build (one module for cockpit and web, hooks/return-words.ts). EN: 'Are you back?' - "Yes, I'm here" / 'No, the teamlead stays in charge'; 'Away in: jaira, shop' or 'Away in: all projects'; after No: 'The teamlead stays in charge. Are you back?' with Yes alone. DE: 'Bist du zurück?' - 'Ja, ich bin da' / 'Nein, der Teamlead bleibt am Steuer'; 'Weg in: jaira, shop' or 'Weg in: allen Projekten'; 'Der Teamlead bleibt am Steuer. Bist du zurück?'. RU: 'Ты снова здесь?' - 'Да, я здесь' / 'Нет, тимлид остаётся за главного'; 'Тебя нет в: jaira, shop' or 'Тебя нет во всех проектах'; 'Тимлид остаётся за главного. Ты снова здесь?'. RU avoids 'вернулся', which is masculine. Language: 'language' in settings.json in the cockpit, the browser's in the web, else English.
- **2026-12-29 20:27 · Sascha** — design: 'No' is kept in away.json beside the absence ('kept'), so every session honours it and it ends with the absence; it touches neither the mandate nor who set 'away'. Only the person can give it (as with 'jaira mandate on'): kept by an agent, the mandate would go on acting beside a person who writes. On the web 'No' therefore needs the unlocked device, 'Yes' does not. One command for both answers: 'jaira back --answer yes|no', over all projects one is away in; 'phone' elsewhere is left alone, the question does not name it. When the person writes, the question is a dialog before the message goes, like the cache guard's; dismissed or nobody to ask = as today. The row for 'phone' keeps its buttons: F99985.
- **2026-12-29 20:39 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 20:40 · Sascha** — critique: read whole. Let stand: 'until' and 'accepts for you' left the frame's row, the Overview still says them; a session of a project that is not away shows no question though others are; the row for 'phone' keeps Back/Back everywhere for F99985.
- **2026-12-29 20:40 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 20:41 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 20:44 · Sascha** — waiting: bug hunt (subagent) since 20:44
- **2026-12-29 20:46 · Sascha** — testing: note: edge: the web's hint 'Unlock this device to say No.' beside the question is English only; fix: a word of return-words.ts, with the hunt's findings. Seen in a headless browser at phone width: question in RU and DE, Yes ends it. No on an unlocked device only by test (signed change).
- **2026-12-29 20:50 · Sascha** — bughunt: change: core/away/away.go:143 - class: a No outlives a new setting of away that lasts longer than the one it was said about, while by_person beside it is dropped for exactly that case (isLonger, line 133); so an agent can stretch the person's No without end; example: person: away --until 30m, back --answer no; agent (CLAUDECODE=1): jaira away -> no until, by_person false, kept still true, and 'jaira back --if-away' ends nothing: what the person writes never ends an absence only an agent set. The mandate does not act there, so it costs quiet, not a wrong accept; ran: those four commands with a build of db6fd1a2c in an empty home, then 'jaira away --json' (state away, kept true, by_person false). TestNoHoldsForThatAbsenceAlone wants a No to survive a new end time, but only sets it as the person
- **2026-12-29 20:50 · Sascha** — bughunt: change: internal/cli/away.go:120 - class: after 'away --all' the question names only the projects in jaira's project list plus this one, but Yes and No (core/away/away.go:269) act on the 'all' entry, that is on every repository; the web question reads the same list (internal/cli/web_away.go:25); example: two git repositories without a listed board, 'away --all' in p1: away_in is [p1] and away_everywhere false, so it asks 'Away in: p1', and Yes there ended it in p2 too; ran: away --all in p1, away --json in p1 (away_in [p1]) and p2 (state away), back --answer yes in p1, away --json in p2 (state here)
- **2026-12-29 20:50 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:4389 - class: the cockpit now calls a flag that older jaira lacks, while MIN_JAIRA (core/mod/builtin/jaira-cockpit/hooks/board.ts:1138, 'the one place that says which one it needs', for a mod installed from the marketplace beside any jaira) still says 0.3.7; example: jaira 0.8.10 answers 'back --answer' with exit 2, so Yes on the band and in the Overview only shows an error and the person stays away (the Back buttons it replaces are gone), No fails and is asked again with every message, and the question reads 'Away in: ' with no name, as away_in is missing. Writing and Yes in the dialog still end it through --if-away, and /cockpit back works; ran: jaira back --answer no with 0.8.10 (unknown flag, exit 2), the rest read
- **2026-12-29 20:50 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:4760 - class: the cockpit knows its own dialog by the header text alone, and the new one is the everyday word 'Away' (core/mod/builtin/jaira-cockpit/hooks/texts.ts backHeader); any AskUserQuestion of the model with one question under that header is taken for the cockpit's, with all questions beside it; example: a teamlead asks with header 'Away' what to do while the person is away: the question is not filed before it opens, so dismissed or cut off it stands on no list; read (guardHeader 'Cold cache' has the same pattern but no such likely clash)
- **2026-12-29 20:50 · Sascha** — hunt report: 4 findings, all change, none a blocker, all notes on 1CKBK7 | read whole: core/away/away.go, internal/cli/away.go and web_away.go, core/web/away.go with its signed and unsigned doors, set-away of the web page, presence.ts, return-words.ts; register.tsx only in the presence, prompt.submit, dialog, cache guard and band/Overview parts; tests, docs, README, texts.ts, types and the role as the diff | not checked: the rest of register.tsx (5444 lines) and board.test.ts were not read whole; the test suites were not run; the built page only for the new words, not rebuilt; no live Claude Code or browser session, so the dialog on a phone (bridge) is unproven
- **2026-12-29 20:50 · Sascha** — bughunt: done at db6fd1a2c - first hunt, 4 findings (4 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/away/away.go core/away/away_test.go core/mod/builtin/jaira-cockpit/hooks/presence.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/return-words.ts core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/1CKBK7.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 core/web/away.go core/web/ui/dist/assets/index-Buu04Qvr.js core/web/ui/dist/index.html core/web/ui/src/features/set-away/model/away.test.ts core/web/ui/src/features/set-away/model/away.ts core/web/ui/src/features/set-away/model/types.ts core/web/ui/src/features/set-away/ui/AwayPanel.svelte docs/COMMANDS.md docs/PHONE.md internal/cli/away.go internal/cli/away_test.go internal/cli/web_away.go internal/cli/web_away_test.go
- **2026-12-29 20:51 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
