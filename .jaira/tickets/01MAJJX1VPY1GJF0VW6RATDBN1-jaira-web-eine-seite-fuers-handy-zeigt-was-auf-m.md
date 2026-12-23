---
id: 01MAJJX1VPY1GJF0VW6RATDBN1
title: "jaira web: eine Seite fuers Handy zeigt, was auf mich wartet, mit Accept und Give back"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
context: |-
  Am Handy laesst sich ein Ticket heute nicht bequem annehmen oder zurueckgeben. Idee einer Person am 2026-12-24.
  Was geprueft ist:
  - Die Claude-App zeigt Mods nicht: laut Doku laeuft ein Mod ueber Remote Control auf dem Rechner und zeichnet nur in dessen Terminal (code.claude.com/docs/en/plugins/mods/overview, Tabelle 'Where mods run'). '/cockpit workers' geht dort als Text.
  - Ein Terminal am Handy zeichnet das Cockpit, ist aber sehr schmal.
  - Ein Artifact auf claude.ai ginge, kostet aber Tokens bei jeder Aktualisierung, veraltet dazwischen, und ein Knopf dort merkt sich die Entscheidung nur.
  Vorschlag: eine Seite in 'jaira web', eine Spalte 'Wartet auf mich'. Je Ticket die Notizen nach blocker, edge, limit, elsewhere, die Empfehlung, und die Knoepfe Accept und Give back mit einem Feld fuer den Grund. Aufruf ueber ein privates Netz, etwa von einem Rechner, der immer laeuft.
  Offen:
  - Berk fuehrt die Tickets zu jaira web; PB664F ('Braucht dich': Fragen im Browser beantworten) ist nah dran. Zusammenlegen oder darauf aufbauen? Erst mit Berk klaeren.
  - jaira web hoert heute nur auf 127.0.0.1. Wie kommt das Handy hin, und wer darf druecken? Accept ist die Entscheidung einer Person, kein Agent darf sie ueber die Seite treffen.
  - Nach Accept startet im Cockpit die Sitzung fuer den Pull Request, nach Give back ein Worker. Wer tut das, wenn die Seite drueckt?
tags: []
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T23:13:39Z
updated-at: 2026-12-23T23:30:50Z
updated-by: Sascha
goal: "Eine Person oeffnet am Handy eine Seite von jaira web und sieht, welche Tickets auf sie warten, mit Notizen und Empfehlung. Erster Schnitt: nur lesen."
claimed-by: NX2CFP-4150571
claimed-at: 2026-12-23T23:17:20Z
---

# jaira web: eine Seite fuers Handy zeigt, was auf mich wartet, mit Accept und Give back

## Definition of Done

- [-] <A checkable statement, readable by someone who was not here>
  proof: Platzhalter der Vorlage, die Punkte 2-8 sind die Kriterien
- [x] jaira web hat eine eigene Seite 'Waiting for me' unter einer eigenen Adresse, verlinkt von der bestehenden Seite: alle Tickets in Personen-Lanes (human, signoff) aller Boards, die der Person zugewiesen sind, aelteste zuerst; Filter Alle/Abnahme/Fragen; Test
  proof: core/web/ui/src/pages/waiting; TestWebWaitingListsMyTicketsOfEveryBoard, TestWaitingPageAndEmptyAnswer, waiting.test.ts 'the filter'
- [x] Jede Karte zeigt Handle, Titel, Lane, Wartezeit, den Stand der Definition of Done, offene Notizen nach blocker/edge/limit/elsewhere farbig wie im Cockpit, die Empfehlung falls eine am Ticket steht, und bei einer Frage deren Text; Test
  proof: WaitingCard.svelte; waiting.test.ts 'notes: the four classes', 'a card carries goal, what, why', 'the recommendation', 'waited'
- [x] Bei 360 px Breite scrollt nichts seitlich, Text ist mindestens 15 px, Tippflaechen mindestens 44 px, hell und dunkel lesbar; mit Screenshot geprueft
  proof: Chromium 360x740 hell und dunkel, 49 echte Tickets und 4 Beispiele: scrollWidth 360, kleinste Schrift 15,2 px, keine Tippflaeche unter 44 px, Text-Kontrast ab 4,5; Screenshots angesehen
