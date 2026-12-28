---
id: 01MAEWMQ8JH7YYDR1A2G0XSYXV
title: Zwei Tests messen Sekunden und sind auf einer vollen Maschine rot
status: done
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
commits:
  - 372ff287acd9365b2f90b23f266130712042d9f9
  - d37ea3d6f0b77401e9463ab179083169dc2b18f7
  - 2ddbdc03c4c713770e32915632836759a816beb1
created-at: 2026-12-22T12:46:54Z
updated-at: 2026-12-22T17:52:29Z
updated-by: Sascha
claimed-by: NX2CFP-492628
claimed-at: 2026-12-22T15:49:19Z
outcome-what: "Beide Tests pruefen Verhalten statt Uhrzeit: die zwei Schreiber treffen sich je Runde neu, und 'hangs' prueft eine Datei, die nur ein ueberlebendes Kind schreibt. Die Tests von core/role laufen unter WSL ohne die /mnt-Ordner im PATH."
outcome-why: "Kein echter Fehler: langsames fsync liess den zweiten Schreiber am Lock verhungern, und die 20-s-Grenze mass den ganzen reap.sh-Lauf. Geprueft: Nebenlaeufigkeit (Lock-Mutanten rot), Fehlerwege (ueberlebendes Kind rot), Eingaben und Rechte nicht betroffen, nur Tests geaendert."
outcome-resolves: go test wird bei diesen zwei Tests durch Last allein nicht mehr rot; ein haengendes Lock oder ein ueberlebendes Kind faellt weiter auf.
review-summary: "Delta-Review ab d37ea3d6f (8 Zeilen in core/role/main_test.go). Der PATH-Filter der Tests in core/role nimmt unter WSL jetzt nur noch Windows-Laufwerke heraus (/mnt/c, /mnt/d ...); eine Linux-Platte wie /mnt/data/go/bin bleibt. Damit ist der einzige fix-now-Punkt aus Runde 1 erledigt. Unveraendert der Rest: die zwei Schreiber treffen sich je Runde neu, statt sich am Lock auszuhungern, und 'hangs' prueft eine Datei, die nur ein ueberlebendes Kind schreibt, statt 20 Sekunden zu messen."
review-gaps: |-
  note: limit: core/role/main_test.go:29 ein Linux-Ordner, der auf einem Laufwerksbuchstaben eingehaengt ist (/mnt/f/bin), faellt weiter weg; am Ticket bewusst so notiert, der Fehler ist laut
  note: limit: core/settings/settings_test.go TestUpdateTwoWritersAtOnce haengt weiter am 5-s-Limit des Locks (core/ticket/store.go:68): dauert eine einzige Schreibung laenger, wird er rot; gemessen rund 0,2 s je Schreibung, einmal beim parallelen Bauen rund 1 s
  note: limit: core/ticket/store.go:1773 das Lock ist nicht fair: wer pausenlos schreibt, kann einen Wartenden nach 5 s in den Fehler treiben; das Ticket laesst das bewusst so
  note: elsewhere: internal/tui und internal/cli koennen auf voller Maschine weiter in das 600-s-Limit von go test laufen (gemessen in der Lane testing, von mir nicht wiederholt); neues Ticket
test-verdict: "pass: Runde 2, nur der Fix 2ddbdc03c: core/role ganz mit -race gruen (RC=0), vet sauber; Filter geprueft: /mnt/c/Windows und /mnt/d fallen weg, /mnt/data/go/bin, /mnt/wsl/x und /mnt bleiben. Der Fix schreibt nichts. Runde 1: alle Pakete gruen, internal/tui in 4 Teilen"
hunt-verdict: "pass: stop-after-fix, no hunt in round 2"
review-verdict: "accept: DoD 1-3 erfuellt, der fix-now-Punkt aus Runde 1 ist geschlossen, kein Blocker"
review-round: 2
review-check: |-
  1. cd /home/alex/projects/.worktrees/jaira-0xsyxv
  2. go test -count=1 ./core/settings -run TestUpdateTwoWritersAtOnce - es erscheint "ok", meist nach 10 bis 40 Sekunden
  3. go test -count=1 ./core/role -run TestReapTearsDownWhatTheSetupBuilt - es erscheint "ok", auf voller Maschine nach ein bis drei Minuten
  4. Gegenprobe: sed -i 's/rc=0; "$tbin" -k/rc=0; "$tbin" --foreground -k/' core/role/builtin/jaira-dispatcher/scripts/reap.sh
  5. Schritt 3 wiederholen - nach etwa zwei Minuten erscheint FAIL mit "outlived the timeout"
  6. git checkout core/role/builtin/jaira-dispatcher/scripts/reap.sh - die Gegenprobe ist zurueckgenommen
