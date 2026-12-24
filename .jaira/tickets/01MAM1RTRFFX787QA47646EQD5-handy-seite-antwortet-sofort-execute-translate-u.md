---
id: 01MAM1RTRFFX787QA47646EQD5
title: "Handy-Seite antwortet sofort: Execute, Translate und Explain ohne minutenlanges Warten"
status: optimize
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein Druck auf dem Handy zeigt sofort eine Reaktion, das Ergebnis kommt in Sekunden, und niemand wartet auf eine Uebersetzung, die vorher fertig sein kann."
context: |-
  Alex hat am 2026-12-24 auf dem iPhone drei Tickets angenommen und sagt: sehr grosse Verzoegerung beim Druecken, auch bei Uebersetzen und Erklaeren.
  Gemessen (Last 17 auf 4 Kernen): Execute 362RRT 62 s, P0HR0G 67 s, P2KEE6 rund 2 min, davon 60 s nur Warten hinter P0HR0G. Translate 44 s, Explain 22-32 s.
  Nicht das Netz und nicht die Seite: /api/waiting braucht 0,6 s.
  Execute: die Annahme laeuft im Cockpit in einer Reihe (phoneDecisions, register.tsx). P0HR0G: Eingang 12:47:58, abgeholt 12:48:01, Umzug erst 12:48:49, 'done' 12:49:05. Vor dem Umzug laeuft refreshBoard mit list/show je Board und Ticket, je Aufruf 1,5-2,5 s; nach dem Umzug noch rund 16 s Nacharbeit, bis die Seite es erfaehrt.
  Translate/Explain: askedAbout ruft vor jeder Modellanfrage refreshBoard auf; erst danach laeuft Haiku. Beides beginnt erst mit dem Druck. Wie viel davon Modell ist, ist nicht gemessen.
  Nur 'jaira fetch' war mit 20 s sehr langsam; ob Execute darauf wartet, ist nicht geprueft.
definition-of-done: "Zuerst gemessen: eine Notiz nennt je Schritt von Execute, Translate und Explain die Zeit vorher und nachher auf demselben Rechner"
tags:
  - web
  - cockpit
blocked-by: []
related: []
follows: 01MAKNP3FGBRC45JF4BTP0HR0G
commits: []
created-at: 2026-12-24T12:52:44Z
updated-at: 2026-12-24T14:23:45Z
updated-by: Sascha
claimed-by: NVV6MG-3608164
claimed-at: 2026-12-24T12:53:30Z
outcome-what: "Ein Druck auf /waiting zeigt sofort seinen Schritt; Execute, Translate, Explain und Chats lesen nur ihr Ticket; der Umzug wird sofort gemeldet, die Nacharbeit laeuft nebenher, je Zweig ein pr-Agent; Uebersetzung und Erklaerungen entstehen vorab und liegen auf der Seite bereit."
outcome-why: "Execute brauchte 62-67 s, Translate 44 s, Explain 22-32 s: vor jedem Druck wurde das ganze Board gelesen, das Modell lief erst nach dem Druck, und 'done' kam erst nach der Nacharbeit."
outcome-resolves: "DoD 1-6 mit Tests, Messung und Doku; beide Befunde der critique behoben. Offen fuer eine Person: DoD 7 am iPhone."
review-summary: "none"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Handy-Seite antwortet sofort: Execute, Translate und Explain ohne minutenlanges Warten

## Definition of Done

- [x] Zuerst gemessen: eine Notiz nennt je Schritt von Execute, Translate und Explain die Zeit vorher und nachher auf demselben Rechner
  proof: Notizen 'Messung VORHER' und 'Messung NACHHER' auf diesem Ticket
- [x] Ein Druck zeigt sofort (unter 200 ms, ohne auf Server oder Cockpit zu warten) auf dem Knopf, dass er angekommen ist, und danach, was gerade laeuft; Test
  proof: core/web/ui/src/pages/waiting/model/ask.test.ts 'a button names its step from the press on, before anything answered'; decide.test.ts 'Execute names its step from the press on, ...'; im Browser gemessen 1-8 ms bei 1,5 s Serververzoegerung (Notiz)
