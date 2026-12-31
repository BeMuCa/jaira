---
id: 01MB2W4Y7YTBS7F8EWHD2HPM0G
title: "Sammel: Update, Lanes und Installation"
status: done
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
  - 75be1bd3ac2e55f336c78e1cfef15ddc540fdf09
  - d5c17f42df5b02e661457a68f9b5d8418237daeb
created-at: 2026-12-30T07:03:06Z
updated-at: 2026-12-30T19:30:55Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T10:25:06Z"
claimed-by: NVV6MG-2739930
claimed-at: 2026-12-30T12:33:57Z
executed-by: sonnet-5-6 medium
outcome-what: "No lane or jaira-section rewrite in linked worktrees; own release/market addresses with a query work and --json keeps stderr JSON-only without leaking; 'jaira lanes' names a shadowed lane copy; two Windows zips documented"
outcome-why: reap.sh kept worktrees over files nobody asked for; five FVD0FM leftovers; a customised lane was passed over silently
outcome-resolves: "DoD 1-9 and 11-14 met with proofs; 10 (customer scanner) stays open, only a download at the customer can show it. Checked: concurrency (no new writers), error paths (warnings carried into the error object), unusual input (query with @, %40, repeated or encoded ref), permissions (addresses shown without user and query)"
review-summary: "Full review of 5ffe0ec and 75be1bd. In a linked git worktree the first command after an upgrade no longer rewrites lanes or the jaira section. A release or market address with its own query now works (path goes before the query, exactly one ref). With --json, self upgrade and lanes market keep stderr for the error object only and carry warnings in a field; addresses are printed without user name and query. 'jaira lanes' and 'lanes add' name a person's edited catalogue copy of a shipped lane. The two Windows zips are documented. Targeted tests green; the whole suite was not run."
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  note: edge: internal/cli/update.go:75 - a linked worktree of a bare clone, of a --separate-git-dir repository or of a submodule is still rewritten, because gitwt.MainCheckout answers "" there (core/gitwt/gitwt.go:74); fix: decide by the commondir file alone
  note: edge: internal/cli/self.go:231 - self upgrade --json puts the child's whole stderr, its JSON error object included, into one warnings string (bughunt); fix: take the message out of the object
  note: edge: internal/cli/update.go:113 - a new linked worktree still prints "run 'jaira update'", and running it there leaves the uncommitted files D6WQG3 is about; fix: no pointer in a linked worktree
  note: limit: DoD 10 stays open: only a release downloaded at the customer can show it, no code round can; a person ticks, rewords or drops it before done
  note: limit: DoD 8 - the scanner and finding at the customer were never confirmed; docs/WINDOWS.md names the Defender findings reported for the release files
  note: limit: the settings screen lane catalogue offers the built-in without saying a copy is shadowed; jaira lanes and lanes add say it
test-verdict: "pass: build, go vet linux+windows, shipped-history, ticket-commit check ok; whole internal/cli ok (2190s), then touched tests after the warning fix; market, selfupdate, lane, wintrap, role shipped-version ok; real linked worktree stays clean while main is rewritten; shadowed lane named; connection failure exits 1 with JSON only. No new writers. DoD 10 open: only a download at the customer shows it"
hunt-verdict: "pass: bughunt done at 75be1bd3a, 2 change edges (no blocker, notes for the person), 0 pre-existing; change touches address secrets: hunter covered permissions/input, no closing hunt due"
review-verdict: "accept: no blocker found; DoD 1-9 and 11-14 are met by the code, DoD 10 stays open for a person (no code change can close it), whole suite not run"
review-round: 2
review-verdict-gaps: |-
  note: edge: internal/cli/update.go:75 - a linked worktree of a bare clone, of a --separate-git-dir repository or of a submodule is still rewritten, because gitwt.MainCheckout answers "" there (core/gitwt/gitwt.go:74); fix: decide by the commondir file alone
  note: edge: internal/cli/self.go:231 - self upgrade --json puts the child's whole stderr, its JSON error object included, into one warnings string (bughunt); fix: take the message out of the object
  note: edge: internal/cli/update.go:113 - a new linked worktree still prints "run 'jaira update'", and running it there leaves the uncommitted files D6WQG3 is about; fix: no pointer in a linked worktree
  note: limit: DoD 10 stays open: only a release downloaded at the customer can show it, no code round can; a person ticks, rewords or drops it before done
  note: limit: DoD 8 - the scanner and finding at the customer were never confirmed; docs/WINDOWS.md names the Defender findings reported for the release files
  note: limit: the settings screen lane catalogue offers the built-in without saying a copy is shadowed; jaira lanes and lanes add say it
