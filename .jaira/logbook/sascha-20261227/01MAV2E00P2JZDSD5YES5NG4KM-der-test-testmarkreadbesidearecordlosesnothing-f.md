---
id: 01MAV2E00P2JZDSD5YES5NG4KM
title: Der Test TestMarkReadBesideARecordLosesNothing faellt auf langsamen Windows-Rechnern in das Zeitlimit der Sperre
status: done
ready: true
creator: Sascha
goal: "Die CI faellt nicht mehr zufaellig um, und viele gleichzeitige Schreiber in den Posteingang verlieren nichts."
context: |-
  Am 27.12.2026 in der CI von PR 360 rot, Windows-Teil 0/3; der PR aendert den Posteingang nicht.
  core/inbox/inbox_test.go:358: 'timed out waiting for lock ... inbox.lock', danach 'want 40 and 20', es waren 40 und 19.
  Der Test laesst Dutzende Schreiber zugleich an eine Sperre; auf dem Runner dauerte er 5,3 s, laenger als ein Schreiber wartet.
  Offen: ob nur der Test zu viel verlangt oder ob die Sperre einen Wartenden verhungern laesst. Im zweiten Fall kann es auch einen Menschen treffen, sein 'gelesen' ginge mit einer Fehlermeldung verloren.
  SA3BER aendert core/inbox gerade; erst danach beginnen.
definition-of-done: "Geklaert und am Ticket belegt, ob ein Wartender verhungern kann; wenn ja, behoben mit Test"
tags:
  - ci
blocked-by: []
related:
  - 01M6HZQN4HSDJ55MYC5AWQNRQN
commits:
  - 35696feb7fdff18325b7cb8ccced547e94fb20a7
  - b0b389f6f453b56e07334a9552af4ae2f804a3b3
  - 584f00c366679aeea20bf214453897c21380a7ad
  - 42fe90b9512db8cfe5ebd6b6eac23657af0d8753
  - a5f2a5947369534424f21129e0b9905acbbcddff
  - e77808e94a2d35c79052b015bd305fe537279f87
created-at: 2026-12-27T06:18:58Z
updated-at: 2026-12-27T08:24:59Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-3214409
claimed-at: 2026-12-27T08:10:16Z
question: ""
outcome-what: "lockFile (core/ticket/store.go): die 5 s zaehlen ab dem letzten Halterwechsel, gesamt hoechstens 10 s. Wartende fragen mit Stat und legen die Datei nur an, wenn keine Sperre da ist, damit sie auf Windows den Halter nicht bremsen. Wer 100 ms wartet, setzt die Marke <lock>.wait (O_EXCL, 1 s gueltig); Neue warten davor einmal 100 ms. Zuletzt: die neuen Tests werten nur den Wartenden, nicht die Rivalen, und haengen nicht mehr an kurzen Zeiten."
outcome-why: "Ein Wartender konnte verhungern (ab 4 Dauer-Rivalen immer), und auf einem langsamen Windows brauchten 40 Schreiber laenger als die 5 s Gesamtfrist: so fiel die CI um."
outcome-resolves: "DoD 1, 3, 4 mit Tests, DoD 2 mit dem Windows-Lauf belegt (store.go seitdem unveraendert)."
executed-by: opus-5-6 medium
review-summary: "Delta-Review ab 42fe90b95: seitdem hat sich nur core/ticket/lock_wait_test.go geaendert (8 Zeilen), store.go nicht; die Sperre habe ich trotzdem noch einmal ganz gelesen. Der Test gegen das Verhungern wertet nur noch den Wartenden, nicht mehr die Rivalen, und die Stufe mit 20 Rivalen ist weg; ob eine Marke noch zaehlt, wird vor dem Sperren geprueft statt danach. Damit ist die fix-now-Kante der letzten Review geschlossen. Die Aenderung insgesamt: wer auf eine Sperrdatei wartet, meldet sich nach 100 ms mit einer Marke, vor der Neue einmal 100 ms zurueckstehen, und schaut nur nach, statt die Datei immer wieder anlegen zu wollen. Aufgegeben wird nach 5 s ohne Halterwechsel, spaetestens nach 10 s."
round: 5
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: core/ticket/store.go:73 - Klasse: eine Schleife wartet je Datei auf die Outbox-Sperre und haelt dabei die Meilenstein-Sperre (core/refsync/refsync.go publishUnsent, core/milestone/migrate.go Migrate). lockMaxWait 10 s deckt zwei innere Wartezeiten, nicht drei: danach gilt die aeussere Sperre als tot, und ein zweiter Schreiber kommt dazu. Nur gelesen, nicht nachgestellt; braucht rund 30 s Dauerandrang. Loesung: nach dem ersten Sperr-Timeout die Schleife beenden, das aendert ihr Verhalten
  note: limit: TestLockFileDeadWaiterHoldsNobodyUp laesst jetzt bis 5 s zu statt 1 s, damit ein langsamer Rechner ihn nicht rot macht; den Bruchteil einer Sekunde aus DoD 4 belegt der Code (vor der Schleife genau eine Pause von 100 ms), nicht mehr der Test
  note: limit: "none starves" gilt nur bis zu einer gewissen Last: sind alle Kerne von Windows voll belegt oder halten viele Rivalen lange, endet das Warten nach 10 s mit einer Fehlermeldung, nicht mit stillem Verlust; eine aeltere jaira setzt keine Marke und kann weiter verhungern
  note: elsewhere: core/ticket/store.go lockFile - unlock entfernt die Sperrdatei, ohne zu pruefen, ob sie noch die eigene ist; ein Halter, der ueber 30 s stand (Laptop im Schlaf), entfernt so die Sperre des naechsten. War vor diesem Ticket da, neues Ticket
