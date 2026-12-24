---
id: 01MAKNP3FGBRC45JF4BTP0HR0G
title: "jaira web zeigt alle bekannten Projekte unter einer Adresse, mit Umschalter, auch am Handy"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Person startet jaira web irgendwo und wechselt im Browser und am Handy zwischen allen Projekten, die jaira kennt."
context: |-
  jaira web zeigt nur das Repo, in dem es gestartet wurde. Fuer ein zweites Projekt braucht es heute einen zweiten Server und am Handy eine zweite Adresse.
  Entschieden von Alex am 2026-12-24:
  - Start in jedem Ordner; alle bekannten Projekte erscheinen getrennt und lassen sich umschalten; das Handy ist der wichtigste Fall.
  - Aus dem Pull Request #290 von kinan9011 (geschlossen, 50000 Zeilen, 'git fetch upstream pull/290/head') wird nur dieser Teil uebernommen. Er war zu gross auf einmal; wir liefern Stueck fuer Stueck.
  - Uebernommener Code wird geprueft und an unsere Regeln angepasst, nicht kopiert und geglaubt.
  Was es dort gibt: core/web/hub.go (ein Handle je Repo, /api/repos/{repo}/..., Abgleich mit der Projektliste), hub_test.go, internal/cli/web_hub_test.go, Entscheidung D5 in docs/superpowers/specs/2026-12-19-web-board-design.md.
  Was es hier gibt: core/project (Load, Remember, Discover; Datei ~/.jaira/projects.json), internal/cli/web.go (openStore, ein Server je Repo), /waiting mit Entscheidungen und Bitten ans Cockpit (KZ1CGZ, 362RRT).
  Nicht hier: das ganze Board im Browser, Ticket-Sync, core/edit, Port 4747, Dienst-Installation aus #290; Repos suchen und per Link clonen (EEX2HX, Berk).
  Bekannt: projects.json fuehrt nur Boards, die einmal geoeffnet wurden; auf dem Server fehlt darum das jaira-Repo selbst.
  Auf dem Server laeuft die echte Seite als Dienst 'jaira-web' auf Port 7420 mit --allow-host: derselbe Aufruf und der Link /waiting muessen weiter gehen.
definition-of-done: "'jaira web' startet in jedem Ordner, auch ohne Repo; ausserhalb eines Boards oeffnet es das zuletzt benutzte Projekt; kennt jaira keins, sagt die Seite, wie eins dazukommt; Test"
tags:
  - web
blocked-by: []
related:
  - 01M6H73BR7PRH6EFWC6REEX2HX
follows: 01MAKHB58TD8E4RGFN9Y362RRT
commits:
  - f712a21f3c5f35d9fd40d86f0a05a19d04b60bde
created-at: 2026-12-24T09:21:32Z
updated-at: 2026-12-24T10:23:06Z
updated-by: Sascha
claimed-by: NVV6MG-3546679
claimed-at: 2026-12-24T09:22:47Z
question: ""
outcome-what: "jaira web bedient alle bekannten Projekte unter einer Adresse: je Projekt ein eigener Server unter /p/<key>/ (core/web/hub.go), ein Umschalter mit Zahl oder Grund oben auf beiden Seiten, das Projekt in der Adresse; Start in jedem Ordner; Syncer, Personen und Identitaet je Projekt statt global"
outcome-why: Ein zweites Projekt brauchte einen zweiten Server und am Handy eine zweite Adresse
outcome-resolves: "DoD 1-10 mit Beweis am Punkt. Geprueft: Nebenlaeufigkeit (-race, zwei Projekte zugleich), Fehlerwege (kaputtes Projekt, Panik, verschwundenes Projekt), Eingaben (unbekannter Schluessel, Schraegstrich im Namen, gleicher Ordnername), Rechte (jeder Pfad gegen fremden Host und Herkunft; Unterschrift eines anderen Projekts). Offen fuer die Person: das echte Handy"
review-summary: none
review-gaps: "Entfernt: Behandlung eines fehlenden Syncers in web_source.go (kommt nicht vor). Gelassen: der leere Zweig in epics.go epicRefs, aelter als diese Aenderung"
test-verdict: "pass: core/web mit -race gruen; internal/cli ganz (542 Tests, 3 Teile) gruen auf dem Stand vor Merge und Aufraeumen, danach alle Web- und Handy-Tests mit -race gruen; 84 Tests der Seite gruen, vite build committet. Im Browser: Umschalten, Neuladen, kaputtes/unbekanntes/kein Projekt bei 390 px ohne seitliches Scrollen; Handy-Weg mit virtuellem Authenticator ueber HTTPS in zwei Projekten: registrieren, entsperren, zurueckwechseln bleibt offen, Execute nimmt nur das Cockpit des eigenen Projekts, Lock sperrt beide. Zwei Schreiber: TestWebServesTwoProjectsApart. Nicht gelaufen: volle Go-Suite, volle -race-Suite, Cockpit-Suite (Regel des Teamleads: einmal am Ende des Stapels). Offen fuer die Person: echtes Handy (DoD 11)"
---

