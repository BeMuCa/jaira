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
updated-at: 2026-12-22T15:40:27Z
updated-by: Sascha
claimed-by: NX2CFP-2257120
claimed-at: 2026-12-22T13:59:03Z
outcome-what: "Beide Tests pruefen Verhalten statt Uhrzeit: die zwei Schreiber treffen sich je Runde neu, und 'hangs' prueft eine Datei, die nur ein ueberlebendes Kind schreibt. Die Tests von core/role laufen unter WSL ohne die /mnt-Ordner im PATH."
outcome-why: "Kein echter Fehler: langsames fsync liess den zweiten Schreiber am Lock verhungern, und die 20-s-Grenze mass den ganzen reap.sh-Lauf. Geprueft: Nebenlaeufigkeit (Lock-Mutanten rot), Fehlerwege (ueberlebendes Kind rot), Eingaben und Rechte nicht betroffen, nur Tests geaendert."
outcome-resolves: go test wird bei diesen zwei Tests durch Last allein nicht mehr rot; ein haengendes Lock oder ein ueberlebendes Kind faellt weiter auf.
review-summary: "Nur Tests geaendert, dazu der ausgelieferte Text der Lane in-progress (gleich mit core/lane/builtin). 1) TestUpdateTwoWritersAtOnce: zwei Schreiber starten je Runde neu (20 Runden), statt je 50-mal ohne Pause zu schreiben; keiner wartet laenger als eine Schreibung, und das Ergebnis wird nach jeder Runde geprueft. 2) hangs: statt 20 s auf der Uhr prueft der Test eine Datei, die nur ein Kind schreibt, das den Timeout ueberlebt. 3) Die Tests von core/role lassen unter WSL die langsamen /mnt-Ordner aus dem PATH. Selbst geprueft an d37ea3d6f: 16 Schleifen auf 16 Kernen, settings 10/10 mit -race, reap 3/3; beide Pakete ganz gruen; Lock nie frei, kein Lock und ueberlebendes Kind machen die Tests rot."
review-gaps: |-
  note: edge: fix-now: core/role/main_test.go:36 dropWindowsPath wirft unter WSL jeden PATH-Ordner unter /mnt/ weg, auch /mnt/data/go/bin auf einer Linux-Platte; Folge "go: executable file not found", rot ohne echten Fehler (vom Bughunt nachgestellt). Fix: nur Laufwerksbuchstaben treffen, z.B. regexp ^/mnt/[a-z](/|$)
  note: limit: core/ticket/store.go:1773 das Lock ist nicht fair: wer pausenlos schreibt, kann einen Wartenden nach 5 s in den Fehler treiben; das Ticket laesst das bewusst so, im Betrieb schreibt niemand so
  note: elsewhere: internal/tui und internal/cli koennen auf voller Maschine weiter in das 600-s-Limit von go test laufen (gemessen in der Lane testing, von mir nicht wiederholt); neues Ticket
test-verdict: "pass: alle Tests mit -race gruen, aber nicht in einem Lauf: internal/tui lief zuerst in das 20-min-Limit (Last, kein Haengen), dann in 4 Teilen 468/468 gruen; core/role und core/settings getrennt gruen; vet Linux und Windows sauber; DoD 1-3 geprueft; unter Last je 10/10 gruen; Fehlerwege: Lock nie frei, ohne Lock, ueberlebendes Kind -> jeweils rot; zwei Schreiber: beide Schreibungen in jeder der 20 Runden da"
hunt-verdict: "pass: bughunt done at d37ea3d6f, 1 change (kein Blocker, als edge-Notiz), 0 pre-existing"
review-verdict: "accept: DoD 1-3 erfuellt, kein Blocker; eine kleine Luecke im PATH-Filter geht einmal zurueck"
review-round: 1
review-check: |-
  1. cd /home/alex/projects/.worktrees/jaira-0xsyxv
  2. go test -count=1 ./core/settings -run TestUpdateTwoWritersAtOnce - es erscheint "ok"
  3. go test -count=1 ./core/role -run TestReapTearsDownWhatTheSetupBuilt - es erscheint "ok", auch wenn es auf voller Maschine ein bis drei Minuten dauert
  4. Gegenprobe: in core/role/builtin/jaira-dispatcher/scripts/reap.sh Zeile 503 hinter "$tbin" das Wort --foreground einfuegen und Schritt 3 wiederholen - nach etwa zwei Minuten erscheint FAIL mit "outlived the timeout"
  5. git checkout core/role/builtin/jaira-dispatcher/scripts/reap.sh - die Gegenprobe ist zurueckgenommen
review-verdict-gaps: |-
  note: edge: fix-now: core/role/main_test.go:36 dropWindowsPath wirft unter WSL jeden PATH-Ordner unter /mnt/ weg, auch /mnt/data/go/bin auf einer Linux-Platte; Folge "go: executable file not found", rot ohne echten Fehler (vom Bughunt nachgestellt). Fix: nur Laufwerksbuchstaben treffen, z.B. regexp ^/mnt/[a-z](/|$)
  note: limit: core/ticket/store.go:1773 das Lock ist nicht fair: wer pausenlos schreibt, kann einen Wartenden nach 5 s in den Fehler treiben; das Ticket laesst das bewusst so, im Betrieb schreibt niemand so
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
