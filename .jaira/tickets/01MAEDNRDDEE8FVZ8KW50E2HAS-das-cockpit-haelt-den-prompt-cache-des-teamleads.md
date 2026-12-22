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
updated-at: 2026-12-22T22:50:21Z
updated-by: Sascha
claimed-by: NX2CFP-1650697
claimed-at: 2026-12-22T22:05:07Z
outcome-what: "Das Cockpit schickt der Teamlead-Session etwa 10 Minuten vor Ablauf des Prompt-Caches einen Weckruf mit der Lage, hoechstens drei hintereinander (cacheWakes)"
outcome-why: "Ein Cache-Lesen kostet bei 200k Kontext 0,04 Dollar, das Neuschreiben 1,60"
outcome-resolves: "Der Teamlead verliert seinen Cache nicht mehr, waehrend seine Worker laufen oder eine Frage offen ist"
review-summary: "Volle Review bei 2b8e0ae0a, eigener Diff gegen upstream/master. Das Cockpit prüft jede Minute, ob die Teamlead-Session still ist, Claude Code ihren Prompt-Cache als warm mit 1 Stunde TTL meldet und davon noch 1 bis 10 Minuten übrig sind. Läuft dann ein Ticket, das diese Session als parent session nennt, oder wartet eines mit einer schon gesagten Frage, schickt es eine Zeile mit der Lage. Das hält den Cache eine weitere Stunde warm. Höchstens ein Weckruf je Antwort und drei in Folge (Option cacheWakes, 0 = aus). Direkt vor dem Senden wird noch einmal geprüft, ob die Session still ist und nichts anderes sie geweckt hat. Der Blocker der letzten Review ist behoben: Restzeit und TTL kommen aus session.usage().promptCache, nicht mehr aus einer Schätzung."
round: 5
back-from: review
back-by: lane
back-count: 2
review-gaps: |-
  note: edge: fix-now: core/mod/builtin/jaira-cockpit/tests/board.test.ts, Block 'the wake that keeps the cache warm' - die Tests laufen 50 bis 120 Minuten einzeln durch und liegen nah an der Grenze von 5 s je Test: auf einer stark belegten Maschine (Load 73 auf 16 Kernen) liefen 18 von 25 in den Timeout, mit höherer Grenze waren alle 25 grün; das kann die CI ohne echten Fehler rot machen. Lösung: wie der Helfer due() im Obergrenzen-Test w.cache.requestAt zurücksetzen und nur die letzten Minuten laufen, vor allem in der Liste never (14 Fälle mit go(w, 70))
  note: limit: startet der Teamlead neu, hat er eine neue Adresse; laufende Tickets nennen die alte, also kein Weckruf, bis neue Worker starten (steht so in den Notizen)
  note: elsewhere: core/mod/builtin/jaira-cockpit/hooks/cache.ts:12 ttlMs - Band und Cache-Wächter schätzen die TTL weiter aus rateLimits statt aus promptCache.ttl; war vor dieser Änderung schon so
test-verdict: "pass: go build, go vet ./core/..., go test ./... gelaufen; claude plugin test 1118 pass, 0 fail; DoD 1-10 (ohne 5) im Baum geprueft. Live auf 2.1.356 mit verkuerztem Fenster: ttl 1h drei Weckrufe, kein vierter, je rund 35k aus dem Cache gelesen; mit FORCE_PROMPT_CACHING_5M in zwei Minuten keiner. Fehlerweg: verweigerter Weckruf zaehlt nicht (Test). Zwei Zeilen in einer Minute: nur eine geht raus (Test)"
hunt-verdict: "pass: bughunt done at f2e50c0f9, 0 change, 0 pre-existing; danach nur upstream/master 8d8c9d3e5 eingemergt, das allein Release-Notes verschiebt"
review-verdict: "accept: DoD erfüllt, der Blocker der letzten Review ist behoben, kein Defekt gefunden; ein fix-now an den Tests"
review-round: 4
review-verdict-gaps: |-
  note: edge: fix-now: core/mod/builtin/jaira-cockpit/tests/board.test.ts, Block 'the wake that keeps the cache warm' - die Tests laufen 50 bis 120 Minuten einzeln durch und liegen nah an der Grenze von 5 s je Test: auf einer stark belegten Maschine (Load 73 auf 16 Kernen) liefen 18 von 25 in den Timeout, mit höherer Grenze waren alle 25 grün; das kann die CI ohne echten Fehler rot machen. Lösung: wie der Helfer due() im Obergrenzen-Test w.cache.requestAt zurücksetzen und nur die letzten Minuten laufen, vor allem in der Liste never (14 Fälle mit go(w, 70))
  note: limit: startet der Teamlead neu, hat er eine neue Adresse; laufende Tickets nennen die alte, also kein Weckruf, bis neue Worker starten (steht so in den Notizen)
  note: elsewhere: core/mod/builtin/jaira-cockpit/hooks/cache.ts:12 ttlMs - Band und Cache-Wächter schätzen die TTL weiter aus rateLimits statt aus promptCache.ttl; war vor dieser Änderung schon so
