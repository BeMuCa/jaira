---
id: 01MAY9HGH2NHQPDDJY8PESGK5H
title: "Der Bughunt laeuft nicht leer: nach der ersten Runde nur noch die Korrektur pruefen"
status: critique
ready: true
creator: alex
assignee: alex
goal: "Ein Ticket kommt nach dem Beheben der Funde weiter, statt nach jeder Korrektur eine neue ganze Jagd zu beginnen."
context: |-
  Rueckmeldung eines anderen Teamleads vom 2026-12-28, gezaehlt auf dessen Board: 728 Jagden, 472 davon Runde 3 oder spaeter. Funde je Jagd im Mittel: Runde 1 3,6, Runde 2 2,1, Runde 3 bis 12 zwischen 1,7 und 2,3 (schwere Tickets haben mehr Runden, das verzerrt).
  Auf diesem Board am selben Tag gezaehlt: von 200 Tickets mit Jagd im Logbook hatten 124 drei oder mehr Jagden, eines 22.
  Ursache: 'the hunt must cover the branch head' startet nach jeder Korrektur eine neue Runde.
  Es lockert ein Gate: gebaut wird erst, wenn Alex den Weg bestaetigt hat; seine Entscheidung kommt als DoD-Punkt dazu.
definition-of-done: "Nach Runde 1 prueft ein frischer Agent nur die Korrektur und das, was sie beruehrt; eine neue Jagd gibt es nur nach einem Blocker oder wenn die Korrektur neue Module beruehrt; Test der Regel"
tags:
  - lanes
  - roles
blocked-by: []
related:
  - 01MAY8X26VZYCYV52FXF52P4MZ
commits: []
created-at: 2026-12-28T12:20:57Z
updated-at: 2026-12-28T20:46:01Z
updated-by: Sascha
claimed-by: NVV6MG-256857
claimed-at: 2026-12-28T19:48:06Z
question: ""
outcome-what: "Neuer Befehl 'jaira hunt <id>' rechnet aus Notizen und git, welche Lesung faellig ist: erste Jagd ganz, danach nur die Korrektur, nach einem Blocker eine Abschlussjagd ueber alles (bei Rechten und Geheimnissen mit zweitem Jaeger), nach vier Lesungen mit offenem Blocker entscheidet der Teamlead. Das Gate vor signoff verlangt die Abschlussjagd. Lanes und Rollen folgen dem Befehl."
outcome-why: Bisher begann jede Korrektur eine neue ganze Runde; 127 von 204 Tickets hatten drei oder mehr Jagden.
outcome-resolves: "Nach dem Beheben der Funde wird nur noch die Korrektur gelesen, dann kommt das Ticket weiter."
executed-by: opus-5-6 medium
---

# Der Bughunt laeuft nicht leer: nach der ersten Runde nur noch die Korrektur pruefen

## Definition of Done

- [x] Nach Runde 1 prueft ein frischer Agent nur die Korrektur und das, was sie beruehrt; eine neue Jagd gibt es nur nach einem Blocker oder wenn die Korrektur neue Module beruehrt; Test der Regel
  proof: core/gitrepo/hunt.go HuntPlan; TestHuntPlan (core/gitrepo/huntplan_test.go)
- [x] signoff, Abnahme und Teamlead-Rolle nehmen Jagd plus gepruefte Korrektur als Abdeckung des letzten Commits
  proof: jaira-role-signoff, jaira-role-acceptance, jaira-teamlead SKILL.md ('fix check', closing_due); core/gate/gate.go CodeNeedsClosing, TestSignoffNeedsHuntOnHEAD
- [x] Eine feste Hoechstzahl an Runden; danach entscheidet der Teamlead, was als bekannte Grenze stehen bleibt
  proof: core/gitrepo/hunt.go MaxHuntReads=4, ReadLimit; TestHuntPlan 'the fourth reading finds a blocker'; testing-Lane 'The limit', jaira-teamlead 'The limit is yours to decide'
