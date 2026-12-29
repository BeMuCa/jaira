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
updated-at: 2026-12-29T23:17:11Z
updated-by: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-479172
claimed-at: 2026-12-29T23:13:41Z
executed-by: sonnet-5-6 medium
---

# jaira people alias loescht bei zwei gleichnamigen Zeilen auch die falsche

## Definition of Done

- [ ] join entfernt genau die zusammengefuehrte Zeile; Test mit zwei gleichnamigen Zeilen in beiden Reihenfolgen
- [ ] Alle anderen Stellen in core/people, die eine Zeile nach Namen loeschen, sind geprueft und im Ticket genannt
- [ ] Release Note in core/release/notes/<ID>.md
- [ ] Zusammenfuehren trifft genau die gemeinte Zeile, auch wenn die Zielzeile denselben Namen traegt (kein Panic, keine falsche Zeile), ohne Ruecksicht auf Gross-/Kleinschreibung und Reihenfolge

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
