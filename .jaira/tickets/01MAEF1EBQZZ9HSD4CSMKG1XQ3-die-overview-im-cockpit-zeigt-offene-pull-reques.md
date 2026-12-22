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
updated-at: 2026-12-22T18:31:27Z
updated-by: Sascha
claimed-by: NX2CFP-458086
claimed-at: 2026-12-22T17:54:23Z
outcome-what: "Overview hat oben den Abschnitt 'Pull requests' aus 'jaira pr --all': wartet auf eine Person, CI rot oder offene Threads, CI laeuft; je Zeile Nummer als Link, Tickets, Titel, Grund. Gelesen im Hintergrund beim Oeffnen und alle 5 min, solange offen. Der Filter haelt 'PR ist offen, wartet auf CI/Review/Merge' zurueck und sonst nichts dazu; jaira-role-pr meldet genau diese Form an die Elternsession. Ein zitierter task-notification-Block gilt nicht mehr als Rahmen (frame.ts, digest.ts, sorted)."
outcome-why: "Offene PRs standen nirgends im Cockpit; der Teamlead meldete sie von Hand, und jede solche Nachricht weckte ihn. Ein 'needs you:' um ein Zitat herum ging verloren."
outcome-resolves: "DoD 1-11 mit Test belegt. Geprueft: Gleichzeitigkeit (nie zwei Abfragen zugleich), Fehlerpfade (kein Netz, keine Forge, kein JSON, altes jaira), Eingaben (300 PRs, leere Felder, fremde Adresse), Rechte (Link nur http/https, kein Kommando). Offen: 12, eine Person sieht den Abschnitt im Terminal und klickt die Nummer."
review-summary: "none"
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: "optimize, Runde 2 (Fix seit be77add1f): nichts zu entfernen; der ueberfluessige Import von pullRequestsIn in triage.ts ging mit dem Fix"
test-verdict: "pass: Runde 2 bei 527b707ee: Cockpit-Suite 1036 Tests gruen, go test core/shipped core/mod core/release gruen, Typpruefung ohne neuen Fehler; die drei Funde und Nachbarn als Tests. Runde 1: ganze Go-Suite gruen, go vet 0; mit echtem 'jaira pr' 2 PRs richtig einsortiert, ohne Forge kein Abschnitt, ohne Netz oder gh eine Zeile mit Grund. Offen fuer die Person: 12 (Terminal, Klick)."
hunt-verdict: "fail: bughunt done at 527b707ee, 2 change (1 Blocker: jedes Wort mit sechs Buchstaben galt als Ticket), 1 pre-existing derselben Klasse, wird mitbehoben"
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
  proof: core/mod/builtin/jaira-cockpit/hooks/triage.ts isOpenedPr; core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'the report of an opened pull request' (7 gehalten, 39 wecken); core/role/builtin/jaira-role-pr/SKILL.md 'Where your stops and your report go'
- [x] Kein Modellaufruf fuer diesen Abschnitt
  proof: core/mod/builtin/jaira-cockpit/hooks/register.tsx readPrs ruft nur 'jaira pr'; Test aus Punkt 1 prueft modelCalls 0
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/KG1XQ3.md
- [x] Zitiert eine Nachricht einen <task-notification>-Block, wird der ganze Text beurteilt und behalten, nicht nur das Zitat; ein 'needs you:' darum herum geht nicht verloren (register.tsx, sorted; Befund aus DWWQMQ); Test
  proof: core/mod/builtin/jaira-cockpit/hooks/register.tsx sorted, hooks/frame.ts body; core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'a message that quotes a frame'
- [x] Regel fuer den PR-Bericht: ein unnoetiger Weckruf ist besser als eine verlorene Bitte; gehalten nur, wenn jeder Satz erkannt ist; Test mit Zusatzsatz, Frage, rotem CI, 'needs you:' auf Englisch, Deutsch und Russisch
  proof: core/mod/builtin/jaira-cockpit/tests/triage.test.ts PR_ASKS (39 Faelle, EN/DE/RU; Code-Zitat, zweite Adresse, Wort an der Stelle des Tickets)
- [x] Eingaben der PR-Liste: kein, viele, sehr langer Titel, Titel mit Zeilenumbruch, PR ohne Ticket, ohne CI, Entwurf, Adresse die kein http ist, kaputtes JSON, altes jaira ohne 'pr'; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts PRS (ohne Ticket, ohne CI, Entwurf, javascript-Adresse, Zeilenumbruch), 'many pull requests are all listed' (300, Titel 5000 Zeichen), NO_PRS (kein JSON, altes jaira)
- [x] Zwei Abfragen laufen nie gleichzeitig; eine haengende Abfrage haelt weder Overview noch die uebrigen Abschnitte auf; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'a forge that does not answer holds up nothing, and is not asked twice at once'
- [x] Klasse zum zitierten Block: ein Rahmen gilt nur dort, wo ihn die Engine setzt, nicht als Zitat im Text; auch in /cockpit report und in der Zeile im Workers-Tab; Test
  proof: core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'a message that quotes a frame' (8 Lagen, 2 Wege; Rahmen der Engine mit und ohne Artifact-Warnung; Workers-Tab; eigener Bericht mit Zitat)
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
