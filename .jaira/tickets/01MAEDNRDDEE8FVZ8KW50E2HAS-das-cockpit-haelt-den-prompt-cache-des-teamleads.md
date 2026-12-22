---
id: 01MAEDNRDDEE8FVZ8KW50E2HAS
title: "Das Cockpit haelt den Prompt-Cache des Teamleads warm, solange Arbeit laeuft"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Teamlead und Vorarbeiter verlieren ihren Prompt-Cache nicht, waehrend Arbeit laeuft, und nutzen den Weckruf fuer einen kurzen Blick auf den Stand. Das kostet weniger als ein kalter Cache."
context: |-
  Schweigt der Teamlead laenger als eine Stunde, ist sein Prompt-Cache weg, und der naechste Zug schreibt den ganzen Kontext neu.
  Mit dem Filter (W4KK5T) wecken ihn Worker seltener. Damit laeuft der Cache oefter ab als heute.
  Idee von Alex 22.12.2026: das Cockpit prueft, wie lange der Cache noch lebt, und schickt bei etwa 10 Minuten Rest eine kleine Lagepruefung. Nicht intensiv.
  Rechnung nach API-Preisen fuer Opus 5.6 mit 200k Kontext: einmal lesen rund 0,04 Dollar, kalt neu schreiben (1 Stunde TTL) rund 1,60 Dollar. Ein Weckruf ohne Werkzeuge lohnt sich also, auch mehrmals hintereinander. Jeder Werkzeugaufruf liest den Kontext noch einmal.
  Darum sammelt das Cockpit die Lage selbst und legt sie in den Weckruf; der Agent antwortet kurz.
  Beim Vorarbeiter auf Haiku kostet ein kalter Cache nur rund einen Cent. Wichtiger ist dort ein kleiner Kontext.
  Was es gibt: core/mod/builtin/jaira-cockpit/hooks/cache.ts rechnet die Restzeit aus (Abo 60 Minuten, API-Key 5 Minuten), register.tsx hat einen Takt von 60 Sekunden, und guarded() warnt vor dem Schreiben auf einen kalten Cache.
definition-of-done: "Bleiben dem Cache etwa 10 Minuten und laeuft Arbeit (ein Worker aktiv oder eine Weiterleitung offen), schickt das Cockpit genau einen Weckruf; jeder normale Zug setzt die Uhr zurueck; Test (Entscheidung Alex 22.12.2026)"
tags:
  - cockpit
blocked-by: []
related:
  - 01MAECYV6X7JPTVMR5TYW4KK5T
  - 01MAEDCP4HME4110PWX62AYQY0
follows: 01MAECYZV0ETHTYEM3JRXT42NY
commits: []
created-at: 2026-12-22T08:25:20Z
updated-at: 2026-12-22T21:49:17Z
updated-by: Sascha
claimed-by: NX2CFP-1964664
claimed-at: 2026-12-22T20:23:41Z
outcome-what: "Das Cockpit schickt der Teamlead-Session etwa 10 Minuten vor Ablauf des Prompt-Caches einen Weckruf mit der Lage, hoechstens drei hintereinander (cacheWakes)"
outcome-why: "Ein Cache-Lesen kostet bei 200k Kontext 0,04 Dollar, das Neuschreiben 1,60"
outcome-resolves: "Der Teamlead verliert seinen Cache nicht mehr, waehrend seine Worker laufen oder eine Frage offen ist"
review-summary: "Jede Minute prüft das Cockpit in der Teamlead-Session, ob seit der letzten Antwort rund 50 Minuten vergangen sind. Wenn ja, und wenn ein eigenes Ticket (parent session = diese Session) gerade bearbeitet wird oder eine schon gesagte Frage offen hat, schickt es eine kurze Lagezeile: Tickets in Arbeit, stehende Worker, offene Fragen. Die Antwort darauf liest den Prompt-Cache und hält ihn eine weitere Stunde warm. Höchstens drei solche Zeilen hintereinander (cacheWakes, 0 = aus). Kein Weckruf bei laufendem Zug, offenem Dialog, kleinem Kontext, vollem Abo-Fenster, altem Blick aufs Board oder nach einem abgebrochenen Zug. Ob der Cache wirklich noch warm ist, schätzt das Cockpit selbst, statt den Wert von Claude Code zu lesen."
round: 4
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  blocker: DoD 3 - core/mod/builtin/jaira-cockpit/hooks/register.tsx isNudgeDue schätzt Restzeit und TTL (rateLimits nicht leer = 1 Stunde, Uhr ab Zugende) und liest $.session.usage().promptCache (isWarm, expiresAt, ttl) nicht. Meldet Claude Code ttl 5m und isWarm false, geht der Weckruf trotzdem raus und schreibt den ganzen Kontext neu, bis zu dreimal. Nachgestellt mit einem eigenen Test im Wake-Block: 1 Weckruf statt 0. Erreichbar im Abo mit FORCE_PROMPT_CACHING_5M; nicht in einer echten Session geprüft
  note: elsewhere: core/mod/builtin/jaira-cockpit/hooks/cache.ts:12 ttlMs - Band und Cache-Wächter nutzen dieselbe Schätzung der TTL, das war vor dieser Änderung schon so
  note: limit: startet der Teamlead neu, hat er eine neue Adresse; laufende Tickets nennen die alte, also kein Weckruf, bis neue Worker starten (steht so in den Notizen)
