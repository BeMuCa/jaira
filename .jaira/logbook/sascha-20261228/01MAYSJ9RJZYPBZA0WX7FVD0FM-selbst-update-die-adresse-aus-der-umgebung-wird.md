---
id: 01MAYSJ9RJZYPBZA0WX7FVD0FM
title: "Selbst-Update: die Adresse aus der Umgebung wird streng gelesen, https faellt nie auf http zurueck"
status: done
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
  - 4c803aca261c0170979f3b43a98ae8fc98f57746
  - 1e7b0e485308b68a69e3dba2596165e85d8dfd32
  - 32737edfee454cd8ab9cf0ab64050fef0faf0059
  - 787b6c7e3eefba2bc161a9d1450a13096f7c25ad
  - 41bcac3a51dd3cd66347f3b7b1e9a35b5f4b0dd1
  - 06ba5e66274d87c44e7ca74bcaa05683ab866bcf
  - 7a4515dabe7d5cceaaeea3c862e27b68a2bd0234
  - c15d77aabd2264c5e62c82602ce86cbb3cede3f8
  - 88044e6f3529b9e308598aa415eb8755aa4f54c9
  - 0888b57883af792201b57a8437260bb665834821
  - 04841a532dce991b1efa67a0b0a340e8fea738f8
  - 61f500b800ac52e45ce655bc3edc85f0476207c7
  - 28bf3ce2be42b17fdc322bce1973e426a6740eeb
  - 8234c41eac3796031a44a5edaa4258bcd179fad4
created-at: 2026-12-28T17:01:00Z
updated-at: 2026-12-28T19:07:11Z
updated-by: Sascha
claimed-by: NVV6MG-3413155
claimed-at: 2026-12-28T18:28:23Z
outcome-what: "Neun Commits aus PR 392 (Autor Kinan) plus eigene: net/url fuer die Adressen, Pruefung jeder Weiterleitung und Download-Adresse, Warnung bei nicht genutzter Adresse, keine Zugangsdaten in Ausgaben; nach dem Review: ref vorne im Query, adopt nennt uebersprungene Lanes"
outcome-why: "OverrideOf las den Host von Hand, Weiterleitungen auf http wurden befolgt, das Passwort stand in Warnungen und Fehlern"
outcome-resolves: "1: readOverride/trusted; 2: CheckStep im Client und in market.fetch; 3: ShownAddress/CleanError; 4: Notiz"
executed-by: opus-5-6 medium
review-summary: "Volles Review, zweite Runde (54 geaenderte Zeilen seit 61f500b80). jaira liest die drei Adressen aus der Umgebung (JAIRA_RELEASE_API, JAIRA_RELEASE_DOWNLOADS, JAIRA_MARKET_API) jetzt mit net/url, also mit demselben Parser, der spaeter die Verbindung aufbaut. Erlaubt sind https und http nur fuer localhost, 127.0.0.1 und ::1 ohne Benutzerteil; http://localhost:80@anderer.host wird nicht mehr genutzt. Eine nicht genutzte Adresse nennt jaira auf stderr mit Grund und fragt dann GitHub. Jede Weiterleitung und jede Download-Adresse einer Lane wird geprueft, von https auf http geht es nie. Warnungen und Fehler zeigen von der eigenen Adresse nur Host und Pfad. Neu seit der ersten Runde: der Tag dieser Version steht vorne im Query, und lanes market adopt nennt uebersprungene Lanes mit Grund."
review-gaps: |-
  note: edge: core/market/market.go:72 - hat JAIRA_MARKET_API im Query ein @ oder %40 und ein eigenes ref, gehen zwei verschiedene ref hinaus (nachgestellt: ?ref=v0.3.0&ref=main&user=bob%40corp.com); ein Server, der den letzten Wert liest, liefert main statt des Tags. Fix: das eigene ref aus dem rohen Query streichen, ohne den Rest neu zu kodieren; der Test prueft dann, dass es nur ein ref gibt
  note: edge: internal/cli/market.go:108, dazu :85 und internal/cli/self.go:120 - mit --json steht die Warnung als Klartext vor dem Fehler-JSON auf stderr, ein JSON-Parser scheitert daran (nachgestellt mit lanes market adopt); Exit-Code und stdout stimmen. Fix: entscheiden, ob die Warnung unter --json wegfaellt oder ein Feld im JSON wird
  note: limit: https mit Benutzerteil bleibt erlaubt, das Verbot gilt nur fuer http; so steht es auch in der Release-Notiz
  note: elsewhere: internal/cli/self.go:213 - self upgrade --json ersetzt das Programm, ohne eine wirksame fremde Adresse zu nennen; war vorher schon so, neues Ticket
  note: elsewhere: core/selfupdate/selfupdate.go:190 - der Pfad wird hinter einen Query der eigenen Adresse geklebt, eine Adresse mit ?token=x funktioniert deshalb nicht; war vorher schon so, neues Ticket
  note: elsewhere: internal/cli/market.go:51 und :144 - --json gibt die Download-Adresse der Liste ganz aus, samt Query und Benutzerteil; war vorher schon so, neues Ticket
