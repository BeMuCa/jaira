---
id: 01MAEF1EBQZZ9HSD4CSMKG1XQ3
title: "Die Overview im Cockpit zeigt offene Pull Requests: welcher auf die Person wartet und wo CI laeuft"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Die Person sieht in der Overview auf einen Blick, welche Pull Requests auf sie warten, wo CI laeuft und wo es rot ist, ohne dass der Teamlead es ihr meldet."
context: |-
  Offene Pull Requests stehen nirgends im Cockpit. Der Teamlead meldet sie von Hand, und jede solche Worker-Nachricht weckt ihn.
  In der Messung HN9YXE waren 36 von 487 Worker-Nachrichten 'PR ist offen, wartet auf Review oder Merge'.
  Entscheidung Alex 22.12.2026: der Teamlead bekommt nur, was ein Mensch noch tun oder beantworten muss. Pull Requests und CI zeigt das Cockpit in der Overview.
  Die Daten gibt es schon: 'jaira pr --all --json' nennt je Pull Request Nummer, Titel, Link, Tickets, CI, offene Threads, angefragte Reviews und unter 'unsettled', was fehlt.
  Die Overview (core/mod/builtin/jaira-cockpit/hooks/overview.ts, overview-pane.tsx) hat Abschnitte wie 'Owed after done'; dieser kommt dazu.
  Die Abfrage geht ins Netz: nicht bei jedem Takt, und die Overview darf nicht darauf warten.
  Startet nach W4KK5T, weil beide register.tsx aendern. Bis dahin gehen PR-Nachrichten weiter an den Teamlead.
definition-of-done: "Die Overview hat einen Abschnitt fuer offene Pull Requests, getrennt nach: wartet auf die Person, CI laeuft, CI rot oder offene Threads; je Zeile Nummer, Ticket und Titel; Test"
tags:
  - cockpit
blocked-by: []
related:
  - 01MAECYV6X7JPTVMR5TYW4KK5T
  - 01MAEEB7HA1E7XJGTN3MHN9YXE
commits: []
created-at: 2026-12-22T08:49:11Z
updated-at: 2026-12-22T18:17:21Z
updated-by: Sascha
claimed-by: NX2CFP-458086
claimed-at: 2026-12-22T17:54:23Z
outcome-what: "Overview hat oben den Abschnitt 'Pull requests' aus 'jaira pr --all': wartet auf eine Person, CI rot oder offene Threads, CI laeuft; je Zeile Nummer als Link, Tickets, Titel, Grund. Gelesen im Hintergrund beim Oeffnen und alle 5 min, solange offen. Der Filter haelt 'PR ist offen, wartet auf CI/Review/Merge' zurueck und sonst nichts dazu; jaira-role-pr meldet genau diese Form an die Elternsession. Ein zitierter task-notification-Block gilt nicht mehr als Rahmen (frame.ts, digest.ts, sorted)."
outcome-why: "Offene PRs standen nirgends im Cockpit; der Teamlead meldete sie von Hand, und jede solche Nachricht weckte ihn. Ein 'needs you:' um ein Zitat herum ging verloren."
outcome-resolves: "DoD 1-11 mit Test belegt. Geprueft: Gleichzeitigkeit (nie zwei Abfragen zugleich), Fehlerpfade (kein Netz, keine Forge, kein JSON, altes jaira), Eingaben (300 PRs, leere Felder, fremde Adresse), Rechte (Link nur http/https, kein Kommando). Offen: 12, eine Person sieht den Abschnitt im Terminal und klickt die Nummer."
review-summary: "core/mod/builtin/jaira-cockpit/hooks/triage.ts isOpenedPr: rund 60 Zeilen Wortlisten (Contains, Scan, Reviewer, Tests) lesen den freien Dreizeiler von jaira-role-pr und halten trotzdem nur 10 von 34. Stattdessen core/role/builtin/jaira-role-pr/SKILL.md: ist nur noch Review/Merge offen, meldet die Rolle genau eine Zeile '<ID>: PR opened - <link>. Waiting on: CI, review, merge.', alles Weitere als 'needs you:'; was drin ist, steht im Pull Request. Der Filter erkennt dann nur Kopf und Warten."
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Die Overview im Cockpit zeigt offene Pull Requests: welcher auf die Person wartet und wo CI laeuft

## Definition of Done

- [x] Die Overview hat einen Abschnitt fuer offene Pull Requests, getrennt nach: wartet auf die Person, CI laeuft, CI rot oder offene Threads; je Zeile Nummer, Ticket und Titel; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the overview' > 'the open pull requests stand first, by whose turn it is, each with its link, tickets and title'
- [x] Eine Zeile oeffnet den Pull Request im Browser oder zeigt den Link
  proof: core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx pulls: Link href={r.url}; derselbe Test prueft jede Adresse
