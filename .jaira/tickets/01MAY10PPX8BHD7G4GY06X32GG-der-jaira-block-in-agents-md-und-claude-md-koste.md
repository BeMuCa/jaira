---
id: 01MAY10PPX8BHD7G4GY06X32GG
title: "Der jaira-Block in AGENTS.md und CLAUDE.md kostet bei jeder Anfrage: nur einmal schreiben und kuerzen"
status: optimize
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
updated-at: 2026-12-30T13:58:15Z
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
