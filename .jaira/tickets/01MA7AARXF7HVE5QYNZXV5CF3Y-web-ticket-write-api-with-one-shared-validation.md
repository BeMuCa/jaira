---
id: 01MA7AARXF7HVE5QYNZXV5CF3Y
title: Web ticket write API with one shared validation path in core
status: in-progress
ready: true
creator: Kinan
assignee: Kinan
goal: "Every ticket edit the CLI can do is available over HTTP, and CLI, TUI and web all call the same core functions for validation."
context: |-
  Today much of the field and tag validation lives in internal/cli, not in core: set's forbidden fields (status, id, approved) and blocked-by resolution (cli/tickets.go newSetCmd), tag normalize/register (cli/tags.go registerTags/normalizeTags), DoD/plan ticks (cli/checklist.go), notes (cli/resume.go AppendNote), claim (cli/claim.go). The web server must not copy these.
  Move each rule into core (the owning package), make the CLI and TUI call it, then expose it over HTTP in the web adapter internal/cli/web_source.go.
  Write calls go through ticket.Store.Mutate, then ticket.SetReady(doc, gate.Ready(t)) as in internal/tui/edit.go:commitEdit.
  Ref-only tickets are rejected through refsync.Syncer.Reject.

  Part of the web-board epic: one Kanzo-style web board with drag and drop and every TUI feature, replacing the epic-only `jaira web`. Full design, decisions D1-D13 and API list: docs/superpowers/specs/2026-12-19-web-board-design.md (written by ticket HQD6AT; until it is merged read that ticket's context). Kanzo is AGPL-3.0, jaira is MIT: re-create the look from ~/projects/kanzo/docs/img screenshots, copy no Kanzo code or CSS. Add core/release/notes/<this ticket handle>.md for every change a user can notice.
definition-of-done: "POST /api/repos/{repo}/tickets creates a ticket (title, goal, context, dod, tags, assignee, board, lane) through Store.Create; PATCH .../tickets/{id} sets fields (goal, context, assignee, title, tier, question, mode, waiting-on, body) and refuses status, id, approved"
tags:
  - web
blocked-by:
  - 01MA7A9ACFNYZQ75VJNHHQD6AT
related: []
commits: []
created-at: 2026-12-19T14:12:13Z
updated-at: 2026-12-19T16:50:02Z
updated-by: Kinan
claimed-by: DZQ75T-85991
claimed-at: 2026-12-19T16:23:27Z
---

# Web ticket write API with one shared validation path in core

## Definition of Done

- [x] POST /api/repos/{repo}/tickets creates a ticket (title, goal, context, dod, tags, assignee, board, lane) through Store.Create; PATCH .../tickets/{id} sets fields (goal, context, assignee, title, tier, question, mode, waiting-on, body) and refuses status, id, approved
  proof: core/web/write.go:writeRoutes (POST tickets, PATCH tickets/{id}); internal/cli/web_write.go:CreateTicket,PatchTicket; TestWebCreatesAndPatchesATicket
- [x] Endpoints exist for: notes (append), DoD/plan/after-done items (add, edit text, set todo/doing/done with proof), tags (add/remove, new names registered with a colour in .jaira/tags), milestones (set/clear), claim/release, reject (with reason), archive, delete (file), restore from logbook/archive, logbook
  proof: core/web/write.go routes notes/dod/tags/milestones/claim/release/reject/archive/restore/logbook/DELETE; TestWebNotesChecklistsAndTags, TestWebPutsATicketIntoMilestones, TestWebClaimsAndReleases, TestWebFilesAndRemovesATicket
- [x] The validation these endpoints use sits in core packages and the CLI commands call the same functions; no rule exists twice (grep proves cli no longer holds its own copy)
  proof: core/edit/*.go holds the rules; internal/cli calls edit.Set/Tag/Create/Checklist/AddItems/Note/Claim/Reject/Archive/Delete/Logbook; grep of internal/cli for approved_by_move, unknown_lane, normalizeTags finds none
- [x] Every write answers with the updated ticket; a stale file (behind its ref) answers 409 like StaleError; the DoD gate and ready computation behave as in the CLI
  proof: core/web/write.go:writes answers Board.Detail + push_error; internal/cli/web_write.go:webErr maps ErrStale/ErrOnRefOnly to 409; TestWebRefusesARefOnlyAndAStaleTicket; ready via edit.refreshReady
- [x] Tests per endpoint including refusals; existing CLI tests still pass unchanged; go test ./... -race green; release note line only if CLI output or exit codes changed
  proof: internal/cli/web_write_test.go (per endpoint with refusals); go test ./... -race green; CLI tests unchanged; release notes core/release/notes/V5CF3Y.md
- [x] every text a write takes (title, goal, context, body, note, dod text and proof, reject why) is refused when it holds what the ticket file cannot hold (NUL, control characters other than tab and newline), by one core check, with one parametrised test over CLI and web
  proof: core/edit/edit.go:CleanText; core/edit/edit_test.go:TestCleanText; internal/cli/web_write_test.go:TestEveryWriteRefusesWhatATicketFileCannotHold (CLI and web)
- [x] a web write and a CLI write to the same ticket at the same moment both land (store lock), test runs under -race
  proof: internal/cli/web_write_test.go:TestAWebWriteAndACLIWriteToOneTicketBothLand (-race, store lock)

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] read every rule the writes use and where it sits today: cli set/create/tag/dod/note/claim/reject/archive/delete/restore/logbook/milestone add-rm, tui edit.go commitEdit and model.go reject/archive/delete; note the table on the ticket
- [x] core/edit package (shape of core/move): Refusal error {Reason, Usage bool, Message}; cli classify maps *edit.Refusal to ExitUsage/ExitValidation with the same reason and message, so CLI output and exit codes stay byte-identical
- [x] edit.ResolveRef / edit.ResolveBlocker (from cli tickets.go) and edit.Writable(s, t) — the unknown-lane read-only refusal copied three times in set, tag and dod; cli callers switch
- [x] edit.CleanText: one check refusing what a ticket file cannot hold (NUL, control chars other than tab and newline; CRLF folded to LF) applied to every text any write takes; parametrised test
- [x] edit.Set(s, people, id, []Assignment, append): forbidden id/status/approved, list fields, link resolve, board landing, mode, stop-after-fix, assignee canonical, review round, keepVerdictGaps, then SetReady; cli set and tui commitEdit both call it
- [x] tags: normalizeTags/registerTags into core/tag (NormalizeAll, Register under the store lock); edit.Tag(id, add, remove) keeps existing lines; cli tag and create call it
- [x] edit.Checklist (state, text, proof per section, Writable, SetReady) and edit.AddItems; cli dod calls them
- [x] edit.Note (empty-text refusal, AppendNote with actor and time); cli note calls it
- [x] ClaimActive/StaleClaim into core/ticket; edit.Claim(id, session, steal, now) and edit.ReleaseClaim(id, session); cli claim calls them; web session id is web:<actor>
- [x] edit.Create(Spec): lane exists, link resolve, tags normalise+register, assignee canonical, template merge, NewBody, Store.Create, SetReady; cli create keeps flag parsing, branch follows, ref-only flush and its output
- [x] edit.Reject (file vs ref via refsync.Syncer.Reject, duplicate-of, StampCommits), edit.Archive (StampCommits), edit.Delete(force; referenced refusal), edit.Restore(id -> its archive/logbook file), edit.Logbook (terminal lane, after-done refusal, StampCommits); cli and tui call them; tui delete passes force=true so its behaviour does not change
- [x] milestone membership: editRefusal wording into core/milestone; web goes through milestone.Edit with its own syncer as recorder (no cli refs global)
- [x] checkpoint: go test ./... unchanged; grep proves cli no longer holds forbidden-field, tag normalise/register, unknown-lane, claim-active or logbook-gate code
- [x] core/web: Writer interface on Handle; routes under /api/repos/{repo}/ registered before the epic catch-all: POST tickets, PATCH tickets/{id}, notes, dod/{n} + dod items add, tags, milestones {add,remove}, claim, release, reject, archive, restore, logbook, DELETE {confirm}; DisallowUnknownFields, MaxBytesReader 1 MiB
- [x] webSource implements Writer: under w.mu, actAsNow, core call, answer Detail(id) plus push_error; error map Refusal usage->400 else 409, ErrNotFound->404, ErrStale/ErrOnRefOnly/ErrAmbiguous->409
- [x] tests per endpoint with refusals: forbidden field, stale file 409, ref-only 409, unknown lane read-only, bad tag name, new tag gets a colour in .jaira/tags, dod item out of range, empty note, reject without why, delete with wrong confirm, logbook outside terminal lane, restore of unknown id
- [x] concurrency test: web PATCH and a direct Store.Mutate on one ticket at once, both land, -race
- [x] release note only if CLI or TUI behaviour changed (decide from the diff); mark these rows built in docs/superpowers/specs/2026-12-19-web-board-design.md
- [x] go test ./... -race green; gofmt only the files changed

## Progress
- **2026-12-19 16:23 · Kinan** — dispatcher: branch feat/v5cf3y stacked on feat/hqd6at (HQD6AT pushed, not merged; person's choice 2026-12-19). Runs in a wave beside 4ZWKCM. Open decisions: none, spec D1-D13 settles shape. Planning option on, as for HQD6AT.
- **2026-12-19 16:27 · Kinan** — pre-process: plan written. Decisions taken from the code, not asked:
1. New package core/edit, shaped like core/move: one function per write, called by CLI, TUI and web. Owning packages keep what is theirs (tag normalise/register into core/tag, ClaimActive into core/ticket).
2. CLI output must stay byte-identical: core returns edit.Refusal {Reason, Usage, Message}; cli classify maps it to the old exit code and reason. Web maps Usage to 400, other refusals to 409.
3. 'waiting-on' in the DoD is not a field: it is blocked-reason, which the TUI edit labels 'waiting on' (internal/tui/edit.go:29).
4. 'release' = 'jaira claim --release', not 'jaira release': the latter clears the assignee on the ref and deletes the local file, which is not what a release button on a card means. Spec table row says 'jaira release'; correct the spec row when marking it built.
5. Milestones 'set/clear' = POST tickets/{id}/milestones {add[], remove[]}, same as 'milestone add/rm'. A ticket can sit in several milestones (no single-membership rule in core/milestone), so 'set' must not drop others.
6. Tag remove has no CLI command today; edit.Tag takes add and remove, CLI keeps add only (no new flag).
7. Found rules that differ between CLI and TUI today: CLI archive stamps commits, TUI does not; CLI delete refuses a referenced ticket, TUI does not; TUI edit does not canonicalise assignee. Plan: archive stamps everywhere, assignee canonical everywhere, TUI delete passes force=true (it already asks for the handle) so it does not change. Each TUI change gets a release note line.
8. Ref-only tickets: Store.Mutate already answers ErrOnRefOnly and stale files ErrStale; web answers 409 for both. Only reject works on the ref (refsync.Syncer.Reject), as in TUI.
9. Web create does not derive follows from a branch (server cwd means nothing); follows only when given.
10. Web claim session id: web:<actor>.
Edges: NUL/control chars refused once in core; CRLF folded to LF; empty note/why refused; body capped at 1 MiB per request; unknown JSON keys 400; concurrency via store lock, web serialised on w.mu; failure halfway (tag register after create, SetReady after set) behaves as CLI does today. No 'seen by a person' item: API only, no UI. Blocker rule left default.
- **2026-12-19 16:42 · Kinan** — in-progress: rules table (where each lived -> where it sits now). set/create/tag/dod/note/claim/reject/archive/delete/restore/logbook/members: cli files -> core/edit (new pkg; Refusal{Reason,Kind,Message}; cli wraps RunE via codeRefusals so exit codes and reasons are byte-identical). tag normalise/register -> core/tag (NormalizeAll, Register). ClaimActive/StaleClaim -> core/session/lease.go, NOT core/ticket as planned: session imports ticket (LegacyLocal), so ticket cannot import session (cycle). cli keeps ClaimActive/StaleClaim/registerTags as var aliases only so cli tests stay untouched. TUI: edit.go commitEdit -> edit.Set; model.go archive/delete(force=true)/reject -> edit.Archive/Delete/Reject. Dead end: first CleanText folded only CRLF; the file layer also folds a lone CR (loopbrake_test), so CleanText folds both. Behaviour changes with release notes: archive stamps commits in TUI, assignee canonical in TUI edit, unknown-lane refusal in TUI edit and in 'dod --add', why whitespace squeezed in TUI reject. Milestone wording (editRefusal) stays in cli: it needs refs/refuseIfFiled globals; web uses edit.Members + milestone.Edit and maps the errors itself.