- [x] An mindestens 10 alten Tickets gezaehlt, welche echten Blocker die spaeteren Runden fanden und ob der neue Weg sie auch faende; Ergebnis als Notiz
  proof: Notiz 'Zaehlung (DoD 4)' auf ESGK5H: 204 Tickets gezaehlt, 12 einzeln angesehen
- [x] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md
  proof: core/shipped/shipped.sha256 und core/shipped/lanes: scripts/shipped-history.sh --check gruen, go test core/shipped core/lane core/role gruen; core/release/notes/ESGK5H.md
- [x] Alex hat den Weg am 2026-12-28 bestaetigt; vor dem Umstellen zeigt die Zaehlung an 10 alten Tickets, dass kein ernster Blocker verloren ginge (decision Alex 2026-12-28)
  proof: Notizen Zaehlung, Probe 2 und Probe 3 auf ESGK5H: beide spaet gefundenen Blocker der Probe werden gefunden; decision (teamlead 2026-12-28) Option 2
- [x] Gab es Blocker, liest vor signoff EIN frischer Jaeger die ganze Aenderung einmal; vorher finden zwei Jaeger an den alten Staenden von SA3BER und MXTWXJ die spaet gefundenen Blocker (decision teamlead 2026-12-28)
  proof: Notizen Probe 2 (MXTWXJ) und Probe 3 (SA3BER): beide gefunden; HuntPlan ReadClosing, TestHuntPlan 'a blocker: the correction, then the whole change once'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 12:22 · alex** — Teamlead 2026-12-28: PX0WQ0 (Jaeger bekommt nur Handle und Rolle) beruehrt dieselben Rollen und Lanes; bitte als Zweites auf demselben Zweig mitnehmen. Zuerst die Zaehlung an 10 alten Tickets, dann umstellen; zeigt sie verlorene ernste Blocker, halt an und frag.
