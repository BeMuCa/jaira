---
id: 01M8MATJVWTNTWS8075FVX6N7V
title: "Comms-Block oben rechts: Benachrichtigungen und Chat"
status: critique
ready: true
creator: Berk
assignee: Berk
goal: "Im Board oben rechts neben der Ticket-Anzahl einen Comms-Block zeigen: ungesehene Eintraege farbig mit Zahl; Taste B oeffnet Comms mit Tabs Notification (N) und Chat (C); der Block ersetzt die Banner-Zeile und die i-Liste aus WQNRQN."
context: |-
  Heute gibt es keinen einzigen Ort fuer Nachrichten im TUI. WQNRQN (Branch feat/WQNRQN-inbox, in progress) baut ein lokales Inbox-System: jaira inbox, jaira msg, handover/take, eine Banner-Zeile, ein Umschlag-Marker auf Karten und eine Liste auf Taste i. Dieses Ticket ersetzt die Banner-Zeile und die i-Liste durch einen Comms-Block. Es folgt auf WQNRQN.
  Wunsch der Person (woertlich, deutsch):
  "Damit man Benachrichtigungen sieht oder Sammeln kann, sollten wir rechts oben auf dem Board, rechts neben der Ticket Anzahl ein kleinen Block haben der für die Benachrichtigungen steht. Wenn Nachrichten drinne sind welche nicht gesehen wurden soll der block eine andere Farbe kriegen und eine Zahl drauf haben für die Anzahl der Berichtigungen. "B" Taste soll den Benachrichtigungs-Block aufklappen, um die Benachrichtigungen annzuzeigen. Rechts eine Liste mit den Benachrichtigungsblöcken als Preview und rechts die ausgewählte Benachrichtigung mit allen Infos. Mit der neusten Bencahrichtigung ganz oben. Wie wärs wenn wir das ganze Comms nennen, für communication und dort neben benachrichtigungen auch Nachrichten/Messages von Teamkollegen zu bekommen? Das heißt wir teilen es drinne auf zwischen den Tabs "(N) Notification" und "(C) Chat" (mit jeweils den buchstaben davor um zwischen beiden zu togglen). Wir sollten auch definieren was alles in Notification angezeigt wird. Vorerst nur Ticket zuweisungen, aber potentiell kann man auch mehr aufnehmen wie zb epic oder milestone creation etc."

  Annahmen (nicht von der Person bestaetigt):
  - "Rechts eine Liste" ist als "links" gelesen: Liste links, gewaehlte Benachrichtigung rechts.
  - Notification zeigt vorerst nur Ticket-Zuweisungen. Epic- und Milestone-Meldungen kommen spaeter.
  - Der Umschlag-Marker auf Karten aus WQNRQN wird nicht erwaehnt und bleibt.
  - B2GKN7 setzt ein Nachrichten-Icon in die Cockpit-Anzeige. Pruefen, dass es nicht doppelt zum Comms-Block wird.
  Offen: wie "gesehen" gespeichert wird (pro Person, pro Session) ist nicht entschieden. WQNRQN legt den Zustand an.
definition-of-done: "Comms-Block steht oben rechts im Board, rechts neben der Ticket-Anzahl; Banner-Zeile und Taste-i-Liste aus WQNRQN sind weg"
tags:
  - tui
blocked-by: []
related: []
follows: 01M6HZQN4HSDJ55MYC5AWQNRQN
commits: []
created-at: 2026-11-29T18:59:35Z
updated-at: 2026-12-01T16:06:54Z
updated-by: Berk
claimed-by: w-wqnrqn
claimed-at: 2026-12-01T15:39:33Z
outcome-what: "Comms block in the board head (✉ n, accent when unseen); B opens Comms with tabs (N) Notification and (C) Chat; the banner above the lanes and the i list are gone; jaira inbox lists the board's own asks too"
outcome-why: "what waits for you and your team's messages sit in one place; the old banner and i list showed only recorded assignments and no chat"
outcome-resolves: the banner and the i key; the Comms block and B; the Notification kinds (one test per V1 kind); Chat both directions; enter and x ack only the entry
---

