---
id: 01MAS4E8694595N3DHNJAHVD53
title: "Der Teamlead beantwortet Fragen, die ein Kollege ueber jaira msg schickt"
status: in-progress
ready: true
creator: Sascha
goal: "Schreibt Alex an Berk eine Frage, antwortet Berks Teamlead von selbst, ohne Ticket und ohne dass Berk am Rechner sitzt."
context: |-
  Heute landet eine jaira-Nachricht nur im Posteingang der Person. Kein Agent liest sie, also wartet der Absender, bis die Person sie selbst sieht.
  Wunsch: Alex am 26.12.2026. Agenten sollen sich ohne Ticket austauschen koennen, lokal und zwischen Rechnern, ueber einen Ref.
  Grundlage: WQNRQN (Branch feat/WQNRQN-inbox) baut 'jaira msg' und einen Posteingang je Person auf refs/jaira/inbox. Noch nicht in master.
  Gefahr: Jeder mit Push-Recht kann schreiben. Eine Nachricht darf deshalb nie ein Befehl sein. B2GKN7 schliesst die Weitergabe an Claude aus genau diesem Grund aus; dieses Ticket erlaubt sie nur fuer Antworten auf Fragen und nur, wenn die Person es einschaltet.
  Sichtbar: Auf einem oeffentlichen Repo kann jeder die Nachrichten lesen. Verschluesselung steht als Idee in ZQS9X7.
  Tempo: jaira holt Refs standardmaessig alle 10 Minuten (core/refsync/schedule.go, DefaultFetchEvery). Fuer ein Gespraech ist das zu langsam.
  Lokal: Auf demselben Rechner soll eine Nachricht sofort und ohne Netz ankommen. Heute braucht jaira msg den Remote. Das haengt am Versuch T3 aus AMJB8G.
definition-of-done: "Ausgeschaltet, bis die Person es fuer ein Projekt auf ihrem Rechner einschaltet; Test"
tags:
  - cockpit
  - roles
blocked-by: []
related:
  - 01M8AF7J4NW1AXQGMSDVB2GKN7
  - 01M8MATD6TCN6MSZ6GS4ZQS9X7
  - 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-26T12:15:35Z
updated-at: 2026-12-29T12:29:22Z
assignee: "Sascha"
updated-by: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-1389640
claimed-at: 2026-12-29T12:00:09Z
executed-by: opus-5-6 medium
---

# Der Teamlead beantwortet Fragen, die ein Kollege ueber jaira msg schickt

## Definition of Done

- [x] Ausgeschaltet, bis die Person es fuer ein Projekt auf ihrem Rechner einschaltet; Test
  proof: core/inbox/answering_test.go TestAnsweringIsOffUntilItIsTurnedOnForAProject; internal/cli/answering_test.go TestOnlyAPersonAtATerminalTurnsAnsweringOn
- [x] Eine Frage weckt genau eine Teamlead-Session des Projekts; die Antwort geht als Nachricht an den Absender zurueck; Test
  proof: core/inbox/answering_test.go TestAQuestionGoesToOneSessionAndItsAnswerBackToTheAsker (six sessions at once); internal/cli/answering_test.go TestATeamleadAnswersAQuestionFromAnotherComputer
- [x] Der Teamlead antwortet nur auf Fragen. Bittet die Nachricht um eine Aktion oder Aenderung, legt er sie der Person vor und tut nichts (decision Alex 2026-12-26)
  proof: internal/cli/answering.go handedRules, checked in TestATeamleadAnswersAQuestionFromAnotherComputer; kind request is never handed over: TestOnlyQuestionsAndAnswersOfOthersAreHandedOver; role text in jaira-teamlead 'A colleague writes'
- [x] Die Nachricht erscheint beim Agenten als fremder Text mit Absender, nie als Eingabe der Person; Test
  proof: internal/cli/answering.go printHanded, TestATeamleadAnswersAQuestionFromAnotherComputer (forged end line, @path); the prompt holds only keys: board.test.ts 'nothing but a key reaches the prompt'
- [x] Zwei Teamleads koennen sich nicht endlos gegenseitig antworten; Test
  proof: core/inbox/answering_test.go TestTwoTeamleadsCannotGoOnWithoutAPerson
- [x] Eine Antwort enthaelt nichts aus privaten Quellen: andere Projekte, ~/.jaira, Umgebungsvariablen; auf einem oeffentlichen Repo sagt jaira vor dem Senden, dass jeder mitlesen kann
  proof: core/inbox/answering.go private, TestAReplyCarriesNothingPrivate; handedRules says before each reply what everybody can see. Since ADR 0080 the text itself is encrypted, so jaira names who wrote to whom and when, on every repository
- [x] Eine Nachricht ist auch zwischen zwei Rechnern in hoechstens einer Minute da, ohne den Server mit Fetches zu belasten; gemessen
  proof: measured: 17.7 s between two HOMEs over a bare remote, worst case 20 s plus run time; 8 looks made 4 ls-remote and 1 fetch (note of 2026-12-29); TestLookingCostsOneQuestionToTheRemote
- [x] Release-Notiz unter core/release/notes/<ID>.md
  proof: core/release/notes/AHVD53.md