test-verdict: "pass: core/market, core/selfupdate, core/release, internal/wintrap, core/role-Pruefung, betroffene internal/cli-Tests gruen (RC=0); beide fix-now-Kanten zu, je mit Test; DoD 1-4 erfuellt; schreibt nichts. Ganze Suite noch nicht gelaufen: CI des Pull Requests"
hunt-verdict: "pass: bughunt done at 28bf3ce2b, 2 change (kein Blocker, als Notiz), 0 pre-existing; danach nur eine Zeile in der Release-Notiz"
review-verdict: "accept: alle vier Punkte erfuellt und durch Tests belegt, beide Kanten der ersten Runde behoben, kein Blocker; zwei kleine Kanten bleiben als Notiz. Die ganze Testsuite lief hier nicht, sie steht vor dem Merge noch aus"
review-round: 2
review-verdict-gaps: |-
  note: edge: core/market/market.go:72 - hat JAIRA_MARKET_API im Query ein @ oder %40 und ein eigenes ref, gehen zwei verschiedene ref hinaus (nachgestellt: ?ref=v0.3.0&ref=main&user=bob%40corp.com); ein Server, der den letzten Wert liest, liefert main statt des Tags. Fix: das eigene ref aus dem rohen Query streichen, ohne den Rest neu zu kodieren; der Test prueft dann, dass es nur ein ref gibt
  note: edge: internal/cli/market.go:108, dazu :85 und internal/cli/self.go:120 - mit --json steht die Warnung als Klartext vor dem Fehler-JSON auf stderr, ein JSON-Parser scheitert daran (nachgestellt mit lanes market adopt); Exit-Code und stdout stimmen. Fix: entscheiden, ob die Warnung unter --json wegfaellt oder ein Feld im JSON wird
  note: limit: https mit Benutzerteil bleibt erlaubt, das Verbot gilt nur fuer http; so steht es auch in der Release-Notiz
  note: elsewhere: internal/cli/self.go:213 - self upgrade --json ersetzt das Programm, ohne eine wirksame fremde Adresse zu nennen; war vorher schon so, neues Ticket
  note: elsewhere: core/selfupdate/selfupdate.go:190 - der Pfad wird hinter einen Query der eigenen Adresse geklebt, eine Adresse mit ?token=x funktioniert deshalb nicht; war vorher schon so, neues Ticket
  note: elsewhere: internal/cli/market.go:51 und :144 - --json gibt die Download-Adresse der Liste ganz aus, samt Query und Benutzerteil; war vorher schon so, neues Ticket
