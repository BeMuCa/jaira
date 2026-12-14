---
id: 01M857RDEP36JX7Y3S52WFHPZT
title: "Der Lane-Verlauf eines Boards ist als Graph zu sehen und einzustellen: Lanes als Knoten, Uebergaenge und Loops als Kanten, je Lane Agent, Modell und Anzahl Agenten"
status: done
ready: true
creator: BeMuCa
goal: "Eine Person sieht den Ablauf eines Boards als Graph - jede Lane ein Knoten, jeder Uebergang und jeder Loop (critique/optimize/testing zurueck nach in-progress) eine Kante mit ihrer Grenze - und stellt je Knoten ein, welcher Agent bzw. welches Modell die Lane laeuft und wie viele Agenten sie gleichzeitig bearbeiten (Fan-out), ohne Lane-Dateien von Hand zu editieren."
context: |-
  Wunsch von Berk 2026-11-23: 'lane-verlauf als graph mit nodes, loops und lanes, wo man einstellen kann wieviele agenten die tickets bearbeiten sollen (fan out) oder loops und welcher agent die lane durchlaufen soll'. Vergleich: LangGraph-artige Ansicht.
  Heute: der Ablauf steht verteilt in .jaira/lanes/order (Reihenfolge), den Lane-Dateien (agentic, model-tier, Prompt) und den Loop-Regeln (max 3 Rueckgaben). Sehen kann man ihn nur als Text: 'jaira lanes', der Lanes-Block in CLAUDE.md, die Lane-Vorschau in den Settings (2B4KC9).
  Was es dazu schon gibt, nur jeweils ein Teil: ATDG74 (ideas) - N Agenten je Lane (Schwarm), parallel wenn RAM reicht; CXH98W (signoff) - Modell fuer Orchestrator und Worker in den Settings; 403F8T (ideas) - Schwarm-Debatte; ENCFVZ (signoff) - Lane-Arten mit skill/script/receipt; mehrere Boards je Repo (Fan-out ueber Boards, Milestone jaira-board-fan-out).
  Keines zeigt den Ablauf als Bild, und keines stellt Agent, Anzahl und Loop-Grenze an einer Stelle ein.
  Offen fuer den Brainstorm: TUI oder jaira web oder beides; was davon nur Ansicht ist und was in die Lane-Dateien zurueckschreibt (Lane-Dateien bleiben die Quelle, die Datei ist die API); wie N Ergebnisse zusammengefuehrt werden (ATDG74).
definition-of-done: "Brainstorm: Ort (TUI/web), was angezeigt und was eingestellt wird, wie es in die Lane-Dateien zurueckschreibt; als Notiz am Ticket"
tags:
  - tui
blocked-by: []
related:
  - 01M67K72RDJY2N2R2KQGATDG74
  - 01M658C7SP4V29E95574CXH98W
  - 01M6M72GP39ZAGPEKY6F403F8T
  - 01M67K7GEZF694985EHTENCFVZ
  - 01M58G28438KJJD3YDGM2B4KC9
commits:
  - a251bca5214eca26a3c5c206b072c8d3c20108b6
  - 7f954667c2977cde8f45772b18b66e43d6751bab
  - c485a0cf09b892f639b710b71948c82ffd877d93
  - 33e6adc3492a152ecd2be46e1c982ca04f530f56
  - 045d34d9b143f9da19d62106f0857a496087025f
  - b92876cf4c28eaaa7fe871f957ba9fde0e658102
  - 99a80d0517596fa866d47d64ef0a144e14be285f
  - 0cfd45fd17b5e72979c8ff7ec7c8b8fda5a833b8
  - 3f74a9af62ce9bf88d8c8706317e0c2a6be28d0e
  - 530d59bb391bed55f98a55e5bb6fe4be6e332c12
