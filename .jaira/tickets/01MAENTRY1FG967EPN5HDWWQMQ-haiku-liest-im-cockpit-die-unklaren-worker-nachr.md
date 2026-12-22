---
id: 01MAENTRY1FG967EPN5HDWWQMQ
title: Haiku liest im Cockpit die unklaren Worker-Nachrichten und haelt Zwischenstaende zurueck
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Der Teamlead wird fuer deutlich weniger Zwischenstaende geweckt, ohne dass mehr Fragen oder stehende Arbeit untergehen."
context: |-
  Der Filter aus W4KK5T entscheidet ohne Modell und weckt bei allem Unklaren. Gemessen an 1634 Nachrichten aus sechs Projekten haelt er nur 120 von 886 Zwischenstaenden zurueck.
  Regeln und Haiku zusammen liessen in MB7WNH nur 197 unnoetige Weckrufe uebrig, uebersahen dafuer 14 bis 18 von 395 Nachrichten, bei denen Arbeit steht, und 4 bis 6 von 320 Fragen. 12 der 18 und 5 der 6 haette die Zeile 'needs you:' gefangen; W4KK5T macht sie zur Pflicht.
  Alex will Haiku gleich dazunehmen (22.12.2026). Es ersetzt den Vorarbeiter (XT42NY) fuer diese Entscheidung: kein eigener Tab, kein Gedaechtnis, ein Aufruf je unklarer Nachricht.
  Ein Aufruf ueber claude dauert etwa 4 bis 6 Sekunden. Zahlen und Anweisung: docs/WORKER-MESSAGE-EVAL.md, private Daten in ~/.local/share/jaira-measure.
definition-of-done: "Haiku liest nur, was die Regeln weder klar als Zwischenstand noch als Weckgrund erkennen; 'needs you:', Fragen, Fehler und Tickets mit question, in human oder signoff wecken ohne Modell; Test"
tags:
  - cockpit
blocked-by: []
related: []
follows: 01MAECYV6X7JPTVMR5TYW4KK5T
commits: []
created-at: 2026-12-22T10:47:53Z
updated-at: 2026-12-22T15:40:47Z
updated-by: Sascha
claimed-by: NX2CFP-2258047
claimed-at: 2026-12-22T13:59:03Z
outcome-what: "Mit \"message-filter\": \"haiku\" in ~/.jaira/settings.json liest Haiku im Cockpit jede Worker-Nachricht bis 2000 Bytes, die die Regeln unklar lassen, in einer einzelnen Anfrage ueber $.model.complete (hooks/haiku.ts). Nur das Wort FILE von Haiku 5 oder neuer haelt sie zurueck, alles andere und alles Laengere weckt. 'Held back:' und /cockpit report nennen Regel oder Modell. Ausgeliefert wird es abgeschaltet."
outcome-why: Die Regeln allein hielten nur 120 von 886 Zwischenstaenden zurueck; der Rest kostete je einen vollen Zug des Teamleads.
outcome-resolves: "Gemessen an 2121 alten Nachrichten: 478 bis 483 statt 120 von 886 unnoetigen Weckrufen gespart, keine Frage und keine stehende Arbeit zusaetzlich verpasst. Klasse der Funde behoben: nichts wird gekuerzt beurteilt; Modellnamen nur ab Version 5; Reihenfolge nach Ankunft; shipped-Liste vollstaendig. Geprueft: Gleichzeitigkeit, Fehlerpfade, Eingaben, Rechte unveraendert. Offen: DoD 4 (Alex) und 12 (Blick ins Terminal)."
review-summary: none
review-gaps: "nichts entfernt; gesucht nach vorhandener Kuerzung (digest.ts clip schneidet nach Zeichen, nicht nach Bytes, und nur das Ende ab) und nach vorhandenem Modellaufruf (reasonPrompt, classifyPrompt: andere Frage, anderer Zeitpunkt); isHaikuOn liest settings.json wie writeMetrics in register.tsx"
test-verdict: "fail: core/shipped lacks haiku.ts (TestEveryInstalledFileIsAShippedVersion); cockpit 1038/1038 green, live check ok"
hunt-verdict: "fail: bughunt done at 5bab0616c, 3 change (1 blocker: a long message loses its middle before Haiku judges it), 1 pre-existing"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Haiku liest im Cockpit die unklaren Worker-Nachrichten und haelt Zwischenstaende zurueck

