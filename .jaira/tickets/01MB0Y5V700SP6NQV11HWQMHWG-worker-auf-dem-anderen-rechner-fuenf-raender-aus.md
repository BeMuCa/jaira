---
id: 01MB0Y5V700SP6NQV11HWQMHWG
title: "Worker auf dem anderen Rechner: fuenf Raender aus dem Review von XX4FK3"
status: critique
ready: true
creator: Sascha
goal: "Beim Fortsetzen, Stoppen und Uebernehmen zwischen zwei Rechnern geht keine Arbeit verloren und nichts bleibt still liegen."
context: |-
  XX4FK3 ist fertig, das Review liess fuenf Raender offen:
  1. 'worker stop --on' gleich nach answer, start oder continue wird als 'for an earlier worker' abgelehnt, der Worker laeuft weiter (core/remote/listener.go:408).
  2. Ein Start ohne freien Platz laesst worker-on auf diesem Rechner stehen; ein Start woanders wird bis --here abgelehnt (startWorker in internal/cli/workers.go).
  3. 'Go on here' auf der Seite prueft beim Druck nicht noch einmal: ein inzwischen zurueckgekehrter Rechner verliert, was er nicht gepusht hat (decide.ts isLeftSilent).
  4. Ein Continue nennt nicht den Stand des Branches; einer, der auf Platz wartet, startet auf dem, was inzwischen gepusht wurde (listener.go:643).
  5. notedParent nimmt die Adresse aus jeder Notiz 'parent session:' und prueft nicht, ob es eine Sitzung dieser Person ist (workers_continue.go:669).
definition-of-done: "Punkt 3 zuerst: beim Druck wird der Stand des anderen Rechners neu gefragt; Test"
tags:
  - concurrency
  - cli
blocked-by: []
related: []
follows: 01MAZ2J7TRA4AGGNSK3VXX4FK3
commits: []
created-at: 2026-12-29T13:00:04Z
updated-at: 2026-12-29T21:44:58Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-2002836
claimed-at: 2026-12-29T21:13:13Z
executed-by: sonnet-5-6 medium
outcome-what: "Go on here asks the other computer again; a stop right after a start reaches that worker; a start without room claims nothing; a continue names the branch commit; a parent address counts only from one's own note; startAnew names --force where needed"
outcome-why: "XX4FK3's review left these edges where work was lost or left lying between two computers"
outcome-resolves: the five edges of the ticket context and the two points about continue --here
review-summary: "core/remote/listener.go job.Looked is not needed: branchStand ignores an empty earlier tip, so 'if Tip == \"\"' does the same; internal/cli/workers_continue.go 'who == s.Actor ||' repeats what identity.Matcher already matches - use the Matcher alone"
---

# Worker auf dem anderen Rechner: fuenf Raender aus dem Review von XX4FK3

## Definition of Done

- [x] Punkt 3 zuerst: beim Druck wird der Stand des anderen Rechners neu gefragt; Test
  proof: register.tsx goOnHere asks again before --here; test 'Go on here asks the other computer again and takes nothing from one that answers'
- [x] Ein Stop gleich nach einem Start trifft den neuen Worker; Test
  proof: listener.go replaced; TestAStopRightAfterAStartIsForThatWorker
- [x] Ohne freien Platz bleibt kein worker-on stehen; Test
  proof: workers.go startWorker checks spawn.sh before claiming; TestAStartWithoutRoomClaimsNothing
- [x] Ein Continue nennt den Commit und sagt, wenn der Branch weiter ist; Test
  proof: listener.go branchStand; TestAContinueNamesTheCommit
