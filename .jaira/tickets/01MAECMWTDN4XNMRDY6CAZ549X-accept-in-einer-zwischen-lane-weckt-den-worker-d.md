---
id: 01MAECMWTDN4XNMRDY6CAZ549X
title: "Accept in einer Zwischen-Lane weckt den Worker des Tickets, statt ihn im Leerlauf stehen zu lassen"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Nimmt eine Person ein Ticket im Cockpit in einer Zwischen-Lane an, arbeitet danach ein Worker in der naechsten Lane weiter, ohne dass jemand ihm von Hand schreibt."
context: |-
  Nach Accept in einer Zwischen-Lane bleibt der Worker des Tickets im Leerlauf, bis ihm jemand von Hand schreibt.
  Beispiel vom 22.12.2026, Board mit eigenen Lanes: Accept schob ein Ticket von script-approval nach voice. Der Worker-Tab war offen, erfuhr aber nichts.
  Ursache: accepting() in core/mod/builtin/jaira-cockpit/hooks/register.tsx schreibt nach dem Move nur eine Zeile in die eigene Session (toSessionAccepted) und eine Notiz aufs Ticket. Den Worker spricht es nicht an.
  Give back kann das schon, in derselben Datei: chooseWorker waehlt alten oder neuen Worker, send-text schreibt in seinen Tab, spawnWorker startet einen neuen. Diesen Weg wiederverwenden, keinen zweiten bauen.
  Nicht betroffen: Accept nach done (acceptEnds). Dort gilt weiter die Regel aus X6JHQX: welches Ticket als naechstes laeuft, entscheidet der Teamlead, nie der Knopf.
  Entscheidung Alex 22.12.2026: lebenden Worker anschreiben, sonst einen neuen starten.
definition-of-done: "Accept in eine Lane, die ein Agent bearbeitet und die nicht terminal ist, schreibt dem lebenden Worker des Tickets, dass angenommen wurde und in welcher Lane es weitergeht; Test (Entscheidung Alex 22.12.2026)"
tags:
  - cockpit
  - acceptance
blocked-by: []
related:
  - 01M7157NFTE0AME0MS7MX6JHQX
commits: []
created-at: 2026-12-22T08:07:23Z
updated-at: 2026-12-22T08:30:10Z
updated-by: Sascha
claimed-by: NX2CFP-1104366
claimed-at: 2026-12-22T08:07:51Z
outcome-what: "Accept im Cockpit in eine Lane, die ein Agent bearbeitet, uebergibt das Ticket ueber handOver() an den alten oder genau einen neuen Worker - derselbe Weg wie Give back, aus givingBack() herausgeloest. Toast, Notiz und Teamlead-Zeile nennen, wer weiterarbeitet. Ein Tab ohne laufenden Claude zaehlt nicht mehr als Worker; ein gescheitertes spawn.sh mit offenem Tab wird gemeldet."
outcome-why: "Der Worker blieb nach einem Accept in einer Zwischen-Lane im Leerlauf, weil accepting() nur die eigene Session und das Ticket informierte."
outcome-resolves: "Nach Accept in einer Zwischen-Lane arbeitet ein Worker weiter, ohne dass jemand ihm schreibt. Geprueft: Gleichzeitigkeit, Fehlerwege, lange Fehlertexte, kein Text in Dialog oder Shell."
review-summary: "none"
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: "nothing to remove: handOver() is shared by Give back and Accept, whom/workerIs by both lines; left toWorker() apart (by design never starts a worker, PYR4JK) and handOver's board guard (needed to narrow the module variable)"
test-verdict: "pass: go build/vet RC=0, go test -race ./... in 3 shards RC=0, cockpit 625 pass; DoD 1-8 in the tree; 5 mutations of the wake path all turn tests red; DoD 9 left for the person"
hunt-verdict: "fail: a worker tab whose claude has ended counts as alive - Accept types into the shell and nobody works the ticket (bughunt at 970d74488)"
---

# Accept in einer Zwischen-Lane weckt den Worker des Tickets, statt ihn im Leerlauf stehen zu lassen

## Definition of Done

