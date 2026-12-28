---
id: 01MAEF1EBQZZ9HSD4CSMKG1XQ3
title: "Die Overview im Cockpit zeigt offene Pull Requests: welcher auf die Person wartet und wo CI laeuft"
status: done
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
commits:
  - ff4f193a560c766e79ef12823e63ee8bfee66fad
  - d545c706e2e706cd99c68926b73df4384a21b82b
  - be77add1f440bc25c6519d8cb3c34811603312e8
  - 527b707ee88057c83a66afd30e63c86c7f255cdb
  - 324b5a1967f3850542587d5486c5af44978f5e48
  - b562ff776577c6e01cf13e0443f001262e7706ff
  - 799f4290aa516ca7a840699750dea639527a6204
created-at: 2026-12-22T08:49:11Z
updated-at: 2026-12-22T19:04:02Z
updated-by: Sascha
claimed-by: NX2CFP-1033898
claimed-at: 2026-12-22T18:45:09Z
outcome-what: "Overview hat oben den Abschnitt 'Pull requests' aus 'jaira pr --all': wartet auf eine Person, CI rot oder offene Threads, CI laeuft; je Zeile Nummer als Link, Tickets, Titel, Grund. Gelesen im Hintergrund beim Oeffnen und alle 5 min, solange offen. Der Filter haelt 'PR ist offen, wartet auf CI/Review/Merge' zurueck und sonst nichts dazu; jaira-role-pr meldet genau diese Form an die Elternsession. Ein zitierter task-notification-Block gilt nicht mehr als Rahmen (frame.ts, digest.ts, sorted)."
outcome-why: "Offene PRs standen nirgends im Cockpit; der Teamlead meldete sie von Hand, und jede solche Nachricht weckte ihn. Ein 'needs you:' um ein Zitat herum ging verloren."
outcome-resolves: "DoD 1-11 mit Test belegt. Geprueft: Gleichzeitigkeit (nie zwei Abfragen zugleich), Fehlerpfade (kein Netz, keine Forge, kein JSON, altes jaira), Eingaben (300 PRs, leere Felder, fremde Adresse), Rechte (Link nur http/https, kein Kommando). Offen: 12, eine Person sieht den Abschnitt im Terminal und klickt die Nummer."
review-summary: "Die Overview im Cockpit hat oben einen Abschnitt 'Pull requests'. Er liest 'jaira pr --all --json' beim Oeffnen und danach alle 5 Minuten, solange sie offen ist, nebenher und nie zweimal zugleich. Jeder offene PR steht in genau einer Gruppe: wartet auf eine Person, CI rot oder offene Threads, CI laeuft; die Nummer ist ein Link. Kein PR oder keine Forge: kein Abschnitt; ein Fehler: eine Zeile mit dem Grund. Der Filter legt eine Worker-Nachricht ueber einen PR nur noch ab, wenn sie genau 'PR opened - <url>' plus 'Waiting on: CI, review, merge' sagt; jede andere, die einen PR als solchen nennt, weckt oder geht an Haiku. jaira-role-pr meldet kuenftig in dieser Form. Zitierte Rahmen der Engine (task-notification, agent-message, cross-session-message) gelten nicht mehr als Rahmen, der Text darum herum bleibt erhalten."
round: 5
back-from: testing
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: triage.ts NAMES_PR kennt nicht jede Schreibweise ('PR12', '#12', '!12', 'мерж-реквест'); mit 'Waiting on: CI' wird so eine Nachricht weiter abgelegt, wie vor dem Ticket (Entscheidung vom 2026-12-22)
  note: limit: PR-Berichte werden erst abgelegt, wenn 'jaira update --roles' lief; die alte Dreizeilen-Form weckt weiter, die Release-Note sagt es
  note: limit: scheitert ein spaeteres Lesen, ersetzt die Fehlerzeile die Liste bis zum naechsten Lesen (5 Minuten oder Overview neu oeffnen)
  note: elsewhere: core/market/market_test.go:132 TestListPinsTheCatalogueToTheRunningTag lief unter Last einmal in das 30-s-Timeout, allein gruen; von diesem Diff nicht beruehrt (new ticket)
  note: elsewhere: ADR-Entwurf 0062 in PR #255 sagt, das Cockpit frage keine Pull Requests ab; das widerspricht jetzt dem Code (7YQ1JC)
