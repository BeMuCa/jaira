---
id: 01M95VJ5VTF60X65RJ9NY14JME
title: "Worker, Dispatcher und Teamlead schalten mode=conversational nur, wenn die Person mitlesen will"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Ein beantworteter Design-Entscheid laesst das Ticket autonom: der Worker committet selbst. mode=conversational setzt ein Skill nur, wenn die Person ausdruecklich mitlesen will."
context: |-
  Heute: core/role/builtin/jaira-worker/SKILL.md:91-95 schreibt vor: hat die Person offene Entscheidungen beantwortet, dann 'jaira set <id> mode=conversational'. Gleiches in jaira-dispatcher/SKILL.md:60 und jaira-teamlead/SKILL.md:97.
  Folge: nach jeder Antwort auf eine Design-Frage committet der Worker nicht mehr selbst, sondern reicht der Person eine git-commit-Zeile. Die Abnahme im Cockpit scheitert dann mit 'requires the commits ... git has none', solange die Person nicht committet hat.
  Ausloeser 06.12.: ein Ticket bekam mode=conversational direkt nach Alex' Antworten auf drei Fragen (1a/2a/3a). Alex hatte Mitlesen nicht verlangt und will, dass Agenten auch dann selbst committen.
  Schon am 26.10. derselbe Fall: Alex fragte 'почему conversational, пусть коммит сам'.
  Alex' Regel: eine Antwort macht ein Ticket nicht conversational. Nur wenn die Person sagt, dass sie mitlesen will.
  Zu pruefen: ob conversational als Modus ueberhaupt bleiben soll oder ob 'Diff nach jedem DoD-Punkt zeigen' ohne Commit-Verzicht reicht.
definition-of-done: "jaira-worker, jaira-dispatcher und jaira-teamlead SKILL.md setzen mode=conversational nur auf ausdruecklichen Wunsch der Person; eine beantwortete Frage wird als Note und 'dod --add' festgehalten, der Modus bleibt leer"
tags:
  - lanes
blocked-by: []
related: []
commits: []
created-at: 2026-12-06T14:19:11Z
updated-at: 2026-12-06T14:35:39Z
updated-by: Sascha
claimed-by: NX2CFP-63398
claimed-at: 2026-12-06T14:20:58Z
outcome-what: "Worker, dispatcher, teamlead and role-lane skills, the in-progress lane, the agent block, README and docs/AGENTS.md now say: an answered question is a note plus a DoD item and leaves the mode empty; conversational is set only on an explicit read-along request and the worker commits each item itself after the person saw its diff."
outcome-why: "Answers turned tickets conversational, workers stopped committing, and the cockpit acceptance failed with 'git has none' until Alex committed by hand (06.12., 26.10.)."
outcome-resolves: Answering a design question keeps a ticket autonomous; agents commit in every mode.
review-summary: "Per-item commits in conversational mode (jaira-worker/SKILL.md:123, jaira-dispatcher/SKILL.md:93, jaira-role-lane/SKILL.md:272, release note line 2) break the critique beside the work: jaira-role-lane says diff = earlier rounds, not yours, worktree_diff = your object, so items committed earlier in the same round drop out of what it judges. Simpler: commit as on any ticket, at the end of the lane before the move; the per-item pause stays a reading pause only."
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Worker, Dispatcher und Teamlead schalten mode=conversational nur, wenn die Person mitlesen will

## Definition of Done

- [x] jaira-worker, jaira-dispatcher und jaira-teamlead SKILL.md setzen mode=conversational nur auf ausdruecklichen Wunsch der Person; eine beantwortete Frage wird als Note und 'dod --add' festgehalten, der Modus bleibt leer
  proof: core/role/builtin/jaira-worker/SKILL.md:92, jaira-dispatcher/SKILL.md:59, jaira-teamlead/SKILL.md:97
- [x] Auch in mode=conversational committet der Worker selbst, oder die Entscheidung dagegen steht begruendet im Ticket
  proof: core/role/builtin/jaira-worker/SKILL.md:123, jaira-dispatcher/SKILL.md:93, jaira-role-lane/SKILL.md:272
- [x] Die drei Skill-Texte widersprechen sich nicht; der jaira-Skill und docs/AGENTS.md:318 sagen dasselbe
  proof: docs/AGENTS.md:307, core/board/announce.go:94 (CLAUDE.md/AGENTS.md block), README.md:356; core/role/jaira/SKILL.md never mentions the mode
- [x] Release-Notiz unter core/release/notes/<ID>.md
  proof: core/release/notes/Y14JME.md
- [x] Alex 06.12.: an answered design question never makes a ticket conversational; the worker commits itself in every mode
  proof: core/role/builtin/jaira-worker/SKILL.md:92,123; jaira-dispatcher/SKILL.md:59,93; jaira-teamlead/SKILL.md:97

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-06 14:21 · Sascha** — parent session: uds:/run/user/1000/cc-socks/69224.sock
- **2026-12-06 14:21 · Sascha** — decision (teamlead 06.12., Alex): answering a design question never turns a ticket conversational; only an explicit request from the person to read along does; the worker commits itself in every mode. Edit only core/role/builtin/.
- **2026-12-06 14:21 · Sascha** — brainstorm: wrong today: worker/dispatcher/teamlead set mode=conversational after any answered design question, and conversational stops the in-progress lane from committing (agent block in core/board/announce.go, core/lane/builtin/20-in-progress.md, jaira-role-lane, docs/AGENTS.md, README). Options: (a) keep the mode, set it only on an explicit read-along request, worker commits in every mode - small, keeps the diff-per-DoD pause; (b) drop the mode entirely - removes a field users may have, schema+validate+tests change, bigger; (c) only stop setting it after answers, keep hand-back commit lines - leaves the cockpit 'git has none' failure for read-along tickets. Chosen (a), as decided by Alex via teamlead 06.12.
- **2026-12-06 14:22 · Sascha** — open decisions: none - 'keep the mode at all?' settled by Alex's decision via teamlead: keep it, it means 'show the diff after every DoD item and wait', no longer 'do not commit'. Plan: worker/dispatcher/teamlead/role-lane skills, 20-in-progress lane, announce.go agent block (+CLAUDE.md/AGENTS.md regenerated), docs/AGENTS.md, README, release note.
- **2026-12-06 14:26 · Sascha** — decisions: kept the mode (diff after each DoD item + wait) rather than dropping it - dropping needs schema/validate changes and Alex only objected to the commit hand-back. Commit timing in the mode: each item once the person has seen its diff. Siblings fixed too: lane 20-in-progress, agent block in core/board/announce.go (CLAUDE.md/AGENTS.md hand-patched to the new block, jaira:version line kept), README, show --brief help, comments in flow.go/git.go. ~/.claude/skills untouched (teamlead).
- **2026-12-06 14:30 · Sascha** — critique: Per-item commits in conversational mode (jaira-worker/SKILL.md:123, jaira-dispatcher/SKILL.md:93, jaira-role-lane/SKILL.md:272, release note line 2) break the critique beside the work: jaira-role-lane says diff = earlier rounds, not yours, worktree_diff = your object, so items committed earlier in the same round drop out of what it judges. Simpler: commit as on any ticket, at the end of the lane before the move; the per-item pause stays a reading pause only.
- **2026-12-06 14:35 · Sascha** — critique round 1 fixed: conversational mode now commits at the end of the lane, not per item; proofs re-checked (lines unchanged).
