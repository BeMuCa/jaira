---
id: 01MAH6DX3J94921RAQF220VJQ3
title: "Der Teamlead startet Worker auch auf einem Server, ueber Herdr und git"
status: critique
ready: true
creator: Sascha
assignee: Sascha
context: |-
  Idee (Alex, 23.12.2026): der Teamlead laeuft auf dem eigenen Rechner, einzelne Worker laufen auf einem Server, der per SSH ueber Herdr erreichbar ist. So bleiben schwere Tests vom eigenen Rechner weg, und die Arbeit laeuft weiter, wenn er aus ist.
  Was schon geht (geprueft mit hc 0.1.20): 'hc run --on <maschine>' startet dort ein Terminal, 'hc exec --on' fuehrt einen Befehl aus, 'hc machine ls' zeigt die Maschinen. Code und Tickets reisen ohnehin ueber den Remote.
  Was fehlt: spawn.sh legt Worktree und Tab nur lokal an; reap.sh und close-tab.sh raeumen nur lokal auf.
  Offene Hauptfrage: Nachrichten. Worker und Teamlead reden heute ueber einen lokalen Socket, der reicht nicht zum Server. Moegliche Wege: das Feld question am Ticket oder Remote Control. Zuerst ausprobieren.
  Stolperstein: unter Windows mit WSL kennt das hc in WSL die Maschinen der Herdr App nicht, nur das hc.exe unter Windows kennt sie.
  Erlaubnis, Vorschlag: ein Eintrag in ~/.jaira/settings.json mit Maschine, erlaubten Projekten (ohne Eintrag keines) und Hoechstzahl der Worker. Ohne Eintrag laeuft alles lokal.
  Wahl, Vorschlag, die erste passende Regel gilt: 1. die Person hat es gesagt; 2. Projekt nicht erlaubt oder kein Platz: lokal; 3. braucht den Bildschirm, Windows oder ein lebendes Cockpit: lokal; 4. der eigene Rechner ist ueberlastet oder die Arbeit laeuft ueber Nacht: Server; 5. sonst lokal. Der Teamlead sagt in einer Zeile, wo und warum.
  Vorher: Alex probiert es in einem anderen Projekt von Hand aus; was dort herauskommt, kommt als Notiz hierher. jaira selbst wird weiter lokal entwickelt.
tags:
  - roles
  - concurrency
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T10:16:25Z
updated-at: 2026-12-23T11:35:45Z
updated-by: Sascha
goal: "Der Teamlead kann einen Worker auf einem Server starten, den die Person in ihren Einstellungen erlaubt hat, seine Fragen erhalten und beantworten und hinterher dort aufraeumen, ohne dass sich ohne diese Einstellung etwas aendert."
claimed-by: NX2CFP-516763
claimed-at: 2026-12-23T11:00:38Z
outcome-what: "spawn.sh --on <maschine> startet einen Worker auf einem erlaubten Server; server.sh watch/answer tragen Fragen und Antworten ueber das Ticket; reap.sh raeumt dort auf; Eintrag server in settings.json"
outcome-why: "schwere Tests und Nachtarbeit sollen vom eigenen Rechner weg, ohne dass sich ohne Einstellung etwas aendert"
outcome-resolves: alle Punkte mit nachgestelltem hc getestet; der Blick auf den echten Server steht unter after-done
review-summary: "none"
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: "Runde 2: Sonderregel gegen doppelte answer-Notes entfernt statt verfeinert. Aus Runde 1: Lane-Regel nach person-lane.sh gezogen statt verdoppelt. Belassen: hcx neben bounded() in herdr-hc.sh, bounded haelt ein Budget fuer mehrere Aufrufe, hcx reicht stdin durch"
test-verdict: "fail: volle Suite wartet noch auf die Sperre, zurueck wegen des Funds der Jagd"
hunt-verdict: "fail: bughunt done at 2d7192709, 1 change blocker: die volle ULID gilt als anderes Ticket"
---

# Der Teamlead startet Worker auch auf einem Server, ueber Herdr und git

## Definition of Done

- [-] <A checkable statement, readable by someone who was not here>
  proof: Platzhalter der Vorlage, nie ausgefuellt; die Punkte 2 bis 10 sind die Definition of Done