- **2026-12-28 12:23 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 12:25 · alex** — Zaehlung (DoD 4), Logbook dieses Boards: 204 Tickets mit Jagd, 127 mit 3 oder mehr Jagden, 837 Jagden. Blocker (Marke 'bughunt: change: blocker'): Runde 1 163, Runde 2 73, Runde 3 und spaeter 174 in 51 Tickets. Diese 174 maschinell geprueft (git diff und blame zwischen den Commits zweier Jagden): 147 liegen in oder direkt neben den Zeilen der letzten Korrektur, 133 davon hat sie selbst geschrieben; eine Pruefung nur der Korrektur haette sie im Blick. Die uebrigen 27 einzeln gelesen: die meisten hat die Korrektur ausgeloest oder sie liegen in ihrer Nachbarschaft; bei 9 sind die Commits weg, also nur nach dem Text beurteilt.
VERLOREN ginge sicher: SA3BER Runde 15, Sicherheitsloch - liegt das Board in HOME, landet der geheime Nachrichtenschluessel mit 'git add .jaira' im geteilten Repo (core/ticket/store.go UserDir). Im Code seit Runde 1, vierzehn Jagden sahen es nicht, die letzte Korrektur beruehrt die Datei nicht.
WAHRSCHEINLICH verloren, beide im Code seit Runde 1: MXTWXJ Runde 4 (ein Fernbefehl laeuft doppelt oder zu spaet, listener.go accept; die Runde davor war ohne Blocker) und DPRT1V Runde 9 (falsches 'no room', spawn.sh:450). UNSICHER: MXTWXJ Runde 5 (ein alter stop beendet nach 24 h einen Worker) und DY4JXP Runde 6 (ungezeichnete Berichte gelten als gelesen).
Einzeln angesehen, Blocker ab Runde 3: SA3BER 1MYFKE 6XM7R2 XW8KMC WNVF8M MXTWXJ MHERA9 W4KK5T FYHJ39 F1V59P 7KMFSZ 8TT890 - die zwoelf mit den meisten spaeten Blockern, also keine Zufallsauswahl.
Wo gespart wuerde: nach einer Runde ohne Blocker fanden 49 von 355 Folgejagden einen Blocker (14 %), nach einer Runde mit Blocker 140 von 278 (50 %). Bei hoechstens 3 Runden waeren 336 Jagden entfallen.
Grenze: die Folgejagd liest laut Rolle schon heute nur den Diff; was eine zweite GANZE Jagd faende, hat hier niemand gemessen.
- **2026-12-28 12:26 · alex** — Frage an den Teamlead: Die Zaehlung zeigt mindestens einen verlorenen ernsten Blocker (SA3BER Runde 15, Sicherheitsloch). Wie weiter? 1 Probe mit ganzer Abschlussjagd (Recommended), 2 bauen wie beschrieben, 3 nur Runden ohne Blocker ersetzen, 4 nicht umstellen
1. (Recommended) Neuer Weg plus EINE ganze Jagd mit frischen Augen vor signoff, wenn es Blocker gab. Vorher eine Probe: zwei Jaeger lesen die alten Staende von SA3BER (c7f60adcf) und MXTWXJ (6fd557033) ganz. Finden sie die verlorenen Blocker nicht, frage ich wieder.
2. Bauen wie beschrieben. Spart am meisten; der Verlust oben wird in Kauf genommen.
3. Nach einem Blocker weiter jagen wie heute, nach einer Runde ohne Blocker nur die Korrektur pruefen, dazu die Hoechstzahl. Spart weniger; SA3BER ginge an der Hoechstzahl trotzdem verloren.
4. Nicht umstellen, nur PX0WQ0 bauen.
- **2026-12-28 12:26 · alex** — decision (teamlead 2026-12-28): Option 1. Sie ist strenger als der Weg, den Alex bestaetigt hat, und haelt seine Bedingung (kein ernster Blocker verloren); darum ohne neue Rueckfrage. Findet die Probe sie nicht, wieder fragen.
- **2026-12-28 12:27 · alex** — waiting: Probe-Jaeger 1 von 2 (Subagent, alter Stand SA3BER, ohne Hinweis und ohne Git-Geschichte) since 12:27
- **2026-12-28 12:32 · alex** — Probe 1 (SA3BER, Stand c7f60adcf, ganze Jagd ohne Vorwissen): der verlorene Blocker aus Runde 15 (geheimer Schluessel im geteilten Board, core/ticket/store.go UserDir) wurde NICHT gefunden, obwohl der Jaeger die Datei ganz gelesen hat. Gemeldet, nur gelesen und nicht nachgestellt: 6 Funde, 2 davon als Blocker - (a) pre-existing internal/tui/model.go:2311 openMove/applyMove: 'm' in den Details verschiebt das Ticket unter dem Board-Cursor statt des geoeffneten; (b) change core/people/people.go:521 join: loescht nach Namen, bei zwei Zeilen mit gleichem Namen gehen beide verloren.
- **2026-12-28 12:32 · alex** — waiting: Probe-Jaeger 2 von 2 (Subagent, alter Stand MXTWXJ, ohne Hinweis und ohne Git-Geschichte) since 12:32
- **2026-12-28 12:36 · alex** — Probe 2 (MXTWXJ, Stand 6fd557033, ganze Jagd ohne Vorwissen): der verlorene Blocker aus Runde 4 (Befehl laeuft doppelt oder zu spaet, core/remote/listener.go accept/Open) wurde GEFUNDEN, als erster Fund. Der unsichere aus Runde 5 (angenommener stop laeuft nach 24 h) wurde nicht als eigener Fund genannt. Insgesamt 10 Funde, 3 als Blocker.
Ergebnis beider Proben: 1 von 2 gefunden, SA3BER Runde 15 nicht. DoD 7 ist damit nicht erfuellt.
NEBENFUNDE: vier gemeldete Blocker haben im heutigen Zweig noch denselben Code (nachgesehen, nicht nachgestellt): (1) internal/tui/model.go:2400 und 2483 - 'm' in den Details nimmt das Ticket unter dem Board-Cursor; (2) core/people/people.go:559 - join loescht nach Namen, zwei gleichnamige Zeilen gehen beide verloren (nur nach Handbearbeitung oder fremdem Push); (3) internal/cli/workers_remote.go:226 und workers.go:94 - answer/start --on lesen die Datei hier statt des neueren Refs; (4) internal/cli/workers_remote.go:154 - ein hier unbekannter Commit gilt als 'nicht gepusht'. Kein Ticket angelegt.
- **2026-12-28 12:36 · alex** — Frage an den Teamlead: Die Probe fand 1 von 2 verlorenen Blockern (MXTWXJ ja, SA3BER nein), Alex' Bedingung ist nicht erfuellt. 1 trotzdem bauen, wenn Alex zustimmt (Recommended), 2 zweiter Jaeger nur fuer Rechte und Geheimnisse, neue Probe an SA3BER, 3 nicht umstellen
1. (Recommended) Bauen mit der ganzen Abschlussjagd. Eine Luecke wie SA3BER bleibt moeglich; das schwaecht Alex' Bedingung, also braucht es sein Wort.
2. Zur Abschlussjagd ein zweiter Jaeger nur fuer Rechte und Geheimnisse, wenn die Aenderung so etwas beruehrt. Erst Probe an SA3BER. Kostet eine Jagd mehr je solchem Ticket.
3. Nicht umstellen, nur PX0WQ0 bauen.
- **2026-12-28 12:37 · alex** — decision (teamlead 2026-12-28): Option 2, zuerst die Probe an SA3BER mit einem Jaeger nur fuer Rechte, Geheimnisse und Dateien, die ein Repo verlassen. Findet er den Blocker, gilt: ganze Abschlussjagd, dazu dieser zweite Jaeger, wenn die Aenderung so etwas beruehrt; dann bauen. Findet er ihn nicht, entscheidet Alex.
- **2026-12-28 12:37 · alex** — decision (teamlead 2026-12-28): Option 2 - erst Probe an SA3BER mit einem Jaeger nur fuer Rechte, Geheimnisse und Dateien, die das Repo verlassen, mit allgemeiner Pruefliste. Gefunden: bauen (ganze Abschlussjagd, dazu dieser Jaeger, wenn die Aenderung so etwas beruehrt). Nicht gefunden: wieder fragen, dann geht es an Alex. Die vier Nebenfunde als Tickets.
Weil ich den Fund kenne, schreibt die Pruefliste ein frischer Agent, der weder den Fund noch die Beispiele aus der Anweisung sieht.
- **2026-12-28 12:40 · alex** — waiting: Probe-Jaeger 3 (Subagent, nur Rechte und Geheimnisse, alter Stand SA3BER, Pruefliste unveraendert vom ahnungslosen Agenten) since 12:40
- **2026-12-28 12:43 · alex** — Probe 3 (SA3BER, Stand c7f60adcf, Jaeger nur fuer Rechte, Geheimnisse und was das Repo verlaesst): der Blocker aus Runde 15 wurde GEFUNDEN, als zweiter von 5 Funden (core/ticket/store.go UserDir, message-key im Board). Die Pruefliste (12 Fragen) schrieb ein Agent ohne Kenntnis des Falls; die Beispiele aus der Anweisung (HOME, was git add mitnimmt) habe ich ihm nicht gegeben und die Liste nicht geaendert. Grenze: je Fall ein Lauf. Damit ist nach der Entscheidung vom 2026-12-28 zu bauen.
Neuer, nicht nachgestellter Fund: Confirm (core/inbox/trust.go) entscheidet nach der von allen schreibbaren Personenliste, ob eine Zeile 'meine' ist, und signiert dann einen fremden Schluessel als eigenen Computer.
- **2026-12-28 12:46 · alex** — Entwurf (Worker): die Regel rechnet jaira selbst aus den Notizen und aus git, nicht der Agent - neuer Befehl 'jaira hunt <id>', der auch PX0WQ0 erfuellt (Dateien, Commits, Blocker-Regel, kein Ziel, kein Kontext, keine Notizen).
Reihenfolge: 1 erste Jagd ganz; danach liest ein frischer Agent nur die Korrektur (Dateien, die noch keine Jagd kannte, ganz); gab es je einen Blocker, folgt nach der sauberen Pruefung EINE Abschlussjagd ueber alles; danach nur noch Korrekturpruefungen.
Grenze: 4 Lesungen. Findet die vierte oder eine spaetere noch einen Blocker, geht es erst mit einer decision-Notiz des Teamleads oder einer Person weiter. Die Abschlussjagd faellt wegen der Grenze nie aus, und jede Korrektur wird gelesen.
Das Gate vor signoff verlangt neben der Abdeckung des letzten Commits auch die Abschlussjagd. stop-after-fix erspart die Korrekturpruefung, nicht die Abschlussjagd.
Der Jaeger fuer Rechte und Geheimnisse gehoert zur Abschlussjagd; ob die Aenderung so etwas beruehrt, entscheidet die testing-Lane.
- **2026-12-28 12:51 · alex** — Nebenfunde nachgestellt: N3KZX0 ('m' nimmt das falsche Ticket) ja, 8TNTDK (people alias loescht beide Zeilen) ja, push it first bei start --on ja (eigenes Ticket). worker answer/start --on mit aelterer Datei: NICHT bestaetigt - im Test fehlte die Frage in der Datei hier, answer und start wurden trotzdem richtig gesendet; kein Ticket.
- **2026-12-28 13:13 · alex** — Teamlead: der Worker haelt seit etwa 12:55 an einem Dialog von Claude Code, den nur Alex beantwortet (Tab t1ky). Der Fund zu den Schluesseln ist ein eigenes Ticket, FKB2JE; hier nicht weiter verfolgen.
- **2026-12-28 18:07 · Sascha** — Teamlead 2026-12-28: der haengende Worker ist geschlossen. Seine Arbeit liegt ohne Commit im Worktree jaira-esgk5h (Befehl 'jaira hunt', core/gitrepo/hunt.go, huntplan_test.go, Lane- und Rollentexte); Entwurf in den Notizen von 12:43 und 12:46. Der naechste Worker liest zuerst 'git diff' dort und baut weiter. Der Fund zu den Schluesseln ist mit FKB2JE in 0.8.5 erledigt, nicht noch einmal anfassen.
- **2026-12-28 19:53 · Sascha** — Weitergebaut (Worker 2): Test fuer 'jaira hunt' (internal/cli/hunt_test.go), Gate-Faelle fuer needs_closing_hunt, Release Notes. Bleibt wie vorher (HuntCoverage, von einem Test so festgelegt): eine neue, nach der Jagd committete Datei macht die Abdeckung im Gate nicht 'fail'; 'jaira hunt' nennt sie aber als zu lesen, und die testing-Lane verlangt 'nothing'.
- **2026-12-28 19:54 · Sascha** — waiting: go test core/gate, core/gitrepo, internal/cli (eigene Laeufe, Rechner voll belegt) since 19:54
- **2026-12-28 19:59 · Sascha** — waiting: Tests core/lane, core/shipped, core/role, core/gate, core/move, core/gitrepo, internal/cli und shipped-history --check (eigene Laeufe) since 19:59
- **2026-12-28 20:09 · Sascha** — core/role lief in das 10-Minuten-Limit von go test (Last ueber 20), kein Test ist gefallen; neu in zwei Haelften mit 30 min. waiting: diese Tests since 20:09
- **2026-12-28 20:46 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