- [x] Accept in eine Lane, die ein Agent bearbeitet und die nicht terminal ist, schreibt dem lebenden Worker des Tickets, dass angenommen wurde und in welcher Lane es weitergeht; Test (Entscheidung Alex 22.12.2026)
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > the worker that carried it is told ...; a worker at work gets the line too; hooks/register.tsx accepting()
- [x] Lebt kein Worker mehr oder waehlt chooseWorker einen neuen, startet Accept genau einen neuen ueber denselben Weg wie Give back; Test (Entscheidung Alex 22.12.2026)
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > no worker tab open / a tab whose worker is too cold: exactly one new worker; hooks/register.tsx handOver(), von givingBack() und accepting() benutzt
- [x] Wartet der Worker an einem Freigabe-Dialog oder ist die Tab-Liste nicht lesbar, wird nichts getippt und kein zweiter Worker gestartet, und die Person sieht warum; Test
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > a tab at an approval dialog; a pane at a dialog under an idle tab; an unreadable tab list; a dialog that opens before the Enter
- [x] Accept nach done und Accept in eine Lane, in der eine Person antwortet, wecken und starten keinen Worker; Test
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > accepted into done; accepted into a lane a person answers in; only a lane an agent works wakes one; hooks/board.ts acceptWakes
- [x] Die Zeile an die Teamlead-Session und die Notiz auf dem Ticket nennen, wer weiterarbeitet, damit kein zweiter Worker gestartet wird; Test
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > the worker that carried it is told ... (note + submitted), a tab whose worker is too cold, an unreadable tab list (Zeile nie gekuerzt)
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/AZ549X.md
- [x] Kein Herdr, kein spawn.sh oder kein eindeutiger Branch: die Annahme gilt, kein Worker startet, Toast, Notiz und Teamlead-Zeile sagen warum; Test
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > no Herdr; no spawn.sh; a spawn.sh that fails; several branches that could be its own
- [x] Ein zweiter Druck auf ein schon verschobenes Ticket und ein Accept, das unterwegs in einer Freigabe-Lane stehen bleibt, wecken und starten keinen Worker; Test
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > a ticket somebody else moved first; a chain of approvals that stops partway wakes nobody
- [ ] seen by a person: im Cockpit unter Herdr ein Ticket aus einer Freigabe-Lane mitten im Board annehmen (z. B. script-approval -> voice, offener Worker-Tab) - der Worker bekommt die Zeile und arbeitet weiter
- [x] Ein Worker-Tab, in dem kein Claude mehr laeuft, zaehlt nicht als lebender Worker: nichts wird in die Shell getippt, genau ein neuer startet; Test
  proof: tests/board.test.ts "Accept in the middle of the board hands the ticket to a worker" > the tab / the pane alone says no claude runs in it any more; hooks/sessions.ts claudeIn(), hooks/register.tsx paneState()

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] handOver() aus givingBack() herausloesen: Tab-Liste, Dialog, chooseWorker, tippen oder spawnen; Give back verhaelt sich unveraendert (bestehende Tests gruen)
- [x] Waiting.acceptWakes in snapshotOf: Ziel-Lane agentic, nicht terminal, keine Personen-Lane
- [x] accepting() ruft handOver() nach dem Move; Toast, Notiz und Teamlead-Zeile nennen den Worker; share und onMoved durchreichen
- [x] Tests fuer jeden DoD-Punkt in tests/board.test.ts
- [x] Release-Note, README und Teamlead-Skill nachziehen

