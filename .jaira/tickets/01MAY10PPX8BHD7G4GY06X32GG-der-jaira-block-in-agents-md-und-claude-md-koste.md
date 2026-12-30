---
id: 01MAY10PPX8BHD7G4GY06X32GG
title: "Der jaira-Block in AGENTS.md und CLAUDE.md kostet bei jeder Anfrage: nur einmal schreiben und kuerzen"
status: in-progress
ready: true
creator: alex
assignee: Sascha
goal: "Ein Agent bekommt den jaira-Block hoechstens einmal, und nur das, was jede Session braucht; wer das Board bearbeitet, findet den Rest trotzdem."
context: |-
  Anlass: Alex fragte am 2026-12-28, wohin die Tokens gehen; ein anderes Projekt meldete die Doppelung.
  Heute schreibt 'jaira init/update' denselben Block (rund 2200 Woerter) in AGENTS.md und in CLAUDE.md. Bindet CLAUDE.md die AGENTS.md mit '@AGENTS.md' ein, bekommt der Agent ihn zweimal, mit jeder Anfrage.
  Das meiste darin braucht nur eine Session, die am Board arbeitet: Lanes, Milestones, Epics, Boards, Commit-Regeln.
  Zu bedenken:
  - jaira muss fuer jeden Agenten mit einer Shell gehen, nicht nur fuer Claude Code. Einen Skill liest nicht jeder; eine Datei oder ein Befehl, auf den der Block zeigt, schon.
  - Regeln, die auch ohne Board-Arbeit gelten (Handle im Commit, .jaira/tickets/ nicht von Hand aendern, kein PR ohne Auftrag), muessen im Block bleiben.
  - Was hinter 'jaira:local' steht, gehoert dem Projekt und bleibt unberuehrt.
  - CFN1YW aendert den Text des Blocks; darauf aufsetzen.
definition-of-done: "Bindet eine der beiden Dateien die andere ein, steht der Block nur in der eingebundenen; eine schon doppelte wird durch 'jaira update' aufgeraeumt; Test"
tags:
  - core
  - docs
blocked-by: []
related:
  - 01M263QP00MQZ4WR4VC5D4ETTS
  - 01MASY0EJRATMDH2TF73CFN1YW
commits: []
created-at: 2026-12-28T09:51:58Z
updated-at: 2026-12-30T14:20:54Z
updated-by: Sascha
assigned-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T13:08:13Z"
claimed-by: NVV6MG-3715397
claimed-at: 2026-12-30T13:08:30Z
outcome-what: "The managed block is ~334 words (rules that hold without board work, the few ticket commands, the lane route); the full text is printed by the new 'jaira guide'. Under an '@' include the block stands only in the included file and the second copy is removed, its local area kept as text."
outcome-why: The block was ~2500 words and reached an agent twice with every request where CLAUDE.md includes AGENTS.md.
outcome-resolves: "DoD 1,2,3,5 by tests and release note. DoD 4 open: a haiku trial reached in-progress without breaking a rule but could not commit (my allowlist), and the rerun was denied by auto mode. Checked: error paths (write before remove), unusual input (CRLF, code/comment mentions, symlinked files, mutual include), permissions (nothing new read from outside), concurrency (unchanged plain file writes)."
executed-by: sonnet-5-6 medium
review-summary: none
review-gaps: none
hunt-verdict: "fail: hand-written markdown reader invents or misses includes"
test-verdict: "fail: see bughunt notes"
round: 3
back-from: testing
back-by: lane
back-count: 2
---

# Der jaira-Block in AGENTS.md und CLAUDE.md kostet bei jeder Anfrage: nur einmal schreiben und kuerzen

## Definition of Done

- [x] Bindet eine der beiden Dateien die andere ein, steht der Block nur in der eingebundenen; eine schon doppelte wird durch 'jaira update' aufgeraeumt; Test
  proof: core/board/include_test.go TestTheBlockStandsOnlyInTheIncludedFile, TestRenewAndDryRunFollowTheInclude
- [x] Der Block ist hoechstens 600 Woerter lang; der Rest steht an einer Stelle, die jeder Agent mit einer Shell lesen kann, und der Block sagt, wann man sie liest
  proof: core/board/include_test.go TestTheBlockIsShort (334 words with 14 lanes); the rest is 'jaira guide' (internal/cli/guide.go), named in the block's first bold lines
- [x] Text hinter jaira:local und um den Block herum bleibt erhalten; Test
  proof: core/board/include_test.go TestTheSecondBlocksLocalAreaStays; announce_test.go TestAnnounceSurvivesLocalMarkerVerbatim
