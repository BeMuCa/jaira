---
id: 01MAYB1XFT451D13PP5V8TNTDK
title: jaira people alias loescht bei zwei gleichnamigen Zeilen auch die falsche
status: done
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
commits:
  - f9336c2d1fcdda6386b614e606191f52b2c56c42
  - ae585793a0f315e285155f36c4dd3098efba82e5
  - a51f7ec52966e2ad7dda2cec694c68800e01dad6
created-at: 2026-12-28T12:47:23Z
updated-at: 2026-12-30T00:11:24Z
updated-by: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-1499564
claimed-at: 2026-12-29T23:57:41Z
executed-by: sonnet-5-6 medium
outcome-what: "people alias: join entfernt genau die zusammengefuehrte Zeile (nach Stelle); gehoert der Name auch einer Zeile mit mehr als Schluesseln, wird abgelehnt; alle Schluesselzeilen des Namens werden zusammengefuehrt"
outcome-why: "Zwei gleichnamige Zeilen verloren beide samt Aliasen, ids und Schluesseln; ein Join mit verbleibender Namenszeile meldete Erfolg ohne Wirkung"
outcome-resolves: "DoD 1-4; geprueft: Fehlerpfade (Ablehnung aendert nichts), Eingaben (doppelte Namen, Gross/klein, Reihenfolge, Name als Alias einer anderen Zeile), Nebenlaeufigkeit und Rechte unveraendert"
review-summary: "Full review of f9336c2d1 and ae585793a. 'jaira people alias' used to delete every line carrying the joined line's name; it now removes exactly the joined line, by its place in the list. All keys-only lines going by the alias are joined into the person; if another line with more than keys goes by it, the command is refused and nothing changes. A release note is added."
review-gaps: |-
  note: edge: core/people/people.go:268 - a second line of the same person that carries the alias (hand-edited "alice: al / bob: <key> / alice: bob") gets alias refused with "bob is a name of alice"; nothing is lost. Fix: the every-line check skips lines named like p, and the join loop must then join only onlyKeys lines, else that second line's aliases are dropped
  note: elsewhere: core/people/people.go:154 - a write re-sorts the lines while Find answers a name held twice with the first in file order, so a hand-edited ambiguous name can change its person on any write (also a keys line differing only in case); there before this ticket
  note: elsewhere: core/people/people.go:117 and internal/cli/people.go:491 - control characters from a fetched people ref reach the terminal unfiltered; there before this ticket
  note: elsewhere: core/people/people.go Claim with Rename renames by name, so of two lines of one name the first is renamed; nothing is lost
test-verdict: "pass: Runde 2: vet, core/people -race, wintrap, Rollen-Manifest, internal/cli People|Alias|Whoami RC=0; Scratch-Board: doppelter Name mit id -> rc=3, Ref unveraendert; p per Alias gefunden -> Join; parallele Aufrufe korrekt; ohne Remote rc=3; DoD 1-4 geprueft; ganze Suite: noch nicht gelaufen"
hunt-verdict: "pass: closing hunt done at ae585793a, 0 blocker; 1 change-Rand (zweite Zeile derselben Person zaehlt als fremd, Ablehnung statt Join) und 3 pre-existing als Notizen; secrets-Hunter lief, 0 change"
round: 2
back-from: testing
back-by: lane
back-count: 1
review-verdict: "accept: DoD 1-4 hold in the code, no blocker; affected tests green (core/people, internal/wintrap, the shipped-versions test in core/role); whole suite not run, it belongs to the batch PR"
review-round: 2
review-verdict-gaps: |-
  note: edge: core/people/people.go:268 - a second line of the same person that carries the alias (hand-edited "alice: al / bob: <key> / alice: bob") gets alias refused with "bob is a name of alice"; nothing is lost. Fix: the every-line check skips lines named like p, and the join loop must then join only onlyKeys lines, else that second line's aliases are dropped
  note: elsewhere: core/people/people.go:154 - a write re-sorts the lines while Find answers a name held twice with the first in file order, so a hand-edited ambiguous name can change its person on any write (also a keys line differing only in case); there before this ticket
  note: elsewhere: core/people/people.go:117 and internal/cli/people.go:491 - control characters from a fetched people ref reach the terminal unfiltered; there before this ticket
  note: elsewhere: core/people/people.go Claim with Rename renames by name, so of two lines of one name the first is renamed; nothing is lost
