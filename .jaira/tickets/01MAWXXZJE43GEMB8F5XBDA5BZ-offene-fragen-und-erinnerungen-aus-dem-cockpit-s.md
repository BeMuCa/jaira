---
id: 01MAWXXZJE43GEMB8F5XBDA5BZ
title: "Offene Fragen und Erinnerungen aus dem Cockpit stehen auch in den Notifications (Comms, jaira inbox) und lassen sich dort beantworten"
status: critique
ready: true
creator: alex
assignee: alex
goal: "Wer das Board im Terminal offen hat, sieht dort alles, was auf ihn wartet, auch die Fragen, die ein Teamlead im Chat gestellt hat, und beantwortet sie dort."
context: |-
  Alex am 2026-12-27: ansehen, wie Berks Chat mit den Notifications im Terminal arbeitet, und unsere Erinnerungen und Fragen aus dem Cockpit dort dazunehmen; dasselbe im Web (eigenes Ticket).
  Heute gibt es zwei Listen, die nichts voneinander wissen:
  - Comms (Taste i) und 'jaira inbox': core/inbox, Arten in inbox.go. Kind Question kommt nur aus dem Feld 'question' eines Tickets (derive.go).
  - Cockpit 'Waiting for you': Fragen aus dem Chat, je eine JSON-Datei unter ~/.jaira/questions/<Monat>/ (hooks/asks.ts), dazu 'Owed after done'.
  Die Fragen liegen nur auf diesem Rechner und koennen Privates nennen: sie duerfen nie auf einen Ref, in ein Ticket eines anderen Projekts oder zu anderen Personen.
  Berk arbeitet gerade an derselben Datei internal/tui/inbox.go (CN3SY9, BKHK32, JAS3WT). Darum erst danach bauen.
definition-of-done: "Offene Fragen dieses Projekts aus ~/.jaira/questions stehen als eigene Eintraege in Comms und 'jaira inbox', mit Text, Optionen und Empfehlung; Fragen anderer Projekte nicht; Test"
tags:
  - tui
  - cockpit
blocked-by: []
related:
  - 01M8MATJVWTNTWS8075FVX6N7V
  - 01MAVJYVV2K84W0D10DQCN3SY9
  - 01M8AF7J4NW1AXQGMSDVB2GKN7
commits: []
created-at: 2026-12-27T23:38:48Z
updated-at: 2026-12-28T01:26:29Z
updated-by: alex
claimed-by: NVV6MG-1616744
claimed-at: 2026-12-28T00:49:00Z
executed-by: opus-5-6 medium
outcome-what: "Comms und 'jaira inbox' zeigen offene Chat-Fragen (neues Paket core/question, Art chat_question) und offene after-done-Schritte (after_done). Enter in Comms beantwortet eine Frage (internal/tui/inboxanswer.go); die Antwort liegt in ~/.jaira/questions/answers.json, bis ein Cockpit sie im 10-s-Takt abholt und wie einen Klick im Pane ausfuehrt (boardAnswers in register.tsx)."
outcome-why: "Die Fragen aus dem Chat standen nur im Cockpit; wer das Board offen hatte, sah sie nicht und konnte sie dort nicht beantworten."
outcome-resolves: "DoD 1-6 mit Tests belegt; Punkt 7 sieht ein Mensch an. Geprueft: zwei Boards und zwei Cockpits zugleich (Lock, versionierter Store), Fehler mitten im Abholen (Antwort bleibt), kaputte und fremde Dateien, .gitignore im Fragenordner. Die ganze Suite lief nicht (tests: affected)."
---

# Offene Fragen und Erinnerungen aus dem Cockpit stehen auch in den Notifications (Comms, jaira inbox) und lassen sich dort beantworten

## Definition of Done

- [x] Offene Fragen dieses Projekts aus ~/.jaira/questions stehen als eigene Eintraege in Comms und 'jaira inbox', mit Text, Optionen und Empfehlung; Fragen anderer Projekte nicht; Test
  proof: TestOnlyTheOpenQuestionsOfTheProjectAreListed (core/question), TestInboxListsTheOpenQuestionsOfTheChats (internal/cli), TestAChatsQuestionIsShownWholeAndAnsweredInComms (internal/tui)
- [x] Eine Antwort in Comms kommt beim Cockpit genauso an wie eine dort gegebene: die Frage ist ueberall erledigt, die Session bekommt die Antwort einmal, am Ticket steht die answer-Notiz; Test
  proof: board.test.ts 'an answer given on the board' > goes once to the session that asked, onto the ticket, into the record and off the list; TestAnAnswerWaitsUntilItIsTaken (core/question)
