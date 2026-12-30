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
commits:
  - 5ffe0ec686b305a24ce087f6dd0ab80fb9c27e96
created-at: 2026-12-30T07:03:06Z
updated-at: 2026-12-30T12:16:49Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T10:25:06Z"
claimed-by: NVV6MG-3878333
claimed-at: 2026-12-30T10:25:24Z
executed-by: sonnet-5-6 medium
outcome-what: "No lane or jaira-section rewrite in linked worktrees; own release/market addresses with a query work and --json keeps stderr JSON-only without leaking; 'jaira lanes' names a shadowed lane copy; two Windows zips documented"
outcome-why: reap.sh kept worktrees over files nobody asked for; five FVD0FM leftovers; a customised lane was passed over silently
outcome-resolves: "DoD 1-9 and 11-14 met with proofs; 10 (customer scanner) stays open, only a download at the customer can show it. Checked: concurrency (no new writers), error paths (warnings carried into the error object), unusual input (query with @, %40, repeated or encoded ref), permissions (addresses shown without user and query)"
review-summary: "internal/cli/market.go: the same lane warning reads bare in 'lanes market --json' and with 'jaira: warning: ' in adopt's and in the error object - warner.add takes prefix and text apart, JSON stores the text only. internal/cli/self.go: the comment on Skipped() still says the line goes to stderr under --json."
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Sammel: Update, Lanes und Installation

## Definition of Done

- [x] [D6WQG3] Ursache benannt: welcher Befehl oder Hook schreibt den Block und die Lane in einen Worktree
  proof: internal/cli/update.go nudgeIfStale -> refreshStaleBoard: state dir is per working tree, so the first command in every new worktree rewrote lanes and the jaira block
- [x] [D6WQG3] In einem Worktree schreibt jaira sie nicht, oder reap.sh erkennt unveraenderte jaira-Dateien und raeumt trotzdem auf; was eine Person geaendert hat, haelt weiter auf; Test
  proof: TestAutomaticRefreshWritesNothingInALinkedWorktree
- [x] [00269T] core/market/market.go:72: die Anfrage traegt genau ein ref, das des Tags, auch wenn die Adresse ein @ und ein eigenes ref im Query hat; der Rest bleibt unveraendert; Test
  proof: TestThePinIsTheOnlyRef
- [x] [00269T] internal/cli/market.go:85 und :108, self.go:120: mit --json steht auf stderr nur gueltiges JSON, die Warnung ist ein Feld darin; Test
  proof: TestLanesMarketNamesASkippedOverride, TestSelfUpgradeNamesASkippedOverride, TestMarketJSONKeepsStderrAndAddressesClean
- [x] [00269T] internal/cli/self.go:213: 'self upgrade --json' nennt eine wirksame fremde Adresse; Test
  proof: TestSelfUpgradeJSONNamesOverrideAndSkippedAddress
- [x] [00269T] core/selfupdate/selfupdate.go:190: der Pfad kommt vor den Query der eigenen Adresse; Test
  proof: TestAPathGoesBeforeTheQueryOfAnOverride
- [x] [00269T] internal/cli/market.go:51 und :144: --json gibt weder Benutzerteil noch Query der Adresse aus; Test
  proof: TestMarketJSONKeepsStderrAndAddressesClean
- [x] [XYE0M3] Ursache ist benannt (Scanner, Fundname, warum das Binary auffällt)
  proof: docs/WINDOWS.md (from 32TTSS): Defender, Bearfoos.A!ml / Wacatac.C!ml, unsigned binary and ML heuristics
- [x] [XYE0M3] Das Windows-Release besteht aus einem Zip, oder es ist dokumentiert, wofür das zweite ist
  proof: docs/WINDOWS.md 'Why a release has two Windows zips'
- [ ] [XYE0M3] Ein frisch heruntergeladenes Windows-Release wird vom Scanner beim Kunden nicht mehr gemeldet
- [x] [VHS67E] Ein Mensch mit einer eigenen, angepassten Kopie von critique, optimize oder testing unter ~/.jaira/lanes erfaehrt von jaira selbst, dass sie verdeckt ist - nicht nur aus den Release-Notes. Nachgestellt mit einem JAIRA_LANES_DIR, das eine solche Kopie enthaelt.
  proof: TestLanesSaysWhichCatalogueCopyAddPassesOver
- [x] [VHS67E] Ein Test haelt die Meldung fest und faellt, wenn sie verschwindet.
  proof: TestShadowedNamesAnEditedCopyOfABuiltin
- [x] [VHS67E] Eine Zeile in core/release/NOTES.md unter '## Unreleased', wenn sich aendert, was der Benutzer sieht oder tut.
  proof: core/release/notes/2HPM0G.md (NOTES.md is closed history per CLAUDE.md)
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/2HPM0G.md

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
- **2026-12-30 11:34 · Sascha** — decisions: (8) the cause is taken from docs/WINDOWS.md; which scanner the customer had on 2026-10-30 was never confirmed. (10) stays open: only a release the customer downloads can show it, and signing is off (SignPath refused). (VHS67E) the warning does not depend on DAW7WP, so it is in; form (1), 'jaira lanes' and 'lanes add' name the shadowed file. Precedence unchanged.
- **2026-12-30 11:34 · Sascha** — waiting: whole package go test ./internal/cli (-timeout 30m) since 11:34
- **2026-12-30 12:16 · Sascha** — go test ./internal/cli whole package: ok, 2190s under load (needs -timeout; 10m default times out). market, selfupdate, lane, shipped, wintrap, role shipped-version test: ok
- **2026-12-30 12:16 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:16 · Sascha** — critique: internal/cli/market.go: the same lane warning reads bare in 'lanes market --json' and with 'jaira: warning: ' in adopt's and in the error object - warner.add takes prefix and text apart, JSON stores the text only. internal/cli/self.go: the comment on Skipped() still says the line goes to stderr under --json.
- **2026-12-30 12:16 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