- [x] Kein offener Pull Request, keine Forge oder kein Netz: der Abschnitt fehlt oder sagt es in einer Zeile, der Rest der Overview bleibt schnell; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'no pull requests to show, and the board all the same' (5 Faelle), 'a forge that does not answer holds up nothing, and is not asked twice at once'
- [x] Der Filter legt 'PR ist offen, wartet auf Review/Merge' nur noch ab; Frage, rotes CI oder eine weitere Bitte an den Menschen wecken den Teamlead weiter; Test (Entscheidung Alex 22.12.2026)
  proof: core/mod/builtin/jaira-cockpit/hooks/triage.ts isOpenedPr; tests/triage.test.ts 'the report of an opened pull request' (7 gehalten, 23 wecken); core/role/builtin/jaira-role-pr/SKILL.md 'Where your stops and your report go'
- [x] Kein Modellaufruf fuer diesen Abschnitt
  proof: core/mod/builtin/jaira-cockpit/hooks/register.tsx readPrs ruft nur 'jaira pr'; Test aus Punkt 1 prueft modelCalls 0
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/KG1XQ3.md
- [x] Zitiert eine Nachricht einen <task-notification>-Block, wird der ganze Text beurteilt und behalten, nicht nur das Zitat; ein 'needs you:' darum herum geht nicht verloren (register.tsx, sorted; Befund aus DWWQMQ); Test
  proof: core/mod/builtin/jaira-cockpit/hooks/register.tsx sorted, hooks/frame.ts body; core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'a message that quotes a frame'
- [x] Regel fuer den PR-Bericht: ein unnoetiger Weckruf ist besser als eine verlorene Bitte; gehalten nur, wenn jeder Satz erkannt ist; Test mit Zusatzsatz, Frage, rotem CI, 'needs you:' auf Englisch, Deutsch und Russisch
  proof: core/mod/builtin/jaira-cockpit/tests/triage.test.ts PR_ASKS (23 Faelle, EN/DE/RU)
- [x] Eingaben der PR-Liste: kein, viele, sehr langer Titel, Titel mit Zeilenumbruch, PR ohne Ticket, ohne CI, Entwurf, Adresse die kein http ist, kaputtes JSON, altes jaira ohne 'pr'; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts PRS (ohne Ticket, ohne CI, Entwurf, javascript-Adresse, Zeilenumbruch), 'many pull requests are all listed' (300, Titel 5000 Zeichen), NO_PRS (kein JSON, altes jaira)
- [x] Zwei Abfragen laufen nie gleichzeitig; eine haengende Abfrage haelt weder Overview noch die uebrigen Abschnitte auf; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'a forge that does not answer holds up nothing, and is not asked twice at once'
- [x] Klasse zum zitierten Block: ein Rahmen gilt nur dort, wo ihn die Engine setzt, nicht als Zitat im Text; auch in /cockpit report und in der Zeile im Workers-Tab; Test
  proof: core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'a message that quotes a frame' (5 Lagen, 2 Wege; Workers-Tab; eigener Bericht mit Zitat); hooks/digest.ts reportLine
- [ ] seen by a person: in Claude Code zeigt Overview den Abschnitt Pull requests lesbar, und ein Klick auf die Nummer oeffnet den Pull Request im Browser

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Rahmen in frame.ts, sorted und reportLine: Zitat eines task-notification-Blocks nicht als Rahmen lesen, mit Test
- [x] PR-Bericht in triage.ts Satz fuer Satz erkennen, mit Test; an alten Nachrichten messen
- [x] PR-Liste lesen und gruppieren (board.ts, overview.ts), rein, mit Test
- [x] Abschnitt zeichnen und im Hintergrund lesen (overview-pane.tsx, register.tsx, texts.ts, types), mit Test
- [x] README, Release-Note, shipped.sha256, alle Gates

