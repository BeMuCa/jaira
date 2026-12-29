---
id: 01MAY9FFTE3N2BF49QGX5KQQRJ
title: "Warteschlange: leichte Befehle gehoeren nicht hinein, und langes Warten faellt auf"
status: done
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
commits:
  - 868a973321fcb0415a8b747e7b34e81fa11f27d6
  - 44e4886e660e57faac762b744cfe850f85f57d81
  - 69e4687de2ba96d037278c182dc8d754ef68de9d
  - c9f20555903020def3a8bfa0f67d6b8e39138159
created-at: 2026-12-28T12:19:51Z
updated-at: 2026-12-28T20:38:35Z
updated-by: Sascha
claimed-by: NVV6MG-877806
claimed-at: 2026-12-28T20:21:02Z
executed-by: opus-5-6 medium
outcome-what: "'jaira queue run': kleine Laeufe warten, sobald der naechste grosse Lauf 5 Minuten wartet und neben die laufenden grossen passt (hoechstens 10 Minuten); was ein laufender grosser eine halbe Minute lang ueber seinem Plan nimmt, zaehlt mit. Kleine Laeufe ohne Geduld starten im Abstand von 5 Sekunden. Der Platz in der Schlange zaehlt den grossen Lauf mit, fuer den ein kleiner wartet. Eine Warnzeile kommt, wenn ein Befehl dreimal so lange wartet, wie seine Art dauert. Worker- und Tester-Rolle nennen, was nicht in die Schlange gehoert."
outcome-why: "Ein Formatierer stand 50 Minuten als 'build' in der Schlange, und grosse Laeufe wurden von einem Strom kleiner Laeufe ueberholt."
outcome-resolves: "Leichte Befehle laufen direkt, zu langes Warten faellt auf, grosse Laeufe verhungern nicht, und kleine warten nicht umsonst. Geprueft: Gleichzeitigkeit (Entscheidung faellt weiter unter registry.lock), Fehlerwege (keine neuen), ungewoehnliche Eingaben (nie gemessen, kein Messwert, kein Speicherwert der Plattform, Eintraege ohne steady), Rechte (nichts Neues von aussen)."
review-summary: "Full review of the whole change (the last round was too large for a delta review). 'jaira queue run' now lets a heavy run that has waited five minutes go first: small runs that come wait until it has started, ten minutes at most, and only when it fits beside the heavy ones already running. A running heavy one counts with its plan, or with the least it took over the last half minute when that is more, so a short peak does not count (new field 'steady' in 'jaira queue --json'). Small runs that waited two minutes for a full machine start five seconds apart instead of all together. A held small run counts the heavy one it waits for in its place. A command that has waited three times as long as its kind takes says so once on stderr and names the way without the queue. The worker and tester roles, the help, docs/COMMANDS.md and the release note say that a formatter, a linter of one file or a single quick test does not belong in the queue."
review-gaps: |-
  note: edge: core/queue/run_windows.go:93 with queue.go:250 - on Windows the memory of a run is its peak so far, which never goes down, so one short peak above the plan counts as steady until the run ends; small runs may then go past an overdue heavy one again for that long; fix: read the memory the job holds at the moment on Windows for steady, or leave memory out of steady there; which one is a choice; read in the code, not run on Windows
  note: limit: a small run that was never measured as heavy gets no long-wait line, also while it is held for a heavy one: jaira keeps no times of small runs to compare with
  note: limit: a program outside the queue that keeps the heavy run out holds small runs too, 10 minutes each at most; decided on the ticket
  note: limit: DoD 4 says no small runs start any more; they still do while the heavy run would not fit even without them, and after 10 minutes of waiting; decided on the ticket, for the person to confirm