# Comms-Block oben rechts: Benachrichtigungen und Chat

## Definition of Done

- [x] Comms-Block steht oben rechts im Board, rechts neben der Ticket-Anzahl; Banner-Zeile und Taste-i-Liste aus WQNRQN sind weg
  proof: internal/tui TestTheBannerAndTheIKeyAreGone; TestTheCommsBlockCountsUnseenAndTurnsAccentWhenThereIsOne (banner and i removed, block at the head)
- [x] Block zeigt die Zahl ungesehener Eintraege und hat eine andere Farbe, sobald mindestens einer ungesehen ist
  proof: internal/tui TestTheCommsBlockCountsUnseenAndTurnsAccentWhenThereIsOne
- [x] Taste B oeffnet Comms
  proof: internal/tui TestBOpensCommsAndNAndCSwitchTabs
- [x] Comms hat die Tabs "(N) Notification" und "(C) Chat"; Taste N und Taste C schalten zwischen ihnen um
  proof: internal/tui TestBOpensCommsAndNAndCSwitchTabs (N and C switch)
- [x] Notification: links die Liste, neuester Eintrag oben; rechts der gewaehlte Eintrag mit allen Feldern
  proof: internal/tui TestTheNotificationListIsNewestFirst; TestTheDetailShowsEveryField
- [-] Notification zeigt vorerst nur Ticket-Zuweisungen
  proof: superseded by DoD 9: berkc 01.12 chose the V1 notification types (note 30.11 23:12), not ticket assignments only
- [x] Chat zeigt Nachrichten je Teamkollege aus jaira msg
  proof: core/inbox TestChatMergesBothDirectionsOldestFirst, TestPartnersAreListedFromEitherDirection; internal/tui TestTheChatTabIsReadOnlyAndSaysHowToAnswer
- [x] core/release/notes/<handle>.md hat eine Zeile fuer die sichtbare Aenderung
  proof: core/release/notes/VX6N7V.md
- [x] Notification zeigt die V1-Typen aus der Note vom 01.12 (1,2,3,4,5,6,8,10+PR abgelehnt,17,18,20), jeder mit eigenem Test, nicht nur Ticket-Zuweisungen
  proof: internal/tui TestEveryNotificationKindIsListed (one row per kind); core/inbox TestAQuestionOnMyHumanTicketIsDerived; core/refsync TestAGiveBackOfMyTicketRecordsAnEntry, TestAForeignCommentOnMyPullRequestRecordsAnEntry

## Options