review-check: "1. cd ~/projects/.worktrees/jaira-8tntdk && go test -count=1 -v -run TestJoiningDropsOnlyTheJoinedLine ./core/people  2. see PASS: no other line is dropped, in both orders. There is no short way by hand: two lines of one name need a hand-edited people ref."
given-back: 0 before round 2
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
  proof: TestJoiningDropsOnlyTheJoinedLine (beide Reihenfolgen, Bob/bob, p per Alias gefunden; nach Erfolg meint der Alias die Person)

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
- **2026-12-29 23:28 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-29 23:30 · Sascha** — testing: note: edge: die Ablehnung bei zwei gleichnamigen Zeilen sagt '"bob" is a name of bob' und nennt nicht, dass es eine zweite Zeile ist; Ausweg ist, die Ref-Datei von Hand zu bearbeiten
- **2026-12-29 23:30 · Sascha** — waiting: bughunt fix check agent since 23:30
- **2026-12-29 23:39 · Sascha** — bughunt: pre-existing: core/people/people.go:154 - class: Bytes() writes lines sorted while Find() answers a name held by two lines with the first in file order, so any write silently changes whom an ambiguous alias means; example (hand-edited list): "a:" / "b: c" / "a: c", c means b; after "jaira people alias c d" it means a and d stays on b; blame: 996c3e7354 (before the ticket); ran: scratch brute-force test on a copy of the package
- **2026-12-29 23:39 · Sascha** — hunt report: 1 finding, pre-existing, note on 8TNTDK | read as a diff: core/people (people.go, people_test.go) and the release note, with Alias, join, onlyKeys, Find and the caller in internal/cli/people.go; go test ./core/people passes; 2.1M brute-forced Alias calls on 3-line lists: nothing lost, no non-keys line dropped, a refusal changes nothing | not checked: internal/cli tests (package unchanged in this diff), the real ref update and its retry under two writers
- **2026-12-29 23:39 · Sascha** — bughunt: done at ae585793a - fix check, 1 finding (0 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/people/people.go core/people/people_test.go core/release/notes/8TNTDK.md
- **2026-12-29 23:40 · Sascha** — waiting: secrets hunter vor dem closing hunt since 23:40
- **2026-12-29 23:42 · Sascha** — bughunt: pre-existing: core/people/people.go:117-133, internal/cli/people.go:491-497 - class: control characters of the fetched people ref reach the terminal unfiltered (Parse keeps them, only writes are checked); example: a hand-pushed line 'mallory<ESC>]0;x<BEL>: m' is printed raw by 'jaira people'; blame: 996c3e735 (before the ticket); read
- **2026-12-29 23:42 · Sascha** — hunt report: secrets only - 1 finding (0 change, 1 pre-existing), note on 8TNTDK | read core/people/people.go, people_test.go, the release note; followed Alias to internal/cli/people.go | core/people tests pass (cached); finding confirmed by reading, not run; core/inbox trust of joined keys not re-read (rule for a join only got narrower, all keys of the joined lines move to the person)
- **2026-12-29 23:43 · Sascha** — secrets hunt: done at ae585793a - 1 finding (0 change, 0 of them blockers, 1 pre-existing); all 12 questions answered
- **2026-12-29 23:43 · Sascha** — waiting: closing hunt agent since 23:43
- **2026-12-29 23:56 · Sascha** — bughunt: change: core/people/people.go:268 - class: the every-line check counts a second line of the SAME person as somebody else; example: hand-edited list "alice: al / bob: jaira-key-v1.k / alice: bob", then "jaira people alias alice bob" is refused with "bob is a name of alice" (before the change the keys line was joined and the alias took effect). Needs a hand-edited duplicate line, nothing is lost; not a blocker; read
- **2026-12-29 23:56 · Sascha** — bughunt: pre-existing: core/people/people.go:183 and :199 - class: a write re-sorts the lines while Find answers an alias shared by two people with the first line in file order, so any write can move that name to the other person, and alias can report success for a name that then means somebody else; example: "d: B, d / a: A, a / a: id=x, B", alias b c: exit ok, after reread b means a, not d; blame: Sorted/Find not in the ticket commits; ran: scratch fuzz test of Alias on a copy of people.go (go test -run TestF)
- **2026-12-29 23:56 · Sascha** — hunt report: 2 findings (1 change, edge only; 1 pre-existing), both notes on 8TNTDK | read whole: core/people/people.go, people_test.go, release note 8TNTDK.md; store.go and the alias/unalias callers in internal/cli/people.go read for context | not checked: the first finding was confirmed by reading only, not run; internal/cli tests not run (package unchanged)
- **2026-12-29 23:56 · Sascha** — bughunt: done at ae585793a - closing hunt, 2 findings (1 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/people/people.go core/people/people_test.go core/release/notes/8TNTDK.md
- **2026-12-29 23:56 · Sascha** — testing: note: edge: zweite Zeile derselben Person mit dem Namen als Alias -> 'alias' wird abgelehnt, nichts geht verloren; fix waere q.Name mit p.Name vergleichen
- **2026-12-29 23:57 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-29 23:57 · Sascha** — waiting: review agent (run-lane.sh) since 23:57
- **2026-12-30 00:08 · Sascha** — review: done at ae585793a
- **2026-12-30 00:08 · Sascha** — worked: review on sonnet-5-6 medium (by jaira move)
- **2026-12-30 00:08 · Sascha** — report: people alias loescht nur noch die zusammengefuehrte Zeile und lehnt ab, wenn eine andere Person den Namen traegt; Commits f9336c2d1, ae585793a gepusht | signoff, context 157k of 1000k, cache warm 60 min | Abnahme durch eine Person; 4 Notizen aus dem Review; ganze Suite: noch nicht gelaufen (Batch-PR)
- **2026-12-30 00:09 · Sascha** — Accepted from signoff: Alex 2026-12-29 'можешь все принять'. Done by the teamlead with --force; next batch PR from feat/8tntdk.
