---
id: 01MB271RZZA239P2Y1DS0PME2J
title: "Ziel eines Tickets ist allein verstaendlich, ohne andere Tickets oder Berichte zu kennen"
status: in-progress
ready: true
creator: Berk
goal: "Ein Mensch, der nur Titel und Ziel eines Tickets liest, weiss, was am Ende anders ist und fuer wen."
context: |-
  Berk am 30.12.2026 zu XX3ZN7: das Ziel lautete 'Dasselbe wie Ticket 8 ohne Herdr, als Gegenstueck zu claude --bg'. 'Ticket 8' war eine Nummer in einem Bericht, der nur auf einem Rechner liegt. Niemand versteht das.
  Heute verlangen AGENTS.md und die Rollen nur vom Kontext, dass ihn ein Fremder versteht. Fuer das Ziel steht dort nur 'one sentence' (core/role/jaira/SKILL.md, jaira-role-brainstorm/SKILL.md, Lane brainstorm).
definition-of-done: "Der erzeugte Block in AGENTS.md/CLAUDE.md, die Rollen jaira und jaira-role-brainstorm und die Lane brainstorm sagen: das Ziel steht fuer sich allein, ohne Verweis auf andere Tickets, Nummern aus Berichten oder Dateien, mit einem schlechten und einem guten Beispiel"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T00:54:22Z
updated-at: 2026-12-30T06:37:43Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
claimed-by: 0PME2J-worker
claimed-at: 2026-12-30T06:31:29Z
---

# Ziel eines Tickets ist allein verstaendlich, ohne andere Tickets oder Berichte zu kennen

## Definition of Done

- [x] Der erzeugte Block in AGENTS.md/CLAUDE.md, die Rollen jaira und jaira-role-brainstorm und die Lane brainstorm sagen: das Ziel steht fuer sich allein, ohne Verweis auf andere Tickets, Nummern aus Berichten oder Dateien, mit einem schlechten und einem guten Beispiel
  proof: core/board/announce.go, core/role/jaira/SKILL.md, core/role/builtin/jaira-role-brainstorm/SKILL.md, core/lane/builtin/05-brainstorm.md; TestAgentNoteSaysTheGoalStandsOnItsOwn
- [x] jaira create und jaira set warnen auf stderr, wenn das Ziel auf ein anderes Ticket verweist statt es zu sagen ('Dasselbe wie', 'same as', 'wie Ticket 8'); das Ticket wird trotzdem angelegt; Test
  proof: internal/cli/tickets.go goalPointsAway, warnOfGoal; TestAGoalThatPointsAwayIsWarnedAbout, TestCreateAndSetWarnOfAGoalThatPointsAway
- [x] Ein Ziel, das nur eine Ticket-ID erwaehnt, aber allein verstaendlich ist, loest keine Warnung aus; Test
  proof: TestAGoalThatPointsAwayIsWarnedAbout
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/0PME2J.md
- [x] Annahmeregel: lieber keine Warnung als eine falsche. Eine Aehnlichkeit mit einem Ticket ('dasselbe wie Ticket 8') zaehlt ueberall im Ziel, ein blosses 'wie Ticket 8' nur am Anfang, ein Handle nur, wenn es das Ticket gibt
  proof: TestAGoalThatPointsAwayIsWarnedAbout

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Regel mit schlechtem und gutem Beispiel in Block, zwei Rollen und Lane
- [x] Erkennung mit Tabelle von Zielen, die warnen und nicht warnen
- [x] create und set warnen auf stderr, auch neben --json
- [x] Release-Notiz, Pruefsummen, Kopie der Rolle in .claude

## Progress
- **2026-12-30 06:37 · Berk** — Der eigene Block dieses Repositorys in AGENTS.md und CLAUDE.md ist nicht mitgeaendert: kein Test vergleicht ihn, und das installierte 0.8.10 schriebe ihn zurueck. Er kommt mit dem naechsten 'jaira update'. Das Board, die Seite und 'jaira epic|milestone' warnen nicht: verlangt sind create und set.