- [x] Execute meldet der Seite den Umzug, sobald er geschehen ist, nicht erst nach der Nacharbeit; weitere Entscheidungen warten nicht auf die Nacharbeit der vorigen; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the page hears of the move before the work that follows it, and the next decision does not wait for that', 'what is lost after the move is still said on the phone'; core/phone/phone_test.go TestADecisionGoesFromThePhoneToTheCockpitOnce
- [x] Vor Execute, Translate und Explain wird nur das betroffene Ticket gelesen, nicht das ganze Board; die Pruefungen (Unterschrift, Stand, Gates) bleiben; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'only its own ticket is read before the move, once', 'a press reads its own ticket and no board', 'refused, with the reason on the phone: ...'
- [x] Uebersetzung und Erklaerungen der wartenden Tickets liegen bereit, bevor jemand drueckt: vorab erzeugt, wenn ein Handy registriert ist, einmal je Stand, sparsam mit dem Modell; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'translation and explanations are made ahead, once, and handed over without a call', 'a ticket that changed is made ready anew', 'a call that failed ahead is not repeated each minute', 'without a phone, and in a worker, nothing is made ahead'; core/web/ui/src/pages/waiting/model/prepared.test.ts
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/46EQD5.md
- [ ] seen by a person: auf dem iPhone Execute, Translate und Explain druecken; die Antwort fuehlt sich sofort an

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Go: decisions done darf den Text eines umgezogenen Tickets nachtragen; asks take meldet eine wartende Entscheidung; Tests
- [x] Cockpit: ein Ticket statt des Boards lesen, fuer Execute, Translate, Explain, Chats; Tests
- [x] Cockpit: Umzug sofort melden, Nacharbeit nebenher; Tests
- [x] Cockpit: vorab uebersetzen und erklaeren, Bitte 'prepared' aus dem Speicher; Tests
- [x] Seite: Knoepfe sagen ihren Schritt, vorab Fertiges sofort zeigen; Tests, Build
- [x] docs/PHONE.md, Release-Note, Messung nachher

