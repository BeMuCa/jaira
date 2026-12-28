---
id: 01MAWXXZJE43GEMB8F5XBDA5BZ
title: "Offene Fragen und Erinnerungen aus dem Cockpit stehen auch in den Notifications (Comms, jaira inbox) und lassen sich dort beantworten"
status: in-progress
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
updated-at: 2026-12-28T01:02:26Z
updated-by: alex
claimed-by: NVV6MG-1616744
claimed-at: 2026-12-28T00:49:00Z
executed-by: opus-5-6 medium
---

# Offene Fragen und Erinnerungen aus dem Cockpit stehen auch in den Notifications (Comms, jaira inbox) und lassen sich dort beantworten

## Definition of Done

- [ ] Offene Fragen dieses Projekts aus ~/.jaira/questions stehen als eigene Eintraege in Comms und 'jaira inbox', mit Text, Optionen und Empfehlung; Fragen anderer Projekte nicht; Test
- [ ] Eine Antwort in Comms kommt beim Cockpit genauso an wie eine dort gegebene: die Frage ist ueberall erledigt, die Session bekommt die Antwort einmal, am Ticket steht die answer-Notiz; Test
- [ ] Eine im Cockpit beantwortete Frage verschwindet aus Comms, und eine Frage, die auch im Feld 'question' des Tickets steht, erscheint nur einmal; Test
- [ ] Offene after-done-Schritte ('Owed after done') der eigenen Tickets stehen dort auch; Test
- [ ] Kein Text einer Frage geht auf einen Ref oder ins Netz; Test
- [ ] core/release/notes/<ID>.md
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
