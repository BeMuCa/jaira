---
id: 01M9TAXW3XK6BGRK5M300EJH1J
title: "Taste A öffnet 'Active Agents': Agenten mit Ticket, Session-ID, Board und Hierarchie"
status: review
ready: true
creator: Berk
assignee: Berk
goal: "Die Agentenliste verschwindet vom Board und öffnet sich mit A als Fenster: je Agent Ticket, Session-ID, Board, Rolle in einer Hierarchie (Teamlead > Worker > Subagent) und ein farbiger Ball für aktiv, wartend, fertig"
context: |-
  Was heute ist: Die Board-Ansicht zeigt unten die Sessions-Liste (internal/tui/view.go renderSessions, seit 8081e7da vom 11.08.2026). Boards mit arbeitendem Agent sind markiert seit 60816cf1e (13.08.2026). Beides immer sichtbar und nimmt Platz.
  Berk will (14.12.2026): die Liste hinter Taste A ('A Active Agents') verstecken und dort mehr sehen.
  Pro Zeile: Ticket-Handle, Session-ID (zum Referenzieren in Nachrichten), Board, Modell.
  Hierarchie: Teamlead oben, darunter seine Worker, darunter deren Subagenten.
  Ball-Farbe: grün = aktiv, gelb = wartet (z.B. auf Person oder Frage), grau = fertig/veraltet. Farbe zusätzlich zu einem Zeichen, damit es ohne Farbe lesbar bleibt.
  Bekannte Lücke: core/session/session.go Session hat nur id, ticket_id, focus, reasoning, model, host, pid, updated_at. Es gibt KEIN Feld für Eltern-Session oder Rolle. Für die Hierarchie braucht es ein neues Feld (z.B. parent und role), das jaira claim / die Skills setzen. Das ist ein Formatwechsel: alte Session-Dateien ohne Feld müssen weiter lesbar sein (als Wurzel ohne Rolle).
  Offen vor dem Bau: woran 'wartet' erkannt wird (Ticket in human/signoff? Session-Fokus?).
  Auf feat/wfhpzt liegt 3ADC5S (Worker aller Worktrees eines Repos) - darauf aufbauen.
  Taste A ist auf origin/master im TUI nicht belegt (git grep '"A"' internal/tui, 14.12.).
definition-of-done: "Board zeigt die Sessions-Liste nicht mehr dauerhaft; A öffnet und esc schließt das Fenster 'Active Agents' (Test)"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-14T13:12:31Z
updated-at: 2026-12-28T01:13:45Z
updated-by: Berk
claimed-by: fix-0EJH1J
claimed-at: 2026-12-28T01:11:36Z
outcome-what: Active Agents hat eine Spalte lane zwischen ticket und board.
outcome-why: "Berk 28.12.: man soll sehen, in welcher Lane ein Worker steht. Name aus dem Board des Tickets, bei einer fehlenden Lane deren id, ohne Ticket ein Strich."
outcome-resolves: "DoD 7"
review-summary: "Delta review from 4c727aa8. Active Agents has a new column 'lane' between ticket and board. It shows the lane the agent's ticket is in, by the name that ticket's own board gives it; a lane the board no longer has is shown by its id, and a session without a ticket shows a dash. The release note names the lane, and a test covers the three cases. The rest of the window is unchanged since the full review at 4c727aa8."
review-gaps: |-
  note: edge: at 80 columns the new lane column leaves the model only a few letters when session ids or lane names are long (internal/tui/agents.go renderAgents, "cla…"); at 120 columns it fits; fix: decide which column gives way on a narrow terminal
  note: limit: on a board without a usable remote the lane comes from the ticket file in this checkout, so a move made in another worktree is not seen, and a ticket that is only there shows a dash and ○; with a remote the newer ref is read (core/ticket/store.go newest, extra), so the earlier note that ref-only tickets show as done was wrong
  note: edge: a session file written before the change under an uncleaned id such as lead.one.json can no longer be cleared with --clear --session lead.one and stays listed as a grey row (internal/cli/session.go); fix: delete the file by hand, or let --clear try the raw id too
  note: limit: --role is free text, not checked against teamlead|worker|subagent
  note: limit: nothing sets --parent/--role yet - the skills do not call checkpoint --parent, so on a real board every session is top level until they do; DoD 3 asks only for the field
  note: elsewhere: stale sessions are listed until their file is removed - same as the old panel