review-check: "1. cd /home/alex/projects/.worktrees/jaira-0e2has/core/mod/builtin/jaira-cockpit  2. claude plugin test . auf einer ruhigen Maschine (rund 2 Minuten): am Ende steht 0 fail  3. Teamlead-Session mit claude --plugin-dir /home/alex/projects/.worktrees/jaira-0e2has/core/mod/builtin/jaira-cockpit starten; ihr Kontext muss über 30000 Token liegen  4. Von dort einen Worker starten, der länger als 50 Minuten arbeitet  5. Nach der letzten Antwort 50 Minuten nichts tippen: es erscheint genau eine Zeile 'jaira-cockpit: a look at the board that keeps your prompt cache warm' mit dem Ticket hinter 'In work', und der Teamlead antwortet mit einer kurzen Zeile ohne Werkzeug  6. Im Band steht danach wieder rund 60 Minuten Cache-Restzeit  7. Gegenprobe: ohne laufenden Worker und ohne offene Frage 50 Minuten warten: es erscheint keine solche Zeile"
stop-after-fix: "true"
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
- **2026-12-22 21:49 · Sascha** — waiting: bug hunt Runde 3 (subagent) since 22:49
- **2026-12-22 22:03 · Sascha** — hunt report: 0 findings in Runde 3 | nur als Diff seit 859546aed gelesen: README.md, plugin.json, hooks/cache.ts (nudgeDue), hooks/register.tsx (wake, keepWarm, isNudgeDue, turn.complete), hooks/texts.ts, tests/board.test.ts, core/shipped/shipped.sha256; kein Modul ganz; was mit J5PZMF hereinkam, nur ueberflogen; claude plugin test auf einer Kopie: 1116 pass, einziger Fehler war die eigene Probe des Hunters; eigene Probe (zwei Zeilen je Minute abgelehnt): der Weckruf kommt danach trotzdem | nicht geprueft: die Wege in einer echten Session; dass expiresAt in Millisekunden steht und mit jeder Anfrage vorrueckt, ist nur in den Typen von 2.1.356 gelesen. Der Hunter hat vor dem Lesen der Rolle einmal das ganze Ticket ausgegeben, war also nicht ohne Vorwissen
- **2026-12-22 22:03 · Sascha** — bughunt: done at f2e50c0f9 - 0 findings (0 change, 0 pre-existing) in 5 modules, follow-up hunt, diff since 859546aed only; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/.claude-plugin/plugin.json core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/cache.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/0E2HAS.md core/shipped/shipped.sha256
- **2026-12-22 22:04 · Sascha** — Basis jetzt upstream/master 8d8c9d3e5 (0.6.14 schon geschnitten); eigener Diff ist git diff upstream/master...HEAD. Die Release-Note liegt weiter in core/release/notes/ ohne Version.
- **2026-12-22 22:04 · Sascha** — waiting: review (run-lane.sh) since 23:04
- **2026-12-22 22:28 · Sascha** — review: Tests: go test core/shipped core/mod core/release ok. claude plugin test im Ganzen nicht fertig geworden (board.test.ts nach 600 s abgebrochen, Load 73). Deshalb board.test.ts in Kopien geteilt: alle Tests grün, 21 davon erst mit höherem Zeitlimit; asks, cockpit, triage 407 pass. Live auf 2.1.356 im Abo gesehen: promptCache {isWarm: true, ttl: '1h'}, expiresAt in Millisekunden, rund 60 min voraus, turn.complete mit reason 'answer'.
- **2026-12-22 22:28 · Sascha** — review: done at 2b8e0ae0a
- **2026-12-22 22:28 · Sascha** — review: fix-now: board.test.ts, Block 'the wake that keeps the cache warm': nicht mehr 50 bis 120 Minuten einzeln durchlaufen, sondern w.cache.requestAt zurücksetzen (wie due()) und nur die letzten Minuten laufen; sonst Timeout bei 5 s auf belegter Maschine. Kein neues Verhalten.
- **2026-12-22 22:30 · Sascha** — stop-after-fix gesetzt (worker): nur das fix-now der Review an den Tests, kein Code der Mod, unter 50 Zeilen.
- **2026-12-22 22:50 · Sascha** — fix-now der Review behoben, nur tests/board.test.ts: der Helfer quiet() setzt die letzte Anfrage zurueck und laeuft nur die letzten Minuten. Gegengeprueft mit fuenf Mutationen (ttl, isWarm, idle, alter Blick aufs Board, woken): jede macht mindestens einen Test rot. Zeilen: 34 dazu, 31 weg, alles Tests.

## After done

- [ ] Nach dem Release 0.6.14 (uebernommen von J5PZMF): im installierten Cockpit ansehen, dass mit 'message-filter: haiku' bei 'Held back:' Haiku als Grund steht und /cockpit report das Modell nennt