- [x] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] P1 core/inbox kinds: question, reject_request, acceptance, pr_ready, milestone_done (derived) and gave_back, rejected, new_milestone, new_epic, roadmap (recorded); Kind label text for each; Entry gains no new field unless needed (Text carries the why/question)
- [x] P2 core/inbox Derive(tickets, milestones, mine, terminal) []Entry: the five state-derived kinds with the keys from the brainstorm note; Rows/Unseen merge recorded entries with derived ones not in Acked, newest first; Ack works on derived keys; one test per kind incl. a new question re-notifying after an ack
- [x] P3 core/refsync Incoming: gave_back (back-from newly set, old status signoff/human/review, sender back-by not me, ticket mine) and rejected (rejected-kind newly set by someone else, ticket mine) in assignmentEntries' diff; new_milestone/new_epic/roadmap from milestone and epic refs (seen keys milestone:<id>, epic:<name> in the inbox Seen map, baseline on first fetch, sender = author of the ref commit via a small gitref helper, skip when it is me); one test per kind
- [x] P4 core/inbox Chat(repo, mine []slug, other slug) []Mail: incoming refs/jaira/inbox/<me>/<them> and outgoing refs/jaira/inbox/<them>/<me> merged, oldest first; Partners(repo, mine) lists the people with either ref; test
- [x] P5 TUI: remove the banner line (view.go) and the i-list/modeInbox key; header shows a Comms block right of 'N tickets' ('✉ n', accent colour when n>0, dim at 0); B opens modeComms with tabs '(N) Notification' '(C) Chat', N/C switch; Notification: left list newest first (kind label, handle, from), right the selected entry with all fields (kind, ticket+title, from, at, branch, commit, text cleaned); enter opens the ticket and acks, x acks; Chat: left partners, right the merged conversation cleaned; esc closes; ✉ card mark stays; help text; TUI tests for block colour/count, B, N/C, list order, detail fields, chat
- [x] P6 jaira inbox shows derived entries too (same Rows), --json kind per entry; README/docs/COMMANDS.md touch only where 'i' or the banner is described; core/release/notes/VX6N7V.md one line per visible change
- [x] P7 go vet + tests of touched packages (core/inbox core/refsync core/gitref internal/tui internal/cli core/shipped); tick DoD with proofs; commit feat(VX6N7V)
- [x] P8 PR types 10/17 (answer 01.12): in the background fetch, at most every 15 min (timestamp in the repo state dir), pr.Read for open PRs whose tickets include one of mine; remember open PR numbers+last foreign activity in the state dir; record pr_comment (new LastForeign by someone else), pr_merged, pr_closed (a remembered PR no longer open: pr.State says merged/closed); silent on ErrNoTool/ErrAuth/ErrNoForge; tests with a fake pr.Run, one per kind and one for the 15-min throttle