hunt-verdict: "pass: bughunt done at 048e85b5, 0 change, 0 pre-existing"
round: 4
back-from: signoff
back-by: person
back-count: 1
test-verdict: "pass at 048e85b5: go build ./..., go vet and gofmt on internal/tui clean; go test -race -count=1 -run 'Agent|Hint|Help' ./internal/tui ok (full suite not run, left to the run before the PR); DoD 7 checked in the tree and in the running binary on the demo board at 120x35 and 80x24: Todo, Implementing, Human Review, Done, and a dash without a ticket; a lane gone from its board shows its id; esc closes. The change writes nothing, so no two-writer check. DoD 6 is left for the person."
review-verdict: "accept: DoD 1-5 met in the diff and its tests (agents_test.go, checkpoint_parent_test.go, hints_test.go); hierarchy handles missing, gone, self and looping parents; build and vet clean; recorded race run at 4c727aa8 green. Two edges (cross-worktree ticket shown as done, old uncleaned session ids) are not blockers. DoD 6 is the person's."
review-round: 3
review-verdict-gaps: |-
  note: edge: agentStateOf/ticketByID look the ticket up only in this checkout's files (m.allTickets <- store.List reads .jaira/tickets on disk), so a live worker in another worktree whose ticket is only on its ref or in its own worktree shows ○ done with board '-' (internal/tui/agents.go agentStateOf "t == nil -> agentDone"); fix: fall back to the ticket at w.Root before calling it gone
  note: edge: --session is now cleaned (internal/cli/session.go), so a session file written earlier under an uncleaned id such as lead.one.json can no longer be cleared with --clear --session lead.one and stays listed as a grey row; the release note tells the user the new form but not about the old file
  note: limit: --role is free text, not checked against teamlead|worker|subagent; the window shows whatever was given
  note: limit: nothing sets --parent/--role yet - the skills (jaira-worker, dispatcher, teamlead) do not call checkpoint --parent, so on a real board every session is top level until they do; DoD 3 asks only for the field
  note: elsewhere: stale sessions are listed until their file is removed - same as the old panel, not introduced here
review-check: "1. tmux new -s ag -x 80 -y 24  2. cd /home/berk/jaira-reports/testboards/0ejh1j && JAIRA_HOME=/home/berk/jaira-reports/testboards/0ejh1j-home /home/berk/jaira-reports/bin/jaira-0ejh1j  3. look under the header: there is no list of sessions any more, the lanes start right below  4. press A: a window 'Active Agents' opens with the legend ● active ◐ waiting ○ done and a table session/role/ticket/board/model  5. check the tree: tl-main (teamlead) at the top, worker-a/-b/-c indented under it, sub-a1 (subagent) indented under worker-a; old-session and quiet-one, which carry no parent, are at the top level  6. check the balls: worker-b is ◐ (its ticket waits for a person), worker-c ○ (its ticket is finished), quiet-one ○ (silent too long), the others ●  7. press esc: the window closes and the board is back; press ? and find the line 'A Active Agents'  8. (DoD 6) do the same on your own board with several agents running, each started with jaira checkpoint --parent <id> --role <role>, and tick DoD 6 if it reads right  9. tmux kill-session -t ag"
---

# Taste A öffnet 'Active Agents': Agenten mit Ticket, Session-ID, Board und Hierarchie

## Definition of Done

- [x] Board zeigt die Sessions-Liste nicht mehr dauerhaft; A öffnet und esc schließt das Fenster 'Active Agents' (Test)
  proof: internal/tui/agents_test.go TestAgentsWindowOpensOnAAndClosesOnEsc; view.go renderBoard no longer draws the session panel
- [x] Jede Zeile zeigt Ticket-Handle, Session-ID, Board und Modell (Test)
  proof: internal/tui/agents_test.go TestAgentRowShowsHandleSessionBoardAndModel
