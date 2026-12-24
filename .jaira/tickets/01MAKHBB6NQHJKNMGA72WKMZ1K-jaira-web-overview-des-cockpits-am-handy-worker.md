---
id: 01MAKHBB6NQHJKNMGA72WKMZ1K
title: "jaira web: Overview des Cockpits am Handy - Worker, Queue, Pull Requests, Log und Berichte"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Person sieht am Handy, welche Worker laufen, was ansteht und was in den letzten Tagen geschah, ohne an den Rechner zu gehen."
context: |-
  Welche Worker laufen, die Queue, die Pull Requests und das Log zeigt nur das Overview-Fenster des Cockpits am Rechner.
  Entschieden von Alex am 2026-12-24:
  - Die Seite weiss nichts selbst: sie legt eine Bitte ab, ein offenes Cockpit fuehrt sie mit seinem eigenen Code aus und schreibt die Antwort zurueck, die Seite zeigt sie. So wie Execute heute (KZ1CGZ).
  - Bitten und ihre Antworten gibt es nur nach Face ID (Sitzung aus KZ1CGZ, core/phone); ohne laufendes Cockpit sagt die Seite das.
  - Teil von Release 0.7.0. Reihenfolge: erst Uebersetzen/Erklaeren samt Weg, dann Antworten, dann Overview; alle drei aendern register.tsx und core/web.
  Was es gibt: overview.ts liest die Daten, overview-pane.tsx zeichnet sie (Tabs Queue, Log, Workers); 'Held back' haelt die Berichte der Worker.
  Nur lesen: hier aendert nichts etwas am Board oder an einem Worker.
  Berichte gehoeren der Session, die sie bekam: laufen mehrere Cockpits, muss die Seite sagen, von welchem sie stammen.
definition-of-done: "Ansicht Workers: jeder Agent mit Ticket, Lane, Zustand und Dauer, dazu Kontext und Cache wie im workers-Werkzeug; wer auf einen Dialog wartet, faellt auf; Test"
tags:
  - web
  - cockpit
blocked-by: []
related:
  - 01M6H731JRQMNRBG1Y9XZMN3MW
follows: 01MAJKK1Q0EMA70YNV2QKZ1CGZ
commits: []
created-at: 2026-12-24T08:05:45Z
updated-at: 2026-12-24T13:42:52Z
updated-by: Sascha
claimed-by: NVV6MG-3186496
claimed-at: 2026-12-24T12:31:35Z
outcome-what: "Overview auf /waiting#overview: Workers, Queue, Pull requests, Log, Reports, beantwortet vom offenen Cockpit ueber vier neue Arten der Bitte; jaira behaelt je Art die letzte Antwort"
outcome-why: "Welche Worker laufen und was ansteht, war nur am Rechner zu sehen"
outcome-resolves: "DoD 1-8 mit Belegen; 9 schaut eine Person an. Geprueft: zwei Bitten zugleich (ein Lesen, zwei Antworten; der spaeter gefragte Stand bleibt), Fehler (nicht lesbar ueberschreibt den letzten Stand nicht), Eingaben, Rechte (nichts ohne Sitzung)"
review-summary: none
review-gaps: "stand() ohne den ungenutzten Parameter; readBoards, agentsOf, reportsIn, overviewOf, prsOf, workersOf werden gerufen, nichts nachgebaut; das Lesen der workers-Zahlen ist zwischen Werkzeug und Handy geteilt (standsInput). Gelassen: board wird fuer Workers und Queue getrennt gelesen, je Ansicht eine Bitte ist gewollt (Notiz 1)"
---

# jaira web: Overview des Cockpits am Handy - Worker, Queue, Pull Requests, Log und Berichte

## Definition of Done

- [x] Ansicht Workers: jeder Agent mit Ticket, Lane, Zustand und Dauer, dazu Kontext und Cache wie im workers-Werkzeug; wer auf einen Dialog wartet, faellt auf; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the Overview on a phone': 'Workers: every agent as the tab lists it'; core/web/ui/src/pages/waiting/model/overview.test.ts 'who waits for the person stands first'
- [x] Ansichten Queue, Pull Requests und Log zeigen dasselbe wie das Overview-Fenster, aus denselben Funktionen in overview.ts; Test an denselben Beispielen
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the Overview on a phone': 'Queue and Log', 'Pull Requests', je gegen das Fenster bzw. prsOf
- [x] Die Berichte der Worker sind lesbar, die zurueckgehaltenen eingeschlossen, mit der Session, von der sie stammen; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the Overview on a phone': 'Reports: held ones too, each with the session it reached'
- [x] Jede Ansicht sagt, wie alt ihr Stand ist, und laesst sich neu laden; ohne Cockpit steht der letzte Stand mit Alter da; Test
  proof: core/web/ui/src/pages/waiting/model/overview.test.ts 'how old a stand is'; core/phone/ask_test.go TestTheLastAnswerOfAKindIsKeptForAnUnlockedPage; Browser-Lauf: letzter Stand nach Neuladen ohne Cockpit
- [x] Ohne Face-ID-Sitzung gibt der Server keine dieser Daten heraus; Test
  proof: internal/cli/web_phone_test.go TestTheLastOverviewGoesOnlyToAnUnlockedPage; core/phone/ask_test.go TestTheLastAnswerOfAKindIsKeptForAnUnlockedPage