# jaira web zeigt alle bekannten Projekte unter einer Adresse, mit Umschalter, auch am Handy

## Definition of Done

- [x] 'jaira web' startet in jedem Ordner, auch ohne Repo; ausserhalb eines Boards oeffnet es das zuletzt benutzte Projekt; kennt jaira keins, sagt die Seite, wie eins dazukommt; Test
  proof: internal/cli/web.go webStart; TestWebListsKnownProjects, TestHubListsProjects, TestHubWithoutProjects; App.svelte 'No project yet', im Browser geprueft
- [x] Jedes bekannte Projekt steht genau einmal im Umschalter, Worktrees unter ihrem Haupt-Checkout; ein neu geoeffnetes Board erscheint ohne Neustart; 'jaira web' in einem Board nimmt es in die Liste auf; Test
  proof: core/web/hub.go list; TestWebListsKnownProjects (Worktree, neues Board, webStart traegt ein), TestHubListsProjects
- [x] Ein Projekt, das sich nicht oeffnen laesst, steht mit Grund da und stoert die anderen nicht; Test
  proof: core/web/hub.go Projects; TestHubListsProjects (Fehler und Panik), TestWebListsKnownProjects (Board ohne tickets)
- [x] Das gewaehlte Projekt steht in der Adresse; neu laden und ein geteilter Link oeffnen dasselbe; der Umschalter zeigt je Projekt, wie viel dort auf mich wartet; Test
  proof: address.test.ts, TestHubListsProjects, TestWebServesTwoProjectsApart (Zahl je Projekt); Neuladen und Umschalten im Browser geprueft
- [x] Entscheidung, Bitte und Antwort gehen immer an das Cockpit des gezeigten Projekts, nie an ein anderes, auch bei gleicher Ticket-Id; ohne Cockpit dort sagt die Seite, in welchem Projekt eins fehlt; Test
  proof: TestWhatAPhoneSignsReachesItsProjectOnly (zwei Klone, Unterordner), TestHubWritesIntoTheNamedProjectOnly; decide.test.ts und ask.test.ts nennen das Projekt
- [x] Umschalter und Seite sind auf 390 px ohne seitliches Scrollen bedienbar; mit Screenshot geprueft
  proof: Headless-Chromium 390x844: scrollWidth 390 auf /waiting, Umschalter offen, Epics, kaputt, unbekannt, leer; kleinste Tippflaeche 44 px
- [x] Der heutige Aufruf mit --port und --allow-host und der Link /waiting gehen weiter; Schutz gegen fremde Herkunft und Host gilt auf jedem neuen Pfad; Test
  proof: TestHubGuardsEveryPath, TestAllowHostReadsAndNeverWrites; gestartet mit --port 7499 --allow-host localhost
- [x] Eine Notiz am Ticket nennt je uebernommener Datei aus #290, was uebernommen, geaendert und verworfen wurde und warum; Commits mit uebernommenem Code nennen Kinan als Quelle
  proof: Notiz 'Uebernommen aus #290'; Commit nennt Kinan
- [x] jaira web --help, docs/COMMANDS.md, docs/PHONE.md und core/release/notes/<ID>.md
  proof: internal/cli/web.go Long, docs/COMMANDS.md, docs/PHONE.md, core/release/notes/P0HR0G.md