test-verdict: "pass: affected tests green (core/queue, core/release, core/shipped, internal/wintrap, internal/cli -run Queue, role file test, go vet linux; core/queue vet windows and darwin); DoD 1-4 verified in the tree; built binary: two small runs held for an overdue suite show place 2 and 3 and '1 ahead; first suite', start at once when it is stopped by a kill, exit code 7 passed through, no entry left behind; four small runs on a full machine started after 2:00 at 5 s distance; the 5-minute wait was set by hand in the entry; sustained use above the plan only by unit test; whole suite: not run yet"
hunt-verdict: "pass: bughunt done at 69e4687de, 1 change, no blocker (note), 0 pre-existing"
round: 3
back-from: signoff
back-by: person
back-count: 1
review-verdict: "accept: all four definition-of-done items are met and the three points given back are fixed; no blocker, one small edge on Windows only. Tests of core/queue, the queue tests of internal/cli, internal/wintrap and the shipped-files test pass; the whole suite has not run yet (tests: affected)"
review-round: 3
review-verdict-gaps: |-
  note: edge: core/queue/run_windows.go:93 with queue.go:250 - on Windows the memory of a run is its peak so far, which never goes down, so one short peak above the plan counts as steady until the run ends; small runs may then go past an overdue heavy one again for that long; fix: read the memory the job holds at the moment on Windows for steady, or leave memory out of steady there; which one is a choice; read in the code, not run on Windows
  note: limit: a small run that was never measured as heavy gets no long-wait line, also while it is held for a heavy one: jaira keeps no times of small runs to compare with
  note: limit: a program outside the queue that keeps the heavy run out holds small runs too, 10 minutes each at most; decided on the ticket
  note: limit: DoD 4 says no small runs start any more; they still do while the heavy run would not fit even without them, and after 10 minutes of waiting; decided on the ticket, for the person to confirm
review-check: "1. cd ~/projects/.worktrees/jaira-5kqqrj && mkdir -p ~/.cache/jaira-5kqqrj/home && go build -o ~/.cache/jaira-5kqqrj/jaira ./cmd/jaira && JAIRA_TEST_MACHINE=\"8 0 16000 15000\" HOME=~/.cache/jaira-5kqqrj/home ~/.cache/jaira-5kqqrj/jaira queue run --as probe sleep 1 - it ends after a second without a message; jaira now knows that this kind takes 1s  2. JAIRA_TEST_MACHINE=\"8 0 16000 100\" HOME=~/.cache/jaira-5kqqrj/home ~/.cache/jaira-5kqqrj/jaira queue run --as probe sleep 1 - it pretends the memory is full: at once a line \"waiting, 0 ahead\", after 3 seconds a second line \"has waited for 3s, and a run of kind probe takes about 1s\" that says to run a light command directly  3. press Ctrl-C - the prompt is back  4. go test ./core/queue -run \"TestSmallRuns|TestSteady|TestAhead\" -v - all five tests say PASS; they stand for the five minutes a heavy run waits, the short peaks, the start one by one and the number ahead  5. rm -r ~/.cache/jaira-5kqqrj - the test build is gone"
given-back: 1 before round 3
---

# Warteschlange: leichte Befehle gehoeren nicht hinein, und langes Warten faellt auf

## Definition of Done

- [x] Die Worker- und Tester-Rolle nennen, was nicht in die Schlange gehoert (z.B. Formatierer, Linter einer Datei, einzelne schnelle Tests)
  proof: core/role/builtin/jaira-worker/SKILL.md:299 und core/role/builtin/jaira-role-tester/SKILL.md, Absatz zu 'jaira queue run' ('What takes seconds does not belong in the queue at all')
- [x] 'jaira queue run' warnt, wenn ein Befehl viel laenger wartet, als er nach frueheren Laeufen dauert, und nennt den Weg ohne Schlange; Test
  proof: core/queue/queue.go:100 (tooLong), internal/cli/queue.go (Meldung 'has waited for ...'); Tests TestTooLong, TestQueueWarnsOfALongWait