review-verdict-gaps: |-
  note: limit: core/role/main_test.go:29 ein Linux-Ordner, der auf einem Laufwerksbuchstaben eingehaengt ist (/mnt/f/bin), faellt weiter weg; am Ticket bewusst so notiert, der Fehler ist laut
  note: limit: core/settings/settings_test.go TestUpdateTwoWritersAtOnce haengt weiter am 5-s-Limit des Locks (core/ticket/store.go:68): dauert eine einzige Schreibung laenger, wird er rot; gemessen rund 0,2 s je Schreibung, einmal beim parallelen Bauen rund 1 s
  note: limit: core/ticket/store.go:1773 das Lock ist nicht fair: wer pausenlos schreibt, kann einen Wartenden nach 5 s in den Fehler treiben; das Ticket laesst das bewusst so
  note: elsewhere: internal/tui und internal/cli koennen auf voller Maschine weiter in das 600-s-Limit von go test laufen (gemessen in der Lane testing, von mir nicht wiederholt); neues Ticket
round: 2
back-from: review
back-by: lane
back-count: 1
stop-after-fix: "true"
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
- **2026-12-22 14:32 · Sascha** — waiting: ganze Testsuite und Bughunt seit 15:32
- **2026-12-22 14:41 · Sascha** — bughunt: change: core/role/main_test.go:35 - class: unter WSL fliegt jeder PATH-Ordner unter /mnt/ raus, auch einer mit Linux-Programmen (zweite Platte, Bind-Mount), nicht nur die Windows-Ordner; example: Go liegt nur unter /mnt/f/bin -> "building jaira: exec: go: executable file not found in $PATH", rot ohne echten Fehler; liegt dort nur ein Programm, nach dem ein Test per LookPath fragt, wird er still uebersprungen (gelesen, nicht ausgefuehrt). Kein Blocker: seltener Aufbau, Fehler ist laut; ran: Go per Bind-Mount unter /mnt/f, go test ./core/role -run TestSpawnRecordsItsTabForReap: rot; gleich mit leerem WSL_DISTRO_NAME: gruen
- **2026-12-22 14:41 · Sascha** — hunt report: 1 finding (1 change, kein Blocker), als Notiz hier; Gegenproben ohne Befund: Update ohne Lock 5/5 rot, Kind ueberlebt timeout (--foreground) -> hangs rot | ganz gelesen: reap_test.go, main_test.go, core/role role.go install.go target.go, settings.go, internal/testhome, Lock in core/ticket/store.go; reap.sh bis auf einen Teil des Hilfetexts | nicht gelesen: die uebrigen Tests in core/role und der obere Teil von settings_test.go; nicht geprueft: macOS und Windows. Nicht unvoreingenommen: der Hunter hat Ziel, Outcome und Notizen des Tickets vor dem Code gesehen (jaira show ohne grep)
- **2026-12-22 14:41 · Sascha** — bughunt: done at d37ea3d6f - 1 finding (1 change, 0 pre-existing) in 4 modules, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md core/role/main_test.go core/role/reap_test.go core/settings/settings_test.go
- **2026-12-22 14:47 · Sascha** — testing: note: edge: unter WSL faellt jeder PATH-Ordner unter /mnt/ weg, auch einer mit Linux-Programmen; Beispiel: Go nur unter /mnt/f/bin -> 'go: executable file not found'; laut und selten, kein Blocker. Fix waere: nur Ordner auf einem 9p-Laufwerk weglassen.
- **2026-12-22 15:18 · Sascha** — testing: note: not this ticket: internal/tui lief im ganzen Lauf mit -race in das Limit von 20 min (Last 35-45, nice 10, -p 4), ohne zu haengen: der laufende Test war 1 s alt. Danach in 4 parallelen Teilen 468 von 468 gruen. Mit dem Standardlimit von 600 s wird go test ./... auf voller Maschine dort weiter rot; auch internal/cli brauchte 886 s. Beide Pakete aendert dieses Ticket nicht.
- **2026-12-22 15:19 · Sascha** — waiting: review (neuer Agent) seit 16:19
- **2026-12-22 15:21 · Sascha** — Review-Tab kam zweimal nicht hoch (t32r, t32s: Shell-Start zu langsam, der eingetippte claude-Befehl ging verloren); beide Tabs geschlossen, das Review laeuft jetzt als frischer Subagent. waiting: review (Subagent) seit 16:21
- **2026-12-22 15:38 · Sascha** — review: done at d37ea3d6f
- **2026-12-22 15:38 · Sascha** — review: fix-now: note: edge: fix-now: core/role/main_test.go:36 dropWindowsPath wirft unter WSL jeden PATH-Ordner unter /mnt/ weg, auch /mnt/data/go/bin auf einer Linux-Platte; Folge "go: executable file not found", rot ohne echten Fehler (vom Bughunt nachgestellt). Fix: nur Laufwerksbuchstaben treffen, z.B. regexp ^/mnt/[a-z](/|$)
- **2026-12-22 15:39 · Sascha** — stop-after-fix gesetzt: der Fix ist unter 50 Zeilen, ohne Lock und Parser. fix-now erledigt: core/role/main_test.go laesst nur noch Laufwerke /mnt/<buchstabe> weg; /mnt/data/go/bin bleibt. Offen bleibt Linux-Go per Bind-Mount auf einem Laufwerksbuchstaben (/mnt/f/bin): nur eine 9p-Pruefung deckte das ab, groesser als der Fall wert ist.
- **2026-12-22 15:41 · Sascha** — waiting: core/role mit -race nach dem Fix seit 16:41
- **2026-12-22 15:44 · Sascha** — waiting: review Runde 2 (frischer Subagent) seit 16:44
- **2026-12-22 15:49 · Sascha** — review: done at 2ddbdc03c
- **2026-12-22 15:50 · Sascha** — report: zwei Tests pruefen Verhalten statt Sekunden, core/role-Tests ohne Windows-Laufwerke im PATH; Branch auf origin gepusht, kein PR | signoff, context 161k of 1000k (vor dem Review gemessen), cache warm 60 min | offen: Abnahme durch Alex; internal/tui (>20 min) und internal/cli (886 s) brauchen auf voller Maschine laenger als das Standardlimit, neues Ticket ist seine Entscheidung
- **2026-12-22 16:07 · Sascha** — Korrektur zur report-Notiz: der Branch ist NICHT gepusht. git push origin scheiterte: 'Could not resolve hostname github.com: Temporary failure in name resolution'. waiting: Push-Wiederholung im Hintergrund, bis 25 min, seit 17:07
- **2026-12-22 17:48 · Sascha** — Accepted from signoff: angenommen:
- note: limit: core/role/main_test.go:29 ein Linux-Ordner, der auf einem Laufwerksbuchstaben eingehaengt ist (/mnt/f/bin), faellt weiter weg; am Ticket bewusst so notiert, der Fehler ist laut
- note: limit: core/settings/settings_test.go TestUpdateTwoWritersAtOnce haengt weiter am 5-s-Limit des Locks (core/ticket/store.go:68): dauert eine einzige Schreibung laenger, wird er rot; gemessen rund 0,2 s je Schreibung, einmal beim parallelen Bauen rund 1 s
- note: limit: core/ticket/store.go:1773 das Lock ist nicht fair: wer pausenlos schreibt, kann einen Wartenden nach 5 s in den Fehler treiben; das Ticket laesst das bewusst so
- note: elsewhere: internal/tui und internal/cli koennen auf voller Maschine weiter in das 600-s-Limit von go test laufen (gemessen in der Lane testing, von mir nicht wiederholt); neues Ticket
- **2026-12-22 17:48 · Sascha** — cockpit: accepted by the person, signoff -> done
- **2026-12-22 17:48 · Sascha** — parent session (neu nach Absturz 17:08): uds:/run/user/1000/cc-socks/9143.sock
- **2026-12-22 17:48 · Sascha** — Korrektur: feat/0xsyxv ist jetzt auf origin, 2ddbdc03c, mit ls-remote geprueft. waiting: Follow-up-Hunt auf HEAD (frischer Subagent) seit 18:48
