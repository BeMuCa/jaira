---
id: 01MAY5EK9KC8T6HT0Q2CRNZ0DZ
title: "herdr-hc.sh auf dem Mac: ein gestarteter Worker nimmt Strg-C nicht an"
status: critique
ready: true
creator: alex
assignee: alex
goal: "Was herdr-hc.sh startet, hoert auch auf dem Mac auf Strg-C, und die Mac-Tests sind wieder gruen."
context: |-
  TestHerdrHcLeavesCtrlCToWhatItStarts (core/role/role_test.go) faellt auf macOS: 'hc was started with Ctrl-C ignored'. Gesehen am 2026-12-28 in PR 387, dessen Aenderung damit nichts zu tun hat.
  Seit 1YAR2C (0.8.3) startet herdr-hc.sh jeden hc im Hintergrund: '( trap - INT QUIT; exec hc ) &' in bounded, etwa Zeile 58. Bash laesst einen Hintergrundbefehl Strg-C ignorieren; 'trap -' soll das zuruecknehmen.
  Vermutung, nicht geprueft: das alte bash 3.2 des Macs nimmt es nicht zurueck.
  Beim Merge von 1YAR2C hatte GitHub keine Mac-Maschine, darum fiel es nicht auf. 0.8.3 ist damit draussen.
  Haelt PR 387 und das Release 0.8.4 auf: klein halten.
definition-of-done: "TestHerdrHcLeavesCtrlCToWhatItStarts ist auf macOS gruen, im CI-Lauf des Pull Requests gesehen; auf Linux und Windows weiter gruen"
tags:
  - roles
blocked-by: []
related:
  - 01MAXCEZH08H6KA0JG7S1YAR2C
  - 01MAY21GCPMNR9KKN8JRAE5NR7
commits: []
created-at: 2026-12-28T11:09:27Z
updated-at: 2026-12-28T11:20:29Z
claimed-by: NVV6MG-1038488
claimed-at: 2026-12-28T11:10:01Z
updated-by: alex
executed-by: opus-5-6 medium
outcome-what: herdr-hc.sh startet hc und den Waechter mit set -m statt mit trap -; der Waechter wird als Gruppe mit KILL beendet statt ueber USR1; hc liest aus /dev/null. CI-Grenze -timeout 40m.
outcome-why: bash 3.2 des Macs nimmt das Ignorieren von Strg-C im Hintergrund nicht zurueck und verpasste das USR1 ab und zu; internal/cli lief auf macOS in die 20 min.
outcome-resolves: "Mit echtem bash 3.2.57 nachgestellt: der Test war alt rot, ist neu gruen, alle hc-Tests gruen in 3.2 und 5.2. Geprueft: Nebenlaeufigkeit (1332 Aufrufe ohne Haenger), Fehlerwege (stummer hc, HUP an die Gruppe), Eingabe (Terminal als stdin), Rechte (nichts Neues). DoD 1 bleibt offen: der Mac-Lauf braucht den Pull Request."
---

# herdr-hc.sh auf dem Mac: ein gestarteter Worker nimmt Strg-C nicht an

## Definition of Done

- [ ] TestHerdrHcLeavesCtrlCToWhatItStarts ist auf macOS gruen, im CI-Lauf des Pull Requests gesehen; auf Linux und Windows weiter gruen
- [x] Ursache mit bash 3.2 nachgestellt oder als Vermutung benannt; ein Kommentar an der Stelle sagt sie
  proof: core/role/builtin/jaira-dispatcher/scripts/herdr-hc.sh:35 (Kommentar); nachgestellt: TestHerdrHcLeavesCtrlCToWhatItStarts mit bash 3.2.57 alt rot, neu gruen
- [x] Andere Stellen der Rollen-Skripte, die im Hintergrund starten und auf 'trap -' bauen, sind durchgesehen
  proof: Notiz 'Durchgesehen' auf dem Ticket: close-tab.sh:264, reap.sh:1008 und :1016, server.sh:296 nicht betroffen
- [x] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md
  proof: scripts/shipped-history.sh --check gruen; core/release/notes/RNZ0DZ.md
- [x] Der Mac-Lauf in .github/workflows/ci.yaml bricht internal/cli nicht mehr nach 20 min ab: -timeout 40m (gemessen am 2026-12-28 auf macOS: 1079 s in PR 387, ueber 1200 s in PR 388, Grenze war 1200 s); kein Test faellt weg
  proof: .github/workflows/ci.yaml:162

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 11:10 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 11:11 · alex** — Nachgestellt mit bash 3.2.57 (docker bash:3.2, Linux): in einem Hintergrundbefehl bleibt Strg-C nach 'trap - INT QUIT' ignoriert, auch nach 'trap : INT QUIT' davor; bash 5.2 nimmt es zurueck. 'set -m' um den Start wirkt in beiden: mit Job-Control setzt bash das Ignorieren gar nicht erst.
- **2026-12-28 11:19 · alex** — Zweiter Mac-Fehler am selben Ort, schon vor diesem Ticket da: unter bash 3.2 verpasste der Waechter in bounded sein USR1 ab und zu (3 von 565 Aufrufen, neues Skript mit USR1 1 von 684) und der Aufruf sass das ganze Limit aus; tab create scheiterte dann. Darum KILL an die Gruppe des Waechters statt trap USR1: danach 0 von 1332. Verworfen: 'trap : INT; trap -' (wirkt in 3.2 nicht); set -m nur fuer hc (ein geschlossener Tab beendet dann den Waechter, hc bliebe ohne Limit).
- **2026-12-28 11:19 · alex** — Durchgesehen, Hintergrundstarts der Rollen-Skripte: close-tab.sh:264/266 (setsid/nohup, schliesst nur einen Tab, startet nichts Bleibendes), reap.sh:1008 (Rumpf raeumt auf, Eltern-Trap beendet ihn mit TERM), reap.sh:1016 und server.sh:296 (trap - setzt den eigenen Handler im Vordergrund zurueck). Keine weitere Stelle baut im Hintergrund auf trap -; nur herdr-hc.sh war betroffen.
- **2026-12-28 11:20 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
