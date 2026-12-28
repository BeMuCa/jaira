---
id: 01MAYSJ9RJZYPBZA0WX7FVD0FM
title: "Selbst-Update: die Adresse aus der Umgebung wird streng gelesen, https faellt nie auf http zurueck"
status: in-progress
ready: true
creator: alex
assignee: Sascha
goal: "Ein Update kommt nur von dem Host, den die Person genannt hat."
context: |-
  core/selfupdate/selfupdate.go: OverrideOf (JAIRA_RELEASE_API, JAIRA_RELEASE_DOWNLOADS) zerlegt die Adresse von Hand statt mit net/url. Der Client hat keine Regel fuer Weiterleitungen, und Overridden gibt die Adresse samt Passwort aus, falls eines darin steht.
  Gefunden beim Vergleich mit PR 392 (kinan9011, 2026-12-28), auf master im Code nachgelesen, nicht nachgestellt. Der PR hat eine eigene Loesung; sie ist Vorlage, uebernommen wird nur dieses Stueck, mit Nennung im Commit. Dort: core/selfupdate/address.go.
definition-of-done: "Die Adresse wird mit net/url gelesen; http nur fuer den eigenen Computer, nie mit Benutzerteil; Test"
tags:
  - core
blocked-by: []
related: []
commits:
  - 04841a532dce991b1efa67a0b0a340e8fea738f8
  - 0888b57883af792201b57a8437260bb665834821
  - 88044e6f3529b9e308598aa415eb8755aa4f54c9
  - c15d77aabd2264c5e62c82602ce86cbb3cede3f8
  - 7a4515dabe7d5cceaaeea3c862e27b68a2bd0234
  - 06ba5e66274d87c44e7ca74bcaa05683ab866bcf
  - 41bcac3a51dd3cd66347f3b7b1e9a35b5f4b0dd1
  - 787b6c7e3eefba2bc161a9d1450a13096f7c25ad
  - 32737edfee454cd8ab9cf0ab64050fef0faf0059
  - 1e7b0e485308b68a69e3dba2596165e85d8dfd32
  - 4c803aca261c0170979f3b43a98ae8fc98f57746
created-at: 2026-12-28T17:01:00Z
updated-at: 2026-12-28T18:45:08Z
updated-by: Sascha
claimed-by: NVV6MG-3413155
claimed-at: 2026-12-28T18:28:23Z
outcome-what: "Neun Commits aus PR 392 uebernommen (Autor Kinan) plus Notiz: net/url fuer die Adressen, Pruefung jeder Weiterleitung und jeder Download-Adresse, Warnung bei nicht genutzter Adresse, keine Zugangsdaten in Ausgaben"
outcome-why: "OverrideOf las den Host von Hand (http://localhost:80@fremd galt als lokal), Weiterleitungen auf http wurden befolgt, das Passwort stand in Warnungen und Fehlern"
outcome-resolves: "1: readOverride/trusted; 2: CheckStep im Client und in market.fetch; 3: ShownAddress/CleanError; 4: Notiz"
executed-by: opus-5-6 medium
review-summary: "Die drei Adress-Variablen (JAIRA_RELEASE_API, JAIRA_RELEASE_DOWNLOADS, JAIRA_MARKET_API) werden jetzt mit net/url gelesen statt am Textanfang geprueft: https gilt, http nur fuer genau localhost, 127.0.0.1 oder ::1 und nie mit Benutzerteil. http://localhost:80@fremder.host zaehlt damit nicht mehr als eigener Computer. Beide Clients lehnen eine Weiterleitung von https auf http ab, auch auf den eigenen Computer; die Lane-Liste prueft zusaetzlich jede Download-Adresse, die der Server nennt. Eine gesetzte, aber nicht benutzte Adresse wird mit Grund auf stderr genannt. Meldungen und Fehler zeigen von der Adresse nur Schema, Host und Pfad, im Zweifel gar nichts."
review-gaps: |-
  note: edge: fix-now: core/market/market.go:70 - hat JAIRA_MARKET_API im Query ein @ oder %40 und schon ein eigenes ref, wird ein zweites ref hinten angehaengt; ein Server, der den ersten Wert liest, liefert main statt des Tags (nachgestellt: ?ref=main&user=bob%40corp.com&ref=v0.3.0). Fix: ref vorne einsetzen statt anhaengen, dazu ein Testfall
  note: edge: fix-now: internal/cli/market.go:102 - adopt verwirft die Warnungen von List; eine Lane, die wegen einer http-Download-Adresse uebersprungen wurde, heisst dann "no lane in the marketplace", ohne Grund (nachgestellt). Fix: die Warnungen wie in lanes market auf stderr ausgeben, dazu ein Test
  note: limit: https mit Benutzerteil bleibt erlaubt, das Verbot gilt nur fuer http; so steht es auch in der Release-Notiz
  note: elsewhere: internal/cli/self.go:213 - self upgrade --json ersetzt das Programm, ohne eine wirksame fremde Adresse zu nennen; war vorher schon so, neues Ticket
  note: elsewhere: core/selfupdate/selfupdate.go:190 - der Pfad wird hinter einen Query der eigenen Adresse geklebt, eine Adresse mit ?token=x funktioniert deshalb nicht; war vorher schon so, neues Ticket
  note: elsewhere: internal/cli/market.go:51 und :140 - --json gibt die Download-Adresse der Liste ganz aus, samt Query und Benutzerteil; war vorher schon so, neues Ticket
