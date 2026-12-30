---
id: 01MB285YWM504YVGA18W34JPX7
title: "Ein Agent, der auf etwas Totes wartet, wird von selbst geweckt"
status: optimize
ready: true
creator: Berk
assignee: Berk
goal: "Bleibt ein Agent bei der Arbeit an einem Ticket stehen, merkt jaira das nach kurzer Zeit und weckt ihn oder sagt es der Person, auch ohne Herdr."
context: |-
  Am 28.12.2026 hing ein Testlauf ohne Zeitlimit. Der Agent an ZX93X2 wartete fast zwei Tage darauf, und die Hauptsession meldete 'arbeitet noch'. Erst Berk fiel es auf.
  Heute: das Cockpit erkennt Stillstand schon (stalledOf in core/mod/builtin/jaira-cockpit/hooks/board.ts: nach 5 Minuten, mit 'waiting:'-Notiz nach 20), aber nur bei Workern in einem Herdr-Tab. Hintergrund-Agenten ohne Tab ueberwacht niemand.
  Berks Vorschlag am 30.12.2026: regelmaessig nachsehen statt nur ein Zeitlimit, weil ein Limit zu kurz oder zu lang sein kann.
  Verwandt: XZBF0V (Worker lassen Laeufe nur mit Zeitlimit laufen).
definition-of-done: "Geprueft wird Fortschritt, nicht Laufzeit: neue Ausgabe, verbrauchte CPU-Zeit oder eine Aenderung am Ticket; ein langer Lauf, der arbeitet, wird nicht gestoert; Test"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T01:14:08Z
updated-at: 2026-12-30T02:39:15Z
updated-by: Berk
claimed-by: 34JPX7-worker
claimed-at: 2026-12-30T02:17:03Z
executed-by: opus-5-6 medium
outcome-what: "The cockpit looks once a minute at each waiting background agent of the session: runs it left behind (output size, CPU time of the process tree), child agents, ticket. 20 min without progress: a message to the agent with what it waits for and since when; 20 more without work: band notice and a line to the session for the person. Tab workers whose runs use CPU are no longer called still. Both roles demand a look before 'still working'."
outcome-why: Only workers with a Herdr tab were watched; one background agent waited two days for a hung test.
outcome-resolves: "The harness state 'waiting on its own background work' is now checked for progress instead of believed. Checked: concurrency (overlapping minutes guarded), error paths (a failed look says nothing, a throw after the tool call cannot rerun it), input (missing files, cut lines), permissions (reads /proc only)."
review-summary: "none"
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "folded the set of live agent states in progress.ts into WORKING of board.ts (was duplicated); left the undeclared 'presence' key in types/index.d.ts alone: 'claude plugin validate' reports it on master too"
---

# Ein Agent, der auf etwas Totes wartet, wird von selbst geweckt

## Definition of Done

- [x] Geprueft wird Fortschritt, nicht Laufzeit: neue Ausgabe, verbrauchte CPU-Zeit oder eine Aenderung am Ticket; ein langer Lauf, der arbeitet, wird nicht gestoert; Test
  proof: core/mod/builtin/jaira-cockpit/hooks/progress.ts standing(); tests/progress.test.ts 'two days disturb nobody' (6 kinds of progress), tests/board.test.ts 'a long run that ... is left alone'
- [x] Ein Hintergrund-Agent ohne Herdr-Tab wird genauso erkannt wie einer mit Tab; Test
  proof: register.tsx wakeForWaiting/watchAgents over agent.list; tests/board.test.ts 'a background agent whose run hangs ...'
- [x] Bei Stillstand bekommt der Agent eine Nachricht mit dem, worauf er wartet und seit wann; bleibt er danach stehen, erfaehrt es die Person; Test
  proof: tests/board.test.ts 'a background agent whose run hangs is told what it waits for and since when, then the person is, once each' and 'an agent that cannot be told ...'
- [x] Pruefen kostet keine Modell-Tokens, solange alles laeuft
  proof: register.tsx watchAgents: one sh script a minute, no model call; test asserts no line to agent or session before 20 min
- [x] Die Worker- und Teamlead-Rolle sagen: vor 'arbeitet noch' nachsehen, ob der Lauf wirklich vorankommt
  proof: core/role/builtin/jaira-worker/SKILL.md 'When you wait', core/role/builtin/jaira-teamlead/SKILL.md 'Never say "still working" before you have looked'
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/34JPX7.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 02:18 · Berk** — found: what the cockpit sees of a background subagent without a tab: $.agent.list() gives id, name, description, parentId, status (waiting = ended its turn, held on background work it owns), tokenCount; the tool.call hook sees its Bash calls (agentId, run_in_background) and the result with the task id and output path. Not in the API: a list of an agent's background tasks, their CPU time - that needs /proc by the output file. A subagent of ANOTHER session is not visible at all.
- **2026-12-30 02:22 · Berk** — decision (worker 2026-12-30): judged once a minute by the cockpit's timer, for subagents of this session in status waiting without a live child agent. Progress = a new or ended run, a growing output file, CPU time of the run's process tree >= 1% of the look, a ticket change. 20 min without any -> message to the agent ($.session.send to its id); another 20 min without work -> the person (band notice + line to the main session), once. 20 not 5 min, because a run in jaira queue may wait 10 min silently and disturbing a working agent is worse. A Monitor with a deadline ends by itself and counts as progress. Suspended machine: one look counts 2 min at most.
- **2026-12-30 02:22 · Berk** — decision (worker 2026-12-30): a worker in a Herdr tab is not reported while the runs under its claude process use CPU (pid from its uds:<pid>.sock). CPU is read from /proc: on macOS/Windows only output and ticket count. Files: new hooks/progress.ts (rules), register.tsx (calls), texts.ts, types, role texts, note.
- **2026-12-30 02:35 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 02:36 · Berk** — critique: core/mod/builtin/jaira-cockpit/hooks/register.tsx watchAgents drops the record of an agent that is in its turn, so one that answers the message is told again every 20 min and the person never: keep the record (still 0) while the agent lives; with that, standing()'s waits parameter in progress.ts is always true - remove it
- **2026-12-30 02:36 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 02:38 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 02:38 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