- [x] Hierarchie Teamlead > Worker > Subagent per neuem Session-Feld; alte Session-Dateien ohne Feld erscheinen als Wurzel (Test)
  proof: core/session/session.go Session.Parent/Role; internal/tui/agents_test.go TestAgentsHierarchyFromTheSessionField (old file without fields = top level)
- [x] Ball grün/gelb/grau für aktiv/wartet/fertig plus Zeichen, lesbar ohne Farbe (Test)
  proof: internal/tui/agents_test.go TestAgentBallActiveWaitingDone (glyphs ● ◐ ○ plus colour)
- [x] Hinweiszeile und ?-Hilfe nennen A; Release-Note in core/release/notes/<ID>.md
  proof: view.go hint 'A agents' + help entry A (hints_test.go TestNarrowBoardShowsAllKeysAndFits); core/release/notes/0EJH1J.md
- [ ] seen by a person: Berk hat das Fenster mit mehreren Agenten angesehen
- [x] Jede Zeile in Active Agents nennt die Lane, in der das Ticket des Agenten steht, mit dem Namen aus dem Board dieses Tickets; Test
  proof: TestAgentRowShowsTheLane; internal/tui/agents.go renderAgents

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-15 11:15 · Berk** — Berk 15.12.2026: 'The hierarchy is independent of the ticket. Only the Agents are in a hierarchy. Then the tickets dont need anything right?' - Ja: das neue Feld (Eltern-Session, Rolle) gehoert an die Session-Datei, nicht an das Ticket. Tickets aendern sich nicht. Berk: der Teamlead treibt das Ticket bis in die Human-Review-Lane.
- **2026-12-15 11:18 · Berk** — decision (teamlead 2026-12-15): (1) Session JSON gets two optional fields, parent (the session id that started this one) and role (free text: teamlead, worker, subagent). Old files without them read as before and show as top-level entries; a parent that is not among the loaded sessions, or a loop of parents, also makes a top-level entry. (2) Who sets them: 'jaira checkpoint --parent <id> --role <role>' - checkpoint is the only command that writes a session file (internal/cli/session.go); claim does not write one, so a flag on claim would write nothing. Flags, not env vars: checkpoint already takes --model/--ticket the same way. The role skills do not call it with --parent yet - that is a follow-up, not this ticket. (3) Status: grey/○ done = the session is quiet (session.StaleAfter, 20 min) or its ticket is in the terminal lane or no longer on the board; yellow/◐ waiting = its ticket has an open question or sits in a lane where a person acts (requires-question or requires-human-exit in this board's lanes); green/● active = everything else. Conservative: only what the files already say, no new heartbeat. (4) Board column = the board of the session's ticket (lane.BoardOf), '-' without one. (5) The window lists the sessions of every working tree (m.workers from 3ADC5S), quiet ones included in grey; the board marker for boards with a live agent stays as it is.
- **2026-12-15 11:36 · Berk** — critique (teamlead 2026-12-15): nothing to change. Checked: simpler shape (role could be implied by depth, but Berk's goal names the role and a worker started by a person is not a teamlead - kept), existing pattern (A is drawn like t's tag legend, returnTo/modal), speculation (none: no config, no role validation), place (state logic in tui/agents.go next to its only reader). limit: state reads the open board's lanes.
- **2026-12-15 11:39 · Berk** — bughunt: change: blocker: internal/tui/agents.go:50 - class: the state ball of an agent whose ticket is on another board is judged against the lanes of the board open in the tab (m.lanes, loaded for m.boardName at model.go:480), while m.allTickets holds every board's tickets; a lane id the open board lacks falls through to active, and a shared lane id takes the open board's terminal/human flags; example: a worker on a ticket in lane 'shipped' (terminal on board 'other') shows ● active from the default board; ran: scratch test in internal/tui setting tk.Board=other, tk.Status=shipped -> agentStateOf = agentActive
- **2026-12-15 11:39 · Berk** — bughunt: change: internal/cli/session.go:62 - class: --parent is stored raw while every session id is normalised by sanitize() (DefaultID, session.go:185 and :188: non [A-Za-z0-9_-] becomes '-', cut at 48), so a parent given as the raw env value never matches and the child shows at top level; example: JAIRA_SESSION_ID='lead.one' checkpoints as id 'lead-one', a child with --parent 'lead.one' stores parent 'lead.one'; ran: scratch board, checkpoint --json shows id lead-one / parent lead.one. Edge, not a blocker: passing the id exactly as shown works
- **2026-12-15 11:39 · Berk** — bughunt: pre-existing: core/session/session.go:44 - class: --session is not sanitised (internal/cli/session.go:33 only sanitises the default), so Path() joins '../' segments out of the sessions directory, for writes and for --clear deletes of any *.json the user can write; example: jaira checkpoint --session ../../escaped --focus x writes $JAIRA_HOME/state/escaped.json, exit 0; blame: 8081e7d (before the ticket); ran: that command on a scratch board
- **2026-12-15 11:39 · Berk** — hunt report: 3 findings (2 change, 1 blocker among them; 1 pre-existing), all as notes on 0EJH1J | read whole: internal/tui/agents.go, core/session/session.go, internal/cli/session.go; internal/tui/model.go and view.go read along the diff, key dispatch and reload paths (not the whole 4800 lines of the package) | not checked: colour bleed when truncate() cuts a styled row mid-style (agents.go:168 via view.go:1961, rune-based cut of ANSI text) - could not make the cut land inside a style in a quick try, cosmetic at worst
- **2026-12-15 11:39 · Berk** — bughunt: done at d814f54f - 3 findings (2 change, 1 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/0EJH1J.md core/session/session.go internal/cli/session.go internal/tui/agents.go internal/tui/agents_test.go internal/tui/helpmarks_test.go internal/tui/hints_test.go internal/tui/model.go internal/tui/qback_test.go internal/tui/view.go
- **2026-12-15 12:33 · Berk** — testing (teamlead 2026-12-15): sent back for the two change findings of the hunt. Fixed: agents.go judges a ticket by its own board's lanes (lanesOfBoard, cached per reload in m.boardLanes) - TestAgentBallReadsTheTicketsOwnBoard fails without the fix, passes with it; checkpoint stores --parent through session.CleanID (the same sanitize DefaultID uses) - TestCheckpointRecordsParentAndRole. note: elsewhere: --session is not sanitised and can write/delete outside the sessions dir (since 8081e7d) - pre-existing, belongs in its own ticket, not fixed here.
- **2026-12-15 12:47 · Berk** — bughunt: change: internal/cli/session.go:63 - class: --parent is now normalised by session.CleanID, but --session (session.go:32) is still stored raw, so a parent whose id came from an explicit --session with any character outside [A-Za-z0-9_-] (or longer than 48) never matches its child - the 1b53e597 fix moved the mismatch from env-derived ids to --session-derived ones instead of closing it; example: checkpoint --session lead.one writes id lead.one, then checkpoint --session kid --parent lead.one stores parent lead-one, and the child shows at top level (before 1b53e597 this pair matched); ran: scratch board with a build of 1b53e597, checkpoint --json shows id lead.one / parent lead-one. Edge, not a blocker: wrong nesting only, no data lost
- **2026-12-15 12:47 · Berk** — hunt report: 1 finding, 1 change (edge), as a note on 0EJH1J; the cross-board ball fix (agents.go:50-84, model.go:496) holds, including board switch and a removed board | read as a diff since d814f54f: core/session/session.go internal/cli/session.go internal/tui/agents.go internal/tui/agents_test.go internal/tui/model.go; read whole (new): internal/cli/checkpoint_parent_test.go | could not check: the first go test -race -p 1 ./internal/cli run reported FAIL with no test name in the part of the output I kept; the rerun passed (ok 130s), so a flaky test there remains unidentified
- **2026-12-15 12:47 · Berk** — bughunt: done at 1b53e597 - 1 finding (1 change, 0 pre-existing) in 6 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/0EJH1J.md core/session/session.go internal/cli/checkpoint_parent_test.go internal/cli/session.go internal/tui/agents.go internal/tui/agents_test.go internal/tui/helpmarks_test.go internal/tui/hints_test.go internal/tui/model.go internal/tui/qback_test.go internal/tui/view.go
- **2026-12-15 12:48 · Berk** — testing round 2 (teamlead 2026-12-15): sent back for the follow-up hunt's finding. Fixed in internal/cli/session.go: --session goes through session.CleanID like the default id, so --parent <same text> matches and '../' cannot leave the sessions dir (closes the earlier pre-existing note too). Client-facing: release note line added. The follow-up hunt saw one FAIL of go test -race ./internal/cli that its rerun did not repeat and whose test name it did not keep - unidentified flake, my two full runs of ./internal/cli passed.
- **2026-12-15 12:55 · Berk** — bughunt: change: internal/cli/session.go:35 - class: a session file an older build wrote under an id that CleanID rewrites (dots, slashes, spaces, over 48 chars) can no longer be named by checkpoint: --clear, --parent and an update all go to the cleaned id; example: lead.one.json from before 4c727aa8 -> 'checkpoint --clear --session lead.one' prints 'Cleared session lead-one', exit 0, and lead.one.json stays listed by 'jaira sessions' and in Active Agents; 'checkpoint --session child --parent lead.one' stores parent lead-one, so child lands at the top level beside lead.one; an update makes a second record. Local, uncommitted state only, removable by hand - edge, not a blocker; ran: branch binary on a scratch board with a hand-made lead.one.json
- **2026-12-15 12:55 · Berk** — hunt report: 1 finding, 1 change (edge, not blocker), as a note on 0EJH1J; claim --session stays uncleaned but nothing matches claimed-by against session files, so no mismatch | read as a diff since 1b53e597: internal/cli/session.go, internal/cli/checkpoint_parent_test.go, core/release/notes/0EJH1J.md; no new files | go test -race -p 1 on core/session, internal/cli, internal/tui passed but came from the cache (free memory was 1.9 GiB at start)
- **2026-12-15 12:55 · Berk** — bughunt: done at 4c727aa8 - 1 finding (1 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/0EJH1J.md core/session/session.go internal/cli/checkpoint_parent_test.go internal/cli/session.go internal/tui/agents.go internal/tui/agents_test.go internal/tui/helpmarks_test.go internal/tui/hints_test.go internal/tui/model.go internal/tui/qback_test.go internal/tui/view.go
- **2026-12-15 12:55 · Berk** — note: limit: (third hunt, 4c727aa8) a session file an older build wrote under an uncleaned explicit --session id (e.g. lead.one.json) is no longer reached by checkpoint --session lead.one, which now means lead-one: --clear leaves the old file, an update starts a second record. Kept on purpose: local, never-committed state; default ids were always clean; the release note tells the reader to use the cleaned form; the old file can be deleted by hand. teamlead 2026-12-15.
- **2026-12-15 12:57 · Berk** — review: done at 4c727aa8
- **2026-12-28 01:07 · Berk** — Berk 28.12.2026, beim Ansehen von agents-120x35.png: 'We should also see the lane the worker is at.' Zurueck nach in-progress fuer eine Spalte lane.
- **2026-12-28 01:11 · Berk** — critique: 9e7d49ec only (lane column); earlier parts stand on the notes up to 4c727aa8. The lookup reuses ticketByID and lanesOfBoard, so the name comes from the ticket's own board. Under 50 lines, critique and optimize read in one pass.
- **2026-12-28 01:13 · Berk** — testing: note: edge: at 80 columns the lane column takes the room the model had: with long session ids or lane names the model is cut to a few letters (worker-alpha-longer + Implementing shows 'cla…'; three nested levels show 'c…'). At 120 columns it fits. Which column gives way is a design choice.
- **2026-12-28 01:13 · Berk** — bughunt: done at 048e85b5 - 0 findings (0 change, 0 pre-existing) in 1 module, follow-up hunt over 4c727aa8..048e85b5, by the lane's own agent, no second one started; concurrency, error paths, input, permissions checked; tried: lane missing from its board, wide characters in the lane, widths 50-120, truncated row (no colour runs into the border); files: internal/tui/agents.go internal/tui/agents_test.go core/release/notes/0EJH1J.md