- [ ] Ein Agent, der nur den kurzen Block hat, nimmt ein Ticket, arbeitet es und schliesst es ohne Regelverstoss ab; an einem Wegwerf-Board mit Claude Code ausprobiert, Ergebnis als Notiz
- [x] Woerter vorher und nachher stehen in core/release/notes/<ID>.md
  proof: core/release/notes/6X32GG.md (2500 -> 330 words)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-28 10:10 · alex** — 'jaira update --agent-file agents' haelt den Block schon heute nur in AGENTS.md und laesst in CLAUDE.md den Import '@AGENTS.md'. Zu tun bleibt: das von selbst erkennen, wenn die eine Datei die andere einbindet, und kuerzen.
- **2026-12-28 12:04 · alex** — Hinweis eines anderen Teamleads vom 2026-12-28, von Alex hier nicht selbst gesagt: sein Projektstandard kommt ohne CLAUDE.md aus, alle Regeln stehen in AGENTS.md. 'jaira update' darf dort keine CLAUDE.md neu anlegen, solange AGENTS.md den Block traegt; pruefen, dazu ein Test.
- **2026-12-30 13:08 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR. Branch starts from batch/3 (PR 423, not merged yet).
- **2026-12-30 13:30 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 13:30 · Sascha** — waiting: go test ./core/board in the queue (background b0npyfkl8) since 13:30
- **2026-12-30 13:51 · Sascha** — waiting: core/board tests in the queue and a haiku trial on a throwaway board since 13:51
- **2026-12-30 13:53 · Sascha** — trial (DoD 4, haiku, throwaway board, new block only, --setting-sources project): read the block, ran 'jaira guide' first, assigned/claimed CYKCN1, moved it lane by lane to in-progress, wrote and checked hello.sh, ticked plan and DoD with proof, wrote a note; no rule broken seen. It did NOT close the ticket: my allowlist refused 'git checkout -b', so no commit. A second run with git allowed was denied by auto mode ([Undermining Oversight]); not retried another way. DoD 4 stays open.
- **2026-12-30 13:53 · Sascha** — waiting: core/board tests in the queue (byeujlgj5) since 13:53
- **2026-12-30 13:57 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:58 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:59 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-30 13:59 · Sascha** — waiting: bug hunter (sonnet), affected tests and a function check since 13:59
- **2026-12-30 14:01 · Sascha** — bughunt: change: blocker: core/board/announce.go:678 - class: a hand-written jaira:local area is deleted when the other file merely contains it as a substring (mid-sentence, negated, in code, or inside jaira's own block); example: CLAUDE.md '@AGENTS.md' + local area 'Deploy to staging.', AGENTS.md says 'Never: Deploy to staging. (old, wrong)' -> CLAUDE.md is left as just '@AGENTS.md', the text is gone; also runs unattended via the refresh after an upgrade; ran: go test -overlay scratch probe on AnnounceInAgentFiles (err nil, text lost)
- **2026-12-30 14:01 · Sascha** — bughunt: change: blocker: core/board/announce.go:827 (used at :778) - class: jaira's own import is recognised by an LF-only exact match, so on a CRLF checkout (core.autocrlf) it counts as a user's include; example: after '--agent-file agents', CRLF files: '--agent-file claude' is refused ('take that @AGENTS.md line out first', worked before), and '--agent-file both' exits 0 but writes AGENTS.md only; same LF-only match in setClaudeImport :892; ran: go test -overlay scratch probe (claude -> error, both -> nil)
- **2026-12-30 14:01 · Sascha** — bughunt: change: core/board/announce.go:600-616 - class: regex include detection disagrees with markdown; examples: '@AGENTS.md' in a 4-space indented code block or inside a ````-fence counts as include (the block leaves CLAUDE.md although nothing imports it); a line starting ```x```, or `<!--` in a code span before a later '-->', hides a real include (block stays doubled); an include written in the jaira:local area is skipped (:609); ran: go test -overlay scratch probe on includes() for the first four
- **2026-12-30 14:01 · Sascha** — bughunt: change: core/board/announce.go:592 - class: an include whose target does not exist yet is ignored, then the same run creates the target; example: CLAUDE.md '@AGENTS.md', no AGENTS.md: first run gives 'AGENTS.md (created) CLAUDE.md (appended)', block doubled until the next run; ran: go test -overlay scratch probe
- **2026-12-30 14:01 · Sascha** — bughunt: change: core/board/announce.go:644 with core/agentfile/agentfile.go:43 - class: jaira's own rewrite that removes a block from one file or appends one to the other is not recognised by SameOutsideBlock (needs a block on both sides), so core/gitrepo/git.go:439 counts it as a code change (hunt coverage unknown) where the hunted paths include the agent files or are empty; read
- **2026-12-30 14:01 · Sascha** — bughunt: change: README.md:506-510 - class: docs still describe the old block; example: says both agent files carry each lane's description, loops and 'nothing runs by itself' / 'jaira next --per-lane'; the block now has only the route and person/fresh lanes, the rest is in 'jaira guide' (and under an include only one file carries it); read
- **2026-12-30 14:01 · Sascha** — hunt report: 6 findings, all change, 2 blockers, notes on 6X32GG | read whole: core/board (announce, include), core/agentfile, internal/cli update.go and guide.go; README/docs/root.go around the change | not checked: a real Claude Code import of the edge spellings; go test of the whole repo not run
- **2026-12-30 14:01 · Sascha** — bughunt: done at 6ebe6454f - first hunt, 6 findings (6 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/agentfile/agentfile.go core/board/announce.go core/board/announce_test.go core/board/arrival_test.go core/board/include_test.go core/release/notes/6X32GG.md docs/COMMANDS.md internal/cli/guide.go internal/cli/root.go internal/cli/update.go
- **2026-12-30 14:02 · Sascha** — testing: note: edge: hunt finding SameOutsideBlock - jaira removing or appending a whole block counts as a code change for hunt coverage (core/gitrepo/git.go:439); conservative direction (an extra hunt), left as is
- **2026-12-30 14:02 · Sascha** — waiting: core/board tests in the queue after the hunt fixes since 14:02
- **2026-12-30 14:03 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:03 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:03 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-30 14:03 · Sascha** — waiting: hunt fix check (sonnet) and affected tests since 14:03
- **2026-12-30 14:12 · Sascha** — waiting: hunt fix check (sonnet) since 14:12; affected tests green at aa3609920
- **2026-12-30 14:19 · Sascha** — bughunt: change: blocker: core/board/announce.go:615-678 (prose) - class: the hand-written markdown reader disagrees with markdown about what is code or a comment, so an include is invented or missed. Invented (CLAUDE.md loses its block though nothing imports AGENTS.md, Claude Code gets no rules): a '~~~' fence indented 4+ inside a list item (line 608 fenceRe allows 0-3 only, line 636 needs a blank line); indented code right after a heading or a closed fence with no blank line (line 636, read). Missed (block stays in both files): an unclosed '<!--' in running text drops the whole rest (line 651-652); an indented continuation paragraph of a list item after a blank line is taken as code (line 636); a lone backtick pairs across a heading, list items or a whitespace-only blank line (line 666 looks only for "\n\n"); a '```' inside an HTML comment opens a fence that never closes (fences are stripped before comments). Examples: "- ex:\n    ~~~\n    @AGENTS.md\n    ~~~\n" gives true; "Type <!-- to open a comment.\n@AGENTS.md\n", "- item\n\n    @AGENTS.md\n", "## The ` key\n@AGENTS.md\nRun `make`.\n" give false. All need unusual hand-written markdown; a plain '@AGENTS.md' line works. ran: go test -overlay scratch probe of includes() ./core/board (ok; end to end AnnounceInAgentFiles removed CLAUDE.md's block for the '~~~' example)
- **2026-12-30 14:20 · Sascha** — hunt report: 1 finding (change, blocker by the wrong-result rule, unusual input only), note on 6X32GG | read as a diff since 6ebe6454f: README.md, core/board/announce.go (with the callers of includedFile and core/agentfile), core/board/include_test.go; nothing read whole | not checked: how Claude Code itself parses the failing markdown forms (judged by CommonMark); the heading case was read, not run
- **2026-12-30 14:20 · Sascha** — bughunt: done at aa3609920 - fix check, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/agentfile/agentfile.go core/board/announce.go core/board/announce_test.go core/board/arrival_test.go core/board/include_test.go core/release/notes/6X32GG.md docs/COMMANDS.md internal/cli/guide.go internal/cli/root.go internal/cli/update.go
- **2026-12-30 14:20 · Sascha** — waiting: core/board tests in the queue after the include rewrite since 14:20
- **2026-12-30 14:20 · Sascha** — decision (6X32GG worker 2026-12-30): no markdown reader. An include counts only on an unindented line without backticks, outside fences and comments. Every doubtful shape is a miss (two blocks stay, as before this ticket), never a removed block.