- [x] Ein Eintrag in ~/.jaira/settings.json nennt die Maschine, die erlaubten Projekte und die Hoechstzahl der Worker; ohne Eintrag oder fuer ein nicht genanntes Projekt laeuft alles lokal wie bisher, und ein Startversuch dort wird mit Grund abgelehnt; Test (Entscheidung Alex 23.12.2026)
  proof: core/settings/settings.go ServerFor; TestServerForAllowsOnlyWhatTheEntryNames, TestRolesListReportsTheServerForThisProject, TestServerStartNeedsThePersonsEntry
- [x] spawn.sh startet mit einer Angabe der Maschine den Worker dort: Klon pruefen, Worktree und Branch anlegen, Tab oeffnen; ueber der Hoechstzahl wird abgelehnt; schlaegt ein Schritt fehl, bleibt kein halber Start liegen; Test mit nachgestelltem hc
  proof: server.sh there_start/undo, spawn.sh --on; core/role/server_test.go TestServerStartsAWorkerThere (Limit eingeschlossen), TestServerStartLeavesNoHalfStart
- [x] Vor dem Start wird geprueft, was dort fehlt (jaira, git, Claude Code, Zugang zum Remote), und in einer Meldung genannt; nichts wird von selbst installiert, und 'Trust this folder?' sowie der Berechtigungsmodus bleiben bei der Person; Test
  proof: server.sh there_start (lack); TestServerStartNamesWhatIsMissingThere, TestServerStartLeavesTheTrustDialogToThePerson
- [x] Eine Frage des Workers erreicht den Teamlead ueber das Feld question, durch ein Skript, das nur bei einer Aenderung weckt und dazwischen keine Token kostet; die Antwort geht per hc send zurueck und steht als Notiz am Ticket; Test
  proof: server.sh watch und answer; TestServerCarriesAQuestionAndItsAnswer
- [x] Der Worker auf dem Server pusht seinen Branch, bevor das Ticket signoff erreicht, damit Accept im Cockpit den Pull Request oeffnen kann; Test oder Pruefung im Skript
  proof: jaira-worker 'On another machine' verlangt den Push vor der frischen Lane; geprueft von close-tab.sh (TestCloseTabWithTheTicketForAParentWantsThePush) und server.sh watch (TestServerWatchSaysWhatNeedsSomebody, 'signoff, not pushed')
- [x] reap.sh und close-tab.sh raeumen Tab, Worktree und Branch auch auf der Maschine auf, nach denselben Regeln wie lokal; ist die Maschine nicht erreichbar, bleibt alles stehen und eine Zeile sagt es; Test
  proof: reap.sh elsewhere, server.sh there_reap; TestReapClearsAwayThere (auch nicht erreichbar)
- [x] Die Rolle Teamlead nennt die Wahl als geordnete Regeln (Wort der Person; nicht erlaubt oder kein Platz: lokal; Bildschirm, Windows oder lebendes Cockpit noetig: lokal; eigener Rechner ueberlastet oder Arbeit ueber Nacht: Server; sonst lokal) und sagt der Person in einer Zeile, wo und warum
  proof: jaira-teamlead SKILL.md 'Here, or on the person's server'; TestRolesCarryAWorkerOnAnotherMachine
- [x] Unter WSL findet das Skript das hc der Herdr App unter Windows, wenn das hc in WSL die Maschine nicht kennt; Test
  proof: server.sh find_hc; TestServerFindsTheWindowsHcUnderWSL
- [x] Doku im README mit einem Beispiel ohne echten Servernamen, und Release-Note in core/release/notes/20VJQ3.md
  proof: README.md Abschnitt Rollen (Beispiel build/shop), core/release/notes/20VJQ3.md
- [x] Grenzfaelle, je mit Test: kaputter Eintrag in settings.json (kostet nicht die uebrigen Einstellungen), Pfad des Klons mit Leerzeichen und mit ~, CRLF aus hc.exe, zwei Starts zugleich (der zweite wird abgelehnt und raeumt den ersten nicht ab), Abbruch mitten im Start, Ticket laeuft hier oder dort schon
  proof: TestServerForAllowsOnlyWhatTheEntryNames, Testaufbau newServerRig (Leerzeichen, ~, CRLF), TestServerStartsOneAtATime, TestServerStartLeavesNoHalfStart 'cut off halfway', TestServerStartRefusesATicketWorkedOnHere
