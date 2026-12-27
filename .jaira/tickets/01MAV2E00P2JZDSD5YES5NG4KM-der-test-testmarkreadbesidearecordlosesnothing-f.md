---
id: 01MAV2E00P2JZDSD5YES5NG4KM
title: Der Test TestMarkReadBesideARecordLosesNothing faellt auf langsamen Windows-Rechnern in das Zeitlimit der Sperre
status: in-progress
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
created-at: 2026-12-27T06:18:58Z
updated-at: 2026-12-27T06:45:57Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-1912884
claimed-at: 2026-12-27T06:39:27Z
question: ""
outcome-what: "lockFile (core/ticket/store.go): die 5 s zaehlen ab dem letzten Halterwechsel, gesamt hoechstens 30 s. Wer 100 ms wartet, setzt die Marke <lock>.wait; Neue stehen davor bis zu 100 ms zurueck. Pausen hoechstens rund 24 ms, zufaellig."
outcome-why: "Ein Wartender konnte verhungern (ab 4 Dauer-Rivalen immer), und 40 Schreiber zu je 130 ms passen in keine 5 s Gesamtfrist: so fiel die CI um."
outcome-resolves: "DoD 1, 3, 4 mit Tests belegt; DoD 2 (zehnmal auf Windows) braucht einen Windows-Lauf und ist offen. Geprueft: zwei Schreiber zugleich, haengender Halter, tote und falsch datierte Marke, aeltere Version."
executed-by: opus-5-6 medium
review-summary: "core/ticket/store.go lockFile: die Variable yielding und der eingerueckte Versuch sind unnoetig; vor der Schleife einmal 'if markFresh(mark) { time.Sleep(lockYield) }' tut dasselbe und laesst den alten Schleifenkoerper stehen"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Der Test TestMarkReadBesideARecordLosesNothing faellt auf langsamen Windows-Rechnern in das Zeitlimit der Sperre

## Definition of Done

- [x] Geklaert und am Ticket belegt, ob ein Wartender verhungern kann; wenn ja, behoben mit Test
  proof: Messung in der Notiz 06:41; core/ticket/store.go:2029 lockFile; TestLockFileWaiterIsNotStarved, TestLockFileWaitsOnWhileTheLockChangesHands (beide rot auf dem alten Code)
- [ ] Der Test ist auf Windows unter Last zehnmal hintereinander gruen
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