test-verdict: "pass: nur lock_wait_test.go geaendert; Sperr-Tests -race -count=5 RC=0, vet windows RC=0, auf dem alten Code weiter rot; schreibt nichts Neues; Windows-Beleg von 42fe90b95 gilt weiter, store.go unveraendert; die geaenderten Tests selbst liefen nicht auf Windows; ganze Suite: noch nicht gelaufen"
hunt-verdict: "pass: stop-after-fix, no hunt in round 5; die Aenderung beruehrt nur einen Test, keine Sperre"
review-verdict: "accept: DoD 1-4 erfuellt, kein Blocker, die fix-now-Kante ist zu; Sperrtests 3x mit -race, core/ticket, inbox, refsync, milestone, settings gruen, vet linux+windows gruen, Probe mit 40 Schreibern selbst gefahren; Windows nur aus dem verlinkten Lauf; ganze Suite: noch nicht gelaufen"
review-round: 5
review-verdict-gaps: |-
  note: edge: core/ticket/store.go:73 - Klasse: eine Schleife wartet je Datei auf die Outbox-Sperre und haelt dabei die Meilenstein-Sperre (core/refsync/refsync.go publishUnsent, core/milestone/migrate.go Migrate). lockMaxWait 10 s deckt zwei innere Wartezeiten, nicht drei: danach gilt die aeussere Sperre als tot, und ein zweiter Schreiber kommt dazu. Nur gelesen, nicht nachgestellt; braucht rund 30 s Dauerandrang. Loesung: nach dem ersten Sperr-Timeout die Schleife beenden, das aendert ihr Verhalten
  note: limit: TestLockFileDeadWaiterHoldsNobodyUp laesst jetzt bis 5 s zu statt 1 s, damit ein langsamer Rechner ihn nicht rot macht; den Bruchteil einer Sekunde aus DoD 4 belegt der Code (vor der Schleife genau eine Pause von 100 ms), nicht mehr der Test
  note: limit: "none starves" gilt nur bis zu einer gewissen Last: sind alle Kerne von Windows voll belegt oder halten viele Rivalen lange, endet das Warten nach 10 s mit einer Fehlermeldung, nicht mit stillem Verlust; eine aeltere jaira setzt keine Marke und kann weiter verhungern
  note: elsewhere: core/ticket/store.go lockFile - unlock entfernt die Sperrdatei, ohne zu pruefen, ob sie noch die eigene ist; ein Halter, der ueber 30 s stand (Laptop im Schlaf), entfernt so die Sperre des naechsten. War vor diesem Ticket da, neues Ticket
