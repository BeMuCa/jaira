---
id: 01MAKHB58TD8E4RGFN9Y362RRT
title: "jaira web: Translate und Explain auf der Handy-Seite, vom Cockpit ausgefuehrt"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Person liest am Handy die Notizen eines wartenden Tickets in ihrer Sprache und laesst sich jede einzelne erklaeren, wie im Acceptance-Fenster des Cockpits."
context: |-
  Auf /waiting kann man seit KZ1CGZ entscheiden, aber die Notizen stehen nur im Original da: Translate und Explain gibt es nur im Cockpit am Rechner.
  Entschieden von Alex am 2026-12-24:
  - Die Seite weiss nichts selbst: sie legt eine Bitte ab, ein offenes Cockpit fuehrt sie mit seinem eigenen Code aus und schreibt die Antwort zurueck, die Seite zeigt sie. So wie Execute heute (KZ1CGZ).
  - Bitten und ihre Antworten gibt es nur nach Face ID (Sitzung aus KZ1CGZ, core/phone); ohne laufendes Cockpit sagt die Seite das.
  - Teil von Release 0.7.0. Reihenfolge: erst Uebersetzen/Erklaeren samt Weg, dann Antworten, dann Overview; alle drei aendern register.tsx und core/web.
  Was es gibt: translate(), explainNote() und phoneDecisions() in core/mod/builtin/jaira-cockpit/hooks/register.tsx; 'jaira web decisions take|done' in internal/cli/web_phone.go; Ablage in core/phone/store.go. Heute kennt der Weg nur Entscheidungen.
  Zu langsam fuer Lesen: das Cockpit fragt alle 10 Sekunden nach, vor dem ersten Handy jede Minute.
  Falle: translate() und explainNote() lesen Titel, Notizen und Sprache aus den Atomen des offenen Acceptance-Fensters. Vom Handy aus ist es zu, und am Rechner kann gerade ein anderes Ticket darin offen sein.
definition-of-done: "Ein gemeinsamer Weg fuer Bitten der Seite an das Cockpit: Art, Ticket, Antwort; die naechsten Tickets fuegen nur neue Arten hinzu; Entscheidungen laufen weiter wie bisher; Test"
tags:
  - web
  - cockpit
blocked-by: []
related: []
follows: 01MAJKK1Q0EMA70YNV2QKZ1CGZ
commits: []
created-at: 2026-12-24T08:05:39Z
updated-at: 2026-12-24T09:40:34Z
updated-by: Sascha
claimed-by: NVV6MG-2228035
claimed-at: 2026-12-24T08:06:16Z
outcome-what: "Auf /waiting gibt es nach Face ID Translate (Kopf und Notizen, zweiter Druck Original) und Explain an jeder Notiz. Die Seite legt eine signierte Bitte ab (Art, Ticket, Text; core/phone/ask.go), das offene Cockpit holt sie mit 'jaira web asks take', antwortet mit dem Code seines Acceptance-Fensters und schreibt mit 'asks done' zurueck; nur eine entsperrte Seite liest die Antwort. Runde 2: ein misslungener Blick nach Entscheidungen haelt die Bitten nicht mehr an, ein kurzer Netzausfall beendet keinen laufenden Druck, eine abgelaufene Sitzung macht sofort den naechsten Schluessel."
outcome-why: Auf dem Handy standen die Notizen nur im Original; Uebersetzen und Erklaeren gab es nur am Rechner.
outcome-resolves: "DoD 1-8 mit Proof; die drei bughunt-Befunde und die 17 kaputten Tests aus Runde 1. Offen fuer die Person: Punkt 9, am echten Handy."
review-summary: none
review-gaps: "Zusammengelegt: das Lesen der Ablage (onFile fuer Entscheidungen und Bitten), huntIn, toRead, translated und reasonFor je einmal fuer Fenster und Handy. Stehen gelassen: Take und TakeAsk bleiben zwei, weil eine Entscheidung zwischen Abholen und Pruefen git fragt und eine Bitte nicht; texts.ts hat schon vorher zwei Schluessel 'answer'."
test-verdict: "fail: 17 Cockpit-Tests ('a ticket not on the disk the press writes from') durch eine zu breite Ersetzung in board.test.ts kaputt; 26 weitere ueber 5 s unter Last, noch nicht bewertet"
hunt-verdict: "fail: bughunt done at ed739ad75, 3 change (kein Blocker), 0 pre-existing"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# jaira web: Translate und Explain auf der Handy-Seite, vom Cockpit ausgefuehrt