created-at: 2026-11-23T22:17:22Z
updated-at: 2026-12-14T00:09:21Z
assignee: BeMuCa
updated-by: Berk
claimed-by: worker-wfhpzt
claimed-at: 2026-11-26T10:46:36Z
outcome-what: "The Compact View (v) sets a lane: t steps the focused lane's tier, + and - its agents (1-9). Each press rewrites one frontmatter line of the lane file (core/lane/tune.go SetTier, SetAgents), parsed before it is written; the step shows the planned count in front of its tier (3×cheap), a line under the graph names the file written."
outcome-why: "The flow was visible (R68J0X) and the key existed (FSPJP9), but changing who runs a lane still meant opening the lane file by hand."
outcome-resolves: "Concurrency: atomic write; a hand edit between read and write loses (noted). Error paths: a refused or failed write opens the REFUSED box and leaves the file alone; a reload error is shown, not dropped. Unusual input: tier taken from other lane files goes through SetScalar quoting; agents clamps at 1 and 9 and writes nothing there; lanes without agent step or without a file refuse. Permissions: writes only l.Source and, for a byte-equal custom lane, its catalogue twin as E does. Open: a shipped lane set this way is skipped by 'jaira update --lanes'."
review-summary: "The compact view (v) can now change a lane's settings. With a lane highlighted, t steps its model-tier (cheap, strong and every tier another lane file of the board names, alphabetically, round and round) and + (or =) / - set its agents between 1 and 9. Each press goes through core/lane/tune.go: under a lock file (<lane>.md.lock, the same ticket.LockFile settings.go uses) it reads the lane file, changes exactly one frontmatter line (model-tier, or agents; agents back at 1 removes the key so the file returns byte-identical), parses the result as the loader would and only then writes it atomically (temp file + rename, mode 0644). A lane without agent step or a built-in lane is refused with a REFUSED box and nothing written; so is agents above 1 on a lane that produces outcome-what or plan. After the write the board is reloaded, the step shows the count in front of the tier ('3×cheap', only on an agent step), a line under the graph reads tier and agent count back from the file, and a custom lane whose catalogue copy was byte-identical is written through to ~/.jaira/lanes as the E edit does. Named boards write to .jaira/boards/<name>/lanes/. Help, README and COMMANDS.md name the keys; the release note has two one-line entries, the second a '- !' warning that 'jaira update --lanes' now skips a shipped lane set this way."
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: |-
  note: a shipped lane set here is skipped by 'jaira update --lanes' from then on, so later prompt fixes of that lane do not arrive; update reports the skip by name and keeps the setting (seen: 'skipped .../review.md (edited here; jaira lanes use review --force replaces it)'), so nothing is lost silently - carrying model-tier/agents over a shipped update would be the follow-up
  note: the lock guards jaira against jaira only; a hand edit or an E edit of the same lane file between the view's read and its write is overwritten (worker note 2026-11-26 says so) - acceptable, same as settings.go
  note: no test covers a named board (.jaira/boards/<name>/lanes); checked by hand on a scratch board: t wrote only boards/ops/lanes/in-progress.md and left .jaira/lanes alone
  note: pre-existing: internal/tui/lanes.go writeThrough writes the catalogue copy with os.WriteFile, not atomically and without a lock
