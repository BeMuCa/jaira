---
id: 01MAWHMMERKSWZ4EMA9Y7YTZJZ
title: Ein falscher Alias laesst sich mit einem Befehl wieder von einer Person nehmen
status: critique
ready: true
creator: alex
assignee: alex
goal: "Wer sich bei 'jaira people alias' vertippt, nimmt den falschen Namen mit einem Befehl wieder weg, ohne die geteilte Liste von Hand zu aendern."
context: |-
  Alex am 2026-12-27: nach 'jaira people alias' stand ein Tippfehler als weiterer Name in der Liste, und es gibt keinen Weg zurueck.
  'jaira people' kennt nur alias, rename und trust. Der Teamlead hat den Namen von Hand auf refs/jaira/people entfernt.
  Der Code: core/people/people.go, List.Alias und List.Rename; der Befehl daneben in internal/cli.
  Achtung: in derselben Zeile stehen die id des Rechners und die Schluessel fuer den Chat (jaira-key-, jaira-ok-).
definition-of-done: "'jaira people unalias <name> <alias>...' nimmt nur diese Namen aus der Zeile der Person und sendet die Liste wie alias; ids und Nachrichten-Schluessel bleiben; Test"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-27T20:03:59Z
updated-at: 2026-12-27T20:11:24Z
updated-by: alex
claimed-by: NVV6MG-199120
claimed-at: 2026-12-27T20:07:30Z
executed-by: opus-5-6 medium
outcome-what: "New command 'jaira people unalias <name> <alias>...' (people.List.Unalias), help, docs, release note"
outcome-why: A mistyped alias could only be removed by editing refs/jaira/people by hand
outcome-resolves: "Names come off with one command, all or none; ids and keys stay; the answer counts tickets left without an owner. Checked: races (change reruns on the winning list via people.Update), errors (count failure after the write is a stderr line, not a failure), input (case, spaces, duplicates, keys, ids, empty), permissions (nothing new trusted)"
---

# Ein falscher Alias laesst sich mit einem Befehl wieder von einer Person nehmen

## Definition of Done

- [x] 'jaira people unalias <name> <alias>...' nimmt nur diese Namen aus der Zeile der Person und sendet die Liste wie alias; ids und Nachrichten-Schluessel bleiben; Test
  proof: core/people TestUnalias; internal/cli TestUnaliasTakesANameOffAndCountsItsTickets
- [x] Der jaira-Name selbst, ein Name, den die Person nicht hat, und ein Name mit jaira-key- oder jaira-ok- werden mit klarer Meldung abgelehnt; die Liste bleibt dann unveraendert; Test
  proof: core/people TestUnalias (refusal rows); internal/cli TestUnaliasTakesANameOffAndCountsItsTickets (ref unchanged)
- [x] Tragen Tickets den Namen noch, sagt der Befehl wie viele es sind, denn sie gehoeren danach niemandem mehr aus der Liste; Test
  proof: internal/cli TestUnaliasTakesANameOffAndCountsItsTickets; ticketsUnder in internal/cli/people.go
- [x] 'jaira people --help' und core/release/notes/<ID>.md nennen den Befehl
  proof: newPeopleUnaliasCmd in internal/cli/people.go; core/release/notes/7YTZJZ.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 20:07 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 20:11 · alex** — decisions: 'carries the name' = assignee or creator on a ticket of the board (the fields that say whose it is), counted per removed name, filed-away tickets not. All names go or none. Exit 3 for the jaira name, 5 for a name the person does not have, 2 for an id/key. A name another line still holds (hand edit) counts 0: its tickets are somebody's. If the removed name is the git user.name of a computer, 'jaira whoami --set' there adds it again - Claim did that before.
- **2026-12-27 20:11 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