test-verdict: "pass: core/selfupdate, core/market, core/release, internal/wintrap, core/role-Pruefung und die betroffenen Tests in internal/cli gruen (RC=0); DoD 1-4 im Baum geprueft; Binary gegen lokalen Server ausprobiert, Fehlerweg exit 1 ohne Zugangsdaten; schreibt nichts, daher kein Zwei-Schreiber-Test. Ganze Suite noch nicht gelaufen: CI des Pull Requests"
hunt-verdict: "pass: bughunt done at 61f500b80, 2 change (kein Blocker, als Notiz), 3 pre-existing (Notiz fuer die Person)"
review-verdict: "accept: alle vier Punkte erfuellt und durch Tests belegt, kein Blocker; zwei kleine Kanten gehen einmal zurueck. Die ganze Testsuite lief hier nicht, sie steht vor dem Merge noch aus"
review-round: 1
review-verdict-gaps: |-
  note: edge: fix-now: core/market/market.go:70 - hat JAIRA_MARKET_API im Query ein @ oder %40 und schon ein eigenes ref, wird ein zweites ref hinten angehaengt; ein Server, der den ersten Wert liest, liefert main statt des Tags (nachgestellt: ?ref=main&user=bob%40corp.com&ref=v0.3.0). Fix: ref vorne einsetzen statt anhaengen, dazu ein Testfall
  note: edge: fix-now: internal/cli/market.go:102 - adopt verwirft die Warnungen von List; eine Lane, die wegen einer http-Download-Adresse uebersprungen wurde, heisst dann "no lane in the marketplace", ohne Grund (nachgestellt). Fix: die Warnungen wie in lanes market auf stderr ausgeben, dazu ein Test
  note: limit: https mit Benutzerteil bleibt erlaubt, das Verbot gilt nur fuer http; so steht es auch in der Release-Notiz
  note: elsewhere: internal/cli/self.go:213 - self upgrade --json ersetzt das Programm, ohne eine wirksame fremde Adresse zu nennen; war vorher schon so, neues Ticket
  note: elsewhere: core/selfupdate/selfupdate.go:190 - der Pfad wird hinter einen Query der eigenen Adresse geklebt, eine Adresse mit ?token=x funktioniert deshalb nicht; war vorher schon so, neues Ticket
  note: elsewhere: internal/cli/market.go:51 und :140 - --json gibt die Download-Adresse der Liste ganz aus, samt Query und Benutzerteil; war vorher schon so, neues Ticket
review-check: "1. cd ~/projects/.worktrees/jaira-fvd0fm && JAIRA_RELEASE_API='http://localhost:80@other.invalid' go run ./cmd/jaira self upgrade --check  2. Es erscheint 'warning: JAIRA_RELEASE_API is set but not used' mit Grund, danach die neueste Version von GitHub  3. JAIRA_RELEASE_API='https://anna:geheim@127.0.0.1:1' go run ./cmd/jaira self upgrade --check  4. Der Fehler nennt https://127.0.0.1:1, aber weder anna noch geheim  5. JAIRA_MARKET_API='http://anna:geheim@localhost:1' go run ./cmd/jaira lanes market  6. Die Warnung sagt 'plain http may not carry a user name', darunter steht die Lane-Liste von GitHub. Die Weiterleitung von https auf http braucht einen eigenen Server: go test ./core/selfupdate -run TestRedirectSteps deckt sie ab"
round: 2
back-from: review
back-by: lane
back-count: 1
stop-after-fix: ""
---

# Selbst-Update: die Adresse aus der Umgebung wird streng gelesen, https faellt nie auf http zurueck

## Definition of Done