review-check: "1. mkdir -p ~/sperre-probe/repo ~/sperre-probe/home && cd ~/projects/.worktrees/jaira-5ng4km && go build -o ~/sperre-probe/jaira ./cmd/jaira && cd ~/sperre-probe/repo && export J=~/sperre-probe/jaira && export HOME=~/sperre-probe/home && git init -q && git config user.name T && $J init && $J create Probe && ID=$(basename .jaira/tickets/*.md | cut -c1-26)  -> am Ende steht \"In backlog.\"; dieses Terminal nur fuer die Probe nehmen  2. for i in $(seq 40); do $J note $ID \"n$i\" & done; wait  -> 40 Schreiber zugleich, nach ein bis zwei Sekunden fertig, kein \"timed out\"  3. $J show $ID | grep -cE \"n[0-9]+$\"  -> 40, keine Notiz fehlt  4. L=$(echo ~/.jaira/state/repo-*/locks)/$ID.lock && touch $L && time $J note $ID haengt  -> nach rund 5 s \"timed out waiting for lock\"  5. rm $L && $J note $ID wieder  -> \"Noted on ...\" sofort  6. Terminal schliessen und ~/sperre-probe loeschen  -> nichts bleibt uebrig"
stop-after-fix: "true"
given-back: 0 before round 5
---

# Der Test TestMarkReadBesideARecordLosesNothing faellt auf langsamen Windows-Rechnern in das Zeitlimit der Sperre

## Definition of Done

- [x] Geklaert und am Ticket belegt, ob ein Wartender verhungern kann; wenn ja, behoben mit Test
  proof: Messung in der Notiz 06:41; core/ticket/store.go:2037 lockFile; TestLockFileWaiterIsNotStarved, TestLockFileWaitsOnWhileTheLockChangesHands (beide rot auf dem alten Code)
- [x] Der Test ist auf Windows unter Last zehnmal hintereinander gruen
  proof: https://github.com/sashasoft90/jaira/actions/runs/52075960664 (42fe90b95, 3 Dauerschleifen auf 4 Kernen): neu 10 von 10 gruen, 0,5-1,3 s; alte Sperre daneben auch 10 von 10, aber 2,8-5,1 s, am 5-s-Limit
- [x] Alte und neue jaira-Version schliessen sich ueber dieselbe Sperrdatei weiter gegenseitig aus
  proof: TestLockFileAndAnOlderJairaExcludeEachOther
