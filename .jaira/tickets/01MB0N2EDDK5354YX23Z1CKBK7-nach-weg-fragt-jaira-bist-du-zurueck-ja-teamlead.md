---
id: 01MB0N2EDDK5354YX23Z1CKBK7
title: "Nach 'weg' fragt jaira: Bist du zurueck? Ja / Teamlead bleibt am Steuer"
status: optimize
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
updated-at: 2026-12-29T20:40:11Z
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