test-verdict: "pass: go test ./... RC=0 in Runde 1; nach dem Merge von feat/j5pzmf 1115 Cockpit-Tests, core/role, core/mod, core/release gruen; DoD geprueft; live drei Weckrufe, dann keiner; Fehlerpfade: abgelehnter Weckruf, Board nicht lesbar, Zug abgebrochen; schreibt keine gemeinsame Datei"
hunt-verdict: "pass: bughunt done at 859546aed, 0 change, 0 pre-existing; danach nur feat/j5pzmf eingemergt, ohne Konflikt"
review-verdict: "send-back: DoD 3 - der Weckruf geht auch dann raus, wenn Claude Code selbst den Cache als kalt oder die TTL als 5 Minuten meldet"
review-round: 3
review-verdict-gaps: |-
  blocker: DoD 3 - core/mod/builtin/jaira-cockpit/hooks/register.tsx isNudgeDue schätzt Restzeit und TTL (rateLimits nicht leer = 1 Stunde, Uhr ab Zugende) und liest $.session.usage().promptCache (isWarm, expiresAt, ttl) nicht. Meldet Claude Code ttl 5m und isWarm false, geht der Weckruf trotzdem raus und schreibt den ganzen Kontext neu, bis zu dreimal. Nachgestellt mit einem eigenen Test im Wake-Block: 1 Weckruf statt 0. Erreichbar im Abo mit FORCE_PROMPT_CACHING_5M; nicht in einer echten Session geprüft
  note: elsewhere: core/mod/builtin/jaira-cockpit/hooks/cache.ts:12 ttlMs - Band und Cache-Wächter nutzen dieselbe Schätzung der TTL, das war vor dieser Änderung schon so
  note: limit: startet der Teamlead neu, hat er eine neue Adresse; laufende Tickets nennen die alte, also kein Weckruf, bis neue Worker starten (steht so in den Notizen)
review-check: "1. cd core/mod/builtin/jaira-cockpit im Worktree jaira-0e2has  2. claude plugin test . (dauert rund 2 Minuten)  3. Am Ende steht 0 fail, und unter 'the wake that keeps the cache warm' steht nach der Korrektur auch ein Fall, in dem usage().promptCache isWarm false oder ttl 5m meldet: kein Weckruf  4. Teamlead-Session mit claude --plugin-dir <Worktree>/core/mod/builtin/jaira-cockpit starten und von dort einen Worker starten, der länger als 50 Minuten arbeitet  5. 50 Minuten nichts tippen: es erscheint genau eine Zeile 'jaira-cockpit: a look at the board that keeps your prompt cache warm' mit dem Ticket hinter 'In work', und der Teamlead antwortet mit einer kurzen Zeile ohne Werkzeug  6. Im Band steht danach wieder rund 60 Minuten Cache-Restzeit"
---

