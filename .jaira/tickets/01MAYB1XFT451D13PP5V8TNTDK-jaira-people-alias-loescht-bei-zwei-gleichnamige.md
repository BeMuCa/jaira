---
id: 01MAYB1XFT451D13PP5V8TNTDK
title: jaira people alias loescht bei zwei gleichnamigen Zeilen auch die falsche
status: in-progress
ready: true
creator: alex
assignee: Sascha
goal: "Ein people-Befehl entfernt nie Namen, Computer-ids oder Schluessel einer Zeile, die er nicht zusammenfuehrt."
context: |-
  Stehen in der Personenliste zwei Zeilen mit demselben Namen, loescht 'jaira people alias' beide. Aliase, Computer-id und Schluessel der zweiten sind weg, ohne Meldung.
  Nachgestellt am 2026-12-28 mit einem Scratch-Test im Paket core/people: Zeilen 'alice: al', 'bob: <Schluessel>' und 'bob: robert, id=abc123', dann Alias(alice, bob). Ergebnis ohne Fehler: nur alice bleibt, robert und id=abc123 fehlen.
  Ursache: core/people/people.go Zeile 559, join loescht nach Namen (slices.DeleteFunc auf x.Name) statt nach der Stelle in der Liste.
  Selten: jaira schreibt selbst keine zwei gleichnamigen Zeilen. Es braucht eine Bearbeitung von Hand oder einen fremden Push.
  Gefunden von einem Bughunt-Agenten bei der Probe zu ESGK5H.
definition-of-done: join entfernt genau die zusammengefuehrte Zeile; Test mit zwei gleichnamigen Zeilen in beiden Reihenfolgen
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-28T12:47:23Z
updated-at: 2026-12-29T23:28:07Z
updated-by: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-479172
claimed-at: 2026-12-29T23:13:41Z
executed-by: sonnet-5-6 medium
outcome-what: "people alias: join entfernt genau die zusammengefuehrte Zeile (nach Stelle, nicht nach Namen); kein eigener Name als Alias auf der verbleibenden Zeile"
outcome-why: "Zwei gleichnamige Zeilen verloren beide, samt Aliasen, ids und Schluesseln; im umgekehrten Fall Panic"
outcome-resolves: "DoD 1-4; geprueft: Fehlerpfade (kein neuer), ungewoehnliche Eingabe (doppelte Namen, Gross/klein, Reihenfolge), Nebenlaeufigkeit und Rechte unveraendert (reine Listenoperation)"
review-summary: none
review-gaps: "none: place ersetzt die Schleife in merge und das Loeschen in join, sonst nichts doppelt oder tot"
test-verdict: "pass: vet, core/people -race, wintrap, Rollen-Manifest, internal/cli People|Alias|Whoami alle RC=0; DoD 1-4 im Baum geprueft; im Scratch-Board: zwei gleichnamige Zeilen -> nur die gemeinte faellt weg, frueherer Panic-Fall geht; zwei parallele alias-Aufrufe beide angekommen; ohne Remote rc=3, Ref unveraendert; ganze Suite: noch nicht gelaufen"
hunt-verdict: "fail: nach dem Join bleibt eine zweite Zeile gleichen Namens, der neue Alias wirkt nicht trotz Erfolgsmeldung"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# jaira people alias loescht bei zwei gleichnamigen Zeilen auch die falsche

## Definition of Done

- [x] join entfernt genau die zusammengefuehrte Zeile; Test mit zwei gleichnamigen Zeilen in beiden Reihenfolgen
  proof: core/people/people.go join (nach Stelle); TestJoiningDropsOnlyTheJoinedLine
- [x] Alle anderen Stellen in core/people, die eine Zeile nach Namen loeschen, sind geprueft und im Ticket genannt
  proof: Ticket-Notiz 'Geprueft (DoD 2)': join, merge, Unalias
- [x] Release Note in core/release/notes/<ID>.md
  proof: core/release/notes/8TNTDK.md
