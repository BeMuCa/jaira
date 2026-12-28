---
id: 01MAY21GCPMNR9KKN8JRAE5NR7
title: "spawn.sh meldet auf einem vollen Rechner einen Fehlstart, obwohl der Worker laeuft"
status: backlog
ready: true
creator: alex
assignee: alex
goal: "Startet ein Worker, sagt spawn.sh das auch und nennt seinen Tab; niemand startet aus Versehen einen zweiten."
context: |-
  Seit 0.8.3 (1YAR2C) bricht herdr-hc.sh jedes 'hc send' nach JAIRA_HC_TIMEOUT = 5 s ab.
  Am 2026-12-28 um 10:09 auf dem Server bei Last 16: spawn.sh endete mit 'hc send may have worked all the same ... look before you repeat it' und gab keinen Tab aus. Der Worker hatte den Auftrag aber bekommen und arbeitete.
  Stelle: core/role/builtin/jaira-dispatcher/scripts/spawn.sh, 'pane send-text' (etwa Zeile 1091); der Fehler bricht das Skript ab.
  Wer den Fehler liest, startet leicht einen zweiten Worker auf dasselbe Ticket. RY612E ist derselbe Fall beim Give back im Cockpit.
definition-of-done: "Endet das Senden mit 137, sieht spawn.sh nach, ob der Agent im Tab arbeitet: dann gibt es den Tab aus und endet mit 0; Test"
tags:
  - roles
blocked-by: []
related:
  - 01MAXCEZH08H6KA0JG7S1YAR2C
  - 01MAXKS5R8P2R1R6EDMRRY612E
commits: []
created-at: 2026-12-28T10:09:53Z
updated-at: 2026-12-28T10:09:53Z
---

# spawn.sh meldet auf einem vollen Rechner einen Fehlstart, obwohl der Worker laeuft

## Definition of Done

- [ ] Endet das Senden mit 137, sieht spawn.sh nach, ob der Agent im Tab arbeitet: dann gibt es den Tab aus und endet mit 0; Test
- [ ] Arbeitet er nicht, nennt der Fehler den Tab und sagt, dass er offen ist; Test
- [ ] Das Senden eines Auftrags hat mehr Zeit als eine Abfrage (z.B. 30 s, wie server.sh)
- [ ] RY612E ist mitgeloest oder die gemeinsame Stelle ist dort genannt
- [ ] core/shipped/shipped.sha256 stimmt; core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