- [x] Klasse: nichts im Server haengt am Startordner oder an globalem Zustand der CLI; zwei Projekte gleichzeitig, eins davon mit gleicher Ticket-Id, eins als Unterordner im selben git-Repo, geben nie Daten, Namen oder Bitten des anderen; Test auch mit -race
  proof: TestWebServesTwoProjectsApart und TestWhatAPhoneSignsReachesItsProjectOnly, beide mit -race; phonesOf
- [ ] seen by a person: auf dem echten Handy /waiting oeffnen, oben das Projekt wechseln, in einem registrierten Projekt entsperren und entscheiden, in einem anderen den Hinweis lesen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Syncer, Personenliste und Identitaet je Projekt statt globaler refs/peopleCache/g.dir (web_source.go, web_waiting.go, web_phone.go, refs.go)
- [x] core/web/hub.go und key.go: Projekte oeffnen, auflisten, unter /p/<key>/ bedienen, fetchen; Tests
- [x] internal/cli/web.go: Start in jedem Ordner, Hub statt Server; Tests mit echten Repos
- [x] Seite: ?project=, Umschalter mit Zahl und Grund, Texte nennen das Projekt, Sitzung je Projekt; Tests, dist
- [x] Im Browser auf 390 px pruefen, Screenshots
- [x] Hilfe, COMMANDS.md, PHONE.md, README, Release-Notiz, Notiz zu #290

