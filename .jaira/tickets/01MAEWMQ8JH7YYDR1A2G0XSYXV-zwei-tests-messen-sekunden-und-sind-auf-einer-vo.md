---
id: 01MAEWMQ8JH7YYDR1A2G0XSYXV
title: Zwei Tests messen Sekunden und sind auf einer vollen Maschine rot
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "go test ./... ist auf einer ausgelasteten Maschine nur dann rot, wenn wirklich etwas kaputt ist."
context: |-
  Am 22.12.2026 waren zwei Tests in vier Tickets hintereinander rot (MB7WNH, JJEQ7S, W4KK5T, 2AYQY0), obwohl keines davon ihren Code aenderte:
  core/role TestReapTearsDownWhatTheSetupBuilt/hangs: Grenze 20 s, gebraucht 34 bis 75 s, auch allein und mit -race.
  core/settings TestUpdateTwoWritersAtOnce: Zeitlimit der Sperre im vollen Lauf, allein 3 von 3 gruen.
  Die Maschine hatte Last 10 bis 80 auf 16 Kernen, weil mehrere Worker zugleich testen. CI auf master ist gruen. Last ist wahrscheinlich die Ursache, bewiesen ist es nicht.
  Folge: jeder Worker prueft die roten Tests neu, und zwei Pull Requests blieben deshalb stehen und brauchten eine Entscheidung.
definition-of-done: "Geklaert und notiert, ob nur Last oder ein echter Fehler dahintersteckt (reap wartet laenger als seine eigene Grenze, Sperre wird nicht frei)"
tags:
  - ci
blocked-by: []
related: []
commits: []
created-at: 2026-12-22T12:46:54Z
updated-at: 2026-12-22T14:31:26Z
updated-by: Sascha
claimed-by: NX2CFP-2257120
claimed-at: 2026-12-22T13:59:03Z
outcome-what: "Beide Tests pruefen Verhalten statt Uhrzeit: die zwei Schreiber treffen sich je Runde neu, und 'hangs' prueft eine Datei, die nur ein ueberlebendes Kind schreibt. Die Tests von core/role laufen unter WSL ohne die /mnt-Ordner im PATH."
outcome-why: "Kein echter Fehler: langsames fsync liess den zweiten Schreiber am Lock verhungern, und die 20-s-Grenze mass den ganzen reap.sh-Lauf. Geprueft: Nebenlaeufigkeit (Lock-Mutanten rot), Fehlerwege (ueberlebendes Kind rot), Eingaben und Rechte nicht betroffen, nur Tests geaendert."
outcome-resolves: go test wird bei diesen zwei Tests durch Last allein nicht mehr rot; ein haengendes Lock oder ein ueberlebendes Kind faellt weiter auf.
---

# Zwei Tests messen Sekunden und sind auf einer vollen Maschine rot

## Definition of Done

- [x] Geklaert und notiert, ob nur Last oder ein echter Fehler dahintersteckt (reap wartet laenger als seine eigene Grenze, Sperre wird nicht frei)
  proof: Notizen 'Ursache TestUpdateTwoWritersAtOnce' und 'Ursache hangs' am Ticket: kein echter Fehler in Lock oder reap.sh
- [x] Beide Tests pruefen das Verhalten statt einer knappen Uhrzeit, oder ihre Grenze haengt an der Frist des Tests; ein echtes Haengen faellt weiter auf
  proof: core/settings/settings_test.go TestUpdateTwoWritersAtOnce (Runden statt Dauerschleife); core/role/reap_test.go TestReapTearsDownWhatTheSetupBuilt/hangs (Datei <outlived> statt 20 s)
