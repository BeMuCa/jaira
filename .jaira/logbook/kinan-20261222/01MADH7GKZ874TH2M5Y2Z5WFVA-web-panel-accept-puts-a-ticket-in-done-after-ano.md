---
id: 01MADH7GKZ874TH2M5Y2Z5WFVA
title: "Web panel: Accept puts a ticket in done after another session sent it back"
status: done
ready: true
creator: Kinan
assignee: Kinan
goal: "Accept in the web panel is refused, and names the ticket's lane, when the ticket is no longer in the lane the panel shows."
context: |-
  Accept in the web panel can put unfinished work in done.
  It happens when another session has moved the ticket back and the panel still shows signoff.
  Reproduced against a build of 691b2fbe: ticket sent from signoff back to in-progress by the CLI, then the request Accept sends, {"to":"done"}. Answer 200, ticket in done, no refusal.
  The same request with "from":"signoff" is answered 409 'it is in in-progress now, not signoff; nothing was written'.
  Cause: core/web/ui/src/features/edit-ticket/ui/Actions.svelte, the Accept button posts '/move' with only to. The server field from exists since 8BKBNK; Accept was built in 7VBM68, before the two were merged.
  Fix: send from as well: { to: p.accept_to, from: ticket.status }. Keep the value from the click; do not read it again when the write runs.
  The panel shows a refusal beside the button already. No server change is needed.
  The window is short, as the panel follows the disk live; it is longer while updates are offline or a save of the same ticket is still waiting.
definition-of-done: "Accept sends from, the lane the panel shows at the click"
tags:
  - web
blocked-by: []
related:
  - 01MADG3KC9HPF2BEVQ0H82PDE7
follows: 01MA7AB4MYB8N2TQ1GMJ8BKBNK
commits:
  - afaca54344bbb42378d52886cb6ca05caa1cd82d
  - dfe0253fb5268c79ff39a9e0b83282596b753166
  - a9900cf3d1569787e2100747b2be9c6e7cb1d6db
