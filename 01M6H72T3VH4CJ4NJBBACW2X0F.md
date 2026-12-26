---
id: 01M6H72T3VH4CJ4NJBBACW2X0F
title: jaira web legt Tickets an und setzt den Assignee
status: testing
ready: true
creator: berkc
assignee: "Sascha"
goal: "Ein PM legt im Browser ein vollstaendiges Ticket an und weist es einem Entwickler zu, ohne Terminal."
context: |-
  Was heute fehlt: im Browser kann man Tickets nur lesen ('Nothing is edited there', internal/cli/web.go). Anlegen und Zuweisen geht nur mit 'jaira create' / 'jaira assign' im Terminal.
  Teil der Aufteilung von CMN1YT (jaira web als Zentrale fuer PMs = Leute ohne Claude und ohne CLI); dort stehen Brainstorm und Antworten des Maintainers.
  Bekannt: ein Ticket reist auf seinem Ref refs/jaira/tickets/*; 'jaira fetch' meldet dem Entwickler ein neu zugewiesenes Ticket schon per Desktop-Benachrichtigung (docs/COMMANDS.md). Der Web-Weg muss genau denselben Code wie die CLI benutzen, keinen zweiten.
  Bekannt: ein fehlgeschlagener Push bleibt in der Warteschlange von jaira web und geht mit der naechsten Aenderung raus.
  Bekannt: Assignee-Namen kommen aus DVPAPE (fester jaira-Name pro Person); ohne DVPAPE zeigt die Auswahl doppelte Namen derselben Person.
  Offen in CMN1YT, nicht hier: ob der PM auch Lanes bewegen darf. Dieses Ticket bewegt keine Lane.
definition-of-done: "Tab 'Schreiben': Formular mit Titel, Ziel, Kontext, DoD-Punkten (mehrere), Tags (Auswahl aus 'jaira tags') und Assignee (Auswahl aus bekannten Namen); fehlt Ziel, Kontext, DoD oder Assignee, nennt die Seite das fehlende Feld; Test"
tags:
  - web
blocked-by:
  - 01M67K6X23DJ7TDVQ6DVDVPAPE
related:
  - 01M6H72R30DJETQF6HNJV9S8RN
follows: 01M67K6Z3NSBTBXAK4EVCMN1YT
commits: []
created-at: 2026-11-03T17:25:03Z
updated-at: 2026-12-26T14:38:26Z
updated-by: Sascha
claimed-by: NVV6MG-2356841
claimed-at: 2026-12-26T13:36:14Z
outcome-what: "jaira web: tab New ticket writes a complete ticket, and an opened ticket's assignee can be changed; both run the functions 'jaira create' and 'jaira set' run (makeTicket, fieldChange). A push denied for want of write access is reported as that."
outcome-why: A PM without a terminal could read the board but neither file a ticket nor give one to a developer.
outcome-resolves: A complete ticket is created and assigned in the browser; a refused push is shown and the ticket stays here until it can be sent.
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "round 3: nothing to remove, AddItem's own proof-line check went into itemEnd; round 2: the push log line stood twice, now once in pushed; round 1: a misplaced comment in setfields.go"
test-verdict: "pass: round 2, affected suites green with -race, scratch board: template keeps every item, second denied ticket names the reason, two assigns at once give one 409; whole suite: not run yet; DoD 7 left for the person"
hunt-verdict: "fail: 2 change blockers at 016ef9bbb (a write lost in another flush answers 'nothing was queued'; template items over several lines are split)"
round: 3
back-from: testing
back-by: lane
back-count: 2
---

# jaira web legt Tickets an und setzt den Assignee

## Definition of Done

- [x] Tab 'Schreiben': Formular mit Titel, Ziel, Kontext, DoD-Punkten (mehrere), Tags (Auswahl aus 'jaira tags') und Assignee (Auswahl aus bekannten Namen); fehlt Ziel, Kontext, DoD oder Assignee, nennt die Seite das fehlende Feld; Test
  proof: core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte; TestANewTicketNamesEveryFieldItMisses (core/web/write_test.go), TestTheFormOffersEachPersonAndTagOnce (internal/cli/web_write_test.go)
- [x] Das angelegte Ticket ist Byte fuer Byte gleich aufgebaut wie eines aus 'jaira create' mit denselben Werten; Test vergleicht beide
  proof: makeTicket in internal/cli/create.go, called by 'jaira create' and the page; TestATicketFromThePageIsTheOneTheCommandWrites
- [x] In der Ticket-Ansicht laesst sich der Assignee aendern; geschrieben ueber denselben Pfad wie die CLI; Test
  proof: fieldChange in internal/cli/setfields.go, called by 'jaira set' and SetAssignee in internal/cli/web_write.go; TestThePageSetsTheAssignee
- [x] Wird der Push abgelehnt (z.B. nur Leserecht), zeigt die Seite das lesbar an und das Ticket geht nicht verloren; Test mit einem Remote, das Push verweigert
  proof: TestARefusedPushKeepsTheNewTicket, TestAnAssigneeThatCannotBeWrittenSaysSo (remote with a refusing pre-receive hook); TestDenied (core/gitref); browser: new-refused-*.png
- [x] jaira web --help, docs/COMMANDS.md, eine Zeile in core/release/notes/<ID>.md
  proof: internal/cli/web.go (Long), docs/COMMANDS.md row 'jaira web', core/release/notes/CW2X0F.md
- [x] Bad input and rules, each with a test: several fields missing at once, a line break in title or DoD item, a lane that takes no new tickets, a ticket that is only on its ref, one whose assignee somebody changed meanwhile, a filed one, a request through --allow-host (refused, and the form says why)
  proof: TestANewTicketNamesEveryFieldItMisses, TestThePageKeepsTheRuleForNewTickets, TestThePageSetsTheAssignee, TestAllowHostReadsAndNeverWrites, TestTheFormSaysWhereItOnlyReads
- [ ] seen by a person: in jaira web, Board > New ticket: write a ticket and assign it, then change the assignee in the opened ticket; on the phone the form says it only reads

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] createTicket and the field change of 'jaira set' become functions the page can call; CLI output unchanged
- [x] refsync: Rewrite, a change to a ticket that is only on its ref; gitref: a denied push is not 'offline'
- [x] core/web: GET /api/form, POST /api/tickets, PATCH assignee; internal/cli source; tests
- [x] UI: tab New ticket, assignee choice in the opened ticket
- [x] help, COMMANDS.md, README, PHONE.md, release note, dist
- [x] browser run at 390 and 1440 px, light and dark

## Progress
- **2026-12-26 13:35 · Sascha** — Sascha took this ticket over from Berk
- **2026-12-26 13:35 · Sascha** — Alex 2026-12-26: wir uebernehmen CW2X0F von Berk, es gab noch keinen Code. Der Branch feat/cw2x0f zweigt von feat/v9s8rn ab (V9S8RN, in signoff, noch nicht in master); dessen PR kommt zuerst.
Aussehen: der Grundrahmen und die Seite Board aus V9S8RN. Vorlage fuer die Logik: PR #290, features/create-ticket (git fetch upstream pull/290/head), nach dem Lesen uebernehmen und Kinan als Quelle nennen.
Regel aus unserem Kommentar in #290: ein neues Ticket entsteht nur in Lanes, die neue Tickets annehmen (takes_new), ohne Umweg ueber die API. Anlegen geht ueber denselben Weg wie die CLI.
Offen und als Frage zu stellen, falls noetig: wer vom Handy aus anlegen darf, denn heute ist die Seite dort nur zum Lesen und Entscheidungen werden unterschrieben.
Last: der Server hat 4 Kerne und ist voll; schwere Laeufe nur ueber heavy, nur die betroffenen Tests.
- **2026-12-26 13:36 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-26 13:39 · Sascha** — decisions (worker, none left for the person): 1. The phone stays read-only: --allow-host refuses every unsigned write already, creating there would need a signed kind of its own; the form says so there. 2. The lane is not a choice in the form: a ticket goes where 'jaira create' puts it (NewTicketLane), through gate.Create, so takes_new holds. 3. It goes on today's board and follows nothing: the branch the checkout happens to be on says nothing about what a PM writes. 4. All four fields goal, context, DoD, assignee are required on the page, unlike in the CLI. 5. Tab label 'New ticket' (#new), English like the rest of the page. 6. Most tickets have no file, only a ref, and 'jaira set' refuses those: the page writes the ref with the same change function, fetch first and under a lease, as release and reject do. 7. PR #290 (Kinan) read: its split into one create function shared by CLI and page is taken over, its two-step draft form is not.
- **2026-12-26 13:41 · Sascha** — blocked-by V9S8RN became related: the teamlead's note of 2026-12-26 starts this ticket on top of its branch, while it is in signoff. The order of the pull requests stays: V9S8RN first.
- **2026-12-26 14:01 · Sascha** — Found while building: two tickets created at once went out with one push, and the second was reported unsent and kept its file; fixed in fileOnRefOnly, so two parallel 'jaira create' have it too (TestTicketsCreatedAtOnceAreAllSent). A push denied for want of write access was classified as 'remote unreachable'; it is ErrDenied now. Known limits: a typed form is gone on a page reload or a change of project; no choice of board in the form; somebody the board has never seen has to be named once with 'jaira people alias' before they can be chosen. Screenshots: ~/.claude/acceptance/jaira/feat-cw2x0f/*.png, browser script ~/.cache/jaira-cw2x0f/chk/write.mjs.
- **2026-12-26 14:01 · Sascha** — waiting: affected tests of internal/cli and core/web in the heavy queue (background run of this worker) since 14:01
- **2026-12-26 14:02 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 14:03 · Sascha** — critique: read the whole diff, nothing to send back. Let stand: Rewrite repeats the read-parse-touch-write frame of Release and Reject (house pattern, each differs in what it checks); /api/form beside the filter's people list, because it also offers people who hold no open ticket and says read_only.
- **2026-12-26 14:03 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 14:04 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 14:05 · Sascha** — waiting: bug hunt (background agent) and race runs in the heavy queue since 14:05. Hand run done on a scratch board: create, missing fields 400, two creates / two assigns / page + command at once (one 409, nothing lost), refused push (502 for an assignee, unsent + file kept for a new ticket, 'jaira fetch' sends it later)
- **2026-12-26 14:11 · Sascha** — bughunt: change: blocker: internal/cli/create.go:196 (makeTicket, 'if hasTemplate'), reached from internal/cli/web_write.go CreateTicket - class: on a board with .jaira/template.md the template's body replaces the checklist, so every definition-of-done item after the first is dropped without a word, and the template's placeholder item stands as the only criterion; example: the form sends 'the option is there' and 'an invoice goes out', the page answers 'created and sent' with no warning, the ticket has 'definition-of-done: the option is there' and the body '- [ ] <criterion>', the second item is nowhere. The form then empties itself, so the text is gone. 'jaira create --dod a --dod b' had the same loss before this ticket (old internal/cli/tickets.go:424); marked change because the form is a new caller that asks for several items; ran: scratch test in internal/cli, POST /api/tickets with a template.md present, then git show of the ref
- **2026-12-26 14:11 · Sascha** — bughunt: change: blocker: core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte:36 (said = sync.push_error ? ... : 'Saved.') - class: the answer to one assignee change is read off the board-wide push state, not off what became of this ticket, so it is wrong both ways. Example 1: the ticket has a file here, somebody else wrote its ref since the last fetch: PATCH answers 200 with refused:['26GDZT was not sent: grace wrote it first'] and no push_error, the dialog says 'Saved.' and keeps the new name, while the ref and the reloaded page say grace. Example 2: another ticket's write is stuck in the queue: an assignee written to the ref and accepted by the remote is reported as 'Saved on this computer, not sent yet'. Server side: SetAssignee (internal/cli/web_write.go) returns nil in both, push() (web_source.go) leaves a rejected ticket out of its error on purpose; ran: scratch tests of both PATCH calls (status, body, ref read afterwards); the dialog's text: read
- **2026-12-26 14:11 · Sascha** — bughunt: change: blocker: core/outbox/outbox.go:609 with internal/cli/refs.go:131 (fileOnRefOnly) - class: Flush stops at the first ErrDenied, so a ticket queued behind an older unsent one gets no report, and fileOnRefOnly falls through to 'nothing was queued for this ticket', which is false; example: somebody with read access only creates two tickets in the page: the first says 'the remote does not let you write: You are not allowed to push code to this project.', the second and every later one says 'nothing was queued for this ticket', and the sync line shows that too in place of the real cause. The ticket is queued and keeps its file. 'jaira create' takes the same path; ran: scratch test, two POST /api/tickets against a pre-receive hook printing GitLab's denial (a hook with other words, and a dead network, are reported correctly both times)
- **2026-12-26 14:11 · Sascha** — bughunt: change: blocker: core/refsync/refsync.go:1966 (Rewrite) with internal/cli/web_write.go SetAssignee - class: whether a ticket may be assigned (not rejected, lane known) is checked in assignable on the copy from before the fetch; Rewrite then fetches and its change function checks only the assignee; example: grace rejects a ticket that is only on its ref and had no assignee, ada's page has not fetched yet: PATCH answers 200 and the ref holds rejected-kind: wontfix beside assignee: ada, where a known rejection answers 409. Reject checks the fetched copy for this reason and clears the assignee; the lane check has the same gap (read only); ran: scratch test, 'jaira reject --force' in the second clone, then PATCH in the first, then git show of the ref
- **2026-12-26 14:11 · Sascha** — bughunt: change: core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte:58 - class: input typed while a create is under way is thrown away; example: the push takes some seconds, the fields stay editable, the person starts the next ticket, and 'ticket = emptyTicket()' after the await clears it; read
- **2026-12-26 14:12 · Sascha** — hunt report: 5 findings, all change, 4 of them blockers, as notes on CW2X0F | read whole: web_write.go, create.go, setfields.go, web_source.go, web.go, core/web/web.go, write.go, send.go, the write-ticket feature, ReviewPage, TicketDetails, http.ts, tab.ts; read as the change plus the functions on its path, not whole: refsync.go, gitref.go, outbox.go, refs.go, tickets.go, plugin.go, claim.go; dist not read | not checked: the page in a browser, real GitHub/GitLab denials. The hunter had opened the ticket's text before reading this role's rule against it, so the eyes were not fully fresh. The -race run of parallel create, assign and read was clean
- **2026-12-26 14:12 · Sascha** — bughunt: done at cc6ed3ab9 - 5 findings (5 change, 0 pre-existing) in 11 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/gitref/gitref_internal_test.go core/outbox/outbox.go core/refsync/refsync.go core/refsync/send.go core/release/notes/CW2X0F.md core/web/ui/dist/assets/index-Cz_65VCf.css core/web/ui/dist/assets/index-D5BMNYAq.css core/web/ui/dist/assets/index-Dqkp7YsP.js core/web/ui/dist/assets/index-DuKeCsrw.js core/web/ui/dist/index.html core/web/ui/src/entities/ticket/model/types.ts core/web/ui/src/features/write-ticket/api/write.ts core/web/ui/src/features/write-ticket/index.ts core/web/ui/src/features/write-ticket/model/ticket.test.ts core/web/ui/src/features/write-ticket/model/ticket.ts core/web/ui/src/features/write-ticket/model/types.ts core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte core/web/ui/src/pages/review/model/tab.ts core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/shared/api/http.ts core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte core/web/web.go core/web/web_test.go core/web/write.go core/web/write_test.go docs/COMMANDS.md internal/cli/claim.go internal/cli/create.go internal/cli/plugin.go internal/cli/plugin_test.go internal/cli/refs.go internal/cli/setfields.go internal/cli/tickets.go internal/cli/web.go internal/cli/web_source.go internal/cli/web_write.go internal/cli/web_write_test.go
- **2026-12-26 14:12 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 14:18 · Sascha** — fixed the five bughunt findings at their cause: FillItems puts every DoD item into a template's checklist (page and 'jaira create'); SetAssignee sends by itself and answers for this ticket only (Sending: unsent/local, a lost race is 409); sendFile gives a write behind a stopped queue the reason the queue stopped; rejected and unknown-lane checks run inside the change, so on the fetched copy; the form is closed while it is sent. Tests: TestATemplateKeepsEveryItemOfTheDefinitionOfDone, TestFillItems, TestTheAnswerToAnAssigneeIsAboutThatTicket, TestEveryDeniedWriteSaysWhy, TestTheTicketTheRemoteHoldsIsTheOneThatIsChecked; the closed form has no test of its own
- **2026-12-26 14:18 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 14:18 · Sascha** — critique round 2: read only the five findings and the change that answered them; each is answered at its cause, nothing to send back
- **2026-12-26 14:18 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 14:19 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 14:20 · Sascha** — waiting: second bug hunt (background agent) and race runs since 14:20
- **2026-12-26 14:30 · Sascha** — bughunt: change: blocker: internal/cli/refs.go:112 (sendFile), used by SetAssignee at internal/cli/web_write.go:175 - class: a write that another flush of this board took along and lost has no report here and is no longer queued, and sendFile calls that 'nothing was queued for this ticket' instead of a lost race; a flush lists the queue only after its fetch, so any other push of the page (or a jaira command beside it) in flight can do this. Example: the ticket has a file here, grace wrote its ref, ada's page sets Linus while another push is fetching: PATCH answers 200 {unsent: 'nothing was queued for this ticket'}, the dialog says 'Saved on this computer, not sent yet', but the queue is empty, it will never be sent, and the ref says grace; without the other push the same case is a 409. The refusal is on file (src.refused() names it), so it can be told apart; ran: scratch test in internal/cli, src.flush() under w.pushing between the file write and sendFile, -count=5 (5/5)
- **2026-12-26 14:30 · Sascha** — bughunt: change: blocker: core/ticket/checklist.go FillItems (and AddItem, which it calls) - class: in a .jaira/template.md whose definition-of-done item runs over more than one line, only the '- [ ]' line is seen as the item: new items are put between it and its continuation, whose words then stand under the last new item; and a placeholder '<...>' that wraps is not recognised, so it stays as a criterion nobody can tick. Examples: '- [ ] The docs say it,' + '  in German too' with items A, B becomes 'The docs say it, / A / B / in German too'; '- [ ] <A checkable statement,' + '  readable by anyone>' stays, with its second line under B. AddItem alone ('jaira dod --add') did this before; marked change because create and the form reach it with a template for the first time; ran: scratch test in internal/cli, POST /api/tickets with each template, git show of the ref
- **2026-12-26 14:30 · Sascha** — hunt report: 2 findings, both change, both blockers, as notes on CW2X0F | follow-up hunt: read only the diff since cc6ed3ab9 with the functions around it (refs.go, web_write.go, create.go, core/web/write.go, web.go, web_source.go, the write-ticket feature, ReviewPage, TicketDetails); checklist.go and fillitems_test.go are new to the change and read whole | not checked: the page in a browser, the built dist files. The ticket's text, notes included, was opened before the role's rule against it was read, so the eyes were not fully fresh
- **2026-12-26 14:30 · Sascha** — bughunt: done at 016ef9bbb - 2 findings (2 change, 0 pre-existing) in 11 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/gitref/gitref.go core/gitref/gitref_internal_test.go core/outbox/outbox.go core/refsync/refsync.go core/refsync/send.go core/release/notes/CW2X0F.md core/ticket/checklist.go core/ticket/fillitems_test.go core/web/ui/dist/assets/index-Bphn8wdH.js core/web/ui/dist/assets/index-Cz_65VCf.css core/web/ui/dist/assets/index-D5BMNYAq.css core/web/ui/dist/assets/index-Dqkp7YsP.js core/web/ui/dist/assets/index-DuKeCsrw.js core/web/ui/dist/index.html core/web/ui/src/entities/ticket/model/types.ts core/web/ui/src/features/write-ticket/api/write.ts core/web/ui/src/features/write-ticket/index.ts core/web/ui/src/features/write-ticket/model/ticket.test.ts core/web/ui/src/features/write-ticket/model/ticket.ts core/web/ui/src/features/write-ticket/model/types.ts core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte core/web/ui/src/pages/review/model/tab.ts core/web/ui/src/pages/review/ui/ReviewPage.svelte core/web/ui/src/shared/api/http.ts core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte core/web/web.go core/web/web_test.go core/web/write.go core/web/write_test.go docs/COMMANDS.md internal/cli/claim.go internal/cli/create.go internal/cli/plugin.go internal/cli/plugin_test.go internal/cli/refs.go internal/cli/setfields.go internal/cli/tickets.go internal/cli/web.go internal/cli/web_source.go internal/cli/web_write.go internal/cli/web_write_test.go
- **2026-12-26 14:31 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 14:35 · Sascha** — round 3 fixes: itemEnd says where a checklist item ends, so AddItem ('jaira dod --add' too) and FillItems keep an item of several lines whole; sendFile answers a write that another flush lost as a lost race (409), read off the refusal on file; 'gitref:' is gone from what the page shows. Tests: TestFillItems, TestAWriteAnotherFlushTookAlong
- **2026-12-26 14:35 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 14:35 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 14:35 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 14:38 · Sascha** — bughunt: change: blocker: core/ticket/checklist.go:320 (FillItems) - class: whether a template item is a placeholder is read off its first line's '<' and the '>' at the end of everything itemEnd counts to the item (hint, nested bullet, proof, comment), not off the '<...>' itself, so it is wrong both ways. Too few: '- [ ] <criterion>' + '  one per line, checkable' (also '  - e.g. a test name', '  proof: file:line') is no longer seen as a placeholder: the ticket gets '<criterion>' as its first definition-of-done item beside the real ones, which nobody can meet and the last lane's gate counts; at 016ef9bbb the same template lost the placeholder. Too many: '- [ ] <criterion>' + '<!-- keep: name a test -->' loses the template's comment, and a real item '- [ ] <kbd>Esc</kbd> closes it,' + '  see <https://x.y>' is deleted without a word. 'jaira create' and the page both take this path; ran: scratch test in core/ticket on both commits, and in internal/cli POST /api/tickets with such a template.md, then 'jaira show' (first item '[ ] <criterion>', comment gone)