- [x] Beide sind 10 von 10 gruen, waehrend alle Kerne kuenstlich belegt sind; Befehl und Ergebnis am Ticket
  proof: Notiz 'Messung 22.12.2026, Endstand': settings 10/10, reap 8/8 + 2/2, Befehle dort

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 12:51 · Sascha** — Ursache fuer 'hangs' gefunden 22.12.2026, es ist nicht die CPU-Last: unter WSL stehen 69 Windows-Ordner (/mnt/...) im PATH, und jede Suche nach einem Programm geht durch alle. 'go version' braucht damit 6 bis 13 s, ohne sie 6 ms; es haengt in p9_client_rpc. TestReapTearsDownWhatTheSetupBuilt: 71 s mit, 17 s ohne diese Ordner, gleiche Maschine, gruen. Ein Weg fuer den Test: im Test einen PATH ohne /mnt/... setzen. Ob TestUpdateTwoWritersAtOnce dieselbe Ursache hat, ist nicht geprueft.
- **2026-12-22 13:52 · Sascha** — Teamlead 22.12.2026: gestartet auf Wunsch von Alex. Klein halten: nur die zwei Tests. Der Commit mit .jaira/lanes/in-progress.md ist vom Teamlead und Absicht: jaira schreibt diese Datei sonst in jedem Worktree neu, und die Aenderung sperrt den Wechsel nach signoff.
- **2026-12-22 13:59 · Sascha** — parent session: uds:/run/user/1000/cc-socks/1003991.sock
- **2026-12-22 14:06 · Sascha** — Ursache TestUpdateTwoWritersAtOnce (22.12.2026): kein haengendes Lock, das Lock wird jedes Mal frei. Jede Schreibung macht fsync, auf der vollen Maschine im Median 207 ms. Zwei Schleifen mit je 50 Schreibungen: wer gerade schrieb, nimmt das Lock sofort wieder, der andere schlaeft bis zu 128 ms zwischen zwei Blicken und verhungert nach 5 s (lockTimeout). Nachgestellt: alter Test 3 von 3 rot, auch ohne /mnt im PATH. Im echten Betrieb schreibt niemand 50-mal ohne Pause, darum bleibt store.go unveraendert.
- **2026-12-22 14:06 · Sascha** — Ursache hangs: reap.sh ueberzieht seine Grenze nicht; die 20 s massen den ganzen reap.sh-Lauf samt Programmsuche in 69 /mnt-Ordnern. Jetzt schreibt das Kind nach 120 s eine Datei, falls timeout es nicht beendet hat; reap.sh kann nicht vor dem Kind zurueckkehren, weil es stderr offen haelt. Teardown-Frist 5 statt 1 s, damit das Skript vorher seine Argumente notieren kann. PATH im Test nicht gekuerzt: nur Tempo, fuer das Ergebnis nicht noetig.
- **2026-12-22 14:07 · Sascha** — waiting: Lauf 10x beide Tests unter Last plus Mutant reap (background brf7c4cb6) since 15:07
- **2026-12-22 14:20 · Sascha** — Teamlead 22.12.2026: weitere Lastlaeufe hoechstens 6 Schleifen, nice -n 19, bis 5 Minuten, gemessene Last in die Notiz. Der laufende Lauf (16 Schleifen) darf zu Ende laufen; danach pruefen, dass keine Schleife uebrig ist.
- **2026-12-22 14:22 · Sascha** — Korrigiert: PATH wird im Paket core/role doch ohne /mnt gesetzt (TestMain, nur WSL). Unter Last 92 brauchte hangs mit /mnt 143 bis 361 s; das ganze Paket liefe so in die 600-s-Grenze von go test. Erster Lauf (16 Schleifen, Last ~92): settings 10/10 gruen, reap 4/4 gruen, dann von mir beendet; keine Schleife uebrig.
- **2026-12-22 14:22 · Sascha** — waiting: zweiter Lastlauf (6 Schleifen, nice 19, max 5 min) since 15:22
- **2026-12-22 14:30 · Sascha** — Messung 22.12.2026, Endstand, zusaetzlich 6 Schleifen 'timeout 290 nice -n 19 sh -c "while :; do :; done"', dazu die anderen Worker: load average 65-70 auf 16 Kernen, im Mittel 48 laufbereite Prozesse, 9 % idle. settings.test -test.run 'TestUpdateTwoWritersAtOnce$' -test.count 10: 10/10 gruen, je 8-10 s. role.test -test.run 'TestReapTearsDownWhatTheSetupBuilt$': 8/8 gruen, dann von meinem 285-s-Limit abgebrochen, in einem zweiten Lauf (-test.count 2) 2/2 gruen; hangs 47-75 s. Gegenprobe: Lock nie freigegeben -> rot nach 5 s; ohne Lock -> rot; timeout --foreground in reap.sh (Kind ueberlebt) -> hangs rot.