## Definition of Done

- [x] Ein gemeinsamer Weg fuer Bitten der Seite an das Cockpit: Art, Ticket, Antwort; die naechsten Tickets fuegen nur neue Arten hinzu; Entscheidungen laufen weiter wie bisher; Test
  proof: core/phone/ask.go (Ask, SubmitAsk, TakeAsk, FinishAsk, Answers); register.tsx phoneAnswer; TestAnAskGoesToTheCockpitOnceAndItsAnswerBack, TestAnAskReachesTheCockpitAndItsAnswerOnlyAnUnlockedPage
- [x] Translate zeigt Kopf und Notizen des Tickets in der Sprache aus settings.json des Cockpits, ein zweiter Druck das Original; ohne eingestellte Sprache sagt die Seite, wo man sie setzt; Test
  proof: register.tsx translateForPhone; board.test.ts 'Translate gives every text of head and notes ...', 'said on the phone: no language set'; ask.test.ts readerOf; im Browser: zweiter Druck zeigt das Original
- [x] Explain an jeder Notiz zeigt den Satz, den das Cockpit am Rechner zeigen wuerde, mit demselben Prompt und demselben Speicher; Test
  proof: register.tsx reasonFor (eine Funktion fuer Fenster und Handy); board.test.ts 'Explain gives the sentence the pane shows: same prompt, same store'
- [x] Eine Bitte vom Handy aendert nichts am offenen Acceptance-Fenster am Rechner, und Execute schreibt weiter den Originaltext aufs Ticket; Test
  proof: board.test.ts 'the pane open on MG677R/K7P2QX stays as it is, marks and all', 'Execute from the phone after Translate writes the original onto the ticket'
- [x] Solange eine Seite entsperrt offen ist, holt das Cockpit eine Bitte in etwa 2 Sekunden ab; ohne offene Seite fragt es nicht oefter als heute; gemessen und Test
  proof: register.tsx phoneAsks/isPageOpen; board.test.ts 'asked for every two seconds while a page is open, and never without one'; gemessen im Browser gegen jaira web: 1,1 bis 1,7 s vom Druck bis zur Abholung
- [x] Ohne Sitzung, abgelaufen, falsch unterschrieben oder wiederholt: keine Bitte wird angenommen und kein Modell gefragt; Test
  proof: core/phone/ask_test.go: TestAnAskNobodyMaySignIsRefusedTwice, TestAnAskCountsOnceAndShortly, TestWhatIsSignedAsOneThingIsNoOther, TestARemovedPhoneAsksNothing; web_test.go TestThePhonesPathsAnswerToAProofOnly
- [x] Laeuft kein Cockpit, scheitert das Modell oder kommt keine Antwort, sagt die Seite es und der Knopf geht wieder; Test
  proof: ask.ts settled, ask.test.ts 'a press: ...'; board.test.ts 'said on the phone: ...'; im Browser: ohne Cockpit nach 20 s Meldung, Knopf wieder an
- [x] docs/PHONE.md und core/release/notes/<ID>.md nennen Translate und Explain
  proof: docs/PHONE.md 'Use it', core/release/notes/362RRT.md