## Progress
- **2026-12-24 09:22 · Sascha** — teamlead 2026-12-24, rules on this server: this branch is stacked on feat/362rrt (still in testing): merge feat/362rrt in again when it gets new commits. Push to origin (the fork) after every commit, never to upstream, and open or comment on no pull request: the comment on #290 is the teamlead's. The code of #290 is the local ref pr/290 (git show pr/290:core/web/hub.go); its base is older than master. Take the smallest part that meets the definition of done. Affected tests: nice -n 10 go test -p 2, TMPDIR=$HOME/.cache/go-tmp; whole or -race suites and the full cockpit suite only as 'flock -o ~/.cache/heavy-tests.lock nice -n 10 ...' with -timeout 40m, one at a time. The live page runs as user service jaira-web on port 7420 behind tailscale 443: leave both alone, use another port and a JAIRA_HOME of your own for tests, never install into ~/.local/bin.
- **2026-12-24 09:23 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 09:24 · Sascha** — teamlead 2026-12-24, replaces the earlier rule on full suites: no full Go, -race or whole cockpit suite per ticket on this server. Run only the tests of the packages and cockpit files the change touches (nice -n 10, -p 2; -race for the touched packages only where concurrency changed), plus hunt and review, and write in test-verdict what did not run. The full suite and one race run come once, over the last branch of the release-0-7-0 stack, before the pull request.
- **2026-12-24 09:24 · Sascha** — Entscheidungen des Workers (offen fuer Widerspruch): 1) Ein Prozess, je Projekt ein eigener Server mit eigenem Syncer; web_source.go bekommt den Syncer als Feld statt der globalen refs, wie #290 es loest. 2) Adresse: /?project=<key> und /waiting?project=<key>, key = Ordnername + 6 Hexzeichen des Pfads (key.go aus #290). Die Seite ruft nur /api/projects/<key>/...; das alte /api/... ohne Projekt faellt weg, damit nichts Unadressiertes je in ein falsches Projekt schreibt. Eine beim Update offene Seite muss einmal neu geladen werden. 3) Zahl im Umschalter = Tickets auf /waiting dieses Projekts. 4) Gefetcht wird das gezeigte Projekt jede Minute, die anderen alle 10 Minuten. 5) 'jaira web' in einem Worktree zeigt das Projekt des Haupt-Checkouts.
- **2026-12-24 09:24 · Sascha** — question to parent: Handy je Projekt oder einmal fuer alle registrieren? Heute liegt das Handy je Repo in ~/.jaira/repo/<repo>/phone/phones.json, im zweiten Projekt waere es also unbekannt.
1. Einmal fuer alle (Recommended): eine Registrierung und ein Face ID gelten in jedem Projekt dieses Rechners; das schon registrierte Handy wird uebernommen. Jede Unterschrift nennt dann das Projekt, damit sie in keinem anderen gilt. Dafuer darf ein heute nur fuer competence-leader registriertes Handy ab dann ueberall entscheiden.
2. Je Projekt wie heute: weniger Code, jedes Projekt wird einzeln freigegeben. Dafuer in jedem Projekt einmal 'jaira web phone add' am Terminal und Face ID bei jedem Wechsel.
- **2026-12-24 09:24 · Sascha** — decision (Alex 2026-12-24, teamlead): one registration for all projects, but built in its own ticket P2KEE6, which comes right after on this branch. Here the phone store stays per repository as it is: a phone not registered in the shown project sees what waits there and is told that it cannot decide in that project yet. Do not touch core/phone's storage or signatures here; keep the place that picks a project's phone store in one function, so P2KEE6 can change it.
- **2026-12-24 09:27 · Sascha** — Zu Entscheidung 2: der Pfad heisst /p/<key>/api/... (statt /api/projects/<key>/...), so bleibt der Server je Projekt unveraendert hinter http.StripPrefix. Herausgefunden: phonesOf liegt je git-Repo, nicht je Board; zwei Boards in einem Repo (oben und tools/x) teilen sich heute Handys und Schlange, das Cockpit des einen naehme die Entscheidung des anderen. Darum bekommt ein Board in einem Unterordner in phonesOf eine eigene Ablage; ein dort registriertes Handy muss neu registriert werden.
- **2026-12-24 09:39 · Sascha** — teamlead 2026-12-24: heavy runs on this server go through 'heavy <command>' (~/.local/bin/heavy) instead of a hand-written flock: same lock, low priority, output and exit code unchanged. 'heavy --status' shows who runs and waits. Affected tests need no heavy.
- **2026-12-24 09:53 · Sascha** — Uebernommen aus #290 (Kinan, a2b56815a): 1) core/web/key.go + key_test.go fast woertlich; geaendert: ProjectKey statt RepoKey, Ersatzname 'project'. 2) core/web/hub.go neu nach seinem Vorbild (ein Server je Repo, Liste wird bei jeder Frage neu gelesen, kaputtes Projekt steht mit Grund da, Panik beim Oeffnen gefangen); verworfen: Board-, Such-, Roadmap-, Config- und Release-Endpunkte, Ereignisstrom, Datei-Beobachter, 2-s-Abgleich, POST /api/repos - gehoeren zum Board im Browser oder zu Port 4747; die Seite fragt einmal je Minute, das reicht fuer 'erscheint ohne Neustart'. Geaendert: Pfad /p/<key>/api statt /api/repos/<key>, Schutz mit --allow-host und Handy-Unterschriften, die es in #290 nicht gibt; ein Worktree zeigt immer den Haupt-Checkout statt eines versteckten eigenen Eintrags. 3) hub_test.go, web_hub_test.go: Idee 'zwei Repos gleichzeitig, globaler Zustand unberuehrt' und der Helfer soloBoard uebernommen, sonst neu; verworfen, was die gestrichenen Endpunkte prueft. 4) D5: ein Server fuer alle Projekte aus project.Load uebernommen; fester Port 4747 und das Anmelden eines zweiten 'jaira web' verworfen, der heutige Aufruf mit --port bleibt.
- **2026-12-24 09:53 · Sascha** — waiting: Tests von internal/cli in drei Teilen (Hintergrundlauf) since 09:54; danach Commit, Push nach origin und weiter mit critique. Im Browser geprueft (Headless-Chromium, 390 px, Wegwerf-Projekte): Umschalten, Neuladen, kaputtes, unbekanntes und gar kein Projekt, kleinste Tippflaeche 44 px; die Epics-Seite war 459 px breit wegen der Datumsfelder im Filter und ist es nicht mehr.
- **2026-12-24 10:23 · Sascha** — waiting: bug hunt (subagent) since 10:23

## After done

- [ ] In Pull Request #290 auf GitHub schreiben, was uebernommen, geaendert und verworfen wurde (Alex 2026-12-24)