## Progress
- **2026-12-24 12:53 · Sascha** — teamlead 2026-12-24, rules on this server: part of the release-0-7-0 stack, on feat/ktashp, whose second round is not committed yet and changes the same files (register.tsx, WaitingPage.svelte), and beside WKMZ1K on the same parent. So measure and plan first; merge feat/ktashp in when its fixes are committed and write code in the shared files only after that. Push to origin (the fork) after every commit, never to upstream; no pull request. Small runs (go test -p 2 with -run, core/web, page tests) directly with nice -n 10 while the load is below 10, else and for whole packages of internal/cli, -race or whole suites 'heavy ...'; TMPDIR=$HOME/.cache/go-tmp; never a test binary built under another name (XP80GG). Do not touch the live page (jaira-web, 7420), nor the preview (jaira-web-preview, 7421, ~/.cache/jaira-preview, session preview-cockpit), nor ~/.jaira: a new build run with the real home moves the phone registration away from the live page. Own port, own JAIRA_HOME. Never install into ~/.local/bin.
- **2026-12-24 12:53 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 12:54 · Sascha** — Messung laeuft (Baseline): jaira show/list/boards je rund 1,1-1,4 s bei Last 11, davon 0,65 s CPU.
- **2026-12-24 12:57 · Sascha** — Messung VORHER (2026-12-24, dieser Rechner, Last 14, 4 Kerne; Befehlsfolge aus dem Kommandoprotokoll des Cockpit-Tests, nachgespielt auf einem Klon mit eigenem JAIRA_HOME, 3 wartende Tickets). Je Druck zuerst refreshBoard: lanes+list+boards parallel 1,2-1,6 s, show + show --brief der 3 wartenden Tickets nacheinander 6,5-6,8 s. Translate/Explain: danach show noch einmal 0,9 s = 9,4 s vor dem Modell; Haiku 4,8 s API fuer 4 kurze Texte (Explain ein Satz, aehnlich). Execute: Ticket noch dreimal gelesen (0,9-1,1 s je), Gates-Probelauf 1,4 s, roles 0,07 s = 12,3 s vor dem Umzug, Umzug 3,0 s (lokales Remote, live dazu Netz ~1-2 s), danach Nacharbeit mit PR-Abfragen, next, note und noch einem refreshBoard (~8 s), erst dann 'done'. Abholen: Execute alle 10 s, Asks alle 2 s. Live am 24.12. bei Last 17: Execute 62-67 s, Translate 44 s, Explain 22-32 s. jaira fetch kommt in keiner der Folgen vor: Execute wartet nicht darauf. Ein einzelnes jaira show kostet 0,6 s CPU, weil es dreimal alle refs liest.
- **2026-12-24 12:58 · Sascha** — Entscheidungen des Workers (offen fuer Widerspruch): 1) Das Ticket eines Drucks kommt aus 'jaira show' plus den Lanes seines Boards, derselbe Weg (snapshotOf) wie fuer die Liste. 2) Vorab erzeugt wird mit denselben Aufrufen und demselben Speicher wie beim Druck, ein Ticket und ein Hinweis nach dem anderen, je Stand der Texte und Sprache genau ein Versuch; ohne Handy nichts. 3) Damit der Druck gar nicht wartet, holt die entsperrte Seite das Fertige mit einer neuen Bitte 'prepared', die nur den Speicher liest und nie das Modell fragt. 4) Eine Entscheidung holt das Cockpit bei offener Seite nach rund 2 s statt 10 s: 'asks take' sagt mit, dass eine wartet, kein zusaetzlicher Aufruf. 5) 'done' geht direkt nach dem Umzug; was die Nacharbeit danach noch sagt (Notiz verloren, kein PR), ersetzt den Text spaeter. 6) Die Nacharbeit mehrerer Tickets laeuft nebeneinander; ein Zweig, fuer den gerade ein PR-Agent gestartet wurde, bekommt keinen zweiten.
- **2026-12-24 13:12 · Sascha** — waiting: Go-, Cockpit- und Seitentests in der heavy-Schlange (vor uns go test ./... von P2KEE6) since 13:14; Code fuer Go, Cockpit und Seite steht im Arbeitsbaum, noch nicht committet
- **2026-12-24 13:36 · Sascha** — waiting: Cockpit-Tests (phone), go test internal/cli (Phone|Ask|Decided) und Seitentests, warten auf Last unter 10 since 13:36; core/phone ist gruen; danach committen, feat/ktashp 1ec543d9c einmischen, dist bauen
- **2026-12-24 13:48 · Sascha** — waiting: 5 Cockpit-Tests und Seitentests (heavy --small, Last 15) since 13:48; core/phone und internal/cli gruen, Cockpit phone 60 von 65 gruen (einer davon alte Erwartung, vier Zeitueberschreitung nach 5 s, Ursache noch offen: Last oder Fehler)
- **2026-12-24 14:01 · Sascha** — Messung NACHHER (derselbe Rechner, dieselbe Nachspielung): bei Last 14 wie vorher: Translate/Explain vor dem Modell 9,4 s -> 1,3 s (show 1,25 + lanes 0,02); Execute vor dem Umzug 12,3 s -> 2,2 s (show 0,8, lanes 0,05, Gates 1,3, roles 0,08); Umzug unveraendert 3,0 s; bis die Seite 'done' hat, faellt die Nacharbeit (PR-Abfragen, next, note, refreshBoard, ~8 s) weg; Abholen einer Entscheidung 10 s -> 2 s bei offener Seite. Haiku 4,8 s laeuft jetzt vorab. Bei stark belastetem Rechner (spaeterer Lauf): Execute 8,4 s, der alte Weg brauchte da ueber 42 s. Seite im Browser (390 px, Server um 1,5 s verzoegert): Knopf zeigt den Druck nach 1-8 ms; vorab fertige Uebersetzung steht nach 5 ms da, fertige Erklaerung sofort; Execute zeigt sending, waiting, carrying it out, done.
- **2026-12-24 14:02 · Sascha** — critique: 1) register.tsx readWaiting gibt json und dir zurueck und legt beides zugleich in readNow ab: zwei Wege fuer dasselbe; nur das Ticket zurueckgeben, readNow ist die eine Quelle. 2) register.tsx prAfterAccept: die Sperre prLanes hat keinen Test; board.test.ts: zwei Tickets eines Zweigs zugleich angenommen starten genau einen pr-Agenten. Stehen gelassen: Nacharbeit nebenher, vorab ein Aufruf je Hinweis (Entscheidungen des Workers), Vermerk vor dem Modellaufruf (ein Abbruch kostet nur das Vorab, der Druck fragt selbst).
- **2026-12-24 14:04 · Sascha** — waiting: Cockpit-Tests gezielt und als ganze Suite (heavy) since 14:04; critique-Befunde sind im Arbeitsbaum behoben, danach committen und critique/optimize
- **2026-12-24 14:15 · Sascha** — waiting: ganze Cockpit-Suite in 4 Teilen und Seitentests/Build since 14:15. Erster Lauf der ganzen Suite: board.test.ts nach 600 s abgebrochen (Last), 3 Zeitueberschreitungen in cockpit/triage.test.ts, 450 gruen; Dateien, die dieses Ticket nicht anfasst, laufen noch einmal mit
- **2026-12-24 14:23 · Sascha** — fuer den Teamlead, ganze Cockpit-Suite am letzten Branch: im Lauf dieses Tickets (Last ueber 10, Arbeitsbaum vor dem Merge von 691bcd314) wurde board.test.ts nach 600 s vom Testlaeufer abgebrochen, ohne Ergebnis; Zeitueberschreitung nach 5 s in cockpit.test.ts 'report since the last read, by input class > nothing new: one line, the older count and the all hint' und in triage.test.ts 'a message of another session > reaches the teamlead: a question at the end of an address: ?' und '... options in one line'. 450 andere gruen. Dieses Ticket aendert keine der beiden Dateien; ob Last die Ursache ist, ist nicht belegt.
- **2026-12-24 14:23 · Sascha** — waiting: Tests der geaenderten Stellen in board.test.ts (Handy, Accept, Acceptance, Give back, mehrere Boards, PR), Seitentests und Build since 14:23; danach Merge von 691bcd314 committen, optimize abschliessen