# Das Cockpit haelt den Prompt-Cache von Teamlead und Vorarbeiter warm, solange Arbeit laeuft

## Definition of Done

- [x] Bleiben dem Cache etwa 10 Minuten und laeuft Arbeit (ein Worker aktiv oder eine Weiterleitung offen), schickt das Cockpit genau einen Weckruf; jeder normale Zug setzt die Uhr zurueck; Test (Entscheidung Alex 22.12.2026)
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the wake that keeps the cache warm' > 'one wake at 10 minutes left, with the state in it, and none more for the same answer', 'every turn starts the clock over', 'an open question alone counts as work'
- [x] Der Weckruf enthaelt die Lage schon: Tickets in Arbeit, stehende Worker, offene Fragen; der Agent braucht im Normalfall keinen Werkzeugaufruf und antwortet mit einer Zeile, wenn nichts zu tun ist
  proof: texts.ts toSessionWarm; core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the wake that keeps the cache warm' > 'one wake at 10 minutes left, with the state in it, ...'
- [x] Kein Weckruf, wenn keine Arbeit laeuft, der Cache schon kalt ist oder die TTL nur 5 Minuten betraegt; Test
  proof: cache.ts nudgeDue liest promptCache (isWarm, expiresAt, ttl) aus session.usage(); core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the wake that keeps the cache warm' > 'no wake where nothing runs and nothing is asked', 'no wake where the cache lives five minutes, on a subscription too', 'no wake where the engine calls the cache cold', 'no wake where the engine says nothing of the cache', 'the clock runs from the last request, not from the end of the turn'
- [x] Eine Obergrenze fuer Weckrufe hintereinander ohne echte Arbeit ist gesetzt und einstellbar; Test
  proof: plugin.json cacheWakes (Vorgabe 3); core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the wake that keeps the cache warm' > 'at most three in a row; a turn of any other kind starts the count over'
- [-] Gilt fuer Teamlead und Vorarbeiter, nicht fuer Worker, die auf eine Abnahme warten; Test
  proof: Vorarbeiter XT42NY abgelehnt, 22.12.2026
- [x] Der Weckruf stellt keine Frage an die Person neu und verdeckt keine offene
  proof: register.tsx keepWarm nennt nur schon gesagte Fragen; core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the wake that keeps the cache warm' > 'a question not told here yet is not in it: it comes by its own line', 'no wake where a dialog waits for the person'
- [x] Kosten gemessen und notiert: Cache-Lesen durch Weckrufe gegen vermiedenes Neuschreiben an einem Arbeitstag
  proof: Notiz 'Messung vorher': 18.11.2026: 3 Weckrufe 0,11 Dollar gegen 1,01 Dollar vermiedenes Neuschreiben; nachgerechnet aus echten Transkripten
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/0E2HAS.md
- [x] Gilt nur fuer die Teamlead-Session, nicht fuer Worker, die auf eine Abnahme warten; Test
  proof: register.tsx keepWarm (parentOf === eigene Adresse); core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the wake that keeps the cache warm' > 'a session that carries a ticket is never kept warm', 'no wake where the ticket reports to another session'
- [x] Kein Weckruf in einen laufenden Zug oder offenen Dialog, bei kleinem Kontext, bei ausgeschoepftem Abo-Fenster oder altem Blick aufs Board; im Zweifel kein Weckruf; Test
  proof: register.tsx isNudgeDue direkt vor dem Senden; core/mod/builtin/jaira-cockpit/tests/board.test.ts 'the wake that keeps the cache warm' > 'no wake where ...' (14 Faelle), 'no wake where a turn starts while the board is read for it', 'no wake beside another line of the cockpit in the same minute', 'a wake the person stopped does not come again before the next answer'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] cache.ts: Regel nudgeDue (Restzeit, TTL, Kontextgroesse, Limit erreicht, Obergrenze)