test-verdict: "pass: Runde 4 bei b562ff776: Cockpit-Suite 1056 Tests gruen, core/shipped core/mod core/release gruen, go vet 0, shipped-history --check 0, Typpruefung ohne neuen Fehler; 359 echte Nachrichten, kein Rahmen bleibt stehen. Runde 1: ganze Go-Suite gruen; mit echtem 'jaira pr' 2 PRs richtig einsortiert, ohne Forge kein Abschnitt, ohne Netz oder gh eine Zeile mit Grund. Offen fuer die Person: 12 (Terminal, Klick)."
hunt-verdict: "pass: bughunt done at b562ff776, 1 change (limit, Notiz fuer die Person), 0 pre-existing"
question: ""
review-verdict: "accept: DoD 1-11 und 13 erfuellt, kein Blocker; 1056 Cockpit-Tests gruen, go vet sauber, go test ./... gruen bis auf ein Timeout in core/market, das allein gruen lief. DoD 12 ist offen und Sache der Person."
review-round: 5
review-check: |-
  1. In einem Terminal: cd /home/alex/projects/.worktrees/jaira-kg1xq3
  2. Starten: claude --plugin-dir /home/alex/projects/.worktrees/jaira-kg1xq3/core/mod/builtin/jaira-cockpit
  3. Im Band des Cockpits auf 'Overview' klicken. Die Overview geht sofort auf; im Tab Queue steht oben kurz 'Pull requests: reading …'.
  4. Einige Sekunden warten. Jetzt steht dort 'Pull requests (n)', darunter die Gruppen 'Waiting for a person', 'CI red or open threads', 'CI running'; leere Gruppen fehlen. Beim Review: #290 wartet, #255 rot, #289 CI laeuft.
  5. (DoD 12, seen by a person) Eine Zeile lesen: Nummer | Ticket oder 'no ticket' | Titel. Ist sie gut lesbar?
  6. (DoD 12, seen by a person) Auf die Nummer klicken, je nach Terminal mit Strg. Der Pull Request geht im Browser auf.
  7. Auf die Ueberschrift 'Pull requests' klicken: der Abschnitt klappt zu, der Rest bleibt.
  Den Filter kann man von Hand kaum ausloesen; ihn deckt core/mod/builtin/jaira-cockpit/tests/triage.test.ts ab ('the report of an opened pull request', 'a message that quotes a frame').
review-verdict-gaps: |-
  note: limit: triage.ts NAMES_PR kennt nicht jede Schreibweise ('PR12', '#12', '!12', 'мерж-реквест'); mit 'Waiting on: CI' wird so eine Nachricht weiter abgelegt, wie vor dem Ticket (Entscheidung vom 2026-12-22)
  note: limit: PR-Berichte werden erst abgelegt, wenn 'jaira update --roles' lief; die alte Dreizeilen-Form weckt weiter, die Release-Note sagt es
  note: limit: scheitert ein spaeteres Lesen, ersetzt die Fehlerzeile die Liste bis zum naechsten Lesen (5 Minuten oder Overview neu oeffnen)
  note: elsewhere: core/market/market_test.go:132 TestListPinsTheCatalogueToTheRunningTag lief unter Last einmal in das 30-s-Timeout, allein gruen; von diesem Diff nicht beruehrt (new ticket)
  note: elsewhere: ADR-Entwurf 0062 in PR #255 sagt, das Cockpit frage keine Pull Requests ab; das widerspricht jetzt dem Code (7YQ1JC)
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
  proof: core/mod/builtin/jaira-cockpit/hooks/triage.ts isOpenedPr; core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'the report of an opened pull request' (7 gehalten, 51 nicht); core/role/builtin/jaira-role-pr/SKILL.md 'Where your stops and your report go'