## Definition of Done

- [x] Haiku liest nur, was die Regeln weder klar als Zwischenstand noch als Weckgrund erkennen; 'needs you:', Fragen, Fehler und Tickets mit question, in human oder signoff wecken ohne Modell; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'waiting for you' > 'what the rules or the ticket decide is never put to Haiku', 'an unclear message Haiku files is held back...'
- [x] Haiku antwortet nur wecken, ablegen oder unsicher; unsicher, Fehler, Zeitueberschreitung und fehlendes Netz wecken; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'waiting for you' > 7 tests 'an unclear message wakes the teamlead where ...' (WAKE, unsure, more than the word, no answer in time, no network, call refused, Haiku 4.5)
- [x] Gemessen mit genau dieser Reihenfolge an den Daten aus HN9YXE und MB7WNH, vor dem Einbau: uebersehene Fragen, uebersehene stehende Arbeit, gesparte Weckrufe, Kosten; Zahlen am Ticket
  proof: note 'Messung (DoD 3, 9)': verpasst 0 zusaetzlich, 478/483 statt 120 von 886 gespart, 0,066 USD je 623 Anfragen
- [ ] Alex hat die gemessenen Zahlen gesehen und dem Einschalten zugestimmt
- [x] Zurueckgehaltenes steht wie in W4KK5T unter 'Held back', mit der Angabe, ob Regel oder Haiku entschied; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'waiting for you' > 'an unclear message Haiku files is held back, and says that Haiku did, by the model's name'; filter.ts heldLabel, heldOf
- [x] Haiku heisst der Alias, also immer die neueste Version, nie 4.5; das benutzte Modell ist nachlesbar
  proof: core/mod/builtin/jaira-cockpit/hooks/haiku.ts HAIKU, isMeasured; core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'what Haiku is asked' > 'an older Haiku and any other model file nothing, a later Haiku does'; /cockpit report nennt das Modell
- [x] Eine Einstellung schaltet Haiku im Filter ab, dann gilt W4KK5T unveraendert; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'waiting for you' > 'without the setting nobody is asked, and unclear wakes as before'; core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'what Haiku is asked' > 'it is asked only where the settings say so'
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/DWWQMQ.md
- [-] Haiku wird als einzelne Anfrage ueber $.model.complete gefragt, nicht als Claude-Code-Session: kein Tab, keine Werkzeuge, kein CLAUDE.md, kein Verlauf; eine Anfrage bleibt unter 3000 Token, lange Nachrichten werden dafuer gekuerzt; Test und gemessene Tokenzahl am Ticket (Frage Alex 22.12.2026)
  proof: decision (teamlead 2026-12-22): statt Kuerzen wecken; ersetzt durch den Punkt 'Eine einzelne Anfrage ... ohne Kuerzen'
- [x] Akzeptanzregel: ein unnoetiger Weckruf ist besser als eine verlorene Nachricht; nur das Wort FILE allein legt ab, jede andere Antwort weckt; Test mit leerer, falscher und zusaetzlicher Antwort
  proof: core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'what Haiku is asked' > 'only the one word files a message'; core/mod/builtin/jaira-cockpit/tests/board.test.ts 'waiting for you' > 'it says more than the word'
- [x] Eingaben: leer, sehr lang, Emoji und Kyrillisch, CRLF bleiben unter der Grenze oder wecken ohne Haiku; zwei Nachrichten gleichzeitig stoeren sich nicht; Test
  proof: core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'what Haiku is asked' > 'whatever a message is written in, the request stays under 3000 tokens or is not sent'; core/mod/builtin/jaira-cockpit/tests/board.test.ts 'waiting for you' > 'two messages at once are each judged by their own answer', 'a message that waited for Haiku stays behind one that came after it'