## Progress
- **2026-12-22 08:07 · Sascha** — parent session: uds:/run/user/1000/cc-socks/1003991.sock
- **2026-12-22 08:09 · Sascha** — Entscheidungen im Plan: (1) Geweckt wird nur bei einer agentic Ziel-Lane. Durchgangs-Lanes ohne Agent (todo, backlog) starten nichts - dort entscheidet der Teamlead, was laeuft. (2) Eine fresh-Lane (human -> review) weckt den Worker ebenfalls: er uebergibt die Lane selbst an einen neuen Agenten. (3) Eine Notiz statt zwei: die accepted-Notiz nennt den Worker gleich mit. (4) toWorker() (PYR4JK) passt nicht: es startet nie einen neuen Worker und fragt chooseWorker nicht.
- **2026-12-22 08:19 · Sascha** — Die Cockpit-Tests brauchen in einem Lauf ~65 s; aufgeteilt nach describe-Bloecken in 5 Kopien ~20 s, gleiche Summe. Falle: endet ein Test, bevor nach dem Druck alles fertig ist, meldet der Lauf 'the file ran to its end' (unbehandelte Rejection) statt des Tests - w.clock.settle() ans Ende. shipped-history.sh --write sortiert das ganze Manifest um; darum nur die eigenen 5 Zeilen angehaengt.
- **2026-12-22 08:19 · Sascha** — critique: hooks/register.tsx accept()/accepting()/acceptWith() still return whether the ticket moved, and since onMoved nobody reads it: two signals for one fact - return void, onMoved is the one signal. Stehen gelassen: toWorker() neben handOver() - es startet absichtlich nie einen Worker (PYR4JK).
- **2026-12-22 08:22 · Sascha** — waiting: bug hunt (subagent) und go test ./... -race, seit 09:22
- **2026-12-22 08:27 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1962 (handOver, called from accepting :785) with typeInto :2030 - class: an open worker tab counts as a living worker although no claude runs in it: handOver takes any tab labelled <ID>/worker as alive, and typeInto refuses only agent_status 'blocked'; toWorker :2005 has the same pattern. Example: the worker's claude was ended in the last hour (its session record survives session.end, cache still 'warm'), the tab with its shell stays, Herdr reports agent '-' and agent_status '-': Accept types the line and Enter into the shell, starts no worker, and ticket note, toast and teamlead line all say 'the worker that carried it goes on' - so nobody works the ticket and the teamlead starts none. spawn.sh already checks agent = claude before it types. Marked change because Accept is a new caller; Give back has had the same fault since before this ticket. ran: scratch test with agent_status '-' (send-text 1, Enter 1, spawns 0); live herdr tab list shows open <ID>/worker tabs with '-'
- **2026-12-22 08:27 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2108 (spawnWorker, reached from accepting :785) with run :212 - class: a call that hit its timeout is reported as one that never ran; also jaira() :640, where a move over 30 s reads 'jaira did not run'. Example: spawn.sh needs over 120 s (worktree made again, a slow .jaira/worktree-setup): the note says 'spawn.sh did not run', toast and teamlead line say no worker started, although it ran up to there and may have left a half set up worktree or an open tab. openChat :1260 looks at the tab list after a failed spawn.sh, spawnWorker does not. Marked change because Accept is a new caller; the code is older (05a8d99fc) and Give back has it too. ran: scratch test in which spawn.sh throws a timeout; what the engine does with the running spawn.sh at the timeout was not checked
- **2026-12-22 08:27 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/tests/board.test.ts:189 and the new Accept tests from :6921 - class: the tests rest on input jaira never prints: next_lane 'review' for a ticket in a requires_question lane. lane.Next (core/lane/next.go:37) answers none there, so acceptTo is null and Accept out of human moves and wakes nothing. Example: human -> review, the case most of the new tests use, cannot happen; on the shipped board no Accept reaches the new hand-over at all, only a board with a human_exit lane in the middle does (the approval-chain test covers that one). The fixture is older than this ticket, the new tests built on it are not. ran: jaira list --json (all 3 tickets in human have next_lane ''); scratch test with next_lane '' (0 moves, 0 lines typed)
- **2026-12-22 08:27 · Sascha** — bughunt: pre-existing: core/mod/builtin/jaira-cockpit/hooks/board.ts:196 - class: past an approval lane the walk takes the plain neighbour in the lane order, not the ticket's next lane as lane.OnPath works it out: a question-only lane, a parking lane or an option lane the ticket leaves unticked is taken as the target. Example: draft-approval, voice-approval, human, voice: Accept aims at human, which the gate refuses without a question (core/gate/gate.go:346), so the ticket cannot be accepted from the cockpit. blame: 8d7b271fe (before the ticket); ran: scratch test of snapshotOf (acceptTo 'human'), the gate's refusal read
- **2026-12-22 08:27 · Sascha** — bughunt: pre-existing: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1654 - class: closeAcceptance closes whatever Acceptance pane is open, not the one of the ticket that moved. Example: Execute on ticket A, open the Acceptance of ticket B while A's move still runs: A's move closes B's pane and drops its marks and typed text. blame: f0424c458 (before the ticket), and Accept closed the pane the same way then; ran: scratch test with a held move (B opened, then cockpit-acceptance closed)
- **2026-12-22 08:27 · Sascha** — hunt report: 5 findings, 3 change (1 blocker), 2 pre-existing, all as notes on AZ549X | read whole: hooks/board.ts, sessions.ts, texts.ts, register.tsx from line 170 on (before it only the outline of imports and atoms); read as a diff or in parts: README.md, jaira-teamlead/SKILL.md, shipped.sha256 (current hashes present), .jaira/lanes/in-progress.md, board.test.ts (test world and the new Accept block), spawn.sh; not read: the cockpit's other hooks (threads, overview, digest, cache, filter, metrics) | not checked: a real press under Herdr, and whether the engine kills spawn.sh at its timeout. The hunter saw the ticket's text once: jaira show ran before the skill's rule against it was read
- **2026-12-22 08:27 · Sascha** — bughunt: done at 970d74488 - 5 findings (3 change, 2 pre-existing) in 10 files, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md README.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/sessions.ts core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/AZ549X.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256
- **2026-12-22 08:30 · Sascha** — Bughunt 970d74488 abgearbeitet: (1) Tab ohne Claude: claudeIn() am Tab ('-' von herdr-hc.sh), paneState() am Pane (agent != claude); gilt fuer Give back, Accept, Antwort und das workers-Tool. (2) spawn.sh scheitert oder laeuft in den Timeout: Tab-Liste wird danach gelesen, die Teamlead-Zeile nennt den offenen Tab. (3) Tests laufen jetzt auf einem Board mit Freigabe-Lane; auf dem ausgelieferten Board nennt jaira nach human keine next_lane, dort greift das Wecken also nie - es ist fuer Boards mit einer human_exit-Lane in der Mitte (der Fall aus dem Kontext). Offen als Note fuer die Person: board.ts-Lauf an Freigaben vorbei in eine Frage-Lane, closeAcceptance schliesst das Pane eines anderen Tickets, jaira() meldet Timeout als 'did not run' - alle drei aelter als dieses Ticket.