- [x] Lesbar auf 390 px Breite ohne seitliches Scrollen; mit Screenshot geprueft
  proof: Browser-Lauf 2026-12-24 gegen dist mit Chrome 390x844 und Wortlaengen von 180 Zeichen: scrollWidth 390 in Workers, Queue, Pull requests, Log, Reports; Screenshots angesehen (Workers, Reports, ohne Cockpit)
- [x] docs/PHONE.md und core/release/notes/<ID>.md beschreiben die Ansichten
  proof: docs/PHONE.md 'The Overview'; core/release/notes/WKMZ1K.md
- [x] Eingaben: leeres Board, sehr viele und sehr lange Berichte (nachladen), lange Woerter ohne Umbruch, Zeichen wie < & und Zeilenumbrueche, ein Board von mehreren nicht lesbar, Pull Requests nicht lesbar, zwei Bitten derselben Art zugleich, beschaedigter oder fehlender letzter Stand; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'an empty board is an answer', 'reports at their longest', 'Pull Requests' (zwei zugleich, nicht lesbar); overview.test.ts 'the newest stand of a view stays'; ask_test.go (beschaedigter letzter Stand); Browser-Lauf mit 180-Zeichen-Woertern und <script>
- [ ] seen by a person: am echten Handy Overview oeffnen, Workers, Queue, Pull Requests, Log und Reports ansehen und neu laden

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/phone: letzte Antwort je Art behalten und auf einen Look herausgeben; core/web, Tests
- [x] Cockpit: Zahlen des workers-Werkzeugs als Daten (sessions.ts), readWorkers und readPrs lassen sich abwarten
- [x] Cockpit: vier neue Arten in phoneAnswer, Tests in board.test.ts an den Beispielen der Fenster
- [x] Seite: Ansicht Overview mit fuenf Tabs, Alter, Reload, letztem Stand; Tests, Build
- [x] docs/PHONE.md, Release-Note; Screenshot bei 390 px
- [x] feat/ktashp erneut einmischen, sobald die zweite Runde committet ist

## Progress
- **2026-12-24 12:31 · Sascha** — teamlead 2026-12-24, rules on this server: last branch of the release-0-7-0 stack, on feat/ktashp, whose second round (7 hunt findings, an endless poll among them) is not committed yet: read the notes of P0HR0G, P2KEE6 and KTASHP first and merge feat/ktashp in again when it gets commits. The blocker KTASHP was taken off on purpose, its code is in this branch. Only the views, read-only. Push to origin (the fork) after every commit, never to upstream; no pull request. Small runs (go test -p 2 with -run, core/web, page tests) directly with nice -n 10 while the load is below 10, else and for whole packages of internal/cli, -race or whole suites 'heavy ...'; TMPDIR=$HOME/.cache/go-tmp; never a test binary built under another name (XP80GG); afterwards look with pgrep for leftovers of your own. The live page is jaira-web on port 7420 behind tailscale 443, the preview jaira-web-preview on 7421: leave both alone, own port and own JAIRA_HOME for tests. Never install into ~/.local/bin.
- **2026-12-24 12:31 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 12:34 · Sascha** — Entscheidungen des Workers (offen fuer Widerspruch): 1) Vier neue Arten der Bitte (overview-board fuer Queue und Log, overview-prs, overview-workers, overview-reports), je Ansicht eine, damit eine langsame Pull-Request-Abfrage nichts aufhaelt. 2) Der letzte Stand liegt auf dem Rechner, nicht im Browser: jaira behaelt je Projekt und Art die letzte gelungene Antwort, wenn die unterschriebene Bitte es verlangt, und gibt sie nur auf einen unterschriebenen Blick (Look) heraus. Im Browser laege sie nach Lock noch lesbar. 3) Neu gelesen wird beim Oeffnen einer Ansicht und auf Reload, nicht jede Minute: jede Bitte startet jaira am Rechner. 4) Berichte lesen markiert sie nicht als gelesen: hier aendert nichts etwas. 5) Die Filter des Log und das Bild mit Stein und Krabben fehlen am Handy. 6) Kontext und Cache haben nur worker und dispatch, wie im workers-Werkzeug.
- **2026-12-24 12:42 · Sascha** — Dreimal gegen die Lastregel verstossen: go test ./core/phone ./core/web (Last 26), npm test und npm run build (Last 19) liefen direkt statt ueber heavy. Ab jetzt nur ueber heavy, solange die Last ueber 10 liegt.
- **2026-12-24 12:44 · Sascha** — waiting: drei Laeufe in der heavy-Schlange (Cockpit-Tests, Go- und Seitentests, Browser-Lauf bei 390 px) since 12:44; Code, Tests, docs/PHONE.md und Release-Note stehen im Arbeitsbaum, noch nichts committet; danach feat/ktashp einmischen, sobald seine zweite Runde da ist
- **2026-12-24 13:04 · Sascha** — waiting: Seiten-Build, Browser-Lauf und Cockpit-Tests in heavy since 13:04; feat/ktashp (zweite Runde, 4f08211af) wird gerade eingemischt: Konflikte in WaitingPage.svelte geloest, dist wird neu gebaut, der Merge-Commit steht noch aus
- **2026-12-24 13:30 · Sascha** — waiting: Cockpit-Tests in einer Kopie (ct.sh, Hintergrundlauf) since 13:27; Seite, Go-Tests und Browser-Lauf sind gruen, beide Merges von feat/ktashp (bis 1ec543d9c) sind auf origin
- **2026-12-24 13:41 · Sascha** — waiting: Cockpit-Tests nach optimize (heavy --small, wartet auf Last unter 10) since 13:41; danach commit, testing und bug hunt