- [x] Kein Modellaufruf fuer diesen Abschnitt
  proof: core/mod/builtin/jaira-cockpit/hooks/register.tsx readPrs ruft nur 'jaira pr'; Test aus Punkt 1 prueft modelCalls 0
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/KG1XQ3.md
- [x] Zitiert eine Nachricht einen <task-notification>-Block, wird der ganze Text beurteilt und behalten, nicht nur das Zitat; ein 'needs you:' darum herum geht nicht verloren (register.tsx, sorted; Befund aus DWWQMQ); Test
  proof: core/mod/builtin/jaira-cockpit/hooks/register.tsx sorted, hooks/frame.ts body; core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'a message that quotes a frame'
- [x] Regel fuer den PR-Bericht: ein unnoetiger Weckruf ist besser als eine verlorene Bitte; gehalten nur, wenn jeder Satz erkannt ist; Test mit Zusatzsatz, Frage, rotem CI, 'needs you:' auf Englisch, Deutsch und Russisch
  proof: core/mod/builtin/jaira-cockpit/tests/triage.test.ts PR_ASKS (51 Faelle, EN/DE/RU; Code-Zitat, zweite Adresse, Wort an der Stelle des Tickets)
- [x] Eingaben der PR-Liste: kein, viele, sehr langer Titel, Titel mit Zeilenumbruch, PR ohne Ticket, ohne CI, Entwurf, Adresse die kein http ist, kaputtes JSON, altes jaira ohne 'pr'; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts PRS (ohne Ticket, ohne CI, Entwurf, javascript-Adresse, Zeilenumbruch), 'many pull requests are all listed' (300, Titel 5000 Zeichen), NO_PRS (kein JSON, altes jaira)
- [x] Zwei Abfragen laufen nie gleichzeitig; eine haengende Abfrage haelt weder Overview noch die uebrigen Abschnitte auf; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'a forge that does not answer holds up nothing, and is not asked twice at once'
- [x] Klasse zum zitierten Block: ein Rahmen gilt nur dort, wo ihn die Engine setzt, nicht als Zitat im Text; auch in /cockpit report und in der Zeile im Workers-Tab; Test
  proof: core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'a message that quotes a frame' (8 Lagen, 2 Wege; Rahmen der Engine mit und ohne Artifact-Warnung; Workers-Tab; eigener Bericht mit Zitat)
- [x] seen by a person: in Claude Code zeigt Overview den Abschnitt Pull requests lesbar, und ein Klick auf die Nummer oeffnet den Pull Request im Browser
  proof: seen by Sascha in the cockpit
