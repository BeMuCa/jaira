---
id: 01MB2860Z51PWR02Y0YV156VB9
title: "Das Cockpit zeigt oben die Tickets, ueber die man gerade spricht, mit ihren Knoepfen"
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Wer im Chat mit Claude ueber ein Ticket spricht, kann es oben im Cockpit mit einem Klick oeffnen, annehmen oder verschieben, ohne es zu suchen oder den Befehl zu tippen."
context: |-
  Berk am 30.12.2026, zwei Varianten: (a) das Cockpit reagiert auf den eigenen Prompt, z. B. 'setz ticket X auf done', und bietet den Knopf an; (b) die Tickets aus der letzten Antwort von Claude stehen ganz oben, mit allen moeglichen Bewegungen und 'oeffnen' im Overview.
  Vorschlag: beides ueber dieselbe Regel, naemlich jede Ticket-ID im letzten Prompt und in der letzten Antwort. Den Satz selbst zu deuten ist nicht noetig, und nichts passiert ohne Klick.
  Das Cockpit haengt schon am Absenden des Prompts (core/mod/builtin/jaira-cockpit/hooks/register.tsx, prompt.submit) und liest nach jeder Antwort die Fragen aus.
  Verwandt: Q63EEV (Ticket im Cockpit aufklappen, mit Accept und Deny).
definition-of-done: "IDs aus dem letzten Prompt und der letzten Antwort stehen oben im Cockpit, die aus dem Prompt zuerst; eine ID, die es auf keinem Board gibt, erscheint nicht; Test"
tags:
  - cockpit
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T01:14:10Z
updated-at: 2026-12-30T04:19:33Z
updated-by: Berk
claimed-by: 156VB9-worker
claimed-at: 2026-12-30T04:05:53Z
executed-by: opus-5-6 medium
outcome-what: "The band's first rows are the tickets named in the person's last message, then those in Claude's last answer. Each has Open; one waiting for the person its Acceptance button, one nobody works on 'Move to <next lane>', or what its gate still misses. Three rows together with the waiting list, the rest behind '+n more'."
outcome-why: A ticket spoken about had to be searched for on the board or moved by typing the command.
outcome-resolves: "Only the id is read, never the sentence; nothing is written before a press; pasted documents, code blocks, quotes and agent reports are left out. Checked: concurrency (newest look wins, the press re-reads the lane), error paths (a gate that cannot be asked gives no button), input (long text, CRLF, unclosed fences), permissions (the move runs as the person's press, without --force)."
review-summary: none
review-gaps: "nothing removed: searched for a second id reader (ticketsNamed reads commit scopes only, ticketOf one ticket of a report), a clipping helper (inLine in texts.ts is not exported and that file is built into the web page) and a waiting-row renderer (one function now draws both lists). hooks/talk.ts holds its own words for the same web-page reason"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Das Cockpit zeigt oben die Tickets, ueber die man gerade spricht, mit ihren Knoepfen

## Definition of Done

- [x] IDs aus dem letzten Prompt und der letzten Antwort stehen oben im Cockpit, die aus dem Prompt zuerst; eine ID, die es auf keinem Board gibt, erscheint nicht; Test
  proof: hooks/talk.ts handlesIn/talkedOf; tests/board.test.ts 'the tickets of the last message stand on top, then those of the last answer, and only what is on a board'
- [x] Je Ticket: oeffnen (im Overview) und die Schritte, die in seiner Lane erlaubt sind; ein Schritt mit offenem Gate sagt vorher, was fehlt; Test
  proof: register.tsx showTalk/stepOn/waitingRow; tests/board.test.ts 'each has Open and the step its lane allows', 'a step whose gate is open says what is missing, and has no button'
- [x] Nichts wird ohne Klick geschrieben; Test
  proof: tests/board.test.ts 'a step is written by the press alone, as the person's, and not once the ticket has gone on' (no write command before the press)
- [x] Bei vielen IDs bleibt das Band klein, z. B. drei Zeilen und 'n weitere'; Test
  proof: hooks/talk.ts bandRows; tests/board.test.ts 'many ids: three rows and how many more, which a press shows'