- [x] Eine im Cockpit beantwortete Frage verschwindet aus Comms, und eine Frage, die auch im Feld 'question' des Tickets steht, erscheint nur einmal; Test
  proof: TestAQuestionSettledInTheCockpitLeavesComms (internal/tui), TestAQuestionInTheChatAndOnItsTicketIsListedOnce (core/inbox)
- [x] Offene after-done-Schritte ('Owed after done') der eigenen Tickets stehen dort auch; Test
  proof: TestStepsOwedAfterDoneAreListed (core/inbox)
- [x] Kein Text einer Frage geht auf einen Ref oder ins Netz; Test
  proof: TestAChatQuestionLeavesThisComputerNowhere (internal/cli); die answer-Notiz des Cockpits aus DoD 2 nennt die Frage wie bisher am Ticket
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/BDA5BZ.md
- [ ] seen by a person: in Comms (i) eine offene Chat-Frage oeffnen, mit enter beantworten; die Antwort kommt in der Session an und die Frage verschwindet in Comms und im Cockpit

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 23:43 · alex** — answer: На утро, не срочно: добавить ли `@Имя`, чтобы человек получал уведомление? -> да можно добавить
- **2026-12-27 23:45 · alex** — Alex 2026-12-28: nicht auf Berk warten. Ist Berk mit CN3SY9/BKHK32/JAS3WT zuerst auf master, mischen wir ein, sonst Berk. Darum: Aenderungen an internal/tui/inbox.go klein halten, Neues in eigene Dateien.
- **2026-12-28 00:49 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 00:52 · alex** — design: die Liste der offenen Fragen liegt im Store von Claude Code, Go kommt nicht heran; ~/.jaira/questions ist nur der Beleg. Darum schreibt Comms die Antwort in ~/.jaira/answers.json (0600, unter Lock), das Cockpit liest die Datei alle 2 s und beantwortet die Frage auf dem Weg eines Klicks im Pane (change/reach/noteAnswer). Wer zuerst kommt, entscheidet der versionierte Store, darum genau einmal. Fragen, die nur noch als Datei offen sind, werden ueber die done-Liste desselben Stores entschieden.
- **2026-12-28 00:52 · alex** — Entscheidungen: (1) 'kein Text einer Frage auf einen Ref' gilt fuer Comms/inbox und den Weg der Antwort; die answer-Notiz am Ticket schreibt weiter das Cockpit wie bisher, mit der Frage darin, weil DoD 2 genau diese Notiz verlangt. (2) Beantworten nur in Comms, nicht mit 'jaira inbox': sonst koennte ein Agent fuer den Menschen antworten. (3) Gleich ist eine Frage mit dem Feld 'question', wenn Ticket und Wortlaut (bis zu den Optionen) gleich sind; anders formulierte bleiben beide stehen, eine zu viel ist besser als eine verlorene.
- **2026-12-28 01:02 · alex** — Code, Tests und Doku stehen. Noch offen: answers.json nach ~/.jaira/questions/ verlegen und dort .gitignore '*' anlegen, denn ~/.jaira kann .jaira eines geteilten Boards sein; dann shipped.sha256 mit scripts/shipped-history.sh --write, wenn die Cockpit-Dateien fertig sind. core/web/ui/dist aendert sich nicht (gebaut und verglichen).
- **2026-12-28 01:02 · alex** — waiting: Tests internal/cli, internal/tui und Cockpit-Mod (heavy, drei Hintergrundlaeufe) since 01:02
- **2026-12-28 01:04 · alex** — waiting: Tests internal/tui, Cockpit-Mod und der eine CLI-Test (heavy) since 01:04
- **2026-12-28 01:13 · alex** — waiting: Cockpit-Tests auf dem Stand von master zum Vergleich (5 Zeitueberschreitungen bei Last oder durch den neuen 2-s-Takt?) since 01:13
- **2026-12-28 01:15 · alex** — Sackgasse: ein eigener 2-s-Takt im Cockpit fuer answers.json macht die Cockpit-Tests rund 25% langsamer (board.test.ts liegt schon nah an der 600-s-Grenze je Datei). Darum haengt der Blick am 10-s-Takt PHONE_EVERY_MS.
- **2026-12-28 01:16 · alex** — waiting: Cockpit-Tests in drei Teilen und die Go-/Web-Tests (heavy) since 01:16
- **2026-12-28 01:22 · alex** — waiting: Vergleich der 8 Zeitueberschreitungen (alle knapp ueber 5 s, Last 12) gegen master (heavy) since 01:22
- **2026-12-28 01:26 · alex** — Cockpit-Tests: in drei Teilen unter Last 12 liefen 8 Tests knapp ueber ihre 5 s; dieselben Bloecke allein: 189 von 189 gruen, gleich schnell wie master (109 s gegen 112 s). board.test.ts am Stueck reisst unter Last die 600-s-Grenze je Datei.
- **2026-12-28 01:26 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