- [x] docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: docs/COMMANDS.md:71, core/release/notes/5KQQRJ.md
- [x] Ein grosser Lauf verhungert nicht: wartet er laenger als eine feste Zeit, starten keine kleinen Laeufe mehr vor ihm, bis er dran ist; Test
  proof: core/queue/queue.go:238 (starved), Aufruf :206 (heldFor); Tests TestSmallRunsLetAnOverdueHeavyOneGoFirst, TestSmallRunsHeldBackStillWaitForTheMachine, TestSmallRunsOutOfPatienceStartOneByOne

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
- **2026-12-28 19:27 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 19:27 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 19:27 · Sascha** — waiting: bug hunt round 2 (background subagent) since 20:27
- **2026-12-28 19:29 · Sascha** — bughunt: change: core/queue/queue.go:222 (l.Used = Load{}, read by the hold at :191) - class: small runs are held for an overdue heavy one that cannot start beside a running heavy one, because that one takes more than its plan (cores or memory): the hold looks at the plan only, the heavy run's own check at :175 and :167 at what is really taken; each new small run then waits up to 10 minutes and helps nobody, for as long as the running one stays above its plan; example: 8 cores, no small run at work, video planned with 5 cores takes 6, overdue cockpit needs 3: cockpit is refused ('needs 3.0 cores, 2.0 of 8 are free') and the small run is still held after 9 minutes, though it would start at once without cockpit; the same with a video planned with 1000 MB that takes 14000; it is the other side of the fix for finding 2 of the first hunt, and beside the known limit, which names only programs outside the queue; README.md:1017, the release note and the help of 'queue run' say 'fits beside the heavy ones that run'; ran: scratch test on admit (go test -overlay)
- **2026-12-28 19:29 · Sascha** — bughunt: change: core/queue/queue.go:194 with s.next in try (:325) - class: small runs held for an overdue heavy one all get the same start of their 2 minutes, so on a machine that stays full they all run out of patience together and skip the cores and the memory check in the same moment; before the change each one ran out 2 minutes after it came, one by one; what is left of finding 1 of the first hunt, now 2 minutes later and only when the machine stays full that long; example: 12 small runs held, the suite starts and leaves 100 MB free: 0 of 12 start at first (right), 2 minutes later 12 of 12 start at once; ran: scratch test on Slot.try with the clock moved by 2 minutes (go test -overlay)
- **2026-12-28 19:29 · Sascha** — hunt report: 2 findings, both change, no blocker, as notes on 5KQQRJ | read whole: nothing new; read as a diff since 868a97332: core/queue/queue.go, core/queue/queue_test.go, README.md, the release note, with the code around them; the other files are unchanged since | not checked: Windows and macOS, and real processes over minutes (shown on admit and Slot.try); the hunter had run a full 'jaira show' before reading the hunt rules, so it knew the ticket's story and was not a blind reader
- **2026-12-28 19:29 · Sascha** — bughunt: done at 44e4886e6 - 2 findings (2 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/queue/queue.go core/queue/queue_test.go core/release/notes/5KQQRJ.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/queue.go internal/cli/queue_test.go
- **2026-12-28 19:29 · Sascha** — testing: note: edge: beide Funde der zweiten Jagd sind kein Blocker (kein falsches Ergebnis, Wartezeit begrenzt) und bleiben als Notizen: (1) nimmt ein laufender grosser Lauf mehr als geplant, warten kleine bis 10 Minuten umsonst; (2) bleibt die Maschine nach dem Zurueckhalten 2 Minuten voll, starten die zurueckgehaltenen kleinen zusammen.
- **2026-12-28 19:29 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 19:29 · Sascha** — waiting: review (fresh agent in its own tab) since 20:29
- **2026-12-28 19:32 · Sascha** — review: done at 44e4886e6
- **2026-12-28 19:33 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 19:33 · Sascha** — report: 'jaira queue run' laesst einen grossen Lauf nach 5 Minuten vor die kleinen und warnt bei dreifacher Wartezeit; Rollen, Hilfe, Doku und Release-Note nennen, was nicht in die Schlange gehoert | signoff, context 179k of 1000k, cache warm 60 min | offen, fuer die Person: DoD 4 ist enger umgesetzt als der Wortlaut (kleine starten weiter, wenn der grosse auch ohne sie nicht passt, und nach 10 Minuten) - bei der Abnahme bestaetigen; 3 edge- und 3 limit-Notizen im Review; whole suite: not run yet
needs you: DoD 4 bestaetigen oder zurueckgeben
jaira: 5KQQRJ todo -> signoff · branch: feat/5kqqrj · commits: 868a97332..44e4886e6 (2) · gates: ok · notes: 6 · verdict: accept: all four definition-of-done items are met, no blocker
- **2026-12-28 19:35 · Sascha** — decision (teamlead 2026-12-28): DoD 4 gilt in der engeren Form: kleine Laeufe starten weiter, wenn der grosse auch ohne sie nicht passt, und nach 10 Minuten. Das Ziel, dass ein grosser Lauf nicht verhungert, ist erreicht, und niemand wartet umsonst.
- **2026-12-28 19:35 · Sascha** — Given back from signoff: beheben:
- note: edge: core/queue/queue.go:222 - the hold looks only at the plan of the running heavy runs, while the overdue one is checked against what they really take: with a video planned at 5 of 8 cores but taking 6, a cockpit run of 3 cores cannot start and small runs are still held, up to 10 minutes each, for nothing; confirmed with a probe on admit; fix needs a rule that ignores short peaks
- note: edge: core/queue/queue.go:194 with :325 - small runs held together get the same start of their 2 minutes, so on a machine that stays full they all skip the cores and memory check in the same moment; fix: let only one go per look once patience is over
- note: edge: core/queue/queue.go:239 (Ahead) - a held small run counts only small runs ahead of it, so it says "waiting, 0 ahead; suite has waited long and goes first", and 'jaira queue' shows it at place 1; the reason is right, the number is not; fix: count the heavy run it is held for
angenommen:
- note: limit: a small run that was never measured as heavy gets no long-wait line, also while it is held for a heavy one: jaira keeps no times of small runs to compare with
- note: limit: a program outside the queue that keeps the heavy run out holds small runs too, 10 minutes each at most; decided on the ticket
- note: limit: DoD 4 says no small runs start any more; they still do while the heavy run would not fit even without them, and after 10 minutes of waiting; decided on the ticket, for the person to confirm
- **2026-12-28 19:36 · Sascha** — cockpit: given back to nobody for sure - the old worker runs in no Herdr tab any more; branch feat/5kqqrj is the ticket's worktree's, worktree ~/projects/.worktrees/jaira-5kqqrj; reports to this session (no parent session noted on the ticket); spawn.sh failed: nd gave no answer before the 5s were up
herdr-hc.sh: hc send may have worked all the same, or a person's unfinished draft holds it up: look before you repeat it; tab 5KQQRJ/worker is open
- **2026-12-28 19:37 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 19:57 · Sascha** — Die 3 Kanten der Rueckgabe: (1) neues Feld 'steady' am Eintrag: das Geringste, was ein Lauf in der letzten halben Minute nahm; liegt es ueber dem Plan, zaehlt es, eine kurze Spitze nicht. (2) Nach Ablauf der 2 Minuten startet nur ein kleiner Lauf je 5 Sekunden. Zeit statt 'schon gemessen', damit ein Lauf ohne Messwert die anderen nicht aufhaelt. (3) Ahead zaehlt den grossen Lauf mit, fuer den der kleine wartet.
- **2026-12-28 19:57 · Sascha** — waiting: go test ./internal/cli -run Queue (Hintergrund, Maschine mit Load 32 auf 4 Kernen) since 19:57
- **2026-12-28 20:00 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 20:00 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 20:00 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 20:01 · Sascha** — waiting: bug hunt round 3 (background subagent) since 20:00
- **2026-12-28 20:03 · Sascha** — bughunt: change: core/queue/queue.go:250 (with :388, fed by core/queue/run_windows.go:58 and :93, and core/queue/run_unix.go:342) - class: Steady.MemMB is taken for what a run holds on to, but the memory reading it is the least of can be above that for good: on Windows jobUsage hands over the PEAK of the job, which never goes down, so one short peak of memory above the plan counts as steady until the run ends; on Linux and macOS it is the sum of rss, which counts shared pages once per process (browser, node workers). starved then says the overdue heavy run does not fit, and small runs go past it again, although it would start as soon as they are gone; beside a running heavy one it has no 10-minute patience either; docs/COMMANDS.md and the release note promise 'the least it took' and 'without short peaks'; example: 16000 MB, 9000 free, 8 cores, video planned with 5 cores and 3000 MB peaked once at 15500 on Windows, small runs on 3 cores, overdue cockpit (3 cores, 1000 MB): without the small runs cockpit starts, yet the small run is not held (heldFor -1; with a reading of 3000 it is held); no blocker: needs a memory peak above the plan, and the old order comes back only while that heavy run lasts; ran: scratch test on admit and heldFor (go test -overlay); that the Windows value is the peak: read, not run
- **2026-12-28 20:03 · Sascha** — hunt report: 1 finding, change, no blocker, as a note on 5KQQRJ | read whole: nothing new; read as a diff since 44e4886e6: core/queue/queue.go, core/queue/queue_test.go, internal/cli/queue.go, docs/COMMANDS.md, the release note, with the measuring code around them (load.go, learn.go, run_unix.go, run_windows.go); the other files are unchanged since | not checked: nothing run on Windows or macOS (go vet for Windows is clean), no real processes over minutes, internal/cli tests not run; the hunter had run a full 'jaira show' before reading the hunt rules, so it knew the ticket's story and was not a blind reader
- **2026-12-28 20:04 · Sascha** — bughunt: done at 69e4687de - 1 finding (1 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/queue/queue.go core/queue/queue_test.go core/release/notes/5KQQRJ.md core/role/builtin/jaira-role-tester/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/queue.go internal/cli/queue_test.go
- **2026-12-28 20:04 · Sascha** — testing: note: edge: der Fund der dritten Jagd bleibt als Notiz: unter Windows ist der Speicherwert eines Laufs sein Hoechstwert, eine einzige Spitze ueber dem Plan gilt dort bis zu seinem Ende als 'steady', und kleine Laeufe gehen dann wieder vor. Kein Blocker.
- **2026-12-28 20:05 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 20:05 · Sascha** — waiting: review (fresh agent in its own tab) since 20:05
- **2026-12-28 20:21 · Sascha** — waiting: go test ./internal/cli -run Queue in two parts (review, in line behind other runs of the machine)
- **2026-12-28 20:34 · Sascha** — review: given back 1: fixed - starved (core/queue/queue.go:249) counts a running heavy run with the least it took in the last half minute when that is above its plan, so small runs are no longer held for nothing and a short peak does not count; TestSteadyIsWithoutPeaks and the 'steadily takes more' cases of TestSmallRunsLetAnOverdueHeavyOneGoFirst
- **2026-12-28 20:34 · Sascha** — review: given back 2: fixed - admit (core/queue/queue.go:172 and :209) lets the next small run out of patience start only five seconds after the last one; TestSmallRunsOutOfPatienceStartOneByOne
- **2026-12-28 20:34 · Sascha** — review: given back 3: fixed - Ahead (core/queue/queue.go:267) counts the heavy run a small one is held for, so it says 1 ahead and place 2; TestAhead
- **2026-12-28 20:34 · Sascha** — review: done at 69e4687de
- **2026-12-28 20:34 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 20:35 · Sascha** — report: die 3 Kanten der Rueckgabe behoben: kleine Laeufe warten nicht mehr umsonst neben einem grossen, der dauerhaft mehr als geplant nimmt; nach 2 Minuten starten sie im Abstand von 5 Sekunden; der Platz zaehlt den grossen Lauf mit | signoff, context 155k of 1000k, cache warm 60 min | offen, fuer die Person: Abnahme, dazu eine Kante nur unter Windows (Speicherspitze gilt bis zum Ende des Laufs als steady); whole suite: not run yet
jaira: 5KQQRJ in-progress -> signoff · branch: feat/5kqqrj · commits: 868a97332..69e4687de (3) · gates: ok · notes: 4 · verdict: accept: all four definition-of-done items are met and the three points given back are fixed
- **2026-12-28 20:36 · Sascha** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
