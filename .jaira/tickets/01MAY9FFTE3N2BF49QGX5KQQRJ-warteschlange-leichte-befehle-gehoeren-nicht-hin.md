---
id: 01MAY9FFTE3N2BF49QGX5KQQRJ
title: "Warteschlange: leichte Befehle gehoeren nicht hinein, und langes Warten faellt auf"
status: critique
ready: true
creator: alex
assignee: Sascha
goal: Ein Befehl von Sekunden wartet nicht hinter Laeufen von Minuten.
context: "Rueckmeldung eines anderen Teamleads vom 2026-12-28. Ob ein Befehl schwer oder leicht ist, raet heute der Worker. Ein Formatierer wartete einmal rund 50 Minuten als Art 'build' in 'jaira queue'."
definition-of-done: "Die Worker- und Tester-Rolle nennen, was nicht in die Schlange gehoert (z.B. Formatierer, Linter einer Datei, einzelne schnelle Tests)"
tags:
  - roles
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T12:19:51Z
updated-at: 2026-12-28T19:27:14Z
updated-by: Sascha
claimed-by: NX2CFP-20755
claimed-at: 2026-12-28T19:16:17Z
executed-by: opus-5-6 medium
outcome-what: "'jaira queue run': kleine Laeufe warten, sobald der naechste grosse Lauf 5 Minuten wartet und neben die laufenden grossen passt (hoechstens 10 Minuten). Eine Warnzeile kommt, wenn ein Befehl dreimal so lange wartet, wie seine Art dauert. Worker- und Tester-Rolle nennen, was nicht in die Schlange gehoert."
outcome-why: "Ein Formatierer stand 50 Minuten als 'build' in der Schlange, und grosse Laeufe wurden von einem Strom kleiner Laeufe ueberholt."
outcome-resolves: "Leichte Befehle laufen direkt, zu langes Warten faellt auf, grosse Laeufe verhungern nicht. Geprueft: Gleichzeitigkeit (Entscheidung faellt weiter unter registry.lock), Fehlerwege (keine neuen), ungewoehnliche Eingaben (nie gemessen, 0 Sekunden, kein Speicherwert der Plattform), Rechte (nichts Neues von aussen)."
review-summary: none
review-gaps: "none removed; searched core/queue for an existing 'fits beside the heavy ones' check: admit does it, starved calls it instead of repeating it"
test-verdict: "pass: affected tests green (core/queue -race, internal/cli Queue* ausser den unveraenderten Stop-/Terminal-Tests mit -race; diese liefen ohne -race gruen, wintrap, release, shipped, role/shipped version, go vet GOOS=windows); DoD 1-4 im Baum geprueft; live: zwei kleine Laeufe gleichzeitig warteten 10 s auf einen ueberfaelligen grossen (3 Kerne neben Video mit 5) und starteten danach beide, exit 0; passt der grosse nicht neben das Video, startet der kleine in 0,2 s; fehlender Befehl exit 127, Schlange danach leer. Ganze Suite: nicht gelaufen (tests: affected)"
hunt-verdict: "fail: bughunt done at 868a97332, 1 blocker: nach dem Zurueckhalten starten alle kleinen Laeufe auf einmal, auch auf voller Maschine"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Warteschlange: leichte Befehle gehoeren nicht hinein, und langes Warten faellt auf

## Definition of Done

- [x] Die Worker- und Tester-Rolle nennen, was nicht in die Schlange gehoert (z.B. Formatierer, Linter einer Datei, einzelne schnelle Tests)
  proof: core/role/builtin/jaira-worker/SKILL.md:299 und core/role/builtin/jaira-role-tester/SKILL.md, Absatz zu 'jaira queue run' ('What takes seconds does not belong in the queue at all')
- [x] 'jaira queue run' warnt, wenn ein Befehl viel laenger wartet, als er nach frueheren Laeufen dauert, und nennt den Weg ohne Schlange; Test
  proof: core/queue/queue.go:89 (tooLong), internal/cli/queue.go (Meldung 'has waited for ...'); Tests TestTooLong, TestQueueWarnsOfALongWait