review-check: "1. cd ~/projects/.worktrees/jaira-2hpm0g && mkdir -p /tmp/jc && sed \"s/^description: /description: mine, /\" core/lane/builtin/25-critique.md > /tmp/jc/critique.md && JAIRA_LANES_DIR=/tmp/jc go run ./cmd/jaira lanes - a warning names /tmp/jc/critique.md and says to use jaira lanes use critique  2. rm /tmp/jc/critique.md && JAIRA_LANES_DIR=/tmp/jc go run ./cmd/jaira lanes - the warning about your lane is gone  3. JAIRA_MARKET_API=ftp://x go run ./cmd/jaira lanes market --json 2>/tmp/jc/err; wc -c /tmp/jc/err - the answer has a warnings field naming JAIRA_MARKET_API and the file is 0 bytes (needs network)  4. open docs/WINDOWS.md - a section explains why a release has two Windows zips"
given-back: 0 before round 2
accepted-while-away: "2026-12-30T12:35:54Z"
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
- [-] [XYE0M3] Ein frisch heruntergeladenes Windows-Release wird vom Scanner beim Kunden nicht mehr gemeldet
  proof: moved to its own ticket: only a person at the customer can check it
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
- **2026-12-30 12:19 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:19 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:19 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:22 · Sascha** — bughunt: change: internal/cli/update.go:75 - class: 'linked worktree' is decided by gitwt.MainCheckout (core/gitwt/gitwt.go:74), which also answers "" for a linked worktree whose common git dir is not named .git, so the automatic refresh still rewrites lanes and the jaira section there, against README and release note; example: 'git worktree add' from a bare clone proj.git, from a --separate-git-dir repo, or from a submodule - each new one has its own state dir and is rewritten; ran: probe of those layouts, commondir resolves to proj.git / sep.store, not .git (submodule case: read). Edge: uncommon layouts, and a bare one has no main checkout to do the refresh instead
- **2026-12-30 12:22 · Sascha** — bughunt: change: internal/cli/self.go:231 - class: the child's whole stderr is put into one 'warnings' string, including its structured error object; example: 'self upgrade --json' where an edited skill file makes 'update --roles --json' exit 3 - warnings holds an escaped {"error":{...}} JSON text (several lines, with stderr lines before it glued into the same string) instead of a message; read: self.go:231-240, update.go editedError, root.go report. Edge: nothing is lost
- **2026-12-30 12:22 · Sascha** — hunt report: 2 findings, both change, neither a blocker, noted on 2HPM0G | read whole: every listed file (internal/cli/tickets.go and lanes.go: the lanes commands and their callers, not every other command in them) plus core/selfupdate address.go and cache.go; the rest of the core/lane and internal/cli packages only where the change calls into them | not checked: Windows behaviour and a real release upgrade (no network or release run); tests run: core/market, core/selfupdate, core/lane and the change's internal/cli tests, all pass
- **2026-12-30 12:22 · Sascha** — bughunt: done at 75be1bd3a - first hunt, 2 findings (2 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/lane/shadowed.go core/lane/shadowed_test.go core/market/market.go core/market/market_test.go core/release/notes/2HPM0G.md core/selfupdate/selfupdate.go core/selfupdate/under_test.go docs/WINDOWS.md internal/cli/lanes.go internal/cli/market.go internal/cli/override_warning_test.go internal/cli/quietjson_test.go internal/cli/root.go internal/cli/self.go internal/cli/tickets.go internal/cli/update.go internal/cli/warn.go
- **2026-12-30 12:23 · Sascha** — testing: gates and function checked (build, vet linux+windows, touched tests, real linked worktree stays clean while main is rewritten). waiting: bug hunter since 12:23
- **2026-12-30 12:23 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:23 · Sascha** — waiting: fresh review agent since 12:23
- **2026-12-30 12:34 · Sascha** — review: done at 75be1bd3a
- **2026-12-30 12:34 · Sascha** — review: fix-now not used: the teamlead note of 10:24 says blockers only, edges as notes
- **2026-12-30 12:34 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 12:35 · Sascha** — report: worktrees stay clean after an upgrade, own addresses with a query and --json fixed, shadowed lanes named, two Windows zips documented; pushed to origin, no PR | signoff, context 245k of 1000k, cache warm 60 min | DoD 10 open (only a download at the customer shows it): person ticks, rewords or drops it; 3 edge notes; whole suite: not run yet
- **2026-12-30 12:35 · Sascha** — accepted by the teamlead, the person was away