- [x] Eine Adresse gilt nur, wenn sie zu einer Sitzung derselben Person gehoert; Test
  proof: workers_continue.go notedParent, board.ts noteOf by; TestNotedParent (another author's note ignored)
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/WQMHWG.md
- [x] 'continue --here' prueft alles, was hier ablehnen kann, bevor es den Worker auf dem anderen Rechner stoppt; Test
  proof: workers_continue.go mayContinue before claim (XX4FK3); TestARefusedTakeOverStopsNobodyAndNamesCommandsThatWork, TestARefusedContinueClaimsNothing
- [x] Wird 'continue --here' abgelehnt, nennt die Meldung nur Befehle, die in dieser Lage auch gehen; Test
  proof: startAnew names --force where the ticket names another computer; TestARefusedTakeOverStopsNobodyAndNamesCommandsThatWork

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 13:40 · Sascha** — Aus XX4FK3 dazu: ein Worker mit --no-worktree wird von einem anderen Rechner oder Klon aus weder beendet noch angesprochen; jaira sagt es nur. Ob das besser gehen soll, entscheidet dieses Ticket.
- **2026-12-29 13:45 · Sascha** — from XX4FK3, about --no-worktree: a take-over with --here leaves a worker in a shared folder running beside the new one and only says so; and once such a worker has ended, 'jaira worker continue' tries its folder's branch, which git refuses because the main checkout holds it - it is said, nobody is started
- **2026-12-29 14:00 · Sascha** — from XX4FK3, first of the --no-worktree points: the cockpit itself starts a worker with --no-worktree in the worktree of the ticket's branch when that has another name (register.tsx workPlace, for example repo-fix-login). spawn.sh judges by the folder name and writes shared=1, so after a give-back such a worker does not go on either; jaira says so. Before 575eaab85 it did go on. The branch checked out there, or a flag from the cockpit, would tell the two apart
- **2026-12-29 14:00 · Sascha** — from XX4FK3: 'worker continue --here' claims the ticket and sends the stop before the shared-folder refusal or a failed prepare, so the other computer's worker can be stopped and none starts here (workers_continue.go continueWorker, then continueHere)
- **2026-12-29 14:26 · Sascha** — Der Punkt vom 14:00 (Worker des Cockpits in einem Worktree mit anderem Namen) wird doch in XX4FK3 behoben: shared gilt nur fuer den Haupt-Checkout. Die uebrigen Punkte bleiben hier.
- **2026-12-29 14:32 · Sascha** — the point of 14:00 about the cockpit's workers in a worktree of another name is done in XX4FK3: shared=1 only in the main checkout, and a new worker starts in the worktree that has the ticket's branch. Left here: a worker of ticket B started with --no-worktree in ticket A's worktree
- **2026-12-29 15:42 · Sascha** — from XX4FK3, left there as a refusal: 'worker continue' does not go on where the last worker ran in the main checkout, or where its worktree is gone and there is no feat/<id>. And one guess stays: the worktree is gone, the work was on another branch, but a feat/<id> exists too - that one is taken. The record would have to name the branch
- **2026-12-29 17:15 · Sascha** — Aus dem Review von XX4FK3: der Eintrag des Workers nennt seinen Branch nicht (spawn.sh: branch= dazuschreiben); fehlt der Worktree, startet der neue sonst auf feat/<id>, obwohl der letzte woanders gearbeitet haben kann.
- **2026-12-29 17:36 · Sascha** — done in XX4FK3: 'continue --here' asks every refusal before it claims and stops (mayContinue), with a test; and a worktree that is gone is always refused, no feat/<id> is guessed any more
- **2026-12-29 19:58 · Sascha** — Aus dem letzten Review von XX4FK3 dazu: ein einfacher Start von einem anderen Rechner schreibt nicht auf, dass das Ticket vorher woanders lief (remoteHost.Claim, workers_remote.go): scheitert er, zaehlt beim naechsten continue wieder ein aelterer Worker hier als letzter. Loesung: ranElsewhere vor jedem Claim fragen.
- **2026-12-29 21:12 · Sascha** — Teamlead 2026-12-29: branched from master with XX4FK3. Order of worth: items about lost work first (Go on here asks again, --here checks everything before it stops the other one, the branch in the record), then the messages. Leave out what needs a new rule and say so in a note. Subagents (hunter, reviewer) on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes without another round. While building only the touched tests, through 'heavy'; CI runs the whole suite.
- **2026-12-29 21:13 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 21:15 · Sascha** — decisions (worker, no open question for a person): (1) Go on here asks the other computer again with a plain 'worker continue' and takes over only when it stays silent. (2) a Stop sent by the same computer after the command that made our claim is for that worker. (3) a local start checks room (spawn.sh --check) before it claims. (4) the listener's reply to a Continue names the branch commit and says when it moved. (5) a noted parent address counts only from a note written under my own name. Left out, needs new rules: branch= in the worker record, every --no-worktree point, ranElsewhere before every claim. Items 7 and 8 were mostly done in XX4FK3: one case left, startAnew names 'worker start' which is refused while the ticket names another computer.
- **2026-12-29 21:22 · Sascha** — waiting: Go tests, web build and cockpit tests in the jaira queue (other tickets run ahead) since 21:22
- **2026-12-29 21:44 · Sascha** — in-progress done: go test core/remote all, internal/cli worker tests; web build/check/test 202 ok; cockpit: 61 filtered tests ok, the whole board.test.ts runs longer than the 600s limit on this loaded machine - runs in CI. The web 'Go on here' can now wait up to 100s for the other computer before it takes over.
- **2026-12-29 21:44 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-29 21:44 · Sascha** — critique: drop job.Looked (listener.go), use coreidentity.Matcher(g.dir) alone (workers_continue.go). Let stand: spawn.sh --check runs once more on every local start (same path continue already takes, leaves no place file, on_exit removes it); on a full machine a ticket worked elsewhere now says 'no room' before 'worked elsewhere'; the cockpit keeps any author while jaira whoami says nothing, as its other lists do.