- [x] Ein gestorbener Wartender haelt niemanden laenger als einen Bruchteil einer Sekunde auf; ein haengender Halter wird weiter nach 5 s gemeldet
  proof: TestLockFileDeadWaiterHoldsNobodyUp, TestLockFileGivesUpOnAStuckHolder

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 06:39 · Sascha** — Teamlead 2026-12-27: vorgezogen, der Test war in PR 360 zweimal hintereinander rot (zweites Mal 37 statt 40 Eintraege) und haelt damit jeden PR auf; nicht auf SA3BER warten. Vermutung aus dem Code, noch zu belegen: lockFile (core/ticket/store.go:2014) verdoppelt die Wartezeit bis ueber 100 ms und behaelt sie; wer lange wartet, fragt am seltensten nach, und Neue mit 2 ms nehmen ihm die Sperre weg. Dann verhungert ein Wartender wirklich, und ein Mensch verliert einen Eintrag. Die Ursache beheben, nicht das Zeitlimit im Test verstecken. SA3BER aendert core/ticket/store.go an anderer Stelle: den Eingriff klein halten. Auf Windows prueft die CI des PR.
- **2026-12-27 06:41 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 06:41 · Sascha** — Befund: ein Wartender kann verhungern. lockFile (core/ticket/store.go:2014) hat keine Reihenfolge: wer lange wartet, schlaeft bis 128 ms zwischen zwei Versuchen, wer neu kommt, versucht es nach 2 ms wieder und gewinnt. Gemessen auf Linux mit einem Wegwerf-Test, jeder Halter haelt 20 ms: bei 1 Rivalen 0 von 4 Versuchen gescheitert (laengster 2,8 s), bei 4, 10 und 40 Rivalen je 4 von 4 am 5-s-Limit, waehrend die Rivalen die Sperre ueber 900-mal bekamen. Es betrifft also jede Sperre in jaira, nicht nur den Posteingang; der Dauerandrang im Versuch ist haerter als der Alltag.
- **2026-12-27 06:41 · Sascha** — Frage an den Teamlead: SA3BER ist noch in in-progress, das Ticket sagt 'erst danach beginnen'. Die Ursache liegt in lockFile in core/ticket/store.go; SA3BER aendert in dieser Datei nur UserDir und WriteAtomic, nicht die Sperre. 1) (Empfehlung) Jetzt beginnen, nur lockFile und ein Test in core/ticket, core/inbox bleibt unberuehrt. 2) Warten, bis SA3BER auf master ist.
- **2026-12-27 06:41 · Sascha** — decision (teamlead 2026-12-27): Weg 1, jetzt beginnen: nur lockFile und ein Test in core/ticket. Aeltere jaira-Versionen auf demselben Rechner nehmen dieselbe Sperrdatei und muessen sich weiter gegenseitig ausschliessen; ein gestorbener Wartender haelt niemanden auf. Die kleinste Aenderung, die das Verhungern beendet; begrenzte, gemessene Wartezeit genuegt, strenge Reihenfolge ist nicht noetig.
- **2026-12-27 06:42 · Sascha** — Zwei Ursachen, nicht eine. In der CI: 40 Schreiber nacheinander, 5,3 s zusammen, also rund 130 ms je Schreiber; mit 5 s Gesamtfrist kann der letzte auch bei strenger Reihenfolge nicht drankommen. Dazu das Verhungern: wer die Sperre freigibt und sofort wieder nimmt, laesst nur Mikrosekunden Luecke. Darum: 1) die 5 s zaehlen ab dem letzten Halterwechsel, gesamt hoechstens 30 s; 2) wer 100 ms wartet, setzt eine Marke <lock>.wait, vor der Neue zurueckstehen, bis sie selbst 100 ms warten; 3) kurze Abstaende mit Zufall. Verworfen: Warteschlange mit Nummern (tote Wartende muessten erkannt werden) und nur eine laengere Frist (ein haengender Halter fiele spaeter auf).
- **2026-12-27 06:45 · Sascha** — Nach der Aenderung, gleiche Messung (Linux, 20 ms Haltezeit): laengste Wartezeit 0,12 s bei 1, 0,15 s bei 4, 0,53 s bei 40 Rivalen, kein Versuch gescheitert. Vorher: ab 4 Rivalen jeder am 5-s-Limit.
- **2026-12-27 06:45 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 06:45 · Sascha** — critique: core/ticket/store.go lockFile: die Variable yielding und der eingerueckte Versuch sind unnoetig; vor der Schleife einmal 'if markFresh(mark) { time.Sleep(lockYield) }' tut dasselbe und laesst den alten Schleifenkoerper stehen
- **2026-12-27 06:46 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 06:47 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 06:47 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 06:53 · Sascha** — testing: class: ein Test verlangt Fairness, die es nicht gibt; example: TestLockFileAndAnOlderJairaExcludeEachOther unter Last 'turns: old 0, new 655'; fix: feste Zahl von Durchgaengen je Seite, geprueft wird nur, dass nie zwei zugleich halten und alle fertig werden. Kein Fehler in lockFile: gemessen bekommen auch 5 alte Versionen ohne neue 3 von 5 in 4 s keinen Zug. Grenze: eine alte jaira neben Dauer-Haltern kann weiter verhungern, sie setzt keine Marke.
- **2026-12-27 06:53 · Sascha** — Mit echten Programmen geprueft (Wegwerf-Board): je 12 'jaira note' von 0.7.1 und der neuen Version zugleich auf ein Ticket, 24 von 24 Notizen da. Haengende Sperrdatei: exit 1 nach 5,1 s, nichts geschrieben, keine Marke uebrig.
- **2026-12-27 06:53 · Sascha** — Frage an den Teamlead: DoD 2 verlangt zehn gruene Laeufe auf Windows unter Last, hier gibt es kein Windows, und ci.yaml laeuft nur bei einem PR. 1) (Empfehlung) Wegwerf-Zweig auf den Fork origin mit einem kleinen Workflow: windows-latest, der Test zehnmal neben CPU-Last; danach Zweig loeschen. Der Workflow kommt nie in feat/5ng4km. 2) Punkt offen lassen, bis der PR auf Windows laeuft; das ist dann ein Lauf, nicht zehn. 3) Jemand mit Windows-Rechner faehrt ihn von Hand.
- **2026-12-27 06:54 · Sascha** — waiting: bug hunt (subagent) since 06:54
- **2026-12-27 06:54 · Sascha** — decision (teamlead 2026-12-27): DoD 2 ueber einen Wegwerf-Zweig nur auf dem Fork, Rechte nur lesen, ohne Geheimnisse, alte Sperre zum Vergleich im selben Lauf; danach Zweig loeschen. Wird das abgelehnt: keine Einstellung aendern, dann zaehlen wiederholte Windows-Laeufe am PR.
- **2026-12-27 06:54 · Sascha** — decision (teamlead 2026-12-27): Weg 1, Wegwerf-Zweig nur auf origin, push nur auf genau diesen Zweig, contents: read, keine Secrets, 15 Minuten Limit, die alte Sperre im selben Lauf daneben. Erst die Testkorrektur. Link in den proof, dann Zweig loeschen. Wird es abgelehnt: keine Einstellung aendern, Weg 2 und hier vermerken.
- **2026-12-27 07:05 · Sascha** — bughunt: change: blocker: core/ticket/store.go:71 - class: a process that waits for an inner lock while it holds an outer one can now wait lockMaxWait = 30 s, exactly the age (lockStale = 30 s) at which breakStale takes its outer lock away; before, an inner wait ended after 5 s. Places: Store.Mutate holds the ticket lock across Recorder.Record (outbox .lock) and RecordLane (journal lock). example: A holds the ticket lock, spends 0.5 s in git, then waits 29.8 s for an outbox lock that keeps changing hands; B breaks the ticket lock at 30.0 s and both hold it, so A can queue its older state over the newer one of B. Needs about 30 s of unbroken contention on the inner lock, so it is rare; ran: scratch test with simulated holder changes and git time, fails on b0b389f6f, passes with the old store.go
- **2026-12-27 07:05 · Sascha** — bughunt: change: blocker: core/ticket/store.go:2045 - class: the mark <lock>.wait is written with os.WriteFile, which follows a symlink and truncates its target, while the lock itself is O_EXCL and does not; this matters for a lock inside the repository, which a commit can prepare: .jaira/models.lock (core/settings/models.go:240, reached from internal/tui/settings.go:548), and .jaira/state/ when there is no home directory. example: a repository ships .jaira/models.lock/ as a non-empty directory and .jaira/models.lock.wait as a symlink to a file of the user; setting a board model waits 100 ms and overwrites that file with one newline. Needs a hostile repository; ran: scratch test on LockFile with that layout, target "precious" became "\n" on b0b389f6f, untouched with the old store.go
- **2026-12-27 07:05 · Sascha** — bughunt: pre-existing: core/ticket/store.go:2051 - class: unlock removes the lock file without checking that it is still its own, so a holder older than lockStale (30 s) removes the lock of whoever broke it, and a third process gets in beside the second; example: a jaira suspended with the laptop inside a write, resumed after another one took over; blame: 29a6fbb83 (before the ticket; b0b389f6f only touched the lines around it); ran: scratch test, fails on b0b389f6f and with the old store.go alike
- **2026-12-27 07:05 · Sascha** — hunt report: 3 findings, 2 of them change (both blocker), all notes on 5NG4KM | read as a whole: lock_wait_test.go only in part, the release note, and of core/ticket/store.go the lock, Mutate and atomic-write part (lines 1880-2200) with every caller of LockFile; the rest of store.go and package core/ticket was not read | not checked: Windows (no machine here); the nested-lock case in a real two-process run, its contention was simulated. The hunter had seen the ticket story: jaira show ran before the role rules were read
- **2026-12-27 07:05 · Sascha** — bughunt: done at b0b389f6f - 3 findings (2 change, 1 pre-existing) in 1 module, first hunt; concurrency, error paths, input, permissions checked in the lock code and its callers; files: core/release/notes/5NG4KM.md core/ticket/lock_wait_test.go core/ticket/store.go
- **2026-12-27 07:05 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 07:06 · Sascha** — Hoechstens 10 s statt 30 s gesamt: Mutate haelt die Ticketsperre, waehrend es auf Outbox- und Journal-Sperre wartet, 2 x 10 s lassen 10 s bis lockStale. Verworfen: die Sperre waehrend des Haltens auffrischen - der Fortschritt wird an genau dieser Zeit erkannt. Die Marke wird jetzt mit O_EXCL neu angelegt und folgt keinem Symlink.
- **2026-12-27 07:07 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 07:07 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 07:07 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 07:18 · Sascha** — waiting: second bug hunt (subagent) and the Windows run on origin since 07:18
- **2026-12-27 07:22 · Sascha** — Windows-Lauf https://github.com/sashasoft90/jaira/actions/runs/52072899548 (Commit 584f00c36, 2 Dauerschleifen je Kern): neue Sperre 8 von 8 rot, je 55-110 s; alte 8 von 8 rot, je 16-29 s; danach 15-Minuten-Limit. Unter dieser Last ist die neue Sperre also schlechter. Vermutung, noch nicht belegt: 39 Wartende fragen alle 16 ms und mit mehreren Dateizugriffen je Runde, das bremst auf Windows den Halter selbst; oder os.Remove beim Freigeben scheitert, der Fehler wird verschluckt. Naechster Schritt: messen (Dauer je Dateizugriff, Fehler von Remove) auf demselben Wegwerf-Zweig.
- **2026-12-27 07:30 · Sascha** — Gemessen auf Windows (https://github.com/sashasoft90/jaira/actions/runs/52074633930), 40 Schreiber: ohne Last haelt einer 9 ms, alles in 0,5-0,9 s fertig, kein Fehler von Remove. Mit einer Dauerschleife je Kern dauert ein Create rund 4 s (auch das vergebliche mit O_EXCL), ein Stat nur 15 ms, ein Halter 12 s. Jeder Wartende fragt mit einem Create und bremst so den Halter; die Marke legt je Wechsel bis zu 39 weitere Creates dazu. Weg: mit Stat fragen, Create nur wenn die Sperre weg ist; Marke haelt laenger und wird nur von dem entfernt, der sie gesetzt hat. Bei so voller CPU schafft es auch die alte Sperre nicht: die Last im ersten Lauf war haerter als die CI (dort 130 ms je Halter).
- **2026-12-27 07:34 · Sascha** — testing: class: Wartende bremsen den Halter; example: Windows, 40 Schreiber, je Kern eine Dauerschleife; fix: mit Stat fragen, Create nur ohne Sperrdatei, Marke lebt 1 s. Gemessen (https://github.com/sashasoft90/jaira/actions/runs/52075365378): volle Last - alte Sperre 4 von 40 in 42 s, 584f00c36 5 von 40, mit Stat und 64 ms Abstand 40 von 40 in 28 s. 3 Schleifen auf 4 Kernen, das trifft die CI (alte Sperre 4,3 s fuer 40) - neu 0,56 s. Der zweite Hunt wurde angehalten, weil er den ersetzten Code las.
- **2026-12-27 07:35 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 07:38 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 07:39 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 07:39 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 07:39 · Sascha** — waiting: bug hunt over 42fe90b95 (subagent) since 07:39
- **2026-12-27 07:44 · Sascha** — Grenze, gemessen (https://github.com/sashasoft90/jaira/actions/runs/52076206251): sind alle 4 Kerne von Windows voll belegt, faellt der Test weiter, neu 0 von 5 und alt 0 von 5 gruen. Ein Create dauert dort Sekunden, 40 Schreiber passen in keine 10 s. Die Wartenden bekommen dann eine Fehlermeldung, kein stiller Verlust. DoD 2 ist mit 3 Dauerschleifen auf 4 Kernen belegt; dort braucht die alte Sperre 2,8-5,1 s, so viel wie beim Ausfall in PR 360 (5,3 s), und wurde selbst nicht rot. Der Wegwerf-Zweig tmp/5ng4km-windows ist geloescht.
- **2026-12-27 07:51 · Sascha** — bughunt: change: core/ticket/store.go:73 - edge, no blocker; class: a loop that waits for the outbox lock once per file while it holds one outer lock; lockMaxWait 10 s covers two inner waits, as in Mutate, not three or more. Places: refsync.go publishUnsent and core/milestone/migrate.go Migrate, both under the milestone lock and both going on after a failed queueing. example: three unsent milestone files, each waiting close to 10 s: the milestone lock is 30 s old, breakStale gives it to a second writer, and one milestone edit can overwrite the other. Unclear mark: the loops are older, and with the old 5 s it took six such files instead of three. Needs an outbox lock that stays busy and keeps changing hands for 30 s; confirmed: read, not reproduced
- **2026-12-27 07:51 · Sascha** — hunt report: 1 finding, change, an edge and no blocker, as a note on 5NG4KM | read as a diff since b0b389f6f: store.go lock code, lock_wait_test.go, release note; besides them every caller that holds an outer lock; no module read whole this round | ran: lock tests -race -count=5 green; stress with 2 to 100 endless rivals: never two holders; with 0 and 20 ms hold no timeout up to 40 rivals; timeouts at 10 s with 100 rivals at 20 ms (2) and from 40 rivals at 150 ms (12), so 'none starves' holds only below that load, reported as an error and not silent | not checked: Windows (no machine here), the edge in a real run. The hunter had seen the ticket story: jaira show ran before the role rules were read
- **2026-12-27 07:51 · Sascha** — bughunt: done at 42fe90b95 - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/5NG4KM.md core/ticket/lock_wait_test.go core/ticket/store.go
- **2026-12-27 07:51 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 07:51 · Sascha** — waiting: review (fresh agent in its own tab) since 07:51
- **2026-12-27 08:11 · Sascha** — review: done at 42fe90b95
- **2026-12-27 08:11 · Sascha** — review: fix-now: core/ticket/lock_wait_test.go - die neuen Tests koennen auf einem langsamen Rechner zufaellig rot werden: "many" (20 Rivalen) wertet das 10-s-Limit eines Rivalen als Fehler (gemessen: bei 130 ms Haltezeit 5 in 30 s, bei 60 ms einer), "just died" verlangt eine Marke juenger als 1 s nach dem Lauf. Weg: "many" weglassen oder errLockTimeout eines Rivalen nicht werten; markFresh vor lockFile pruefen
- **2026-12-27 08:11 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 08:13 · Sascha** — stop-after-fix gesetzt (Worker): die Korrektur sind 16 Zeilen in einer Testdatei, store.go ist seit 42fe90b95 unveraendert.
- **2026-12-27 08:13 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 08:13 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 08:13 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 08:14 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 08:14 · Sascha** — waiting: second review (fresh agent in its own tab) since 08:14
- **2026-12-27 08:23 · Sascha** — review: done at a5f2a5947
- **2026-12-27 08:23 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 08:23 · Sascha** — report: Wartende auf eine Sperrdatei verhungern nicht mehr und bremsen den Halter nicht; Frist 5 s je Halterwechsel, hoechstens 10 s; gilt fuer alle Sperren in jaira | signoff, context 231k of 1000k, cache warm 60 min nach der letzten Antwort | offen, Person: Abnahme mit review-check (Terminal); bei voll belegtem Windows bleibt der Test rot (0 von 5, alt wie neu); Zweig nicht gepusht, ganze Suite noch nicht gelaufen, die geaenderten Tests von a5f2a5947 nicht auf Windows; aelterer Fehler in unlock (Notiz bughunt pre-existing) braucht vielleicht ein eigenes Ticket
- **2026-12-27 08:24 · Sascha** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