- [x] Die Adresse wird mit net/url gelesen; http nur fuer den eigenen Computer, nie mit Benutzerteil; Test
  proof: core/selfupdate/address.go trusted() + selfupdate.go readOverride(); TestReleaseHostOverrideRefusesCleartextAndOddSchemes, TestReleaseHostOverrideHonoursHTTPSAndLoopback
- [x] Eine Weiterleitung von https auf http wird abgelehnt; Test
  proof: core/selfupdate/address.go CheckStep()/NewHTTPClient(), core/market/market.go fetch(); TestRedirectSteps, TestListRefusesARedirectToPlainHTTP, TestFetchRefusesAPlainHTTPAddress
- [x] Ausgaben zeigen kein Passwort aus der Adresse; Test
  proof: core/selfupdate/address.go ShownAddress()/CleanError(); TestCleanErrorHidesSecrets, TestOverrideWarningsHideThePassword, TestOverrideErrorsHideThePassword
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/FVD0FM.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 17:32 · Sascha** — Alex 2026-12-28: was sich aus PR 392 direkt uebernehmen laesst, jetzt uebernehmen. Weg: 'git cherry-pick -n -x <sha>' in dieser Reihenfolge (Ref refs/scratch/pr392 liegt lokal), .jaira/, core/web/ui/dist und die Notizen des PRs weglassen, Konflikte auf master aufloesen, dann mit dem urspruenglichen Autor committen (git commit --author), im Betreff die ID dieses Tickets, im Text 'cherry picked from <sha>, PR 392'. Erst lesen, dann uebernehmen: was nicht zu master passt, bleibt weg, mit Grund in einer Notiz. Commits: e4d6c3bfe e792d1def 02705e53b 5963c6c77 8637c2915 0794b3cde.
- **2026-12-28 17:33 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 17:46 · Sascha** — Uebernahme PR 392: alle sechs Commits mit Autor Kinan. Weggelassen: Tickets und Notizen des PRs; TestSpawnRefreshDoesNothingFromATestBinary (SpawnRefresh-Test, auf master schon entfernt/verschoben); TestFetchRefusesAPlainHTTPAddress (gehoert zu einem nicht genannten Commit, Market.Fetch prueft die Adresse nicht selbst - sein einziger Aufrufer nimmt nur Eintraege, die List schon geprueft hat). 'override' in lanes market --json zeigt die Adresse jetzt ohne Benutzerteil und Query. Co-Authored-By-Zeilen der Originale nicht uebernommen (Regel des Repos-Eigentuemers).
- **2026-12-28 17:47 · Sascha** — Dazu 16c90ccd5 aus PR 392 uebernommen, obwohl nicht in der Liste: derselbe Gegenstand, die Pruefung der Adresse sitzt damit an der einen Stelle fetch, und 8637c2915 baut darauf auf. Berichtigt die Notiz davor: TestFetchRefusesAPlainHTTPAddress ist jetzt dabei.
- **2026-12-28 17:48 · Sascha** — Aus PR 392 zusaetzlich zur Liste: 16c90ccd5, 598bdd402, 56b8a2f7b, 954bdd999. Grund fuer 954bdd999: ohne ihn zeigt ein freigegebener Build bei einem als Query gelesenen Passwort mit getipptem %40 Benutzer und Passwortanfang (nachgestellt, der Test des PRs schlaegt ohne die Zeile fehl).
- **2026-12-28 17:49 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 17:50 · Sascha** — critique: gelesen als Ganzes, nichts zu aendern; Pruefung sitzt je an einer Stelle (readOverride, CheckStep, ShownAddress).
- **2026-12-28 17:50 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 17:50 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 17:51 · Sascha** — testing: Binary gegen lokalen Server: Loopback genutzt; http mit Benutzerteil genannt und nicht genutzt; https mit Passwort: Fehler ohne Zugangsdaten, exit 1; getipptes %40: Adresse nicht gezeigt; lanes market --json ebenso. Zwei Schreiber: entfaellt, die Aenderung schreibt nichts.
- **2026-12-28 17:51 · Sascha** — waiting: bug hunt (Unteragent) und go test ./internal/cli (heavy-Warteschlange) since 17:51
- **2026-12-28 18:14 · Sascha** — testing: internal/cli nur mit den Tests, die diese Aenderung betrifft (SelfUpgrade, LanesMarket, SkippedOverride, OverrideWarn, OverrideErr, NewerRelease): gruen, 7 s; dazu core/selfupdate, core/market, core/release, internal/wintrap, core/role-Pruefung gruen. Kein breiter internal/cli-Lauf, auf Ansage des Teamleads (Rechner voll): die ganze Suite laeuft in der CI des Pull Requests auf drei Systemen, gemergt wird nur bei Gruen.
- **2026-12-28 18:26 · Sascha** — bughunt: change: core/market/market.go:70 - class: a JAIRA_MARKET_API whose query holds an @ or %40 and already names a ref gets a second ref appended instead of the first one replaced; example: a released 0.3.0 with https://m.invalid/lanes?ref=main&user=bob%40corp.com asks for ...ref=main&user=bob%40corp.com&ref=v0.3.0, so a server that reads the first value (Go Query().Get does) serves main while Unpinned() reports nothing; without the @ the ref is replaced correctly. Not marked blocker: it needs both an @ and an own ref in the query and a first-value server; ran: scratch test in core/market printing apiBase(), first ref="main"
- **2026-12-28 18:26 · Sascha** — bughunt: change: internal/cli/market.go:102 - class: adopt drops the warnings of List, so a lane that exists but was skipped is reported as not existing (exit 2, no_such_lane); the drop itself is old, but since core/market/market.go:214 a lane with a plain-http download address, which could be adopted before, now reaches it; example: an https lane host listing critique with download_url http://mirror.invalid/critique.md: adopt critique says `no lane "critique" in the marketplace; available: []`, stderr empty, the refusal is never named (lanes market does name it). Not marked blocker: nothing wrong is installed, only the reason is wrong; ran: scratch test in internal/cli
- **2026-12-28 18:26 · Sascha** — bughunt: pre-existing: internal/cli/self.go:213 - class: a release host override in effect is not named on some paths of self upgrade: --json (213-226), --check --json (171), already up to date (188), and any failed download, though the comment at 228 says a replacement from another host never happens quietly; example: self upgrade --json with both overrides set replaces the binary, and neither stdout nor stderr names the override; blame: 9bebf2a2f8, 5ca85e2cdf, 225b88d0fb (before the ticket); ran: scratch test in internal/cli, compared with the same run without --json, which does warn
- **2026-12-28 18:26 · Sascha** — bughunt: pre-existing: core/selfupdate/selfupdate.go:190 - class: a path is glued onto an override that carries a query or fragment, also in DownloadURL at 247; example: JAIRA_RELEASE_API=https://m.invalid/api?token=x requests /api with token=x/releases/latest, so the path is never asked for and the token is spoiled; blame: 5ca85e2cdf (before the ticket); read
- **2026-12-28 18:26 · Sascha** — bughunt: pre-existing: internal/cli/market.go:140 - class: the download address served by the listing is printed whole in --json, query and user part included, also in the listing at 51; example: a download_url ending in ?token=s3cr appears as "url" in the output of lanes market adopt critique --json, so it lands in a log; blame: 2fb8f177aa (before the ticket); ran: scratch test in internal/cli
- **2026-12-28 18:26 · Sascha** — hunt report: 5 findings, 2 of them change (no blocker), all as notes on FVD0FM | read whole: core/selfupdate (non-test files, address_test.go, override_test.go), core/market, internal/cli/market.go, self.go and override_warning_test.go, the release note; docs/COMMANDS.md only as the diff of this ticket and the lines on these commands | not checked: a real private mirror or GitHub over the network, and Windows replace (read only); go test -race ./core/market ./core/selfupdate passed
- **2026-12-28 18:27 · Sascha** — bughunt: done at 61f500b80 - 5 findings (2 change, 3 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/FVD0FM.md core/selfupdate/address.go core/selfupdate/address_test.go core/selfupdate/override_test.go core/selfupdate/selfupdate.go docs/COMMANDS.md internal/cli/market.go internal/cli/override_warning_test.go internal/cli/self.go
- **2026-12-28 18:27 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 18:27 · Sascha** — waiting: review (neuer Agent, run-lane.sh) since 18:27
- **2026-12-28 18:35 · Sascha** — review: done at 61f500b80
- **2026-12-28 18:35 · Sascha** — review: fix-now: (1) core/market/market.go:70 - ref vorne in den Query setzen statt anhaengen, Testfall mit eigenem ref und %40; (2) internal/cli/market.go:102 - adopt gibt die Warnungen von List auf stderr aus, Test mit http-Download-Adresse
- **2026-12-28 18:35 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 18:36 · Sascha** — stop-after-fix gesetzt: zwei fix-now-Kanten, unter 50 Zeilen, weder Sperre noch Parser.
- **2026-12-28 18:45 · Sascha** — stop-after-fix wieder geleert: mit den Tests sind es 53 Zeilen, die Grenze ist 50. Beide fix-now-Kanten zu: ref steht jetzt vorne im Query (TestThePinIsTheFirstRef, acht Query-Formen), adopt nennt die Warnungen auf stderr (TestLanesMarketAdoptSaysWhyALaneWasSkipped).