- [x] Eine Nachricht, die einen Pull Request nennt und nicht genau die Zwei-Zeilen-Form hat, wird nie als Zwischenstand abgelegt, auch nicht ueber die allgemeine Regel; Test mit 'Rotate the token' vor und nach 'Waiting on: CI' (decision teamlead 2026-12-22)
  proof: core/mod/builtin/jaira-cockpit/hooks/triage.ts NAMES_PR in kindOf; core/mod/builtin/jaira-cockpit/tests/triage.test.ts PR_ASKS 'Rotate the token, before/after the wait for CI'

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
- **2026-12-22 18:18 · Sascha** — waiting: bug hunt agent und eigener Testlauf since 19:18
- **2026-12-22 18:22 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/triage.ts:114-115 (kindOf -> isOpenedPr) - class: isOpenedPr judges a text from which code spans, addresses and a leading six-character capital word (HANDLE, line 101) were already removed, so an ask made of one of those is never seen and the PR report is held; example: 'K7P2QX: PR opened - <url>' + 'Waiting on: review, merge' + a last line in backticks 'needs you: rotate the token' -> interim, held; same for 'Waiting on: review, merge https://github.com/acme/app/pull/11' (another pull request to merge) and a last line 'REVOKE'. The version before the ticket held these too, but the rule on this path is this ticket's (d545c706e). ran: node on a copy of triage.ts; claude plugin test on a copy, through session.receive and prompt.submit (code span and second address: held on both)
- **2026-12-22 18:22 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/frame.ts:11,54 (body), also peerText frame.ts:19,28 - class: a quoted frame at the very front of a message is taken for the engine's own, and what stands after its closing tag is dropped; <task-notification> is anchored at its end, <agent-message> and <cross-session-message> are not; example: a message whose text is '<agent-message from="a1">K7P2QX testing done. Waiting: bug hunt agent.</agent-message>' and on the next line 'needs you: start the server for K7P2QX' -> body() gives only the quote, kindOf says interim, the message is held; /cockpit report prints body() too, so the ask is not shown there either. The version before the ticket did the same, but line 11 was rewritten by this ticket (ff4f193a5). ran: claude plugin test on a copy, session.receive and prompt.submit (held on both); cross-session-message at the front: node on frame.ts
- **2026-12-22 18:22 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/triage.ts:99 (PR_NEEDS) - class: filler words count as a full wait by themselves, so a wait that names no check, review or merge is recognised; example: 'K7P2QX: PR opened - <url>' + 'Waiting on: maintainer' (or 'Waiting on: the') -> interim, held; before the ticket 'Waiting on: maintainer' was unclear and woke. No blocker: the pull request itself stands in the Overview. ran: node on copies of triage.ts, new against 8cdfff60d; 'the' by reading
- **2026-12-22 18:22 · Sascha** — hunt report: 3 findings, all change, 2 of them blockers, notes on KG1XQ3 | read whole: frame.ts, triage.ts, digest.ts, filter.ts, overview.ts, overview-pane.tsx, KG1XQ3.md; internal/cli/pr.go and core/pr/pr.go as what the section relies on; NOT whole: register.tsx (filter, pull request, overview, timer and pane parts), board.ts (pull request and parsing parts); as a diff only: texts.ts, types/index.d.ts, both test files, README.md, jaira-role-pr/SKILL.md; shipped.sha256 not read | not checked: whether the engine ever puts two <task-notification> blocks into one delivery (NOTIFICATION in filter.ts is now greedy and would treat them as one report); a click on the link in a real terminal; the full plugin suite did not finish in 110 s, only triage.test.ts ran. The hunter saw the whole ticket once before reading the role, so this hunt was not blind to its story
- **2026-12-22 18:22 · Sascha** — bughunt: done at be77add1f - 3 findings (3 change, 0 pre-existing) in 16 files, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/digest.ts core/mod/builtin/jaira-cockpit/hooks/filter.ts core/mod/builtin/jaira-cockpit/hooks/frame.ts core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/overview.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/triage.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/triage.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/KG1XQ3.md core/role/builtin/jaira-role-pr/SKILL.md core/shipped/shipped.sha256
- **2026-12-22 18:25 · Sascha** — Fix nach Hunt 1, als Klasse: isOpenedPr liest den rohen Text, nicht den von Code und Adressen befreiten; ein Warten muss CI, Review oder Merge nennen. Ein Rahmen gilt nur, wenn hinter ihm nichts oder die eigene Notiz der Engine steht; Worte einer anderen Session werden nicht noch einmal ausgepackt. Selbst gefunden an 45 echten Zeilen: vor '[Subagent hand-back]' steht in 8 eine Artifact-Warnung der Engine, die der erste Anker nicht kannte.
- **2026-12-22 18:26 · Sascha** — waiting: bug hunt agent (Runde 2) since 19:26
- **2026-12-22 18:28 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/triage.ts:97 (PR_OPENED, used in kindOf:117) - class: the optional ticket handle at the front is [0-9A-Z]{6} under the i flag, so any six-letter Latin word in any case passes for a handle, and an ask or warning made of that word is held; example: 'Please: PR #12 opened - <url>' + 'Waiting on: review, merge' -> interim, held; at 8cdfff60d it was needed and woke. Same for Review, Accept, Reject, Revert, Revoke, Urgent in front of 'PR' (those were held before the ticket too, but the definition of done now asks that every part is recognised). The ticket comes from the peer's from-name, so sorted() does reach kindOf. ran: node on copies of frame.ts, digest.ts, triage.ts (peerText, ticketOf, kindOf), new against 8cdfff60d
- **2026-12-22 18:28 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/frame.ts:13,30,56 (ENGINE_NOTE) - class: a kept report whose tail was cut by clipReport (12,000 characters) inside the engine's note: the closing tag is there, the note is not whole, so the frame is no longer taken off; example: a cross-session message of 12,032 characters, cut in its note -> body() returns the text with <cross-session-message ...> around it, in /cockpit report and the pane; at 8cdfff60d the frame came off. No blocker: display only, no word lost, the message is judged before it is cut. Cut before the closing tag, the frame stayed before the ticket too. ran: node on copies, clipReport then body(), new against 8cdfff60d
- **2026-12-22 18:28 · Sascha** — bughunt: pre-existing: core/mod/builtin/jaira-cockpit/hooks/frame.ts:32-33 (peerText) - class: the last <artifact-content-authored-by-others/> in another session's message is always taken for the engine's own, also where the sender only quotes the tag and the engine added none; everything after it is dropped before the message is judged; example: 'K7P2QX testing done. Waiting: bug hunt agent. Quoted tag: <artifact-content-authored-by-others/>' + next line 'needs you: rotate the token' -> interim, held, and /cockpit report does not show the ask. It is a neighbour of the quoted-frame class in the definition of done. blame: 5cd99d8ab (W4KK5T, before the ticket); 8cdfff60d gives the same text. ran: node on copies of frame.ts and triage.ts
- **2026-12-22 18:28 · Sascha** — hunt report: 3 findings, 2 change (1 blocker), 1 pre-existing, notes on KG1XQ3 | follow-up: read as a diff since be77add1f with the code around it: digest.ts, frame.ts, register.tsx (sorted, the receive and submit hooks), triage.ts, triage.test.ts; the other files did not change in code since, no new file | not checked: the plugin suite was not run; findings ran on copies through node, not through the hooks; whether the engine escapes a quoted artifact tag. Frame removal compared old against new on 301 real messages of this machine: no frame left on. The hunter printed the whole ticket before reading the role, so this hunt was not blind to its story
- **2026-12-22 18:28 · Sascha** — bughunt: done at 527b707ee - 3 findings (2 change, 1 pre-existing) in 16 files, follow-up hunt since be77add1f; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/digest.ts core/mod/builtin/jaira-cockpit/hooks/filter.ts core/mod/builtin/jaira-cockpit/hooks/frame.ts core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/overview.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/triage.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/triage.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/KG1XQ3.md core/role/builtin/jaira-role-pr/SKILL.md core/shipped/shipped.sha256
- **2026-12-22 18:31 · Sascha** — waiting: bug hunt agent (Runde 3) since 19:31
- **2026-12-22 18:34 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/triage.ts:120 (kindOf, falls through to 122-134) - class: a pull request report that isOpenedPr rejects because it holds a word more is not thereby unclear: the general interim rule judges it next, and where the only wait named is CI it holds the message, whatever the extra sentence, code span, second address or word in front says; example: "K7P2QX: PR opened - <url>" + "Rotate the token" + "Waiting on: CI" -> interim, held; same with the sentence after the wait, with it in backticks, with a second pull request address, and for "REVOKE: PR #12 opened - <url>" + "Waiting on: CI". With "CI, review, merge" or "review, merge" the same texts are unclear and wake. Mark was unclear: 8cdfff60d held these too, but line 120 and the wait rule in line 133 are from this ticket, and the comment above isOpenedPr promises that a word more is judged as a possible ask. ran: node on copies of hooks/*.ts, kindOf at 8cdfff60d, 527b707ee and HEAD
- **2026-12-22 18:34 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/frame.ts:23,32 (PEER_NOTE in peerText) - class: quadratic search over a run of blank lines in another session's message (\n\s* is tried again from every line break); example: a message with 40,000 line breaks in a row takes about 2 s in peerText, 20,000 about 0.7 s, 0 ms at 527b707ee, and sorted() calls peerText more than once. No blocker: no word lost, and no real message seen has such a run. ran: node on copies, timed
- **2026-12-22 18:34 · Sascha** — hunt report: 2 findings, both change, 1 of them a blocker, notes on KG1XQ3 | follow-up: read as a diff since 527b707ee with the code around it: frame.ts, triage.ts, triage.test.ts, shipped.sha256; sorted in register.tsx as the caller; the other files did not change since, no new file | not checked: the plugin suite was not run, and the findings ran on copies through node, not through the hooks; what length the engine allows a message. Frame removal gave the same text as 527b707ee on 233 real messages of this machine, 126 of them with the artifact tag, none left in a frame. The hunter printed the whole ticket before reading the role, so this hunt was not blind to its story
- **2026-12-22 18:34 · Sascha** — bughunt: done at 324b5a196 - 2 findings (2 change, 0 pre-existing) in 16 files, follow-up hunt since 527b707ee; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/digest.ts core/mod/builtin/jaira-cockpit/hooks/filter.ts core/mod/builtin/jaira-cockpit/hooks/frame.ts core/mod/builtin/jaira-cockpit/hooks/overview-pane.tsx core/mod/builtin/jaira-cockpit/hooks/overview.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/triage.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/triage.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/KG1XQ3.md core/role/builtin/jaira-role-pr/SKILL.md core/shipped/shipped.sha256
- **2026-12-22 18:35 · Sascha** — Testing Runde 3, Entscheidung beim Teamlead. Fund (Blocker, triage.ts:120 kindOf): 'PR opened - <url>' + 'Rotate the token' + 'Waiting on: CI' wird zurueckgehalten: isOpenedPr lehnt ab, danach greift die allgemeine Interim-Regel. Der Stand vor dem Ticket (8cdfff60d) hielt es auch zurueck. Zweiter Fund, kein Blocker (frame.ts PEER_NOTE): 40.000 Leerzeilen in einer Nachricht kosten etwa 2 s. Einschaetzung: DoD stimmt; die Schleife findet jede Runde einen Nachbarn derselben Regel, also kleinere Regel statt weiterer Ausnahme.
1. (empfohlen) Eine Nachricht, die einen PR nennt und nicht genau die Zwei-Zeilen-Form hat, gilt nie als interim; dazu PEER_NOTE linear. Noch eine Runde, Hunt nur ueber das Delta. Preis: mehr solche Meldungen wecken oder gehen an Haiku, Zahl noch nicht gemessen.
2. Als bekannte Grenze annehmen, weiter in review: war vorher schon so, aber eine Bitte kann haengen bleiben.
3. Die PR-Regel aus dem Filter nehmen: jede PR-Meldung weckt wie andere; die Overview bleibt, DoD 4 entfaellt.
- **2026-12-22 18:35 · Sascha** — waiting: Entscheidung des Teamleads (parent session) since 19:35
- **2026-12-22 18:35 · Sascha** — decision (teamlead 2026-12-22): Variante 1. Eine Nachricht, die einen Pull Request nennt und nicht genau die Zwei-Zeilen-Form hat, gilt nie als Zwischenstand; sie ist unklar und geht an Haiku oder weckt. Grund: drei Runden fanden jedes Mal den Nachbarn derselben Regel, also wird die Regel kleiner statt um eine Ausnahme laenger. Alex' Vorgabe (DoD 4) bleibt erfuellt. Danach ist Schluss mit Wortregeln: ein weiterer Fund ist nur dann ein Blocker, wenn die genaue Zwei-Zeilen-Form selbst eine Bitte verschluckt; alles andere wird als limit notiert.
- **2026-12-22 18:38 · Sascha** — Gemessen nach Variante 1 (privat an HN9YXE und MB7WNH, nur Zahlen). HN9YXE: 149 von 487 Nachrichten nennen einen PR; davon needed 118, unklar 31 (vorher 28), abgelegt 0 (vorher 3). MB7WNH: 177 von 1637; needed 109, unklar 68 (vorher 66), abgelegt 0 (vorher 2). Also 5 Nachrichten mehr als vor dem Ticket gehen an Haiku oder wecken. Ablegbare insgesamt gehalten: 54 von 267 (vorher 57) und 118 von 886 (vorher 120); neu verpasst 0. Der langsame Regex in frame.ts ist durch lastIndexOf ersetzt, 100.000 Zeilenumbrueche im Rahmen sind als Zeittest dabei.
- **2026-12-22 18:39 · Sascha** — waiting: bug hunt agent (Runde 4, nur Diff) since 19:39
- **2026-12-22 18:44 · Sascha** — testing: note: limit: NAMES_PR (triage.ts:96) erkennt nicht jede Schreibweise eines Pull Requests; Beispiel 'PR12 opened, rotate the token.' + 'Waiting on: CI' wird weiter abgelegt, ebenso 'pull<Zeilenumbruch>request', '!12', '#12', 'мерж-реквест'. War vor dem Ticket auch so; die genaue Zwei-Zeilen-Form ist nicht betroffen, daher nach der Entscheidung vom 2026-12-22 kein Blocker.
- **2026-12-22 18:44 · Sascha** — bughunt: done at b562ff776 - 1 finding (1 change, 0 pre-existing), as limit in the note above; hunter saw only the diff since 324b5a196 and not the ticket, its report was entered by the worker; files: core/mod/builtin/jaira-cockpit/hooks/triage.ts core/mod/builtin/jaira-cockpit/hooks/frame.ts core/mod/builtin/jaira-cockpit/tests/triage.test.ts
- **2026-12-22 18:44 · Sascha** — waiting: review agent since 19:44
- **2026-12-22 18:50 · Sascha** — review: done at b562ff776
- **2026-12-22 18:51 · Sascha** — report: Overview zeigt die offenen Pull Requests nach dem, der am Zug ist; der Filter legt nur den Zwei-Zeilen-Bericht ueber einen PR ab; zitierte Rahmen der Engine gelten nicht mehr als Rahmen | signoff, context 152k of 1000k, cache warm 60 min | offen: 12 (Person liest den Abschnitt im Terminal und klickt die Nummer); 3 limits und 2 elsewhere in review-gaps; Branch sitzt auf feat/dwwqmq, das noch nicht in master ist
- **2026-12-22 18:57 · Sascha** — Accepted from signoff: angenommen:
- note: limit: triage.ts NAMES_PR kennt nicht jede Schreibweise ('PR12', '#12', '!12', 'мерж-реквест'); mit 'Waiting on: CI' wird so eine Nachricht weiter abgelegt, wie vor dem Ticket (Entscheidung vom 2026-12-22)
- note: limit: PR-Berichte werden erst abgelegt, wenn 'jaira update --roles' lief; die alte Dreizeilen-Form weckt weiter, die Release-Note sagt es
- note: limit: scheitert ein spaeteres Lesen, ersetzt die Fehlerzeile die Liste bis zum naechsten Lesen (5 Minuten oder Overview neu oeffnen)
- note: elsewhere: core/market/market_test.go:132 TestListPinsTheCatalogueToTheRunningTag lief unter Last einmal in das 30-s-Timeout, allein gruen; von diesem Diff nicht beruehrt (new ticket)
- note: elsewhere: ADR-Entwurf 0062 in PR #255 sagt, das Cockpit frage keine Pull Requests ab; das widerspricht jetzt dem Code (7YQ1JC)
- **2026-12-22 18:58 · Sascha** — cockpit: accepted by the person, signoff -> done