- [x] Zusammenfuehren trifft genau die gemeinte Zeile, auch wenn die Zielzeile denselben Namen traegt (kein Panic, keine falsche Zeile), ohne Ruecksicht auf Gross-/Kleinschreibung und Reihenfolge
  proof: TestJoiningDropsOnlyTheJoinedLine (beide Reihenfolgen, Bob/bob, p per Alias gefunden)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 23:12 · Sascha** — Teamlead 2026-12-29 (Alex away, usage limit short): Subagents on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes. Only touched tests, through 'heavy'; the whole suite runs once in the batch PR. Push your branch to origin, open no PR.
- **2026-12-29 23:13 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 23:17 · Sascha** — Geprueft (DoD 2), jede Loeschstelle in core/people: join loeschte nach Namen (behoben, jetzt nach Stelle); merge loescht schon nach Stelle (jetzt ueber dieselbe Hilfe place); slices.DeleteFunc in merge entfernt nur das id-Token dieses Computers aus einer Zeile; Unalias filtert Namen nur innerhalb einer per Zeiger gefundenen Zeile. Keine weitere. join fand p ausserdem per Namen wieder: traf die erste gleichnamige Zeile, bei 'bob: <key>' + 'bob: robert' und Alias(robert, bob) Panic.
- **2026-12-29 23:17 · Sascha** — Rand, nicht behoben (kein Loeschen): Claim mit how=Rename ruft l.Rename(p.Name, ...), das die Zeile nach Namen sucht; stehen zwei gleichnamige Zeilen da und p ist per id die zweite, wird die erste umbenannt. Nichts geht verloren.
- **2026-12-29 23:17 · Sascha** — waiting: go test ./core/people in jaira queue (background task b6ap0v81f) since 23:16
- **2026-12-29 23:22 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-29 23:22 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-29 23:23 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-29 23:23 · Sascha** — waiting: bughunt agent und go test (bqzo1bptn) since 23:25
- **2026-12-29 23:27 · Sascha** — bughunt: change: blocker: core/people/people.go:266-279 (join at 563-571) - class: a keys-only line is joined while a second line of the same name stays, and Find prefers a line own name over any alias, so the new alias has no effect although the command reports "now also goes by" (exit 0); example: "alice: al / bob: jaira-key-v1.k / bob: robert, id=abc123", "people alias alice bob": writes "alice: al, bob, k", Canonical("bob") is still "bob", a rerun says "bob is a name of bob"; with a second keys-only "Bob:" line a rerun joins again and appends "bob" twice. TestJoiningDropsOnlyTheJoinedLine case 1 expects this file but never asks who "bob" is afterwards. Before the change both lines were deleted and the alias did resolve to alice (losing data). ran: go test -overlay <scratch test> ./core/people (changed=true err=nil canonical(bob)="bob")
- **2026-12-29 23:27 · Sascha** — hunt report: 1 finding (1 change, a blocker), as a note on 8TNTDK | read whole: core/people (people.go, store.go, people_test.go; other test files of the package only run), the release note; callers of Alias/Claim looked up, internal/cli/people.go read around alias/unalias/trust | not run: the CLI end to end against a remote; only the package tests and a scratch test
- **2026-12-29 23:27 · Sascha** — bughunt: done at f9336c2d1 - first hunt, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/people/people.go core/people/people_test.go core/release/notes/8TNTDK.md
- **2026-12-29 23:27 · Sascha** — testing: note: edge: 'people alias <Alias von bob> bob' ueber die Join-Zeile meldet 'bob now also goes by bob' (Ref ist richtig); nur Wortlaut
- **2026-12-29 23:27 · Sascha** — waiting: bughunt agent since 23:28
- **2026-12-29 23:28 · Sascha** — decision (worker 2026-12-29): Gehoert der Name ausser zur Zielperson auch nur zu einer Zeile, die mehr als Schluessel hat, wird 'alias' abgelehnt (ErrTaken, nichts geaendert), wie heute schon in der umgekehrten Reihenfolge. Sonst werden alle reinen Schluesselzeilen dieses Namens zusammengefuehrt. Regel: nach Erfolg meint der Alias die Zielperson.
