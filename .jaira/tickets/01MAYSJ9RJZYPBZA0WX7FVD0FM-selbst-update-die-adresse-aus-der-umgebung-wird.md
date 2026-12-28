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
commits: []
created-at: 2026-12-28T17:01:00Z
updated-at: 2026-12-28T17:48:34Z
updated-by: Sascha
claimed-by: NVV6MG-2799231
claimed-at: 2026-12-28T17:33:44Z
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