- [x] Die Seite schreibt nichts: kein Accept, kein Give back, kein neuer schreibender Endpunkt; jaira web hoert weiter nur auf 127.0.0.1 (Entscheidung Teamlead 2026-12-24)
  proof: TestWaitingPageAndEmptyAnswer (405 auf jede Schreibmethode), TestListenIsLoopback; im Browserlauf nur GET
- [x] Eine Notiz am Ticket haelt fest, was Aufruf vom Handy ueber einen privaten Proxy heute verhindert (Host-/Origin-Pruefung) und welche Wege es fuer Accept und Give back gibt; gebaut wird davon nichts
  proof: Notiz 'Wege fuer Accept und Give back vom Handy' an diesem Ticket
- [x] core/release/notes/ATDBN1.md und jaira web --help nennen die Seite; core/web/ui/dist ist neu gebaut
  proof: core/release/notes/ATDBN1.md, Long-Text in internal/cli/web.go, dist aus npm run build, zweiter Build gleich
- [x] jaira web --allow-host <name> laesst genau diesen Hostnamen fuer Lesezugriffe zu, damit ein privater Proxy (z.B. tailscale serve) auf dem Server die Seite ans Handy reicht; ohne das Flag bleibt alles wie heute, gelauscht wird nur auf 127.0.0.1, und Schreibzugriffe ueber den fremden Host werden weiter abgelehnt; Tests fuer erlaubt, falscher Host, Schreiben (Entscheidung Teamlead 2026-12-24)
  proof: Server.guard in core/web/web.go; TestAllowHostReadsAndNeverWrites, TestParseAllowHost, TestWebRefusesABadAllowHost
- [x] Die Seite zeigt ein Ticket wie das Acceptance-Fenster des Cockpits: oben die Ampel gruen/gelb/rot mit ihrem ersten Grund nach derselben Regel wie lightOf in jaira-cockpit/hooks/board.ts, dann Ziel, Was, Warum, dann die Notizen mit denselben Zeichen (blocker rot, edge gelb, limit weiss, elsewhere blau) in derselben Reihenfolge; Test, der beide Regeln an denselben Beispielen vergleicht (Entscheidung Alex 2026-12-24)
  proof: cardsOf in pages/waiting/model/waiting.ts ruft lightOf/gapItems des Cockpits; waiting.test.ts 'light: ...' (14 Beispiele) und 'every reason reads as in the cockpit'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] guard: --allow-host laesst einen Hostnamen nur lesen, Tests
- [x] GET /api/waiting: Tickets aller Boards in Personen-Lanes, mir zugewiesen, aelteste zuerst, Tests
- [x] Seite /waiting: Karten, Filter, Notizen ueber gapItems des Cockpits, Tests
- [x] Screenshots 360 px hell und dunkel, Messung Breite/Schrift/Tippflaechen
- [x] Hilfe, README, COMMANDS.md, Release-Notiz, dist, Notiz Wege fuer Accept/Give back