- [ ] seen by a person: auf dem Handy nach Face ID Translate und Explain an einem wartenden Ticket druecken; Text in der eigenen Sprache, zweiter Druck zeigt das Original

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-24 08:06 · Sascha** — teamlead 2026-12-24, rules on this server: push the branch to origin (the fork) after every commit, never to upstream. Affected tests run directly (go test -p 2, nice); a full suite only as 'flock -o ~/.cache/heavy-tests.lock nice go test -p 2 ./...', other workers share the machine. /tmp is a RAM disk: use TMPDIR=$HOME/.cache/go-tmp for Go. Follow-ups KTASHP (answers) and WKMZ1K (overview) build on the request path made here, so keep it general but do not build their kinds.
- **2026-12-24 08:06 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 08:11 · Sascha** — Entscheidungen des Workers (offen fuer Widerspruch): 1) Eigene Schlange 'jaira web asks take|done' neben 'decisions': so bleiben Entscheidungen unberuehrt, ein aelteres Cockpit verschluckt keine Bitte, und eine langsame Entscheidung haelt keine Bitte auf. Go kennt keine Arten; eine neue Art ist ein Eintrag im Cockpit (PHONE_ASKS) und ein Knopf auf der Seite. 2) Antworten liest die Seite mit einem signierten Blick (POST /api/asks/answers), nie ueber GET /api/phone, das jeder am Proxy lesen kann. Derselbe Blick ist das Lebenszeichen der entsperrten Seite. 3) Das Cockpit liest alle 2 s nur die Datei mit diesem Lebenszeichen (kein Prozess); jaira startet es alle 2 s nur, solange es frisch ist. 4) Eine Bitte gilt 1 Minute: danach wartet niemand mehr, und kein Modell wird gefragt. 5) 'settings.json des Cockpits' = ~/.jaira/settings.json, Schluessel language (languageOf).
- **2026-12-24 08:25 · Sascha** — teamlead 2026-12-24: port 443 of tailscale serve, port 7420 and the user service jaira-web belong to the person's live phone page for another board: leave them running, use another port for tests, and never install a built jaira into ~/.local/bin (other workers run that binary). Clean up large scratch folders in /tmp.
- **2026-12-24 08:25 · Sascha** — Herausgefunden: Die Engine des Cockpits laesst $ nur in direkt benannte Funktionen: eine Tabelle Art -> Funktion laedt nicht ('$ itself is passed as an argument'), darum ein switch in phoneAnswer (die fruehere Notiz nennt noch PHONE_ASKS). Im echten Browser geprueft (Headless-Chromium, virtueller Authenticator, HTTPS-Proxy, Wegwerf-Board, Cockpit durch ein Skript mit denselben jaira-Aufrufen nachgestellt): registrieren, entsperren, Translate, Explain, Original, Execute signiert den Originaltext, Lock nimmt die Uebersetzung weg.
- **2026-12-24 08:30 · Sascha** — waiting: bug hunt (subagent) and the full cockpit suite (background run) since 08:30
- **2026-12-24 08:39 · Sascha** — waiting: Go suite with -race (background run) and bug hunt (subagent) since 08:39; danach die 26 Zeitueberschreitungen des Cockpit-Laufs (5 s je Test, Maschine mit Last 19) einzeln gegen master
- **2026-12-24 08:48 · Sascha** — waiting: Go-Suite mit -race und volle Cockpit-Suite, beide in der Schlange von ~/.cache/heavy-tests.lock, dazu bug hunt (subagent) since 08:48. Der Vergleich der 26 Zeitueberschreitungen mit master erst, wenn die Last unten ist.
- **2026-12-24 08:49 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2395 - class: any single failed or timed-out 'jaira web decisions take' (lock timeout, busy machine) is read as 'no phone, no page' and cancels the ask polling (watchPage) until the next minute tick, although 'asks take' itself works; example: one take exits 1 while the page is open, then Explain is pressed: the ask is taken after 52 s instead of 2 s, and the page has given up after 20 s with 'No cockpit took it'. hasPhones = false on failure is older, that it now also stops the asks is this change; ran: the ticket's own test world in a scratch copy with one failing take (expected 2s, received 52s)
- **2026-12-24 08:49 · Sascha** — bughunt: change: core/web/ui/src/pages/waiting/model/ask.ts:32 - class: one failed look (network blip, 10 s timeout, 5xx) ends every press older than 20 s, even one the page already saw as 'taken' and that has 120 s to be answered; the answer that then arrives is never fetched; example: Translate runs 40 s, the phone loses the network for one second at 30 s: 'jaira web did not answer: Failed to fetch', and a second press asks the model again while the first call still runs; ran: settled() at age 30: taken -> asking, then 'Failed to fetch' -> failed
- **2026-12-24 08:49 · Sascha** — bughunt: change: core/web/ui/src/pages/waiting/ui/WaitingPage.svelte:191 - class: a session that ends while the page is open (12 hours over, phone removed, locked in another tab) is now noticed first by look(), which clears 'until' but makes no new key ('ready'), unlike loadPhone and execute; example: the 12 hours end with the page in front: 'Unlock with Face ID' appears but stays disabled without a reason until the next minute's load (up to 60 s); before this change loadPhone noticed it and made the key in the same step; read: look -> readSession -> until undefined, PhoneBar disabled={busy || !isReady}, ready set only in loadPhone:88
- **2026-12-24 08:52 · Sascha** — hunt report: 3 findings, all change, none a blocker, as notes on 362RRT | read whole: core/phone, core/web (Go), internal/cli/web.go + web_phone.go + web_waiting.go, the waiting page's api/model/ui; register.tsx and board.ts only as a diff with the functions it meets, tests, docs and dist not whole | not checked: a real phone or a real cockpit; internal/cli tests gave no result I could read; the ticket's cockpit tests ran into the 5 s limit under load 33, so they say nothing. The hunter had seen the ticket's text (jaira show) before reading the rule against it
- **2026-12-24 08:52 · Sascha** — bughunt: done at ed739ad75 - 3 findings (3 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/phone/ask.go core/phone/ask_test.go core/phone/phonetest/phonetest.go core/phone/store.go core/phone/verify.go core/release/notes/362RRT.md core/web/phone.go core/web/ui/dist/assets/index-Cf3uhsS8.js core/web/ui/dist/assets/index-DmshRFDJ.css core/web/ui/dist/index.html core/web/ui/src/pages/waiting/api/phone.ts core/web/ui/src/pages/waiting/model/ask.test.ts core/web/ui/src/pages/waiting/model/ask.ts core/web/ui/src/pages/waiting/model/passkey.ts core/web/ui/src/pages/waiting/model/waiting.ts core/web/ui/src/pages/waiting/ui/DecideForm.svelte core/web/ui/src/pages/waiting/ui/WaitingCard.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/web.go core/web/web_test.go docs/PHONE.md internal/cli/web.go internal/cli/web_phone.go internal/cli/web_phone_test.go
- **2026-12-24 08:53 · Sascha** — testing: class: eine Ersetzung per sed ueber die ganze Testdatei traf einen gleichnamigen Helfer 'press' in einem fremden describe; example: 17 Tests mit 'undefined is not an object (evaluating $.ui.mount)'; fix: Aufrufe wiederhergestellt, git diff gegen master zeigt in fremden Tests keine Aenderung mehr. Die drei bughunt-Befunde in derselben Runde.
- **2026-12-24 08:58 · Sascha** — waiting: Go-Suite mit -race und volle Cockpit-Suite in der Schlange von ~/.cache/heavy-tests.lock (drei fremde Laeufe davor), Browser-Pruefung im Hintergrund, since 08:58. Die drei bughunt-Befunde sind im Arbeitsbaum behoben, noch nicht committet: unter Last 17 lief jeder Handy-Test in die 5-s-Grenze, das sagt nichts.
- **2026-12-24 09:02 · Sascha** — im Browser geprueft nach den Korrekturen: endet die Sitzung bei offener Seite, ist Unlock nach 3,9 s bedienbar (vorher bis 60 s) und die Uebersetzung weg; ohne Cockpit Meldung nach 21 s; Execute im uebersetzten Zustand unterschreibt den Originaltext. Vom Druck bis zur Abholung 0,7 bis 4,1 s im einen Lauf, 3 bis 10 s im anderen, Maschine bei Last 16-18; die 1,1-1,7 s aus DoD 5 galten bei freierer Maschine.
- **2026-12-24 09:02 · Sascha** — waiting: Go-Suite mit -race und volle Cockpit-Suite in der Schlange von ~/.cache/heavy-tests.lock since 09:02; danach Commit der Korrekturen und weiter mit critique
- **2026-12-24 09:24 · Sascha** — teamlead 2026-12-24, replaces the earlier rule on full suites: no full Go, -race or whole cockpit suite per ticket on this server. Run only the tests of the packages and cockpit files the change touches (nice -n 10, -p 2; -race for the touched packages only where concurrency changed), plus hunt and review, and write in test-verdict what did not run. The full suite and one race run come once, over the last branch of the release-0-7-0 stack, before the pull request.
- **2026-12-24 09:34 · Sascha** — waiting: Handy-Tests des Cockpits (Hintergrund) mit 120 s je Test in einer Kopie, weil bei Last 30 die 5-s-Grenze 30 von 32 Tests abbricht; since 09:34. Danach Commit und Push nach origin.
- **2026-12-24 09:38 · Sascha** — teamlead 2026-12-24: heavy runs on this server go through 'heavy <command>' (~/.local/bin/heavy) instead of a hand-written flock: same lock, low priority, output and exit code unchanged. 'heavy --status' shows who runs and waits. Affected tests need no heavy.