- [x] board.ts: laufende Tickets aus Tabs und Liste
- [x] register.tsx: letzter Schritt der Minute, nur Eltern-Session, einmal pro Antwort, Zaehler
- [x] texts.ts, plugin.json: Weckruf-Text und Einstellung cacheWakes
- [x] Tests, Release-Note, Messung

## Progress
- **2026-12-22 10:54 · Sascha** — Der Vorarbeiter (XT42NY) ist seit 22.12.2026 abgelehnt. Alles in diesem Ticket gilt nur noch fuer den Teamlead. Startet nach KG1XQ3, weil beide dieselben Dateien des Cockpits aendern.
- **2026-12-22 19:46 · Sascha** — start (teamlead 2026-12-22): Branch feat/0e2has sitzt auf feat/j5pzmf (signoff). Bughunt nur auf den eigenen Diff ab feat/j5pzmf. Ziel ist weniger Verbrauch: miss vorher und nachher und schreibe die Zahlen ans Ticket. Findet eine Lane zum zweiten Mal einen Nachbarn derselben Regel, wird die Regel kleiner statt laenger.
- **2026-12-22 19:47 · Sascha** — parent session: uds:/run/user/1000/cc-socks/9143.sock
- **2026-12-22 19:51 · Sascha** — decision (worker 2026-12-22): 'Weiterleitung offen' stammt vom abgelehnten Vorarbeiter. Gelesen als: eine Frage steht offen am Ticket (Feld question). Teamlead-Session heisst: ihre Adresse steht als 'parent session' am Ticket. Ohne solches Ticket kein Weckruf.
- **2026-12-22 19:51 · Sascha** — decision (worker 2026-12-22): Obergrenze Vorgabe 3 (userConfig cacheWakes, 0 = aus). Gemessen an 13 Arbeitstagen: ab 3 bringt jeder weitere Weckruf fast nichts mehr.
- **2026-12-22 19:51 · Sascha** — Messung vorher (simuliert aus echten Transkripten von drei Teamlead-Sessions, 17.11.-22.12.2026, 13 Tage mit Pausen ueber 60 min; Opus 5.6: Lesen 0,20, Schreiben 1h 8,00 Dollar je MTok). 35-mal lief der Cache ab. Nur wenn ein Worker arbeitet: 3 Weckrufe, 1 kalter Cache vermieden, Kosten 0,11, gespart 1,01 Dollar. Mit dem Filter W4KK5T als Obergrenze gerechnet (gar keine Worker-Nachricht weckt mehr): 10 Weckrufe, 4 vermieden, 0,43 gegen 5,98 Dollar. Grund: meist laeuft der Cache ab, wenn gar nichts laeuft und die Person weg ist. Bei jeder Stille wecken (nicht verlangt, DoD 3 verbietet es) haette bei Obergrenze 3 74 Weckrufe, 3,59 gegen 23,21 Dollar.
- **2026-12-22 19:58 · Sascha** — Am echten Claude Code 2.1.356 geprueft (Probe-Mod, Haiku): session.info().state ist im Leerlauf 'idle', ein eigener prompt.submit startet einen Zug, und turn.complete kommt mit usage beim selben Mod an. Der Zaehler haengt daran.
- **2026-12-22 19:58 · Sascha** — Bekannte Grenzen: 1) Startet der Teamlead neu, hat er eine neue Adresse; laufende Tickets nennen die alte, also kein Weckruf bis neue Worker starten. 2) Laeuft ein Subagent der Teamlead-Session selbst, meldet Claude Code 'busy', also kein Weckruf. 3) Ein Zug ohne usage (API-Fehler, Abbruch vor der Antwort) stellt die Cache-Uhr jetzt nicht mehr neu, auch nicht fuer Band und Cache-Waechter.
- **2026-12-22 19:59 · Sascha** — critique: core/mod/builtin/jaira-cockpit/hooks/texts.ts toSessionWarm: behauptet 'The person knows the open questions' auch fuer eine Frage, die dieser Session noch nicht gesagt wurde (Wartezeit 2 min); so verdeckt der Weckruf sie. Stattdessen nur schon gesagte Fragen nennen (isMarked askedKey) und nichts ueber die Person behaupten
- **2026-12-22 20:07 · Sascha** — Live gesehen am echten Claude Code (Haiku, Fenster auf 59,5 min verkuerzt, Probe-Board): drei Weckrufe, danach keiner; jeder las rund 35k aus dem Cache, schrieb rund 160 Token neu und wurde mit einer Zeile ohne Werkzeug beantwortet. Bei 200k Kontext auf Opus 5.6 sind das rund 0,04 Dollar je Weckruf.
- **2026-12-22 20:07 · Sascha** — teamlead 2026-12-22: J5PZMF ist zurueck in Arbeit. Vor review frisches feat/j5pzmf einmergen und Cockpit-Tests erneut laufen lassen; texts.ts und dialog() moeglichst nicht anfassen.
- **2026-12-22 20:07 · Sascha** — waiting: bug hunt (subagent) since 21:07
- **2026-12-22 20:09 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:794-818 (keepWarm) mit core/mod/builtin/jaira-cockpit/hooks/register.tsx:455-457 (wake) - class: die Bedingungen des Weckrufs (Session idle, noch kein Weckruf nach dieser Antwort) werden gelesen, danach folgen viele awaits (jaira show je Ticket, Store, takeAside), und vor prompt.submit prueft sie niemand noch einmal; wokenAfter setzt wake() erst nach takeAside. examples: (a) die Person startet einen Zug, waehrend die parent-session-Notizen gelesen werden: der Weckruf geht trotzdem raus und laeuft laut Typen als eigener Zug hinter ihrem, und nudging zaehlt ihren Zug als Weckruf; (b) wird eine Frage in derselben Minute faellig (Frage ab Minute 47, Weckruf Minute 50), schickt wakeForQuestions seine Zeile ohne await, keepWarm sieht wokenAfter noch alt und schickt den Weckruf dazu: zwei Zuege statt einem. Gleiches Muster, nur gelesen: zwei eachMinute-Laeufe, die sich ueberlappen (void, kein Schutz). ran: claude plugin test auf einer Kopie der Mod mit eigenem Test: (a) Zustand busy, 1 Weckruf statt 0; (b) 2 Zeilen statt 1
- **2026-12-22 20:09 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:3279-3283 (turn.complete) - class: ein Zug mit usage stellt die Cache-Uhr auf sein Ende, auch wenn seine letzte API-Anfrage viel aelter ist; usage summiert alle Anfragen des Zuges und fehlt nur, wenn keine zaehlte. example: der Zug steht zwei Stunden in einem Dialog oder Werkzeug, dann bricht die Person mit Esc ab: lastAnswerAt = jetzt, 50 Minuten spaeter geht ein Weckruf auf einen Cache, der laengst kalt ist, und schreibt den ganzen Kontext neu. Dasselbe bei reason error nach einer frueheren gezaehlten Anfrage. Die Uhr war vorher schon so ungenau, aber erst der Weckruf gibt darauf Geld aus. Selten: danach muss die Session 50 Minuten still sein. ran: claude plugin test auf einer Kopie der Mod mit eigenem Test (busy 120 min, turn.complete isAborted mit usage): 1 Weckruf statt 0; dass ein abgebrochener Zug usage traegt, steht in den Typen (TurnCompleteFields.usage), nicht live geprueft
- **2026-12-22 20:09 · Sascha** — hunt report: 2 findings, beide change und blocker, als Notizen auf 0E2HAS | nur der Diff seit feat/j5pzmf und die Wege um ihn gelesen, wie beauftragt; kein Modul ganz gelesen | nicht geprueft: beide Faelle in einer echten Session. Der Hunter hat vor dem Lesen der Rolle einmal das ganze Ticket ausgegeben, war also nicht ohne Vorwissen
- **2026-12-22 20:09 · Sascha** — bughunt: done at a96e906aa - 2 findings (2 change, 0 pre-existing) in 5 modules, first hunt, diff since feat/j5pzmf only; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/.claude-plugin/plugin.json core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/cache.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/0E2HAS.md core/shipped/shipped.sha256
- **2026-12-22 20:10 · Sascha** — Korrektur zur Grenze 3: die Uhr fuer Band und Cache-Waechter bleibt wie vorher. Der Weckruf hat eine eigene (warmSince), die nur ein mit Antwort beendeter Zug stellt; nach Abbruch oder Fehler kommt kein Weckruf bis zur naechsten Antwort.
- **2026-12-22 20:15 · Sascha** — waiting: bug hunt Runde 2 (subagent) since 21:15
- **2026-12-22 20:21 · Sascha** — hunt report: 0 findings in Runde 2 | nur als Diff seit a96e906aa gelesen: hooks/register.tsx (wake, keepWarm, isNudgeDue, turn.complete), tests/board.test.ts, core/shipped/shipped.sha256; kein Modul ganz; claude plugin test: 1105 pass, 0 fail | nicht geprueft: die Wege in einer echten Session; dass reason 'answer' eine Antwort des Modells heisst, steht nur in den Typen von 2.1.356. Der Hunter hat vor dem Lesen der Rolle einmal das ganze Ticket ausgegeben, war also nicht ohne Vorwissen
- **2026-12-22 20:21 · Sascha** — bughunt: done at 859546aed - 0 findings (0 change, 0 pre-existing) in 3 modules, follow-up hunt, diff since a96e906aa only; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/.claude-plugin/plugin.json core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/cache.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/0E2HAS.md core/shipped/shipped.sha256
- **2026-12-22 20:23 · Sascha** — review: der Branch sitzt auf feat/j5pzmf; der eigene Diff ist git diff feat/j5pzmf...HEAD
- **2026-12-22 20:23 · Sascha** — waiting: review (run-lane.sh) since 21:23
- **2026-12-22 20:35 · Sascha** — review: Tests selbst gelaufen: claude plugin test 1115 pass, 0 fail; go test core/shipped core/mod core/release ok. Übrige DoD-Punkte am Code bestätigt, auch die Prüfung direkt vor dem Senden.
- **2026-12-22 20:35 · Sascha** — review: done at 8c303244e
- **2026-12-22 20:35 · Sascha** — review: blocker: DoD 3 - isNudgeDue (register.tsx) liest promptCache von $.session.usage() nicht. Vorschlag: isWarm, expiresAt und ttl von dort nehmen statt warmSince und rateLimits zu schätzen; fehlt der Wert, im Zweifel kein Weckruf. Laut Typen (2.1.355 und 2.1.356) rückt jede Anfrage expiresAt vor; damit könnte die eigene Uhr warmSince samt Abbruch-Sonderfall wegfallen. Vorher einmal live ansehen, ob das Feld im Abo gefüllt ist. Test: promptCache {isWarm: false, ttl: '5m'} ergibt keinen Weckruf.
- **2026-12-22 21:49 · Sascha** — Blocker der Review behoben: der Weckruf nimmt isWarm, expiresAt und ttl aus session.usage().promptCache; fehlt der Wert, kein Weckruf. Die eigene Uhr warmSince ist weg. Geblieben ist ein Schalter 'woken': ein Weckruf je Antwort, auch wenn die Person ihn mit Esc abbricht. Live auf 2.1.356 im Abo gesehen: ttl '1h' und mit FORCE_PROMPT_CACHING_5M '5m'; expiresAt rueckt mit jeder Anfrage vor, auch mit einer zwischen den Zuegen.
- **2026-12-22 21:49 · Sascha** — Basis: feat/j5pzmf e8850b1e9 mit upstream/master fa46689fa eingemergt; eigener Diff ist git diff e8850b1e9...HEAD

## After done

- [ ] Nach dem Release 0.6.14 (uebernommen von J5PZMF): im installierten Cockpit ansehen, dass mit 'message-filter: haiku' bei 'Held back:' Haiku als Grund steht und /cockpit report das Modell nennt