- [x] Jede Person liest und schreibt in ihrer eigenen Sprache: Agenten schreiben einander kurz und einfach auf Englisch, der Teamlead des Empfaengers uebersetzt; das Original ist abrufbar; Ticketnummern, Befehle und Namen bleiben unveraendert (Alex 2026-12-26: es braucht eine Sprache, die jeder versteht; Englisch ist Vorschlag des Teamleads)
  proof: core/inbox/answering.go Reply refuses another language than English, TestAQuestionGoesToOneSessionAndItsAnswerBackToTheAsker; internal/cli/answering.go handedRules (translate, names stay); original: jaira messages, checked in TestATeamleadAnswersAQuestionFromAnotherComputer
- [x] Der Teamlead fragt nie selbst nach: jaira stellt ihm eine neue Nachricht zu und weckt ihn; ohne neue Nachricht kostet das Warten keine Tokens; Test (decision Alex 2026-12-26)
  proof: register.tsx wakeForMail; board.test.ts 'only a teamlead session asks for messages, and is woken without their text' (no prompt while there is none)
- [x] Laeuft keine Teamlead-Session, geht nichts verloren: die Nachricht wartet und kommt beim naechsten Start genau einmal an; Test
  proof: core/inbox/answering_test.go TestAMessageWaitsForATeamleadAndComesOnce

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-26 12:24 · Sascha** — Vorschlag Teamlead 2026-12-26 zur Zustellung: Git meldet von sich aus nichts, also sieht ein Hintergrundprozess von jaira ohne Modell nach, nur auf dem eigenen Posteingangs-Ref (git ls-remote auf einen Ref) und nur einer je Rechner und Projekt. Auf demselben Rechner reicht das Beobachten der Datei oder des lokalen Refs, ohne Netz. Das Cockpit weckt dann die Session, so wie es heute Worker-Meldungen zustellt (docs/adr/0078). Zu pruefen: welcher Prozess es ist, jaira web oder das Cockpit, und was ein ls-remote alle 30 bis 60 s kostet.
- **2026-12-27 11:07 · Berk** — Berk 2026-12-27, unabhaengig dieselbe Forderung: eine Nachricht kommt beim Agenten nur in einer festen Vorlage an, z. B. der User xy sagt: 'text', damit sie nicht als Anweisung ausgefuehrt wird.
- **2026-12-29 10:36 · Sascha** — decision (Alex 2026-12-29): Alex uebernimmt das Ticket von Berk ('возьми тикет с берк и сделаем мы его сами'). Weg: ein jaira-Prozess ohne Modell sieht nach dem eigenen Posteingang; das Cockpit in der Teamlead-Session weckt sie ($.prompt.submit, wie wakeForDied seit 0.8.8). Kein eigener Claude, der den Posteingang bewacht. Genau eine Session bekommt die Nachricht; ohne laufenden Teamlead wartet sie. Zuerst pruefen: Zustellung zwischen zwei Rechnern (zwei HOMEs, ein Remote). Teamleads ohne Cockpit bleiben eine Grenze und stehen in der Doku. WQNRQN und SA3BER sind in master.
- **2026-12-29 10:37 · Sascha** — answer: Тикет AHVD53 пока записан на Берка. Мне забрать его и сделать следующим? -> возьми тикет с бекр и сделаем мы его сами
- **2026-12-29 10:38 · Sascha** — answer: Забрать этот тикет у Берка и сделать следующим? -> возьми тикет с бекр и сделаем мы его сами
- **2026-12-29 11:59 · Sascha** — Teamlead 2026-12-29: starts from master. XX4FK3 (core/remote, worker messages, cockpit register.tsx) and 3YBZEQ (cockpit away texts) are near their end and change the cockpit too: build the core part first (watching the own inbox, handing a message to one session, waiting while none runs), the cockpit part last and small, and merge master before the review. Look first at what core/remote already does for 'jaira worker watch' and 'listen': reuse its way of asking the remote instead of a second one. Never send a message to a real person or to the real board while testing: two HOMEs and a local bare remote. Wide suites run in CI only.
- **2026-12-29 12:00 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 12:03 · Sascha** — decisions (worker 2026-12-29), all settled from code and ticket: (1) No daemon: the cockpit runs 'jaira answering next' every 20 s; jaira itself lets one ls-remote per 20 s and project through, whatever number of sessions ask, and fetches only when the tips of the own inbox refs changed. (2) The wake line names only the message key, never its text: a prompt expands @file, so '@~/.ssh/id' in a message would attach a file. The text is read with 'jaira answering show', as foreign text with its sender. (3) Teamlead session = one where the jaira-teamlead skill was started, not every session of the person. (4) Only kinds question and answer wake; request and info stay in the person's inbox as today. A reply exists only for a question, once, and is of kind answer, so it can never be replied to. (5) Against question loops through plain 'jaira msg': at most 10 messages of one sender wake until the person has looked at them in the inbox. (6) Public repo: since ADR 0080 the text is encrypted, so 'everybody can read it' would be false; jaira says before each reply what everybody does see: who wrote to whom and when.
- **2026-12-29 12:17 · Sascha** — measured 2026-12-29 (two HOMEs, one local bare remote, the built binary, two sessions looking every 20 s): a question was handed to one session 17.7 s after 'jaira msg' was started; worst case is 20 s plus the run time. 8 looks of the two sessions made 4 ls-remote and 1 fetch. One 'git ls-remote' for one inbox pattern at GitHub: 0.54 to 0.73 s.
- **2026-12-29 12:29 · Sascha** — waiting: affected Go tests (heavy, scratchpad aff.txt) since 12:29; then commit, the cockpit suite in 8 parts one after the other, critique
