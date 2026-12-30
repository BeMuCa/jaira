---
id: 01MB2W4Y7YTBS7F8EWHD2HPM0G
title: "Sammel: Update, Lanes und Installation"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: Update und Installation verlieren nichts und melden sich richtig.
context: |
  Zusammengelegt am 2026-12-30 auf Wunsch der Person: was zusammen gemacht werden kann, wird zusammen gemacht (ein Worker, ein Review, ein PR).
  Jeder Teil unten war ein eigenes Ticket; die Punkte der Checkliste tragen seine Nummer.

  ## D6WQG3 - jaira update laesst in Worktrees keine ungespeicherten eigenen Dateien liegen
  Ziel: Nach dem Landen raeumt reap.sh auf, ohne dass jairas eigene Dateien es verhindern.
  Rueckmeldung eines anderen Teamleads vom 2026-12-28: das Board-Update schreibt AGENTS.md und lanes/review.md in jeden Worktree, ungespeichert. reap.sh behaelt darum Worktree und Tab ('uncommitted changes'), in den letzten Tagen bei fast jedem Landen. Auch hier setzt der Teamlead AGENTS.md und CLAUDE.md vor jedem Merge von Hand zurueck.

  ## 00269T - Eigene Adresse fuer Updates und Lanes: Reste aus FVD0FM bei Query und --json
  Ziel: Eine eigene Adresse mit Query funktioniert, und --json bleibt lesbar und verraet kein Passwort.
  Fuenf Reste aus Review und Fehlersuche von FVD0FM (2026-12-28), keiner blockiert; die letzten drei gab es schon vorher.
  Es geht um JAIRA_RELEASE_API, JAIRA_RELEASE_DOWNLOADS und JAIRA_MARKET_API.

  ## XYE0M3 - Windows-Zip von jaira wird vom Virenscanner gemeldet
  Ziel: Die Windows-Ausgabe von jaira lässt sich beim Kunden herunterladen und starten, ohne dass ein Virenscanner sie meldet oder in Quarantäne schiebt.
  Was ist falsch:
  - Alex (30.10.2026, bei einem Kunden): der Virenscanner meldet das Windows-Zip von jaira als Virus.
  - Welcher Scanner und welcher Fundname: noch unbekannt – beim nächsten Mal Screenshot/Name festhalten.
  - Alex fragte auch: warum gibt es zwei Windows-Zips im Release? Klären, ob eins reicht.
  Vermutung, nicht geprüft: unsigniertes Binary (typischer Fehlalarm bei selbst gebauten Go/CLI-Programmen).
  Mögliche Wege: Code-Signatur (Zertifikat), Fehlalarm beim Hersteller melden, Build-Optionen prüfen.
  Nicht: dem Kunden raten, den Scanner zu umgehen.

  ## VHS67E - Wer eine Lane adoptiert und angepasst hat, verliert sie stillschweigend an die eingebettete Fassung
  Ziel: Wer eine Katalog-Lane adoptiert und bearbeitet hat, behaelt seine Fassung, oder jaira sagt ihm, dass die eingebettete gewonnen hat - statt sie still zu ersetzen
  Alex am 2026-09-19, aus der review-Lane von VSC1GW heraus aufgemacht.

  Was ist: Installable() in core/lane/order.go:190-205 legt die eingebetteten Lanes in 'seen', BEVOR es ueber ~/.jaira/lanes globbt. Eine eigene Fassung von 'critique', 'optimize' oder 'testing' unter dieser Id wird dadurch nie gesehen. Nachgestellt am gebauten Binary: mit einem JAIRA_LANES_DIR, dessen critique.md eine andere description traegt, zeigt der Fuss von 'jaira lanes' die EINGEBETTETE Beschreibung, und 'jaira lanes add critique' legt die eingebettete Datei auf die Doska.

  Warum das jetzt stoert: fuer die zehn alten built-ins war das immer so. Neu ist, dass VSC1GW genau die drei Lanes eingebettet hat, die es bis gestern NUR ueber 'jaira lanes market adopt' gab - wer sie also adoptiert und angepasst hat, ist genau der Mensch, den es jetzt trifft, und er hat nichts falsch gemacht.

  Was schon entschieden ist und hier NICHT neu aufgemacht wird: die Vorrangregel selbst bleibt, wie sie ist (Alex am 2026-09-19 auf VSC1GW). Die Zeile unter '## Unreleased' in core/release/NOTES.md sagt dem Betroffenen heute, er solle seine eigene Kopie auf eine eigene Id umbenennen.

  Was offen ist: das Umbenennen ist der einzige gebaute Ausweg, und niemand fuehrt ihn. Der Betroffene erfaehrt nichts, solange er die Release-Notes nicht liest - 'jaira lanes' nennt die verdeckte Datei mit keinem Wort. Moegliche Formen, wachsend: (1) 'jaira lanes' meldet eine verdeckte Datei in ~/.jaira/lanes beim Namen; (2) 'jaira validate' warnt; (3) ein Befehl, der die eigene Kopie auf eine freie Id umschreibt. Welche - gehoert in brainstorm.