## Progress
- **2026-12-22 10:55 · Sascha** — Reihenfolge 22.12.2026: startet nach DWWQMQ, weil beide den Filter im Cockpit aendern.
- **2026-12-22 17:54 · Sascha** — Teamlead 22.12.2026: gestartet auf Wunsch von Alex. feat/kg1xq3 setzt auf feat/dwwqmq (8cdfff60d) auf, dessen Commits gehoeren nicht hierher. Zu klaeren in pre-process: der ADR-Entwurf 0062 in PR #255 sagt, das Cockpit frage keine Pull Requests ab. Alex hat am 22.12.2026 ausdruecklich offene PRs und CI in der Overview gewuenscht; das gilt. Den Widerspruch am Ticket notieren, die ADR nicht aendern. Der DoD-Punkt zum zitierten task-notification-Block kommt aus DWWQMQ, weil dieselbe Datei geaendert wird. Keine Namen aus anderen Projekten. Hoechstens 4 schwere Prozesse gleichzeitig.
- **2026-12-22 17:54 · Sascha** — parent session: uds:/run/user/1000/cc-socks/9143.sock
- **2026-12-22 17:59 · Sascha** — ADR 0062 (PR #255, Entwurf) sagt: das Cockpit fragt keine Pull Requests ab. Widerspruch zu diesem Ticket. Es gilt die Entscheidung Alex 22.12.2026: offene PRs und CI in der Overview. Die ADR bleibt hier unveraendert; sie muss in PR #255 oder danach abgeloest werden. Unveraendert bleibt: das Cockpit weckt niemanden wegen eines Pull Requests.
- **2026-12-22 17:59 · Sascha** — decision: gelesen wird 'jaira pr --all --json' beim Druck auf Overview und danach alle 5 min, solange sie offen ist; nebenher, die Overview wartet nie darauf. Kein PR: kein Abschnitt. Fehler (kein gh, kein Netz): eine Zeile mit jairas Grund. Ein PR steht in genau einer Gruppe: rot, offene Threads oder Aenderungen verlangt > CI laeuft > wartet auf eine Person. Die Gruppe heisst 'Waiting for a person', weil jaira pr keinen Autor nennt; auf wen ein Review wartet, steht in der Zeile. Titel ist ein Link (OSC 8), kein Befehl, der einen Browser startet: geht auch in WSL und ueber SSH.
- **2026-12-22 17:59 · Sascha** — decision: der PR-Bericht hat eine feste Form (jaira-role-pr: Link / was drin ist / worauf er wartet). Gehalten wird er nur, wenn jeder Satz als Teil dieser Form erkannt ist; ein Satz mehr, und er gilt als unklar und weckt. Im Teil 'Contains' zaehlen Fehlerworte nicht (dort steht, was der PR behebt), rotes CI und Fragen schon. 'needs you:', eine Frage am Ticket und signoff gehen vor. Gemessen wird privat an den Daten aus HN9YXE und MB7WNH, nur Zahlen ans Ticket.
- **2026-12-22 18:02 · Sascha** — Messung PR-Regel (Daten HN9YXE + MB7WNH, 2121 Nachrichten; Woerter nur an der Trainingshaelfte angepasst): PR-Berichte, die niemand braucht, gehalten Training 8 statt 0 von 15, Pruefhaelfte 5 statt 2 von 19 (HN9YXE); MB7WNH unveraendert 0 von 25, andere Form. Zusaetzlich verpasst: 0 von 957. Bewusst weckend: 'wartet auf Entscheidung des Maintainers' (kann eine Frage sein). Den Rest liest Haiku, wo eingeschaltet.
- **2026-12-22 18:13 · Sascha** — Korrektur Messung: nach Verschaerfung (nach 'Contains' ist nur der erste Satz frei; die alte Ausnahme 'waiting: merge' ist weg, sie hielt auch Nachrichten mit einer weiteren Bitte) Training 7 von 15, Pruefhaelfte 3 von 19 PR-Berichte gehalten, insgesamt 65 statt 57 von 267 Zwischenstaenden (HN9YXE), MB7WNH unveraendert 120 von 886. Zusaetzlich verpasst 0. Grund fuer den Rest: Fehlerworte, 'Entscheidung des Maintainers', freie Zusatzsaetze.
- **2026-12-22 18:14 · Sascha** — critique: core/mod/builtin/jaira-cockpit/hooks/triage.ts isOpenedPr: rund 60 Zeilen Wortlisten (Contains, Scan, Reviewer, Tests) lesen den freien Dreizeiler von jaira-role-pr und halten trotzdem nur 10 von 34. Stattdessen core/role/builtin/jaira-role-pr/SKILL.md: ist nur noch Review/Merge offen, meldet die Rolle genau eine Zeile '<ID>: PR opened - <link>. Waiting on: CI, review, merge.', alles Weitere als 'needs you:'; was drin ist, steht im Pull Request. Der Filter erkennt dann nur Kopf und Warten.
- **2026-12-22 18:16 · Sascha** — Endgueltige Regel nach critique: der Filter kennt nur 'PR offen' + 'wartet auf CI/Review/Merge' (triage.ts isOpenedPr, rund 15 Zeilen); jaira-role-pr meldet kuenftig genau diese zwei Zeilen. Die Zahlen der beiden Messnotizen oben gelten damit nicht mehr: alte Dreizeiler wecken wie bisher (0 von 34 gehalten), neue Berichte werden gehalten, sobald 'jaira update --roles' lief. Verpasst weiterhin nichts zusaetzlich (0 von 957).