- [ ] seen by a person: die Zeile 'Held back:' im Cockpit nennt im Terminal lesbar, wie viele Nachrichten Regel und Haiku zurueckhielten, z. B. 'K7P2QX 2 (1 by rule, 1 by Haiku)'
- [x] Eine einzelne Anfrage ueber $.model.complete ohne Kuerzen: kein Tab, keine Werkzeuge, kein CLAUDE.md, kein Verlauf, unter 3000 Token; was zu lang ist, weckt den Teamlead ohne Haiku; Test mit langer Nachricht, in deren Mitte eine Frage oder ein Halt steht
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'waiting for you' > 'a message too long for Haiku wakes unasked, whatever stands in its middle', 'an unclear message Haiku files...' (Anfrage ohne tools und from); core/mod/builtin/jaira-cockpit/tests/triage.test.ts 'what Haiku is asked' > 'whatever a message is written in, the request stays under 3000 tokens or is not sent'; gemessen Mitte 689, hoechstens 1692 Token

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] read filter, digest, triage and the measurement of HN9YXE and MB7WNH
- [x] write the Haiku request (prompt, cut, reading of the answer) as a pure module
- [x] measure rules first, Haiku on unclear only, through $.model.complete; tune on one part, report the untouched part
- [x] wire it into sorted(): off by default, every failure wakes, mark who held it
- [x] show in Held back and /cockpit report whether rule or Haiku held it, and the model
- [x] tests, README, release note, gates

