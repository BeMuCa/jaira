---
id: 01MB0MTG1DTBSCZPND8RQ912MG
title: "Zwei Arbeitsbaeume: ein ueberholter Ticketstand geht hinaus, eine gesendete Schreibung heisst verloren"
status: testing
ready: true
creator: Sascha
goal: "Schreiben mehrere Arbeitsbaeume dasselbe Ticket, steht am Ende der neueste Stand auf dem Remote, und jaira meldet jede Schreibung richtig."
context: |-
  Zwei Fehler aus dem Review von 3VFJ3F, beide schon vorher da:
  1. Falscher Inhalt: core/gitref/local.go tidyLocal nimmt eine Kette weg, deren letzter Text dem Remote gleicht. Der Eintrag eines anderen Arbeitsbaums fuer eine fruehere Schreibung dieser Kette geht danach einzeln hinaus und setzt den ueberholten Text auf den Remote (sendLocal, core/refsync/local.go:253).
  2. Falsche Meldung: core/refsync/local.go ab Zeile 298 nennt bei einer umstrittenen Kette den gerade gesendeten Eintrag verloren, ohne zu fragen, ob der Remote ihn schon hat. Verloren geht nichts.
definition-of-done: "Ein Eintrag fuer einen Stand, den die Kette schon ueberholt hat, setzt das Remote nie zurueck; Test mit zwei Arbeitsbaeumen, der ohne die Aenderung scheitert"
tags:
  - refs
  - concurrency
blocked-by: []
related: []
follows: 01MAZMR5F57KVD1AFY523VFJ3F
commits: []
created-at: 2026-12-29T10:16:35Z
updated-at: 2026-12-29T20:09:29Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-3075776
claimed-at: 2026-12-29T18:58:57Z
outcome-what: "tidyLocal keeps a chain until the remote's history has every write of it (Took); sendLocal calls a write sent when a failed push left it in the remote's history; a chain that ends on its own base counts as contested; a queued delete marked contested no longer takes a kept chain along."
outcome-why: "A chain was dropped when only its last text matched the remote, so another tree's overtaken entry went out alone over it; and a write the remote had was told as lost with the chain on top of it."
outcome-resolves: "1: 8 cases of two trees, order, older build, text taken back. 2: contested chain in both orders, and a server refusal. 3: note file. Checked: two trees at once (existing writers test), failed push and refused server, byte-identical texts; no permissions touched."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "none; left: a delete that waits in one tree and an overtaken write in another are told as lost or sent depending on who sends first (was so before, nothing goes over the remote)"
test-verdict: "pass: core/refsync all 209 tests in 4 shards RC=0, gitref, snapshot, outbox, wintrap, role RC=0, vet RC=0, -race over the concurrency tests RC=0; internal/cli ref/lost/worktree tests RC=0; DoD 1-3 verified in the tree; built binary with two worktrees: newest stands, server refusal told and queued, 6 of 6 parallel notes arrive; whole suite: not run yet"
---

# Zwei Arbeitsbaeume: ein ueberholter Ticketstand geht hinaus, eine gesendete Schreibung heisst verloren

## Definition of Done

- [x] Ein Eintrag fuer einen Stand, den die Kette schon ueberholt hat, setzt das Remote nie zurueck; Test mit zwei Arbeitsbaeumen, der ohne die Aenderung scheitert
  proof: TestAnOvertakenWriteOfAnotherTreeNeverSetsTheRemoteBack (core/refsync/local_test.go); core/gitref/local.go tidyLocal
- [x] Hat das Remote die Schreibung schon, heisst sie gesendet, gleich welcher Arbeitsbaum zuerst sendet; Test
  proof: TestAWriteTheRemoteHasIsSentWhenTheChainOnTopOfItLoses, TestAWriteTheRemoteHasIsSentWhenTheServerRefusesTheNextOne (core/refsync/local_test.go); core/refsync/local.go sendLocal
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/Q912MG.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 18:58 · Sascha** — Teamlead 2026-12-29: branched from feat/df2and (accepted, pull request 416). First write the two failing tests, then the smallest change; the question 'does the history of the remote hold this write' from 3VFJ3F is there to be reused, no second rule beside it. Never lose a ticket's text: in doubt keep and say so. While building only the touched tests, whole packages once before the review, all through 'heavy --as suite'.
- **2026-12-29 18:59 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 19:04 · Sascha** — Both tests failed first as described (remote set back to 'overtaken'; 2 told as lost instead of 1). Fix 1: tidyLocal asks Took (from 3VFJ3F) instead of comparing the last text; a chain whose text an older jaira already sent as its own commit is now merged and sent rather than dropped. Fix 2: sendLocal asks heldAs of the remote's history after ANY failed push, not only a contested one: a server refusal of the writes on top would mislabel it just the same.
- **2026-12-29 19:04 · Sascha** — waiting: go test core/refsync core/gitref core/outbox (heavy, own background run) since 19:04
- **2026-12-29 19:04 · Sascha** — First test run never started: heavy knows no --as (exit 127); call it as 'heavy <command>'. waiting: go test core/refsync gitref outbox snapshot since 19:04
- **2026-12-29 19:06 · Sascha** — Teamlead 2026-12-29: the parent branch feat/df2and gets one more fix commit (red CI, role scripts); merge upstream/master once 416 is merged, not before the review.
- **2026-12-29 19:17 · Sascha** — Keeping the chain in tidyLocal made mergeLocal see chains that end on their own base: a 3-way merge then takes the other side silently, which TestALostWriteWhoseTextTheRefHadBeforeIsTold forbids. mergeLocal now calls that contested, as before. core/refsync needs -timeout 30m on this machine (lock-wait tests take ~30 s each by design; the 10 min default ran out). waiting: that run since 19:17
- **2026-12-29 19:29 · Sascha** — decision (worker 2026-12-29): the expectation in TestAWriteTheTreeHasMovedOnFromIsNotSentOverTheNewerOne changed for writes, from 'rejected, text kept in a file' to 'sent, text in the history of the remote'. An older jaira had sent the newer text as its own commit; the chain is now merged in instead of dropped. Not chosen: go on dropping such a chain; then the overtaken entry can still go over the newer text when its tree had been in that text before (HeldBefore in send.go), against item 1. waiting: tests since 19:29
- **2026-12-29 19:37 · Sascha** — A chain that tidyLocal keeps is now met by an older jaira's queued delete; sendLocal deleted it with the ticket although the entry was marked Contested (send() asks that, sendLocal did not). It asks now. waiting: whole core/refsync + refs tests in internal since 19:37
- **2026-12-29 19:56 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 19:56 · Sascha** — critique: read whole diff, no finding. Let stand: the contested rule for chains ending on their base sits in mergeLocal, not in mergeApart, because the reason is reporting, not merging.
- **2026-12-29 19:56 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 19:57 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 19:57 · Sascha** — testing: built binary, one clone with two worktrees: offline 'overtaken' in w, then 'newest' in a; fetch from w first, remote has newest. Server refusal: told, stays queued, arrives after. 3+3 notes in parallel from both trees: all 6 on the remote. waiting: bug hunter (subagent) and test shards since 19:57
- **2026-12-29 20:09 · Sascha** — waiting: bug hunter (subagent) since 20:09; tests are green