created-at: 2026-12-22T00:08:13Z
updated-at: 2026-12-22T07:22:25Z
updated-by: Kinan
claimed-by: DZQ75T-1915458
claimed-at: 2026-12-22T02:56:26Z
outcome-what: "The web panel's Accept sends from, the lane the panel showed at the click; two browser tests, dist rebuilt, release note"
outcome-why: "Accept posted only to, so a ticket another session had sent back was still put in done"
outcome-resolves: Accept on a ticket that left the shown lane is answered 409 beside the button and the ticket stays; in signoff it still moves to done
review-summary: "Read at dfe0253f, together with 82PDE7. The Accept button in the web panel now sends the lane the panel showed at the moment of the click, beside the lane it wants to move to. The server already knew that field: it compares it with the ticket before the gate and again inside the write, and answers 409 without writing when they differ. So a ticket another session has sent back stays where it is, and the refusal with its real lane shows beside the button. No Go code changed. Two browser tests cover the refused and the normal Accept; the built page and a release note are included. The merge dfe0253f brings WTHAEG in without a conflict and touches nothing under core/web."
review-gaps: "note: limit: only Accept names the lane it showed, as the ticket asks; Archive and Reject in the same panel still act on the ticket whatever lane it has moved to meanwhile (core/web/ui/src/features/edit-ticket/ui/Actions.svelte)"
test-verdict: "pass: go vet clean, go test -race ./... rc 0 (42 packages ok, 5 without tests), npm test 429/429, e2e 53/53 chromium and 53/53 firefox, fresh dist build identical to the committed one. DoD 1-4 verified: Actions.svelte sends from=ticket.status; e2e 'sent back ... refused beside the button' and 'still in signoff moves to done' green; release note present. 6 parallel CLI-move vs Accept runs per browser: never done over a CLI move."
hunt-verdict: "pass: bughunt done at 6d2fb769, 0 change, 1 pre-existing (noted on 82PDE7, filed as MKQ650)"
review-verdict: "accept: all four criteria are met at dfe0253f; the lane is taken at the click and checked again inside the write; no defects found in this change"
review-round: 1
review-check: "1. In a terminal, in /home/rukawa/orca/workspaces/jaira/z5wfva (head dfe0253f), build the program:\n   mkdir -p /tmp/jaira-try/repo && docker run --rm -u $(id -u):$(id -g) -e HOME=/tmp -e GOCACHE=/c/build -e GOMODCACHE=/c/mod -e CGO_ENABLED=0 -v ~/.cache/jaira-go:/c -v $PWD:/src:ro -v /tmp/jaira-try:/out -w /src golang:1.27 go build -buildvcs=false -o /out/jaira ./cmd/jaira\n2. Make a throwaway board with three tickets in signoff:\n   export JAIRA_HOME=/tmp/jaira-try/home PATH=/tmp/jaira-try:$PATH; cd /tmp/jaira-try/repo; git init -q; git config user.name me; git config user.email me@example.invalid; git commit -q --allow-empty -m init; jaira init\n   for n in one two three; do id=$(jaira create \"try $n\" --goal g --context c --dod d --assignee me --json | jq -r .id); jaira move $id --to in-progress; jaira dod $id 1 --done --proof x; git commit -q --allow-empty -m \"feat(${id: -6}): x\"; jaira move $id --to signoff --what w --why y --resolves r; echo \"try $n = ${id: -6}\"; done\n   You see three lines like \"try one = 6MYE81\". Those are the ids used below.\n3. Start the page: jaira web --port 4599 &   and open http://127.0.0.1:4599/ . You see the three tickets in signoff.\n4. Click 'try one' so its panel is open on the right, with an Accept button. Leave it open.\n5. Freeze the page's server so the panel cannot follow: pkill -STOP -f 'jaira web --port 4599'\n6. Send the ticket back, as another session would: jaira move <id of try one> --to in-progress\n7. In the browser the panel still shows signoff. Press Accept.\n8. Wake the server: pkill -CONT -f 'jaira web --port 4599'\n9. Beside the button you see 'the ticket was moved meanwhile: it is in in-progress now, not signoff; nothing was written'. The ticket sits in in-progress, not in done.\n10. Click 'try two' and press Accept. It moves to done with no message.\n11. Stop the page: pkill -f 'jaira web --port 4599'"
review-verdict-gaps: "note: limit: only Accept names the lane it showed, as the ticket asks; Archive and Reject in the same panel still act on the ticket whatever lane it has moved to meanwhile (core/web/ui/src/features/edit-ticket/ui/Actions.svelte)"
---

# Web panel: Accept puts a ticket in done after another session sent it back

## Definition of Done

- [x] Accept sends from, the lane the panel shows at the click
  proof: core/web/ui/src/features/edit-ticket/ui/Actions.svelte: Accept posts {to, from: ticket.status}, the body built at the click
- [x] A browser test: the panel shows signoff, the CLI moves the ticket to in-progress before the request arrives, Accept is refused beside the button and the ticket stays in in-progress
  proof: core/web/ui/e2e/move.e2e.ts 'Accept after another session sent the ticket back is refused beside the button', green in chromium and firefox
- [x] Accept on a ticket still in signoff moves it to done as before
  proof: core/web/ui/e2e/move.e2e.ts 'Accept in the panel moves a ticket still in signoff to done', green in chromium and firefox
- [x] dist is rebuilt and a release note line is added
  proof: core/web/ui/dist rebuilt with npm run build; core/release/notes/Z5WFVA.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 02:56 · Kinan** — parent session: Orca terminal term_e8a5dee8-1982-4ab6-8927-6afdda1e8b50 (orca orchestration send --to). Worked together with the other of Z5WFVA/82PDE7 on branch feat/z5wfva, umbrella feat/web-board.