- [x] Regel fuer den Zweifel: lieber Tab, Worktree und Branch auf der Maschine stehen lassen und es sagen, als Arbeit loeschen, die nirgends sonst liegt
  proof: server.sh undo; TestServerStartLeavesNoHalfStart 'work left there', TestReapClearsAwayThere 'uncommitted', TestServerStartCutOffKeepsTheRecord
- [-] seen by a person: ein echter Start auf dem Server aus den eigenen Einstellungen - Tab geht auf, eine Frage kommt an, die Antwort kommt zurueck, reap.sh raeumt nach dem Merge auf
  proof: nach after-done verschoben (Teamlead 2026-12-23): reap.sh nach dem Merge laesst sich erst nach done sehen
- [x] Der Tab des Workers und die Tabs, die er dort selbst oeffnet, erscheinen in der Herdr App beim Projekt; geht das fuer die eigenen Tabs des Workers mit hc nicht, steht es als Grenze in der Doku; Test der uebergebenen Angaben
  proof: JAIRA_HERDR_SPACE in herdr-hc.sh und server.sh; TestServerStartsAWorkerThere prueft die Labels; README nennt den Fall ohne App; Blick der Person unter after-done
- [x] Ein frischer Klon auf der Maschine bekommt Autor, Merge-Treiber und jaira.forge wie der lokale Klon, bevor der Worker startet; nichts Globales wird dort geaendert; Test
  proof: server.sh there_start (conf); TestServerStartsAWorkerThere prueft Autor, Treiber, jaira.forge und dass ~/.gitconfig leer bleibt
- [x] jaira-worker kennt den Start ohne erreichbaren parent: Fragen und Bericht gehen dann ueber das Ticket, und spawn.sh gibt das selbst mit; Test
  proof: jaira-worker 'On another machine: --parent ticket', spawn.sh by_ticket; TestServerStartsAWorkerThere, TestRolesCarryAWorkerOnAnotherMachine

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] settings.go: Eintrag server, kaputter Eintrag kostet nichts; roles list loest ihn auf, Tests
- [x] spawn.sh: --parent ticket (Auftrag auf der Kommandozeile) und --on <maschine>
- [x] server.sh: hc finden (WSL), pruefen, starten, zuruecknehmen
- [x] server.sh: watch und answer
- [x] close-tab.sh und reap.sh: --parent ticket, gepushter Branch, Aufraeumen auf der Maschine
- [x] Tests mit nachgestelltem hc
- [x] Rollen teamlead und worker, README, Release-Note, shipped.sha256