- [x] docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: docs/COMMANDS.md:71, core/release/notes/5KQQRJ.md
- [x] Ein grosser Lauf verhungert nicht: wartet er laenger als eine feste Zeit, starten keine kleinen Laeufe mehr vor ihm, bis er dran ist; Test
  proof: core/queue/queue.go:211 (starved), Aufruf :191; Test TestSmallRunsLetAnOverdueHeavyOneGoFirst

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 15:56 · alex** — Gesehen am 2026-12-28 bei E38458: zwei Laeufe der Art 'cockpit' (mit 3 Kernen geplant) warteten seit 15:17 ueber 38 Minuten, waehrend mehrere kleine Go-Laeufe danach starteten.
- **2026-12-28 19:18 · Sascha** — decision (worker 2026-12-28), DoD 4: Der grosse Lauf gilt nach 5 Minuten Wartezeit als ueberfaellig. Dann warten kleine Laeufe, aber nur wenn er ohne die kleinen Laeufe schon Platz haette. Passt er auch ohne sie nicht (ein Video belegt die Kerne), starten kleine weiter: ihr Warten wuerde ihm nicht helfen und widerspraeche dem Ziel. Ein kleiner wartet so hoechstens 10 Minuten: haben die laufenden kleinen bis dahin nicht aufgehoert, ist es ein Dauerlaeufer und Warten nutzt nichts. Das ist enger als der Wortlaut 'keine kleinen Laeufe mehr' - bei der Abnahme bitte ansehen.
- **2026-12-28 19:18 · Sascha** — decision (worker 2026-12-28), DoD 2: 'viel laenger' = dreimal die gemessene Dauer der Art (oder des als schwer gemerkten Befehls). Einmal eine Zeile auf stderr. Ohne Messung keine Warnung.
- **2026-12-28 19:22 · Sascha** — Verworfen: am augenblicklichen Zustand der Maschine messen, ob der grosse Lauf ohne kleine passt. Der Wert schwankt bei jedem Blick (alle 500 ms), ein einziger Blick liesse wieder einen kleinen durch. Es zaehlt nur der geplante Bedarf der laufenden grossen Laeufe.
- **2026-12-28 19:22 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 19:23 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 19:23 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 19:23 · Sascha** — waiting: bug hunt (background subagent) since 20:23
- **2026-12-28 19:24 · Sascha** — bughunt: change: blocker: core/queue/queue.go:194 (with :191 and Slot.next in try, :325) - class: time a small run spends held back for an overdue heavy one counts as time spent waiting for the machine, so its patience is used up before it ever asked the machine; every small run held for 2 minutes or more skips the cores and the memory check, and all of them start in the same moment, right as the heavy one starts; example: 12 small runs wait 3 minutes behind an overdue suite, the suite starts and fills the machine (8 of 8 cores, 100 MB free): 12 of 12 start at once, while a fresh small run is refused with 'all 8 cores are taken'; can run the machine out of memory, and docs/COMMANDS.md promises 'ten minutes with only the machine in its way (a small one: two)'; before the change nothing but the machine held a small run, so the count was right; ran: a scratch test on Slot.try with go test -overlay (12/12 started)
- **2026-12-28 19:25 · Sascha** — bughunt: change: core/queue/queue.go:228 (starved calls admit, which takes max(Expect, Used) at :172 and Used.MemMB at :167 and :222) - class: what a running heavy run takes at the moment still decides whether the overdue one 'fits', against the comment at :209 that only the plan counts; the plan is an average, so looks above it are normal, and each one lets the waiting small runs through; bites where the two plans only just fit; example: 8 cores, video planned with 5, overdue cockpit with 3: at 5.0 used the small run is held, at 5.1 it starts; ran: scratch test on admit (go test -overlay)
- **2026-12-28 19:25 · Sascha** — bughunt: change: core/queue/queue.go:191 and :214 (m.Busy = 0, m.FreeMB = m.MemMB) - class: small runs are held for an overdue heavy one that something other than small runs keeps out; each new small run then waits up to 10 minutes, for as long as that lasts, and it helps nobody; example: 8 cores, a program outside the queue takes 4, no small run is running, the overdue suite needs 6: the suite is refused ('needs 6.0 cores, 4.0 of 8 are free') and the small run is still refused after 9 minutes though 4 cores are free; beside a running video the suite never gets its own 10-minute patience, so there it lasts until the video ends; core/release/notes/5KQQRJ.md and README.md:1016 say it happens when 'only small runs are in its way'; ran: scratch test on admit (go test -overlay)
- **2026-12-28 19:25 · Sascha** — hunt report: 3 findings, all change, 1 of them a blocker, as notes on 5KQQRJ | read whole: core/queue (all platforms), internal/cli/queue.go; read as a diff only: internal/cli/queue_test.go, README.md, docs/COMMANDS.md, both SKILL.md, the release note, shipped.sha256 (its two new sums match) | not checked: Windows and macOS were read, not run; the findings were shown on admit and Slot.try, not with real processes over minutes; the hunter had run a full 'jaira show' before reading the hunt rules, so it knew the ticket's story and was not a fully blind reader
- **2026-12-28 19:25 · Sascha** — bughunt: done at 868a97332 - 3 findings (3 change, 0 pre-existing) in 2 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/queue/queue.go core/queue/queue_test.go core/release/notes/5KQQRJ.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/queue.go internal/cli/queue_test.go
- **2026-12-28 19:25 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 19:27 · Sascha** — Fund 1 (blocker) und 2 behoben: Zurueckgehaltensein zaehlt nicht mehr als Warten auf die Maschine (Test TestSmallRunsHeldBackStillWaitForTheMachine, gegen das alte Verhalten rot), und nur der Plan der grossen Laeufe zaehlt, nicht ihr Verbrauch im Augenblick.
- **2026-12-28 19:27 · Sascha** — note: limit: Fund 3 bleibt so: haelt ein Programm ausserhalb der Schlange den grossen Lauf auf, warten kleine Laeufe trotzdem, je hoechstens 10 Minuten. Fremde Last mitzurechnen liesse bei jeder Messschwankung einen kleinen Lauf durch, und der Wortlaut von DoD 4 verlangt das Warten. README und Release-Note sagen jetzt nicht mehr 'nur kleine Laeufe im Weg'.
- **2026-12-28 19:27 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