## Progress
- **2026-11-29 23:41 · Berk** — Entscheidung 30.11 (berkc): Ein Handover (jaira handover, inkl. --message aus WQNRQN DoD 21) erzeugt immer eine Benachrichtigung beim Empfaenger - Pflicht, gehoert zur Muss-Gruppe. Kombinierte Ideenliste: ~/.claude/jaira-agent/notif-combined.md; welche Punkte in V1 kommen, entscheidet berkc noch.
- **2026-11-30 23:12 · Berk** — Entscheidung berkc 01.12 - Notification-Typen V1 (Nummern aus ~/.claude/jaira-agent/notif-combined.md): (1) Frage an dich (Ticket in human-Lane mit --question), (2) Abnahme wartet (dein Ticket in signoff/human), (3) Direktnachricht (jaira msg / @name), (4) Zurueckgegeben oder abgelehnt (give back mit Grund, jaira reject), (5) Ticket uebernommen/dir zugewiesen inkl. Handover mit Nachricht, (6) Reject-Anfrage eines Agenten, (8) PR bereit, (10) Review-Kommentar auf deinem PR UND PR abgelehnt/geschlossen, (17) PR wurde gemergt (nur das), (18) Milestone fertig, (20) neues Epic/Milestone/Roadmap-Eintrag. NICHT: (7) Schleife erschoepft, (9) neue Version mit Hinweis, alle anderen. Prioritaet: asap, direkt nach WQNRQN.
- **2026-11-30 23:16 · Berk** — question to main (worker w-wqnrqn 01.12): data source for PR types 10 (review comment / closed unmerged) and 17 (merged). Options: 1 (recommended) background fetch asks gh/glab via core/pr at most every 10 min for open PRs whose branch names my tickets, silent without gh; 2 only 'jaira pr --watch' records its change lines into the inbox; 3 drop 10/17 from V1, follow-up ticket. Waiting; working on the rest meanwhile.
- **2026-11-30 23:17 · Berk** — DoD 6 ('Notification zeigt vorerst nur Ticket-Zuweisungen') is superseded by DoD 9: berkc's decision of 01.12 fixes the V1 type list (1,2,3,4,5,6,8,10+PR closed,17,18,20). Marked [-] with that proof, not ticked.
- **2026-11-30 23:17 · Berk** — brainstorm (worker w-wqnrqn 01.12). What exists, read from the code on feat/WQNRQN-inbox: core/inbox keeps recorded entries in inbox.json (kinds assigned, taken, message) with an acked map; refsync Incoming records them when a fetch sees a ref change made by someone else; internal/tui/inbox.go draws a banner above the lanes (view.go:263), the ✉ card mark, and an i-list modal; the header (view.go:1044) ends in 'N tickets'. A change written by this clone is marked seen (refsync noteSeen), so Incoming never reports what my own sessions did. That decides the two sources for the V1 types:
A) from the board's current state, computed when the inbox is read (no stored entry, acked by key): (1) question on a ticket of mine in human, (6) the same when the question starts 'reject?', (2) a ticket of mine in signoff, (8) a ticket of mine in its terminal lane and in no open milestone (the 6TCTFV 'Next: the pull request' rule; no forge call), (18) a milestone whose tickets are all done and that is not filed. These must also fire for what my own agents did in this clone, which a ref diff never sees; they vanish when the state goes away (question answered, ticket accepted, filed).
B) from ref changes someone else made, recorded at fetch (as today): (3) message, (5) assigned/taken/handover incl. message, (4) given back (back-from newly set from signoff/human/review by someone else) and rejected (rejected-kind newly set), (20) a new milestone or epic ref, and a milestone that newly got an after: line (roadmap), sender = author of the ref commit.
'Mine' = assignee is me, or no assignee and creator is me. Keys: question:<id>:<hash of question>, acceptance:<id>:<hash of status+outcome-what+review-summary>, pr_ready:<id>, milestone_done:<milestone id>: a new question or a new round re-notifies, an acked one stays acked.
Options for the TUI shape were already decided by the person in the context (block right of the ticket count, B, tabs N/C, list left + detail right). Chat: one conversation per person, merged from refs/jaira/inbox/<me>/<them> and refs/jaira/inbox/<them>/<me> (decision 30.11, built here because the Chat tab is its only caller), oldest first, read-only; answering stays 'jaira msg'.
Rejected alternatives: hooking 'jaira move' to record question/acceptance entries (misses moves from other clones, needs a second path); polling everything through Incoming only (misses my own agents). Open: PR types 10/17 need gh/glab, asked main (note above).
- **2026-11-30 23:18 · Berk** — waiting: WQNRQN in-progress agent (haiku) on the same files, and main's answer on PR types 10/17, since 00:18; plan P1-P7 written, PR plan item added after the answer
- **2026-12-01 00:35 · Berk** — answer berkc 01.12 (via main) on PR types 10/17: option 1. The background fetch (TUI refresh, jaira fetch/inbox) asks gh/glab through core/pr about the open PRs whose branch names my tickets, at most every 15 minutes (not 10). It records a new foreign review comment, merged, and closed-unmerged as inbox entries, and stays silent without gh/glab or sign-in. Measured cost of one gh pr list --json number,state,headRefName,comments: 0.15 s CPU, 41 MB RAM, ~0.85 s.
- **2026-12-01 15:38 · Berk** — pre-process edges (worker w-wqnrqn, learnt from WQNRQN's review rounds): CLASS 1 untrusted text: every string shown in Comms comes from a ref or a forge (ticket title, question, why, PR title, comment author, milestone/epic name, chat text, sender) -> every one goes through inbox.Clean in TUI and text output, verbatim only in --json. CLASS 2 one bad source must not stop the rest: an unreadable ticket/milestone/epic/inbox ref, a failing gh/glab call, a corrupt PR state file -> skip that item (at most one 'unreadable' entry), the fetch and the other kinds go on; gh missing / not signed in / no forge = silent, no entry. CLASS 3 never acked unseen: opening Comms acks nothing; enter/x acks only the selected entry; a derived entry acked by key comes back only when its key changes (new question text, new round). CLASS 4 own actions: derived kinds fire also for my own agents' changes (they come from board state), recorded kinds only for someone else's change (sender not me). Input classes: empty board, ticket without assignee (creator decides 'mine'), names with aliases (isMine), 0/1/many entries (list scrolls, newest first), narrow terminal (block shrinks to '✉N'), offline (no fetch: derived still shown). Throttle for PR polling: timestamp file in RepoStateDir, 15 min, checked before any gh call; the poll runs inside the existing background fetch only.
- **2026-12-01 15:43 · Berk** — w-wqnrqn (in-progress, part A core only, P1/P2/P4). Decisions where the plan left room: (1) Chat returns []ChatLine{Mail; Out bool} not []Mail, because a bare Mail cannot say whether the reader wrote it; the plan asked for both the []Mail signature and an Out flag, and the flag only works on ChatLine. (2) Partners reads one listing of all refs under refs/jaira/inbox/ (new gitref ListInboxPairs) and derives both directions from it, instead of one sender listing per slug plus a second listing. (3) derived milestone_done At = latest UpdatedAt of its tickets still on the board, Now only when all are filed; it has no person, so it fires for everybody. (4) derived pr_ready and acceptance/question set From to the ticket's updated-by; the plan named it only for question and acceptance. (5) Visible also drops a derived entry whose key a recorded entry already carries (no double row). (6) No Unseen or Rows change: the merge is Visible, since Rows does not take the derived list. P3, P5, P6, P8 not touched.
- **2026-12-01 15:49 · Berk** — w-wqnrqn decisions P3/P8 (01.12): gave_back sender = updated-by (back-by holds only person|lane, not a name); gave_back text = newest progress note when this change added it (send-back reason lands in notes via move Note); rejected sender = rejected-by. Ref kinds: Seen keys milestone:<name>/epic:<name> plus refs:baselined sentinel carried in the inbox Seen map (RecordFetch replaces the map, so Incoming keeps them in ticketSeen). PR poll: core/refsync/prpoll.go, pr-poll.json {at, open}; open nil = baseline (no entries); throttle 15 min; error = silent + time written; Exec moved to core/pr (prRun = pr.Exec in cli).
- **2026-12-01 15:52 · Berk** — w-wqnrqn P3+P8 done, commit 0ec7d5186 (code + ticket by path). Verified: gofmt clean, go build ./... exit 0, go vet on the six packages exit 0, go test core/inbox core/refsync core/gitref core/pr with the skip flags exit 0. Kind tests: kinds_test.go (give-back, own give-back records nothing, rejection, new milestone, new epic, roadmap, first fetch records nothing for refs); prpoll_test.go (comment, merged, closed, 15-min throttle, no gh = no entry no error, one look). Open for P5/P6, not done here: sender of gave_back is updated-by (back-by only holds person|lane); new_* entries carry fetch time as At, not the commit time; pr_merged/pr_closed have no From; a PR whose state call keeps failing is asked again every 15 min; core/release/notes/VX6N7V.md line is not written (P6). Not run: internal/cli and internal/tui tests (vet only).
- **2026-12-01 16:06 · Berk** — w-wqnrqn 01.12 P5-P7 (VX6N7V part C): Comms view replaces the banner and the i list. Derived entries are built by inbox.DeriveBoard (core/inbox/derive.go) from this board's tickets, all milestones, the board's terminal lane and the identity test; the TUI (internal/tui/inbox.go loadInbox) and jaira inbox (internal/cli/inbox.go waiting) both call it, so the two lists cannot drift. Acks are by key only, Comms enter/x never ack a ticket's other entries (showDetailWithoutAck skips ackTicket). Chat reads refs on open and on partner/tab change; nothing fetches. Decisions: Notification and Chat tabs use '(N) Notification' '(C) Chat' as written; j/k move the list in the active tab, N/C switch; the ✉ n block is dim at 0. Not done: a TUI test that a derived question appears through the board (the derive kinds are tested in core/inbox and through jaira inbox in internal/cli TestInboxListsAQuestionOnMyTicketFromTheBoardState); the table test records entries per kind, it does not derive each kind in the TUI. Changed an older test: milestone_assign_test now counts only assigned rows, since new_milestone (part B) is a separate row by design (01.12 type 20).