## Progress
- **2026-12-23 10:40 · Sascha** — decision (Alex, 2026-12-23): der Versuch laeuft in einem anderen Projekt. Gelingt er, kommen die Befunde sofort hierher und das Ticket wird gleich gebaut. Die Erlaubnis (Maschine, Projekte, Hoechstzahl) steht in den Einstellungen, nicht im Repo.
- **2026-12-23 10:51 · Sascha** — Versuch, Zwischenstand 2026-12-23 (anderes Projekt, Linux-Server mit 4 Kernen; Bericht der dortigen Teamlead-Sitzung, hier nicht nachgeprueft).
Geht: hc exec und hc run --on starten dort Befehle und Tabs; Klon und zwei Worktrees in 11 s; jaira 0.6.14 auf dem Server liest und schreibt dasselbe Board ueber die Refs; ein Ticket lief dort allein von brainstorm bis signoff, mit Bughunt und frischem Review; volle Testsuite (406 Tests) 108 bis 119 s.
Luecken: (a) mit --no-parent gestartete Tabs stehen nicht im Ordner des Projekts in der Herdr App, die Person findet sie schlecht; (b) beim ersten Start fragt Claude Code 'Trust this folder?', das beantwortet nur die Person; (c) dort fehlt ein voreingestellter Berechtigungsmodus, die Person stellte beide Tabs von Hand auf auto; (d) die Branches lagen nur auf dem Server, der Worker muss pushen, bevor er sich meldet.
Offen: der Weg der Fragen ist noch nicht erprobt. Geplant dort: Worker setzt das Feld question, der Teamlead liest das Board alle 60 s, die Antwort geht mit hc send zurueck.
- **2026-12-23 11:00 · Sascha** — Versuch, Ergebnis 2026-12-23 (Bericht der dortigen Sitzung): eine Frage war 14 s nach dem Setzen beim Teamlead (Abfrage alle 10 s per Shell-Schleife, 0 Token), der Worker lief 10 s nach der Antwort per hc send weiter. Nicht erprobt: hc send, waehrend der Worker arbeitet; im Bau pruefen. Tabs, die der Worker auf dem Server selbst oeffnet (Review, Bughunt), sieht die Herdr App nicht. decision (Alex, 2026-12-23): gelungen, also sofort bauen. Keine Namen von Servern, Personen oder anderen Projekten in Code, Tests, Doku und Notizen: das Repo ist oeffentlich. Tests nutzen ein nachgestelltes hc, nie den echten Server. Volle Testlaeufe einzeln: flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock nice -n 10 <befehl>.
- **2026-12-23 11:00 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 11:03 · Sascha** — decision (worker 2026-12-23), aus Code und Ticket entschieden, keine offene Frage an die Person:
1) Auf der Maschine laufen dieselben installierten Skripte (spawn.sh, close-tab.sh, reap.sh), angestossen ueber 'hc exec --on'; ein neues server.sh ist nur die Bruecke. So gelten dort dieselben Regeln, ohne sie nachzubauen.
2) settings.json: "server": {"machine": "build", "max-workers": 2, "projects": {"<Ordnername des Hauptklons>": "<Pfad des Klons dort>"}}. 'jaira roles list --json' loest ihn fuer das Projekt auf und nennt den Grund einer Ablehnung.
3) Der Worker dort startet mit '--parent ticket': das Ticket ist sein Teamlead (Feld question, report-Note), kein Socket.
4) Der Auftrag steht auf der claude-Kommandozeile statt getippt zu werden: so ueberlebt er 'Trust this folder?', das die Person beantwortet.
5) Gezaehlt werden alle lebenden Worker-Tabs der Maschine, ueber alle Projekte.
6) Nur ganze Tickets (worker) gehen auf die Maschine, keine einzelnen Lanes und kein dispatcher.
Geprueft: 'hc exec -i -- bash -ls -- args' traegt Skript und Argumente unveraendert, auch ueber hc.exe aus WSL; der Exit-Code kommt durch. Das Vertrauen fuer einen Klon gilt auch fuer seine Worktrees.
- **2026-12-23 11:10 · Sascha** — Alle Probleme aus dem Versuch (Bericht der dortigen Sitzung, 2026-12-23; dort selbst gesehen, hier nicht nachgeprueft).
START: 1. System nicht annehmen, zuerst uname. 2. hc exec startet ohne Shell: Werkzeuge in ~/.local/bin findet nur bash -lc; verschachtelte Anfuehrungszeichen gingen mehrfach schief, also ein Skript ueber stdin (hc exec -i) statt langer Befehlszeilen. 3. hc ls kennt kein --on; die Terminals dort liefert hc exec --on M bash -lc 'hc ls --json', status ist mal Objekt, mal Text. 4. Kein Klon da: Ordner, Klon, Worktree je Ticket. 5. Im frischen Klon fehlen user.name und user.email, merge.jaira.driver und jaira.forge. 6. Aelteres Board: jaira warnt bei jedem Aufruf.
TABS: 7. Mit --no-parent sieht die Person den Tab in der Herdr App nicht. Mit dem Terminal des Teamleads als parent, --label jaira.tab=<ID>/worker und --outlive-parent sieht sie ihn. 8. 'Trust this folder?' haelt den Worker an, bis die Person antwortet. 9. Ohne voreingestellten Berechtigungsmodus stellt die Person von Hand um. 10. Tabs, die der Worker dort selbst oeffnet (Review, Bughunt), sind unsichtbar. 11. hc kill <maschine>/<t> beendet, beendete Terminals bleiben bis hc rm; reap.sh kennt weder Terminals noch Worktrees dort.
FRAGEN: 12. Kein Socket zurueck; Feld question plus Shell-Schleife, 14 s hin, 10 s zurueck. 13. hc send an einen arbeitenden Worker kommt an und wird nach dem laufenden Schritt gelesen, es unterbricht nicht. 14. jaira-worker kennt den Fall 'kein erreichbarer parent' nicht, die Regel musste von Hand in den Auftrag.
LANDEN: 15. Branches blieben ungepusht auf dem Server. 16. Zwei Tickets aenderten dieselbe Changelog-Stelle.
TESTS: 17. Dort fehlen je nach Rechner node, go, jq; Tickets, die sie brauchen, laufen dort nicht.
- **2026-12-23 11:13 · Sascha** — Korrektur 2026-12-23 zu Problem 7 des Versuchs: der parent war in beiden Laeufen leer, auch ohne --no-parent; Label war nur jaira.tab. Dass der Tab dadurch sichtbar wurde, ist nicht belegt. Beobachtet: Terminals, die die Person selbst in der Herdr App geoeffnet hat, haben bei hc get ein gesetztes 'where', die per hc run gestarteten nicht. Vermutung: 'where' entscheidet, wo die App den Tab zeigt.
- **2026-12-23 11:13 · Sascha** — Sichtbarkeit in der Herdr App: 'herdr-app --skill' sagt: 'A terminal started with hc opts into the window with herdr.space=<id>. Workers without a label or a pane stay hidden.' Das erklaert die unsichtbaren Tabs des Versuchs. Ein parent geht ueber Maschinen nicht: hc dort nimmt nur eigene Terminals ('this core only runs local terminals'), mit hc.exe gegen den eigenen Rechner geprueft. Also reicht server.sh das Label herdr.space durch, und herdr-hc.sh vererbt es dort an die Tabs, die der Worker oeffnet. Ob die App das fuer eine andere Maschine im selben Space zeigt, ist ungeprueft und steht unter after-done.
- **2026-12-23 11:23 · Sascha** — Handprobe mit dem echten hc.exe gegen den eigenen Rechner als Maschine (Wegwerf-Klon): Start in 8 s, Tab stand in der Herdr App im Space des Teamleads (where gesetzt), 'Trust this repository?' erkannt und nicht angefasst, watch meldete es, answer lehnte ab. Dabei gefunden und behoben: ist claude im Tab beendet, haette die Shell die Antwort als Befehl ausgefuehrt; answer lehnt das jetzt ab. Bekannte Grenze: Give back im Cockpit startet lokal und wird fuer ein Ticket auf der Maschine von spawn.sh mit Grund abgelehnt; der Weg ist server.sh answer oder spawn.sh --on.
- **2026-12-23 11:24 · Sascha** — critique: drei Befunde in server.sh. 1) reap waehrend eines Starts findet dort noch keine Tab-Akte und loescht den Eintrag hier: Eintrag nach dem Start neu schreiben, reap laesst juengere stehen. 2) look() vergisst Gesagtes nur jede 20. Runde: sobald das Ticket wieder in einer Agenten-Lane ohne Frage ist, sofort vergessen. 3) Zugang nur fuer den Remote der Tafel und origin pruefen, nicht fuer jeden. Form sonst belassen: person-lane.sh ist die eine Regel fuer close-tab.sh und server.sh; auf der Maschine laufen die vorhandenen Skripte.
- **2026-12-23 11:25 · Sascha** — critique, zweiter Durchgang: die drei Befunde sind behoben und je mit Test belegt (TestServerStartOutlivesAReapBesideIt, TestServerWatchForgetsWhenTheTicketIsBackAtWork, nicht erreichbarer Remote 'old' im Testaufbau). Nichts Neues.
- **2026-12-23 11:25 · Sascha** — waiting: Bughunt und volle Testsuite (Agent, go test) since 12:25
- **2026-12-23 11:28 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/server.sh:465-466 - class: answer gilt als schon notiert, sobald ihr Text irgendwo im Ticket als Teilstring vorkommt; dieselbe oder eine kuerzere Antwort auf eine spaetere Frage wird nie notiert. example: auf dem Ticket steht 'answer: 1) yes, blue' von Frage 1, dann server.sh answer <ID> "1" auf Frage 2: Exit 0, gesendet, question geleert, aber keine Note. Der Worker prueft laut jaira-worker, ob die Antwort als answer:-Note am Ticket steht, und findet hoechstens die der alten Frage; Antworten sind oft nur Optionsnummern. ran: Wegwerf-Test im newServerRig (board/log enthaelt nur 'set question=', sent enthaelt die Antwort)
- **2026-12-23 11:28 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/server.sh:357-363 (record vor dem Start und nochmal danach; Zeilen 370-376 raeumen nur einen neuen Eintrag weg) - class: ein abgelehnter Start ueberschreibt den Eintrag eines Workers, der schon laeuft, mit den Angaben des neuen Versuchs (branch, machine, clone); ein Eintrag fuer eine andere Maschine wird vorher nicht geprueft. example 1: Worker laeuft auf feat/ab12cd mit ungepushtem Commit, zweiter Start mit slug 'other' endet mit Exit 3, der Eintrag sagt danach branch=feat/other, und watch meldet 'is in signoff' ohne 'is not pushed'. example 2: settings.json nennt inzwischen eine andere Maschine, der Start dort wird abgelehnt, der Eintrag zeigt trotzdem auf sie: watch, answer und reap.sh erreichen den laufenden Worker auf der ersten nicht mehr. ran: beide als Wegwerf-Test im newServerRig. read: waere der Klon auf der zweiten Maschine in Ordnung, liefe dort ein zweiter Worker, denn there_tab fragt nur die neue Maschine
- **2026-12-23 11:28 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/server.sh:335-341 - class: 'Ticket laeuft hier schon' wird nur am Branchnamen <prefix>/<slug> erkannt, nicht am Ticket; ein Worker hier auf einem anderen Branch (spawn.sh --branch, anderer slug) oder ohne eigenen Worktree (--no-worktree) wird nicht gesehen, obwohl jaira/panes/ ihn mit ticket= nennt. example: Worktree hier auf feat/colour mit ungepushtem Commit 'feat(AB12CD): work' und Eintrag ticket=AB12CD in jaira/panes, spawn.sh --on build ab12cd AB12CD worker: Exit 0, zweiter Worker startet dort vom Default-Branch ohne diese Arbeit. Die Hilfe verspricht die Ablehnung ('a ticket that has a worktree here or commits here that no remote holds'). ran: Wegwerf-Test im newServerRig fuer den anderen Branch; --no-worktree nur gelesen
- **2026-12-23 11:28 · Sascha** — hunt report: 3 findings, alle change und blocker, als Notes an 20VJQ3 | ganz gelesen: server.sh, spawn.sh, person-lane.sh, close-tab.sh, reap.sh, herdr-hc.sh, core/settings/settings.go, internal/cli/roles.go, core/role/server_test.go; nur als Diff: README, Release-Note, SKILL.md von teamlead und worker, role_test.go, settings_test.go, roles_test.go | nicht geprueft: echter Server, hc exec mit Abbruch durch --timeout, macOS und Git Bash (kein Zugriff, nur nachgestelltes hc); shipped.sha256 nicht gelesen (Pruefsummen); volle Testsuite nicht gelaufen. Der Hunter hat vor dem Lesen der Rolle einmal jaira show ausgefuehrt und kannte daher die Geschichte des Tickets; die Funde sind am Code und durch Ausfuehren belegt
- **2026-12-23 11:29 · Sascha** — bughunt: done at 9a4bef4a9 - 3 findings (3 change, 0 pre-existing) in 17 files, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/20VJQ3.md core/role/builtin/jaira-dispatcher/scripts/close-tab.sh core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh core/role/builtin/jaira-dispatcher/scripts/person-lane.sh core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-dispatcher/scripts/server.sh core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/role_test.go core/role/server_test.go core/settings/settings.go core/settings/settings_test.go core/shipped/shipped.sha256 internal/cli/roles.go internal/cli/roles_test.go
- **2026-12-23 11:30 · Sascha** — Funde der Jagd behoben, je an der Ursache: (1) answer notiert immer, die Pruefung auf 'steht schon da' ist weg; nach einem fehlgeschlagenen Senden steht die Antwort zweimal, das ist hingenommen. (2) Ein Eintrag mit anderer Maschine, anderem Klon oder Branch lehnt den Start ab, bevor etwas geschrieben wird. (3) Arbeit hier wird auch an Commits erkannt, die das Ticket nennen und auf keinem Remote liegen, und an den Tab-Akten in jaira/panes (Chats zaehlen nicht).
- **2026-12-23 11:31 · Sascha** — waiting: Bughunt Runde 2 und volle Testsuite (Agent, go test hinter der Sperre) since 12:31
- **2026-12-23 11:33 · Sascha** — bughunt: change: blocker: core/role/builtin/jaira-dispatcher/scripts/server.sh:323 - class: a ticket named by its full ULID (the "id" of 'jaira list --json') is taken for another ticket than its handle: the key is only upper-cased, never reduced to the handle, so every check that keys on it misses - the commits here (server.sh:344), the tabs here (:347), the record of a running worker (:353, read_record :315) and the tab label there (there_tab :139); spawn.sh reads the record of a remote worker by the same raw key (its 'worked on' check before a local start; read, not run). example: AB12CD runs on build, then 'spawn.sh --on build ab12cd 01MAH6DX3J94921RAQF2AB12CD worker' opens a second worker for the same ticket on the same branch and writes a second record; ran: scratch tests on the server_test.go rig: exit 0 and 2 tabs with the same slug and with another slug, exit 0 with a worker tab recorded here, exit 0 with an unpushed 'fix(AB12CD): x' here (by handle the last two are refused with exit 3)
- **2026-12-23 11:33 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/scripts/server.sh:344 - class: unpushed commits here that jaira itself counts as the ticket's (namesTicket, core/gitrepo/derive.go:124: handle or ULID anywhere in the message, any case) but that are not written '<lowercase type>(<HANDLE>)', and commits on a detached HEAD, which --branches does not list; the start is not refused and the worker there begins without that work. example: 'fix(ab12cd): x', 'Fix(AB12CD): x', 'AB12CD: x', 'fix: x' with 'Refs AB12CD' in the body, 'fix(<ULID>): x', each on branch feat/colour, and 'fix(AB12CD): x' in a detached worktree; ran: scratch test on the server_test.go rig, each one exit 0 with a tab opened, where 'fix(AB12CD): x' on a branch gives exit 3. An edge: the board's own rule is the refused form, and the commits here are not lost
- **2026-12-23 11:33 · Sascha** — hunt report: 2 findings, both change (1 blocker, 1 edge), as notes on 20VJQ3 | read whole: none new; read as a diff since 9a4bef4a9: server.sh (with its start path and helpers around it), server_test.go; shipped.sha256 changed by one checksum line, not verified; the other 14 files are unchanged | not checked: a real machine over hc, only the test rig; the finding's local-start half in spawn.sh was read, not run
- **2026-12-23 11:33 · Sascha** — bughunt: done at 2d7192709 - 2 findings (2 change, 0 pre-existing) in 17 files, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/release/notes/20VJQ3.md core/role/builtin/jaira-dispatcher/scripts/close-tab.sh core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh core/role/builtin/jaira-dispatcher/scripts/person-lane.sh core/role/builtin/jaira-dispatcher/scripts/reap.sh core/role/builtin/jaira-dispatcher/scripts/server.sh core/role/builtin/jaira-dispatcher/scripts/spawn.sh core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/role_test.go core/role/server_test.go core/settings/settings.go core/settings/settings_test.go core/shipped/shipped.sha256 internal/cli/roles.go internal/cli/roles_test.go
- **2026-12-23 11:35 · Sascha** — Funde der zweiten Jagd behoben: die volle ULID wird ueberall auf den Handle gekuerzt (handle() in server.sh, ebenso die Pruefung in spawn.sh); Commits hier zaehlen, wie jaira selbst sie zaehlt: Handle irgendwo in der Nachricht, jede Schreibweise, auch auf losgeloestem HEAD. Folge: ein ungepushter Commit eines anderen Tickets, der dieses nur nennt, lehnt den Start mit 'push first' ab; lieber das als doppelte Arbeit.

## After done

- [ ] seen by a person: ein echter Start auf dem Server aus den eigenen Einstellungen - der Tab steht in der Herdr App beim Projekt (Label herdr.space), ebenso Review- und Bughunt-Tabs des Workers; eine Frage kommt an, die Antwort kommt zurueck; reap.sh raeumt nach dem Merge auf
