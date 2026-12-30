---
id: 01MB2W24NAPKFR4D7RFT13AAMN
title: "Sammel: Rechte und Absicherung (Vollmacht, Human-Gates, Dateinamen)"
status: in-progress
ready: true
creator: Sascha
assignee: Sascha
goal: "Kein Agent kommt an einer Grenze der Person vorbei, und nichts Fremdes landet ungeprueft in einer Zeile zum Kopieren."
context: |
  Zusammengelegt am 2026-12-30 auf Wunsch der Person: was zusammen gemacht werden kann, wird zusammen gemacht (ein Worker, ein Review, ein PR).
  Jeder Teil unten war ein eigenes Ticket; die Punkte der Checkliste tragen seine Nummer.

  ## Q6F93S - Vollmacht: archive und delete nehmen kein fremdes Ticket weg
  Ziel: Unter Vollmacht nimmt auch archive/delete kein Ticket einer anderen Person vom Board.
  Aus dem Review von 33PRAH: internal/cli/archive.go und delete.go rufen nie MayReassign. Mit Vollmacht kann ein Agent per archive oder delete --force das Ticket einer anderen Person wegnehmen.

  ## QF2V5C - bug hunt: Dateinamen in der Abschlusszeile sicher ausgeben
  Ziel: Die Abschlusszeile, die ein Jaeger kopiert, ist auch bei ungewoehnlichen Dateinamen unbedenklich.
  Aus dem Review von H52JTE, Note 'elsewhere' zu internal/cli/hunt.go:72: Dateinamen stehen unveraendert in der Zeile. Zuerst dort nachlesen.

  ## VW1WB1 - requires-human-exit gates can be skipped past, and --force leaves them
  Ziel: A lane with requires-human-exit stops an agent both ways: it cannot be jumped over by moving from an earlier lane to a later one, and --force does not take a ticket out of it.
  Found on the video project's board 'video' (ticket FP1S7A there, follow-up RTZHP0), 2026-10-17.
  What is wrong:
  - requires-human-exit only refuses a forward move OUT of the gate lane (core/gate/gate.go:394). A ticket in an earlier lane can move to any later lane past the gate: on a copy of that board, 'jaira move <id> --to voice' from build exits 0, skipping draft-approval and voice-approval; script → build skips script-approval.
  - The skip check (core/gate/gate.go:433, OutputOwed) only looks at output-produces of the lane being left. A gate lane is non-agentic and produces nothing, so passing it is never refused.
  - 'jaira move --force' overrides the requires-human-exit refusal like any other ('Overrode 1 gate refusal(s)').
  Why it matters: the gate in front of a paid step (ElevenLabs voice) is the reason the board exists; today it holds only for a ticket that actually enters it.
  Ruled out: nothing changed in the video project's lanes can fix this; the board only words it as a rule in a skill.
definition-of-done: "[Q6F93S] archive und delete lehnen unter Vollmacht fremde Tickets ab; Test"
tags:
  - gates
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T07:01:34Z
updated-at: 2026-12-30T09:10:39Z
updated-by: Sascha
worker-on: "73ae-5413-18d7-ffe3-8431 2026-12-30T07:17:03Z"
claimed-by: NVV6MG-1841117
claimed-at: 2026-12-30T07:17:19Z
---

# Sammel: Rechte und Absicherung (Vollmacht, Human-Gates, Dateinamen)

## Definition of Done

- [ ] [Q6F93S] archive und delete lehnen unter Vollmacht fremde Tickets ab; Test
- [ ] [QF2V5C] Dateinamen in der Zeile werden gesaeubert oder zitiert; Test
- [ ] [VW1WB1] A forward move that passes over a requires-human-exit lane without entering it is refused for a non-interactive caller, with a message naming the gate
- [ ] [VW1WB1] --force does not override the requires-human-exit refusal for a non-interactive caller, or the decision not to is written down with its reason
- [ ] [VW1WB1] Tests cover both cases
- [ ] core/release/notes/<ID>.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 07:16 · Sascha** — Teamlead 2026-12-30: subagents on sonnet/haiku; blockers only, edges as notes; touched tests through 'heavy'; push to origin, no PR.
- **2026-12-30 07:17 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-30 07:21 · Sascha** — decision (worker 2026-12-30): VW1WB1 as the ticket context says it: --force opens neither the exit of a requires-human-exit lane nor the walk past it for an agent. Person = terminal, board (ByPerson/Interactive), cockpit/web (JAIRA_PRESSED_BY_PERSON). Consequence: the documented 'agent accepts on the person's spoken word with --force' (skill jaira, role acceptance/signoff, docs/AGENTS.md) ends; those texts are changed with it.
- **2026-12-30 07:33 · Sascha** — waiting: queued test runs (cli+tui, shipped+role+release) since 07:33
- **2026-12-30 07:34 · Sascha** — waiting: queued test runs (internal/cli+tui; core/role again, first run hit the 10m go timeout under load) since 07:34
- **2026-12-30 07:44 · Sascha** — waiting: queued runs internal/cli (-timeout 40m) and core/role; first cli run hit the 10m default timeout without a shown FAIL, since 07:44
- **2026-12-30 09:08 · Sascha** — waiting: queued rerun of the internal/cli tests that walked past signoff as an agent (now run as the person), since 09:08
- **2026-12-30 09:10 · Sascha** — waiting: queued gate/move tests and the cli rerun after splitting ForAgent from ByPerson, since 09:10