definition-of-done: "[D6WQG3] Ursache benannt: welcher Befehl oder Hook schreibt den Block und die Lane in einen Worktree"
tags:
  - cli
  - core
  - release
  - roles
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T07:03:06Z
updated-at: 2026-12-30T11:16:35Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T10:25:06Z"
claimed-by: NVV6MG-3878333
claimed-at: 2026-12-30T10:25:24Z
executed-by: sonnet-5-6 medium
---

# Sammel: Update, Lanes und Installation

## Definition of Done

- [ ] [D6WQG3] Ursache benannt: welcher Befehl oder Hook schreibt den Block und die Lane in einen Worktree
- [ ] [D6WQG3] In einem Worktree schreibt jaira sie nicht, oder reap.sh erkennt unveraenderte jaira-Dateien und raeumt trotzdem auf; was eine Person geaendert hat, haelt weiter auf; Test
- [ ] [00269T] core/market/market.go:72: die Anfrage traegt genau ein ref, das des Tags, auch wenn die Adresse ein @ und ein eigenes ref im Query hat; der Rest bleibt unveraendert; Test
- [ ] [00269T] internal/cli/market.go:85 und :108, self.go:120: mit --json steht auf stderr nur gueltiges JSON, die Warnung ist ein Feld darin; Test
- [ ] [00269T] internal/cli/self.go:213: 'self upgrade --json' nennt eine wirksame fremde Adresse; Test
- [ ] [00269T] core/selfupdate/selfupdate.go:190: der Pfad kommt vor den Query der eigenen Adresse; Test
- [ ] [00269T] internal/cli/market.go:51 und :144: --json gibt weder Benutzerteil noch Query der Adresse aus; Test
- [ ] [XYE0M3] Ursache ist benannt (Scanner, Fundname, warum das Binary auffällt)
- [ ] [XYE0M3] Das Windows-Release besteht aus einem Zip, oder es ist dokumentiert, wofür das zweite ist
- [ ] [XYE0M3] Ein frisch heruntergeladenes Windows-Release wird vom Scanner beim Kunden nicht mehr gemeldet
- [ ] [VHS67E] Ein Mensch mit einer eigenen, angepassten Kopie von critique, optimize oder testing unter ~/.jaira/lanes erfaehrt von jaira selbst, dass sie verdeckt ist - nicht nur aus den Release-Notes. Nachgestellt mit einem JAIRA_LANES_DIR, das eine solche Kopie enthaelt.
- [ ] [VHS67E] Ein Test haelt die Meldung fest und faellt, wenn sie verschwindet.
- [ ] [VHS67E] Eine Zeile in core/release/NOTES.md unter '## Unreleased', wenn sich aendert, was der Benutzer sieht oder tut.
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 07:05 · Sascha** — Der Teil VHS67E wartete auf 01M8BQFBMS778FE9WK6YDAW7WP; vor dem Start pruefen.
- **2026-12-30 10:24 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR. A point that depends on the marketplace decision (ticket of Berk, DAW7WP) is left out and said so in a note.
- **2026-12-30 10:25 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 10:39 · Sascha** — waiting: go test ./internal/cli in the queue (b2suln9fb) since 10:39
- **2026-12-30 10:45 · Sascha** — waiting: filtered go test ./internal/cli in the queue since 10:45; the whole package hit go's 10m default timeout under load, no failing test seen in it
- **2026-12-30 11:09 · Sascha** — waiting: filtered go test ./internal/cli (b17aoarvh), log in scratchpad cli.log, since 11:09
- **2026-12-30 11:16 · Sascha** — decision (worker): under --json the two older tests that expected a skipped-override warning on stderr now expect it in the answer's warnings field (DoD 4). waiting: go test ./internal/cli (filtered) since 11:16