test-verdict: "pass at b92876cf4, with a limit: go build ./... and go vet ./... RC=0, gofmt clean, targeted -race tests green (core/lane Tune|SetAgents|Parse; internal/tui Pipeline|NextTier|Catalogue|Help|Workers|LaneFocus; internal/cli Doc; core/release) - the full race suite was NOT run in this lane (house rule: the main session runs it before the PR). DoD 2-4 verified in the tree. Behaviour on a scratch board in a real terminal (tmux): t and + on Review wrote model-tier: cheap and agents: 2, step read 2×cheap, - and t restored the file byte for byte; unwritable lane directory shows REFUSED, file unchanged, no temp or lock file left; two boards pressing + and t at the same moment, three runs, both lines in the file each time (before the lock one was lost - sent back once for that)."
hunt-verdict: "pass: bughunt done at b92876cf4, 1 change finding (count drawn on a lane without agent step) fixed in b92876cf4, 0 pre-existing. The hunt was run by the worker itself over core/lane/tune.go and the compact view, not by a second agent: no subagents on this machine by the brief - the fresh review is the first outside reader."
review-verdict: "accept: every DoD item is met by the diff; tune writes one frontmatter line under a lock, parses before an atomic write, refuses non-agentic and built-in lanes, + then - restores the file byte for byte (checked by hand); targeted -race tests in core/lane and internal/tui green; the update skip is announced, not silent, so no blocker"
review-round: 4
review-verdict-gaps: |-
  note: a shipped lane set here is skipped by 'jaira update --lanes' from then on, so later prompt fixes of that lane do not arrive; update reports the skip by name and keeps the setting (seen: 'skipped .../review.md (edited here; jaira lanes use review --force replaces it)'), so nothing is lost silently - carrying model-tier/agents over a shipped update would be the follow-up
  note: the lock guards jaira against jaira only; a hand edit or an E edit of the same lane file between the view's read and its write is overwritten (worker note 2026-11-26 says so) - acceptable, same as settings.go
  note: no test covers a named board (.jaira/boards/<name>/lanes); checked by hand on a scratch board: t wrote only boards/ops/lanes/in-progress.md and left .jaira/lanes alone
  note: pre-existing: internal/tui/lanes.go writeThrough writes the catalogue copy with os.WriteFile, not atomically and without a lock
review-check: |-
  1. cd /home/berk/git/.worktrees/jAIra-wfhpzt && go build -o /tmp/jr/jaira ./cmd/jaira
  2. mkdir -p /tmp/jr/home /tmp/jr/repo && cd /tmp/jr/repo && git init -q && export HOME=/tmp/jr/home JAIRA_HOME=/tmp/jr/home/.jaira JAIRA_SESSION_ID=check && /tmp/jr/jaira init - you see .jaira/lanes/ with review.md, no remote
  3. cp .jaira/lanes/review.md /tmp/jr/review.orig
  4. /tmp/jr/jaira, press enter on the project, then v - the compact view with lane boxes in a snake
  5. press d until the box Review is highlighted (second row, rightmost box) - its box reads strong
  6. press t, then + twice - the box reads 3×cheap, under the graph: runs on tier cheap with 3 agent(s) at once and Review: tier cheap, 3 agent(s), written to .jaira/lanes/review.md
  7. in a second terminal: diff /tmp/jr/review.orig /tmp/jr/repo/.jaira/lanes/review.md - exactly two changes: model-tier: strong -> cheap and a new line agents: 3; the prompt is untouched
  8. back in jaira press t, then - three times - box reads strong again; cmp /tmp/jr/review.orig /tmp/jr/repo/.jaira/lanes/review.md prints nothing (byte-identical)
  9. press d once (Human Review) and press + - a REFUSED box: lane signoff has no agent step; esc closes it; the file is unchanged
  10. move to Implementing (first row, fifth box) and press + - REFUSED: agents above 1 refused where output-produces names outcome-what or plan
  11. go back to Review, press + once, quit with q, run /tmp/jr/jaira update --lanes --dry-run - it prints skipped .../review.md (edited here; jaira lanes use review --force replaces it)
  12. rm -rf /tmp/jr
  Wrong if: any line other than model-tier/agents changes in step 7, step 8 is not byte-identical, a refused press changes the file, or a review.md.lock / .jaira-tmp-* file is left in .jaira/lanes
---

# Der Lane-Verlauf eines Boards ist als Graph zu sehen und einzustellen: Lanes als Knoten, Uebergaenge und Loops als Kanten, je Lane Agent, Modell und Anzahl Agenten

## Definition of Done