- [x] Text in eingefuegten Dokumenten oder Agentenberichten loest nichts aus; Test
  proof: hooks/talk.ts handlesIn/isDocument, register.tsx prompt.edit; tests/board.test.ts 'a pasted document, a quote and an agent's report put no ticket there'
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/156VB9.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 03:15 · Berk** — decision (worker 2026-12-30): a prompt arrives with pastes already expanded (engine API), so the cockpit listens to prompt.edit, where a paste comes without a key; a paste with a line break or over 200 characters is a document and its ids do not count, one single id pasted does. Code blocks, quoted lines and tagged reports are left out in prompts and answers too. Not tried in a live session by me: that needs a trust dialog, which is the person's.
- **2026-12-30 03:15 · Berk** — decision (worker 2026-12-30): steps. A ticket waiting for this person keeps its band row (Acceptance pane with Accept/Give back and their gates, Answer, Discuss) plus Open. One in a lane nobody works (ideas, backlog, todo) gets 'Move to <next lane>'; its gate is asked with --dry-run before, a refusal is shown in place of the button. One an agent works, a teammate's or a finished one gets Open alone. The press checks that the ticket is still in the lane shown. Three rows for talked-about AND waiting tickets together, so the band grows no taller. Texts live in hooks/talk.ts, not texts.ts: the web page is built from that file.
- **2026-12-30 04:09 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 04:09 · Berk** — critique: two findings, both closed before the commit: what a gate misses stands before the title (a narrow row cuts the title first); a duplicated condition in prompt.submit merged. talkedOf reads isPersons itself instead of taking it as a parameter.
- **2026-12-30 04:09 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 04:09 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 04:09 · Berk** — waiting: first bug hunt (background agent of the worker) and the cockpit suite in parts since 05:09
- **2026-12-30 04:16 · Berk** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2105 - class: the band's rows change without the marks of the tickets now on show being read, also in openTalk (register.tsx:2110); only refreshBoard (:891-905) fills hunts and explained, for the rows shown at that moment, and turn.complete runs it BEFORE talkOf (:4852, :4857). Example: five tickets in signoff, all with bughunt ok, the fifth named in a message or in Claude's answer: its row says 'bughunt ?' and lacks 'Read explanation' until the next minute's refresh; toggleMore (:2342) reads them on opening for this reason. With a stale hunt (fail) the Acceptance pane opened from that row gets hunt undefined, so its light is yellow 'unknown' and not red (board.ts lightOf; read, not run) - that is what the person accepts by, hence blocker. ran: claude plugin test on a scratch copy, one test each for message and answer (both fail: 'bughunt ?' before, 'bughunt ✓' and the read button 60 s later)
- **2026-12-30 04:16 · Berk** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/talk.ts:14 - class: a code fence is recognised by its indent of 0-3 and nothing else, so inline code is taken for a fence and a fence inside a list is not. Examples: (1) '```npm test``` fails on MG677R' + next line 'please fix K7P2QX' gives no id at all, the rest of the message is dropped as an unclosed fence (a backtick fence's first line may hold no further backtick); (2) '- ```' / '  MG677R' / '  ```' / 'please fix K7P2QX' gives MG677R out of the code and loses K7P2QX, for the closing fence is read as an opening one; (3) a fence indented by four, in a nested list, gives the ids in the code. Only rows missing or too many, nothing written, so no blocker. ran: claude plugin test on a scratch copy, handlesIn on the three texts (3 of 3 fail)
- **2026-12-30 04:16 · Berk** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:4821 - class: a pasted document is known only from the prompt.edit that pasted it, so one that reaches the box any other way counts as the person's own words. Example: a message with a pasted report is sent (pasted is emptied, :4808), recalled from the history and sent again: every ticket id in the report stands on top of the band. The engine raises prompt.change, not prompt.edit, for a recalled entry (its own types: 'a recalled history entry, a clear, a plugin's fill'). Only rows too many, so no blocker. read; tests/board.test.ts 'a pasted document, a quote and an agent's report' ends with the same text sent again giving B4CKL6
- **2026-12-30 04:16 · Berk** — hunt report: 3 findings, all change, 1 of them a blocker, 0 pre-existing, as notes on 156VB9 | read whole: hooks/register.tsx, hooks/talk.ts, tests/talk.test.ts, types/index.d.ts, core/release/notes/156VB9.md; read in part: the helpers of hooks/board.ts and presence.ts the change calls, core/gate/gate.go, internal/cli/flow.go; NOT read whole, so not in the closing line: tests/board.test.ts (the change's own hunk and the test world only) and core/shipped/shipped.sha256 (its diff only; the three new hashes match the files) | not confirmed: a document matches only character for character (talk.ts:27), so if Claude Code trims the end of a message or turns tabs into spaces, the ids of a pasted document would stand in the band; handlesIn does so for such texts, whether the engine alters them could not be seen. The hunter was started with the user's chat messages beside the id (they name 156VB9 to be built, not what it is for), and saw the ticket's file name and one line of recent commit subjects
- **2026-12-30 04:16 · Berk** — bughunt: done at 6ef4c3d59 - first hunt, 3 findings (3 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/talk.ts core/mod/builtin/jaira-cockpit/tests/talk.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/156VB9.md
- **2026-12-30 04:17 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 04:19 · Berk** — fixed from the first hunt: marks of a waiting ticket are read wherever the rows change, and for the ticket open in the Acceptance pane as well; fences are scanned line by line (lists, inline code, longer fences); pasted documents stay remembered, so one recalled from the history does not count. Limit: a document pasted in an earlier session, or before a reload of the cockpit, and recalled counts as the person's words.