review-check: "1. cd ~/projects/.worktrees/jaira-fvd0fm && JAIRA_RELEASE_API='http://localhost:80@other.invalid' go run ./cmd/jaira self upgrade --check  2. Es erscheint 'warning: JAIRA_RELEASE_API is set but not used' mit Grund, danach die neueste Version von GitHub  3. JAIRA_RELEASE_API='https://anna:geheim@127.0.0.1:1' go run ./cmd/jaira self upgrade --check  4. Der Fehler nennt https://127.0.0.1:1, aber weder anna noch geheim  5. JAIRA_MARKET_API='http://anna:geheim@localhost:1' go run ./cmd/jaira lanes market  6. Die Warnung sagt 'plain http may not carry a user name', darunter steht die Lane-Liste von GitHub. Weiterleitung und uebersprungene Lane brauchen einen eigenen Server: go test ./core/selfupdate -run TestRedirectSteps und go test ./internal/cli -run TestLanesMarketAdoptSaysWhyALaneWasSkipped decken sie ab"
round: 2
back-from: review
back-by: lane
back-count: 1
stop-after-fix: ""
given-back: 0 before round 2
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
- **2026-12-28 18:45 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 18:45 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 18:45 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 18:46 · Sascha** — waiting: bug hunt Runde 2 (Unteragent) since 18:46
- **2026-12-28 18:47 · Sascha** — bughunt: change: core/market/market.go:72 - class: a JAIRA_MARKET_API whose query holds an @ or %40 and names a ref of its own goes out with two different refs; since the pin now stands in front, a server that reads the last value of a repeated parameter (PHP does) serves the own ref instead of the tag, and the comment at 70 "a server reads the first one" holds only for some servers; before 28bf3ce2b it was the first-value servers that went wrong; example: a released 0.3.0 with https://m.invalid/lanes?ref=main&user=bob%40corp.com asks for ?ref=v0.3.0&ref=main&user=bob%40corp.com, while without the %40 the own ref is replaced; TestThePinIsTheFirstRef reads only the first value and cannot see it. Not marked blocker: it needs an own ref, an @ and a last-value server; ran: scratch test in core/market printing Query()["ref"] = [v0.3.0 main]; the server side is read, not run
- **2026-12-28 18:47 · Sascha** — bughunt: change: internal/cli/market.go:107 - class: plain-text warnings go to stderr under --json too, in front of the structured error that --json promises there (root.go:239), so stderr as a whole is no JSON any more; same pattern from this ticket in market.go:85 (skipped address) and self.go:120; root.go:379 and 384 hold such warnings back under --json; example: --json lanes market adopt critique, with a listing whose download_url is http://mirror.invalid/critique.md: exit 2, stderr starts with "jaira: warning: ..." and then the error object, a JSON parser fails at column 1; also with any one broken lane in the listing and a mistyped id. Not marked blocker: exit code and stdout stay right; ran: built binary against a local server, stderr parsed with python json (JSONDecodeError), same for the skipped address
- **2026-12-28 18:47 · Sascha** — hunt report: 2 findings, both change (no blocker), as notes on FVD0FM | read whole: none anew, all files were read in the first hunt; read as a diff since 61f500b80: core/market/market.go and its test, internal/cli/market.go and override_warning_test.go, with the functions around them | not checked: a real last-value server; the full internal/cli suite (only TestLanesMarket* and TestOverride*, plus core/market and core/selfupdate, all green). The hunter had run jaira show before loading the role, so it saw the story and the earlier notes: these eyes were not fully fresh
- **2026-12-28 18:47 · Sascha** — bughunt: done at 28bf3ce2b - 2 findings (2 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/FVD0FM.md core/selfupdate/address.go core/selfupdate/address_test.go core/selfupdate/override_test.go core/selfupdate/selfupdate.go docs/COMMANDS.md internal/cli/market.go internal/cli/override_warning_test.go internal/cli/self.go
- **2026-12-28 18:48 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 18:48 · Sascha** — waiting: review Runde 2 (neuer Agent, run-lane.sh) since 18:48
- **2026-12-28 18:58 · Sascha** — review: done at 8234c41ea
- **2026-12-28 18:59 · Sascha** — hunt report: 0 findings | read whole: none anew; read as a diff since 28bf3ce2b: core/release/notes/FVD0FM.md, one added line, checked against lanes market adopt in a built binary | done by the review agent because the move to signoff asked for a hunt of HEAD; it had read the ticket's story, so these eyes were not fresh
- **2026-12-28 19:00 · Sascha** — bughunt: done at 8234c41ea - 0 findings (0 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/market/market.go core/market/market_test.go core/release/notes/FVD0FM.md core/selfupdate/address.go core/selfupdate/address_test.go core/selfupdate/override_test.go core/selfupdate/selfupdate.go docs/COMMANDS.md internal/cli/market.go internal/cli/override_warning_test.go internal/cli/self.go
- **2026-12-28 19:00 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-28 19:02 · Sascha** — report: PR 392 uebernommen (die sechs genannten Commits plus 16c90ccd5, 598bdd402, 56b8a2f7b, 954bdd999, Autor Kinan) und vier eigene; Branch auf origin (Fork) gepusht, 8234c41ea | signoff, context 205k of 1000k, cache warm 60 min nach der letzten Antwort | offen: Abnahme durch eine Person (review-check, drei Befehle); ganze Suite erst in der CI des Pull Requests; zwei kleine Kanten und drei alte Fehler als Notiz, fuer die alten ist noch kein Ticket angelegt
- **2026-12-28 19:04 · Sascha** — Accepted from signoff: Alex 2026-12-26 im Chat: 'можешь все принять и сделать следующий релиз'. Vom Teamlead ausgefuehrt, mit --force.