- [x] Brainstorm: Ort (TUI/web), was angezeigt und was eingestellt wird, wie es in die Lane-Dateien zurueckschreibt; als Notiz am Ticket
  proof: Notiz 'Brainstorm (Teamlead, 2026-11-23)' am Ticket; Folgetickets R68J0X, FSPJP9, 3ADC5S
- [x] Der Graph zeigt jede Lane als Knoten und jeden Uebergang und Loop als Kante, Loops mit ihrer Grenze
  proof: internal/tui/pipeline.go renderPipeline (arrows between steps, loop legend with limit, from R68J0X) and renderStep (planned agents in front of the tier); tests TestPipelineShowsEveryStepInOrder, TestPipelineSetsTierAndAgentsInTheLaneFile ('3×cheap')
- [x] Je Lane lassen sich Agent bzw. Modell und Anzahl Agenten einstellen; die Einstellung steht danach in der Lane-Datei
  proof: core/lane/tune.go SetTier/SetAgents, internal/tui/pipeline.go pipelineKey (t, +, -) and tuneLane; tests TestTuneWritesOnlyItsOwnLine, TestTuneRefusesAndLeavesTheFileAlone, TestPipelineSetsTierAndAgentsInTheLaneFile, TestPipelineRefusedSettingSaysWhy, TestPipelineSettingReachesTheCatalogueTwin
- [x] Release-Notiz in core/release/notes/<ID>.md
  proof: core/release/notes/WFHPZT.md

## Options