## Progress
- **2026-12-22 13:52 · Sascha** — Teamlead 22.12.2026: gestartet auf Wunsch von Alex, waehrend 2AYQY0 noch vor signoff steht. feat/dwwqmq setzt auf feat/2ayqy0 (52e982da3) auf, dessen Commits gehoeren nicht hierher. Zuerst messen (DoD 3), dann einbauen, aber abgeschaltet ausliefern. DoD 4 (Alex stimmt den Zahlen zu) ist eine Frage an Alex in signoff und haelt den Bau nicht auf. Der Commit mit .jaira/lanes/in-progress.md ist vom Teamlead und Absicht: jaira schreibt diese Datei sonst in jedem Worktree neu, und die Aenderung sperrt den Wechsel nach signoff.
- **2026-12-22 13:59 · Sascha** — parent session: uds:/run/user/1000/cc-socks/1003991.sock
- **2026-12-22 14:05 · Sascha** — decision: Haiku bekommt eine eigene kurze Anweisung (hooks/haiku.ts), nicht die aus HN9YXE: dort war 'PR wartet auf Review' und 'Ticket in signoff' anders gefragt, und die Regeln haben Fragen schon aussortiert. Geschrieben nach Ansicht nur der einen Haelfte (HN9YXE-Training, MB7WNH A/B/E); D, F, C und HN9YXE-Test blieben beim Schreiben ungelesen
- **2026-12-22 14:17 · Sascha** — Messung (DoD 3, 9), Regeln zuerst, Haiku nur bei Unklarem, Anfrage wortgleich wie im Cockpit ueber $.model.complete, claude-haiku-5-5. 
MB7WNH, 1634 Nachrichten: 511 unklar. Verpasst (von 737, die wecken muessen): Regeln 1, mit Haiku 1 (dieselbe, haelt die Regel). Fragen 0 von 320, stehende Arbeit 0 von 395. Unnoetige Weckrufe von 886: Regeln 766, mit Haiku 408 und 403 in zwei Laeufen. Gespart 478 und 483 statt 120.
HN9YXE, 487 Nachrichten: 112 unklar. Verpasst 0 von 220. Unnoetige Weckrufe von 267: Regeln 210, mit Haiku 132 und 126.
Unter den unklaren waren 86, die wecken muessen (13 + 73): Haiku legte in keinem Lauf eine ab. 60 davon liegen in Daten, die beim Schreiben der Anweisung nicht angesehen wurden (HN9YXE-Test, Projekte C D F).
Kosten: 0,066 USD fuer 623 Anfragen (Schaetzung von Claude Code), rund 0,0001 USD je Nachricht. Token je Anfrage samt Antwort: Mitte 689, hoechstens 1692. Zeit: Mitte 0,65 bis 0,8 s, 95 % unter 4 s.
Lauf 1 hatte 25 Abbrueche nach 10 s, Lauf 3 216, weil der Rechner ueberlastet war; sie wecken, Lauf 3 zaehlt deshalb nur fuer 'nichts verpasst'. Grenze: Markierung stammt von Opus. Skripte privat in ~/.local/share/jaira-measure/dwwqmq (ask.ts, score.py, parts.py)
- **2026-12-22 14:17 · Sascha** — waiting: cockpit test suite (own background run) since 15:17
- **2026-12-22 14:44 · Sascha** — critique: nichts offen. Stehen gelassen: lange Nachrichten verlieren die Mitte vor Haiku (DoD 9 verlangt das Kuerzen; Fragen und Fehlerworte suchen die Regeln vorher im ganzen Text); setzt jemand waehrend der hoechstens 10 s von Haiku eine Frage ans Ticket, meldet sie der Minutentimer
- **2026-12-22 14:48 · Sascha** — testing: live in Claude Code 2.1.355 mit der echten Schnittstelle, Kopie des Mods mit vier erfundenen Nachrichten. An: Fortschritt haelt claude-haiku-5-5 (0,8 s), 'eine Stimme ist auszuwaehlen' weckt, Regel und 'needs you:' ohne Modell. Ohne Einstellung: nur die Regel haelt. Ohne Netz: beide unklaren wecken nach rund 2 s
- **2026-12-22 14:48 · Sascha** — waiting: bug hunt agent und eigener Testlauf (Cockpit in 9 Teilen, go test in 3) since 15:48
- **2026-12-22 15:11 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/haiku.ts:54 (cutForHaiku), Aufruf register.tsx:343 - class: jede unklare Nachricht ueber 2000 Bytes (Kyrillisch ab etwa 1000 Zeichen), deren wichtige Stelle in der Mitte steht: die Mitte wird entfernt, Haiku urteilt ueber einen Text ohne sie, und FILE haelt die ganze Nachricht zurueck. HAIKU_RULES sagt nichts dazu, was bei 'middle left out' gilt. example: 28 Zeilen Fortschritt, dazwischen 'the work is paused here until Berk has merged VW1WB1 into master' -> kindOf unclear, Haiku FILE, der Teamlead wird nicht geweckt. ran: echtes Haiku mit wortgleicher Anfrage (nur Zeitgrenze 60 s), 3 solche Saetze, Englisch (rund 3000 Zeichen) und Russisch (rund 1430 Zeichen), je 3 Laeufe: 18 von 18 FILE; dieselben Saetze in kurzer, ungekuerzter Nachricht: 9 von 9 WAKE
- **2026-12-22 15:11 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/haiku.ts:68 (isMeasured) - class: Haiku-Namen, in denen die Version vor dem Wort steht, gelten als gemessen; ausgeschlossen wird nur 'haiku-4'. example: 'claude-3-5-haiku-20241022', 'us.anthropic.claude-3-5-haiku-20241022-v1:0', 'claude-3-haiku-20240307' und 'claude-4.5-haiku' ergeben true, ihr FILE legt also ab. ran: node, isMeasured auf diese Namen. Kein Blocker: nicht geprueft, ob ein Anbieter den Alias heute so beantwortet
- **2026-12-22 15:11 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:312 (sorted) mit keep :280 - class: das Warten auf Haiku (bis 10 s) laesst eine spaetere Nachricht zum selben Ticket die fruehere ueberholen; at wird vor dem Warten gesetzt, keep legt aber nach dem Warten vorn ab. Betroffen: /cockpit report ('newest first'), die Zeit in listReports (filter.ts, reports[0].at) und die letzte Zeile im Workers-Tab (register.tsx:1646). example: 'step 3 of 5' wartet auf Haiku, 'testing done' kommt danach und ist sofort abgelegt; der Bericht nennt danach 'step 3 of 5' als 1 of 2, also als neueste. ran: Test in einer Kopie, Haiku-Antwort angehalten, zweite Nachricht 1,1 s spaeter. Vor der Aenderung lag dazwischen nur jaira show
- **2026-12-22 15:11 · Sascha** — bughunt: pre-existing: core/mod/builtin/jaira-cockpit/hooks/register.tsx:299 - class: eine Nachricht einer anderen Session, die einen <task-notification>-Block zitiert, wird nur nach dem Zitat beurteilt und auch nur das Zitat wird aufgehoben; der Text darum geht verloren, 'needs you:' eingeschlossen. example: 'needs you: start the test server for T8QS1Y ...' und darunter ein zitierter Block mit 'testing done. Waiting: bug hunt agent.' -> held back by rule, /cockpit report zeigt nur das Zitat. blame: 86da7c4354 (vor dem Ticket), Haiku ist auf dem Weg nicht beteiligt. ran: Test in einer Kopie, origin peer, ohne message-filter
- **2026-12-22 15:11 · Sascha** — hunt report: 4 Funde (3 change, davon 1 blocker; 1 pre-existing), alle als Notizen hier | ganz gelesen: haiku.ts, filter.ts, triage.ts, digest.ts, frame.ts, Release-Note; register.tsx NICHT ganz: Zeilen 40-900, 1395-1440, 2930-3180 und der Diff, der Rest (Panes, Accept, Give back, Threads) nur per Suche; texts.ts, types, README, shipped.sha256 und in-progress.md nur als Diff oder Dateiliste, Tests nur um die Haiku-Faelle | nicht geprueft: ob die Engine Zustellungen nacheinander abarbeitet und ob 10 s Warten im Hook die Eingabe der Person aufhaelt; ganze Testsuite nicht zu Ende gelaufen (Zeitgrenze). Nicht unbefangen: das Ticket samt Notizen war vor der Skill-Anweisung schon gelesen. Erster Haiku-Lauf mit 10 s Grenze: 36 von 36 abgebrochen (Rechner unter Last), zweiter mit 60 s beantwortet alle
- **2026-12-22 15:11 · Sascha** — bughunt: done at 5bab0616c - 4 findings (3 change, 1 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md README.md core/mod/builtin/jaira-cockpit/hooks/filter.ts core/mod/builtin/jaira-cockpit/hooks/haiku.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/triage.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/triage.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/DWWQMQ.md core/shipped/shipped.sha256
- **2026-12-22 15:13 · Sascha** — testing: class: eine Datei, die jaira installiert, fehlt in core/shipped/shipped.sha256; example: haiku.ts war beim Schreiben der Liste noch nicht in git; fix: scripts/shipped-history.sh --write nach git add, am Ende noch einmal pruefen
- **2026-12-22 15:13 · Sascha** — question an den Teamlead: DoD 9 verlangt, lange Nachrichten fuer Haiku zu kuerzen. Der Bughunt zeigt: steht das Wichtige in der weggelassenen Mitte, legt Haiku ab (18 von 18). In der Messung war nur 1 von 623 Anfragen zu lang.
1) Zu lange Nachrichten gehen ungelesen an den Teamlead, DoD 9 wird so umformuliert (Recommended): nichts geht verloren, kostet fast nichts, weniger Code
2) In Stuecke teilen und jedes einzeln fragen: haelt auch lange Zwischenstaende zurueck, mehr Aufrufe und Code
3) Kuerzen wie jetzt: eine wichtige Stelle in der Mitte kann untergehen
- **2026-12-22 15:14 · Sascha** — waiting: Antwort des Teamleads (parent session) zu langen Nachrichten since 16:14
- **2026-12-22 15:19 · Sascha** — go test: TestUpdateTwoWritersAtOnce und TestReapTearsDownWhatTheSetupBuilt/hangs fallen hier wegen Zeitgrenzen unter Last (0,03 s CPU, 14 bis 60 s Wartezeit); auf /dev/shm ist der erste gruen. Der Zweig aendert keine Go- und keine Shell-Datei gegenueber 18ad5a171. Die uebrigen Go-Pakete waren gruen
- **2026-12-22 15:38 · Sascha** — decision (teamlead 2026-12-22): Variante 1. Zu lange Nachrichten (ueber 2000 Bytes) gehen ohne Haiku an den Teamlead, nichts wird gekuerzt. Grund: Alex' oberste Regel, keine Frage geht verloren; so lang war 1 von 623. Einschalten bleibt bei Alex, Standard ist aus