## Progress
- **2026-12-23 23:17 · Sascha** — Teamlead 2026-12-24: erster Schnitt nur lesen, fuer heute Nacht freigegeben. Spaetestens 02:15 pushen, was gruen ist, Stand als Notiz; der Rechner geht um 02:30 aus. Kein PR, kein Merge: PB664F und die anderen Web-Tickets gehoeren Berk, das Zusammenlegen klaeren die Personen morgen. Last klein halten: nice -n 19, GOMAXPROCS=4 go test -p 2.
- **2026-12-23 23:17 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 23:17 · Sascha** — Teamlead 2026-12-24: die Person braucht die Seite in den naechsten Tagen am Handy, mit jaira auf einem Server. Darum gehoert --allow-host in diesen Schnitt. Die Notiz aus der Definition of Done zum Handy-Zugriff beschreibt dann nur noch die Wege fuer Accept und Give back. Klickbarer Entwurf (nur Anordnung, Daten erfunden): /tmp/claude-1000/s/504289119844/scratchpad/phone/index.html
- **2026-12-23 23:18 · Sascha** — Entscheidungen Worker: Seite unter /waiting, gleicher Svelte-Build (App waehlt nach Pfad), ein neuer GET /api/waiting. Schreiben ueber den --allow-host-Namen ist im guard abgelehnt, nicht pro Route.
- **2026-12-23 23:19 · Sascha** — Alex 2026-12-24: die Funktionen des Cockpits uebernehmen, die Ampel ist Pflicht. Fuer diesen Schnitt nur die Anzeige. Der naechste Schnitt bringt ok / fix / ticket je Notiz und Execute wie executionOf; die Seite so bauen, dass das ohne Umbau dazukommt. Entwurf aktualisiert, gleicher Pfad.
- **2026-12-23 23:20 · Sascha** — Idee Alex 2026-12-24, naechster Schnitt: die Seite loest das Cockpit aus. Die Seite legt die Entscheidung (Ticket, Kopf des Branches, ok/fix/ticket je Notiz, Text) lokal ab; das Cockpit auf demselben Rechner nimmt sie und fuehrt sein eigenes Execute aus, samt Worker- oder PR-Tab, und schreibt das Ergebnis zurueck, das die Seite zeigt. So gibt es die Regeln nur einmal. Offen: wer gedrueckt hat (Name aus dem privaten Netz oder einmalige Kopplung des Handys), was ohne laufendes Cockpit passiert (bleibt sichtbar liegen), doppeltes Druecken, Ticket seit dem Anzeigen geaendert. Nicht in diesem Schnitt bauen.
- **2026-12-23 23:23 · Sascha** — Ampel und Notiz-Klassen: die Seite importiert lightOf/gapItems/snapshotOf direkt aus jaira-cockpit/hooks/board.ts, statt sie nachzubauen; GET /api/waiting liefert dafuer lanes- und show-JSON. Folge: aendert jemand diese Funktionen, meldet CI web-dist ein veraltetes dist. Die Worte der Gruende sind kopiert, waiting.test.ts vergleicht sie mit texts.ts.
- **2026-12-23 23:29 · Sascha** — Teamlead 2026-12-24 00:27: die Frist 02:15 entfaellt, der Rechner bleibt an. Gruendlich fertig machen; KZ1CGZ baut direkt darauf auf.
- **2026-12-23 23:29 · Sascha** — Wege fuer Accept und Give back vom Handy (nichts davon gebaut). Heute verhindert guard in core/web/web.go jedes Schreiben: Host muss loopback sein, der --allow-host-Name darf nur GET/HEAD, und ein weitergereichter Schreibzugriff mit umgeschriebenem Host wird an X-Forwarded-*/Forwarded/X-Real-Ip erkannt.
1. Proxy-Identitaet: tailscale serve setzt Tailscale-User-Login; jaira web laesst Schreiben nur fuer ein eingetragenes Login zu. Klein, aber jeder lokale Prozess, auch ein Agent, kann den Header faelschen.
2. Passkey/Face ID (WebAuthn): jede Entscheidung wird am Handy signiert, jaira prueft gegen einen hinterlegten Schluessel. Braucht https und einen festen Hostnamen, beides liefert tailscale serve. Einziger Weg, bei dem ein Agent auf dem Server nicht druecken kann; darum die Empfehlung.
3. Nur vormerken: die Seite schreibt eine Notiz, ausgefuehrt wird am Rechner. Kein Rechteproblem, aber nichts geht ohne Rechner weiter.
Offen in jedem Fall: wer nach Accept den Pull Request und nach Give back den Worker startet, heute tut das nur das Cockpit.
- **2026-12-23 23:29 · Sascha** — Grenzen: 'waits' zaehlt ab der letzten Aenderung des Tickets, jaira haelt nicht fest, wann es in die Lane kam; eine spaetere Notiz setzt die Zeit zurueck. Ein Ticket ohne assignee zeigt das Cockpit, diese Seite nicht (DoD: 'der Person zugewiesen'). Auf einem Server ohne den Worktree des Tickets heisst die Bughunt-Pruefung 'unknown', die Ampel ist dann hoechstens gelb, wie im Cockpit.