- [x] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-11-23 22:39 · BeMuCa** — Berk 2026-11-23: die heutige Compact View (Taste v) wird zu dieser Board-Visualisierung umgebaut statt eine neue Ansicht zu bauen. Sie soll zeigen: Fan-out (N Agenten in einer Lane, ATDG74), wie zwei Boards in einer Join-Lane Infos austauschen oder diskutieren (YTE87T), mehrere Worker, die dasselbe Board parallel durchlaufen, mit ihren Worktrees gebuendelt - damit man alle Staende auf einem Board sieht. Milestone lane-graph; Fable als Teamlead, Haiku-Agenten setzen um.
- **2026-11-23 22:42 · BeMuCa** — Brainstorm (Teamlead, 2026-11-23). Was der Code heute zeigt: die Compact View (internal/tui/pipeline.go, Taste v) zeichnet schon jede Lane als Kasten mit Pfeil zur naechsten, in einer Schlange, mit Punkten je Ticket und Zahl der Agenten. Es fehlen: (1) die Loops - rejects-to und max-rounds stehen in der Lane-Datei (core/lane/lane.go RejectsTo, MaxRounds), die Ansicht zeigt sie nicht; (2) wer die Lane laeuft - model-tier, Person, fresh context stehen in der Lane-Datei, die Ansicht zeigt sie nicht; (3) Einstellen - die Ansicht schreibt nichts; (4) Anzahl Agenten je Lane - dafuer gibt es noch keinen Schluessel in der Lane-Datei (ATDG74); (5) Worker ueber Worktrees - core/session laedt nur die Sessions des eigenen Worktrees (ticket.Store.SessionsDir ist je Worktree), die Ansicht sieht fremde Worker nicht; (6) Join-Lane - haengt an YTE87T, dessen Form Berk erst freigeben muss.
Wege: A) nur TUI, Compact View umbauen (Berks Vorgabe 22:39): klein, nutzt was da ist, gibt jaira web auf. B) TUI und jaira web: doppelter Aufwand, zwei Darstellungen in Schritt halten - gegen 'kleiner als paca'. C) eigener Graph-Screen neben der Compact View: von Berk schon abgelehnt.
Entschieden: A. Die Lane-Datei bleibt die Quelle: die Ansicht liest lane.Set und schreibt nur Frontmatter-Schluessel zurueck (model-tier, agents), nie den Prompt. Welches Modell hinter strong/cheap steht, stellt CXH98W in den Settings ein (noch nicht gemergt) - der Graph stellt je Lane nur den Tier um, kein Modellname in der Lane-Datei, sonst gaebe es zwei Stellen fuer dasselbe.
Schnitt in baubare Teile: 1. Folgeticket 'Loops und Besetzung anzeigen' (nur Ansicht, sofort baubar auf master). 2. ATDG74-Folgeticket 'Lane-Schluessel agents: N' (sofort baubar). 3. WFHPZT selbst: Tier und agents im Graph einstellen, schreibt in die Lane-Datei - nach 1 und 2. 4. Folgeticket 'Worker ueber Worktrees gebuendelt' (Backlog, braucht erst einen Weg, Sessions anderer Worktrees zu lesen). 5. Join-Lane im Graph: erst wenn YTE87T entschieden ist, kein Ticket vorher.
- **2026-11-23 22:44 · BeMuCa** — Folgetickets angelegt: R68J0X (Loops und Besetzung anzeigen, zuerst), FSPJP9 (Lane-Schluessel agents: N, folgt auf ATDG74), 3ADC5S (Worker ueber Worktrees gebuendelt, Backlog). WFHPZT selbst baut danach das Einstellen im Graph (Tier und agents je Lane, schreibt in die Lane-Datei) und wartet auf R68J0X und FSPJP9. Der Brainstorm zu ATDG74 steht im Kontext von FSPJP9: ATDG74 gehoert berkc, eine BeMuCa-Session kann es ohne --steal nicht ziehen und deshalb keine Notiz daran schreiben.
- **2026-11-26 10:48 · BeMuCa** — Worker 2026-11-26, open decisions before the plan: none that need a person. Settled from the code, each open to disagreement: (1) Keys in the Compact View: t steps the focused lane's tier, + (or =) and - change agents 1..9; a/d/w/s, enter, v, 1-9 stay. (2) Tier has no fixed vocabulary in the code (core/lane/template.go calls it a local alias), so t cycles through cheap, strong and every tier a lane file of this board already names; a new alias is still typed by hand. (3) agents back at 1 removes the key instead of writing 'agents: 1' - absent means 1 (FSPJP9), and + then - leaves the file byte-identical. (4) The write goes through lane.Parse before it lands: what the loader would refuse (agents above 1 on a lane that writes outcome-what or plan) is refused with that message and nothing is written. A lane with no agent step refuses both keys. (5) A custom lane whose catalogue copy (~/.jaira/lanes) was byte-equal gets the same write-through the E edit in the lane settings does (internal/tui/lanes.go writeThrough), otherwise the lane settings would call it drifted. (6) Known cost, not solved here: a shipped lane changed this way is no longer a version jaira shipped, so 'jaira update --lanes' skips it (core/lane/refresh.go RefreshSkipped) - same as any hand edit of a lane file. (7) DoD 2 edges: R68J0X drew transitions as arrows and loops as the mark in the node plus the legend under the graph, and decided against a drawn back-arrow across the snake; this ticket keeps that and adds the configured agent count to the node.
- **2026-11-26 10:53 · BeMuCa** — in-progress: seen in a real terminal (tmux, scratch board without remote): t and + on Review wrote 'model-tier: cheap' and 'agents: 3' into .jaira/lanes/review.md, the step read '3×cheap'; + on Todo and HITL opened the REFUSED box. Measured: 'jaira update --lanes --dry-run' afterwards reports review.md as skipped (edited here). Had to find out: Doc.SetScalar writes a number quoted (agents: "3"), so the count goes through SetRaw. The help screen was exactly 60 rows in TestHelpExplainsEveryCardMark; one more help line pushed '@name' below the fold, so that test's terminal is 61 rows now (the help scrolls). Not done: no key for a loop's max-rounds - the brainstorm limits the view to model-tier and agents. Race left as it is: a hand edit of the same lane file between the view's read and its write is overwritten (the write itself is atomic).
- **2026-11-26 10:54 · BeMuCa** — critique: internal/tui/pipeline.go tuneLane: the callbacks hand back a 'what' string and stepAgents returns early at the ends, so - on a lane without agent step does nothing while + on it is refused, and the line under the graph says what was asked for, not what the file says. Instead: callbacks return only the error, tuneLane reloads and writes the line from the reloaded lane (tier and agents), and says nothing when neither changed; stepAgents always calls lane.SetAgents with the clamped number.
- **2026-11-26 10:54 · BeMuCa** — critique, second pass: the one finding is answered in c485a0cf0 (tuneLane reads tier and agents back from the reloaded lane; stepAgents always asks lane.SetAgents). Left standing on the worker note of 2026-11-26: keys t/+/-, tier list from the board's own files, key removed at 1, catalogue write-through as E, update --lanes skipping a lane set this way.
- **2026-11-26 10:56 · BeMuCa** — testing: two writers lose a write. Two jaira boards open on one scratch board, + in one and t in the other sent at the same moment: review.md ended with 'model-tier: cheap' and no agents line - the + was gone, nothing said so. core/lane/tune.go reads, changes and writes without a lock; the atomic write keeps the file whole but not the other writer's line. Fix: take ticket.LockFile(<lane file>.lock) around the read-modify-write, as core/settings/settings.go does for its file. Passed before that: build, vet, gofmt clean; targeted -race tests of core/lane and internal/tui green; normal case (2×cheap, line names the file), + then - restores the bytes, unwritable lane directory shows REFUSED and leaves the file and no temp file.
- **2026-11-26 10:57 · BeMuCa** — critique, after the testing return: read only the lock in core/lane/tune.go and its test. It is ticket.LockFile, the helper core/settings/settings.go and core/board/gitignore.go already use for a file two jaira processes write - no new pattern. Nothing to change. Not covered, by design of those tools: an editor (E, or by hand) takes no lock.
- **2026-11-26 10:58 · BeMuCa** — bughunt: change: internal/tui/pipeline.go renderStep puts the planned agent count in front of whoever runs the lane, agent step or not. A lane file may carry 'agents: 2' without 'agentic: true' (core/lane/lane.go refuses it only beside outcome-what or plan), and a person's lane then reads '2×Person' while the line under the graph and the keys treat it as having no agents to set. Draw the count only where the lane has an agent step. (Hunt run by the worker itself, reading core/lane/tune.go and the compact view whole: the brief forbids a second agent on this machine.)
- **2026-11-26 10:58 · BeMuCa** — bughunt: done at 045d34d9b
- **2026-11-26 10:59 · BeMuCa** — bughunt: done at b92876cf4
- **2026-11-26 11:00 · BeMuCa** — report: compact view sets tier (t) and agents (+/-) per lane and writes model-tier / agents into the lane file under a lock; 5 commits 7f954667c..b92876cf4 | review, context unknown | open: fresh review not started (the main session starts it); full race suite not run; a person should try t, + and - in a real terminal; a shipped lane set this way is skipped by 'jaira update --lanes' - whether update should carry the two keys over is a follow-up nobody has filed (creating a ticket sends a ref, and this worker does not push)
- **2026-12-08 22:30 · Berk** — Berk 08.12.2026: graph on G, v stays the compact view, last card moves to End
- **2026-12-13 22:00 · Berk** — Berk 13.12.: v wegwerfen, nur G. v and G now both open the graph view; the plain compact view is removed (Model.graph field and every !graph branch in internal/tui/pipeline.go, renderStep lost its graph parameter). Inside the graph q/esc quit as before, v and G go back to the board; lane focus accepts G as back too. Help, hint bar, README, docs/COMMANDS.md and the release note updated; test TestGOpens... replaced by TestVAndGOpenTheGraphView.
- **2026-12-14 00:09 · Berk** — Berk accepted in the chat on 14.12.2026, Claude executed the move