- **2026-12-22 02:56 · Kinan** — blocked-by 8BKBNK cleared by the dispatcher: 8BKBNK is merged into feat/web-board (49121a10) and only waits in signoff for Kinan; its server field 'from' is in this branch.
- **2026-12-22 03:08 · Kinan** — critique, first pass, whole diff of afaca543 read together with 758444e5: no findings. The request body is built at the click, so from is the lane shown then and is not read again when the queued write runs. It uses the server's existing from check (core/move/move.go:82) and the existing refusal line beside the button. A fresh build at 758444e5 is identical to the committed dist. Optimize was not carried out in this pass although the diff is under 50 lines: the dispatcher asked for critique only.
- **2026-12-22 03:12 · Kinan** — optimize: read together with 758444e5, nothing to cut in the product change: it is one field in the request body, checked by the server's existing from. The locator its tests share with 82PDE7's was folded in 82PDE7's commit.
- **2026-12-22 03:13 · Kinan** — Teamlead: umbrella origin/feat/web-board moved to 128b7c75 (WTHAEG). After testing and before the review: merge it in, rebuild dist, rerun go vet, go test -race ./..., npm test, both browser suites on the merged head and push; the review names that head. No new hunt unless a conflict outside dist.
- **2026-12-22 03:15 · Kinan** — hunt report: one combined hunt of Z5WFVA and 82PDE7: 1 finding, 0 change, 1 pre-existing (noted on 82PDE7) | read whole: core/web/ui/src/features/edit-ticket (components, model, api), TicketPanel.svelte, internal/cli/web_write.go, web_move.go, web_panel.go, core/web/write.go, written.go, core/move/move.go, core/edit/file.go, and the Archive/Reject/Logbook/Delete/Restore parts of core/ticket/store.go; diff only: e2e/move.e2e.ts | not done: no test suite or e2e run (another agent runs them), dist bundle not rebuilt or compared, drafts.test.ts not read as a whole; the hunter saw the ticket text and notes at the start, so this was not a fully blind read
- **2026-12-22 03:15 · Kinan** — bughunt: done at 6d2fb769 - 1 findings (0 change, 1 pre-existing) across both tickets, first hunt; concurrency, error paths, input, permissions checked; files: core/release/notes/Z5WFVA.md core/web/ui/dist/assets/index-ChqH7gzc.js core/web/ui/dist/index.html core/web/ui/e2e/move.e2e.ts core/web/ui/src/features/edit-ticket/ui/Actions.svelte
- **2026-12-22 03:19 · Kinan** — testing: ran at 6d2fb769. Parallel 'jaira move --to in-progress' against the Accept click, 6 delays per browser: CLI first gives the 'moved meanwhile' refusal; CLI after gives in-progress; no run left done over the CLI move. The hunt's one finding is unrelated to this change (MKQ650).
- **2026-12-22 03:26 · Kinan** — Umbrella 128b7c75 (WTHAEG) merged as dfe0253f, no conflicts, dist rebuilt and unchanged. Gates on dfe0253f: go vet clean; go test -race ./... rc 0, 42 packages ok; npm test 429/429; e2e 53/53 Chromium, 53/53 Firefox. Ticket-commit check red on 6e724f62 only. The hunt read 6d2fb769; by the teamlead's word no new hunt, as the merge had no conflict and does not touch core/web.
- **2026-12-22 03:29 · Kinan** — review: done at dfe0253f
- **2026-12-22 03:39 · Kinan** — report: Accept in the web panel sends from, the lane shown at the click; reviewed at dfe0253f, final branch head be470ee6 adds only a unit test for 82PDE7 | signoff, context 146k of 1000k, cache warm 60 min after the last answer | open: Kinan's signoff; Archive and Reject send no lane (limit)
- **2026-12-22 07:22 · Kinan** — accepted by Kinan in the teamlead session on 2026-12-22 ("accept all signoff tickets"); moved to done with --force on that word.
