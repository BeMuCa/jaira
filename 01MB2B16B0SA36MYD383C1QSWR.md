---
id: 01MB2B16B0SA36MYD383C1QSWR
title: "Alte Notifications verschwinden von selbst, die Fristen stehen in den Settings"
status: testing
ready: true
creator: Berk
assignee: Berk
goal: "Die Notifications bleiben ohne Aufraeumen kurz: Gesehenes verschwindet nach 3 Tagen, alles andere nach 30 Tagen, und jede Person kann beide Fristen aendern."
context: |-
  Berk am 30.12.2026: automatisches Loeschen einfuehren, Zeiten in den Settings aenderbar, Standard 3 Tage nach dem Ansehen und 30 Tage nach dem Eintreffen. Ein frueheres Ticket dazu war nicht auffindbar.
  Heute bleibt ein Eintrag stehen, bis man x drueckt; core/inbox/inbox.go kennt nur pruneAfter = 30 Tage. Welche Eintraege das betrifft und ob der Zeitpunkt des Ansehens gespeichert ist, zuerst pruefen: read in inbox.json haelt offenbar die Zeit des Eintrags, nicht die des Ansehens.
  Vorschlag des Teamleads, Berk kann widersprechen: eine Frage oder Abnahme, die noch offen ist, verschwindet nicht, sonst geht eine Aufgabe still verloren.
  Chat-Nachrichten sind nicht gemeint, sie haben eigene Fristen (7 und 28 Tage auf dem Remote, eigene Kopie bleibt).
definition-of-done: "3 Tage nach dem Ansehen oder 30 Tage nach dem Eintreffen verschwindet ein Eintrag, je nachdem, was zuerst kommt; Test mit gestellter Uhr"
tags:
  - tui
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T02:03:57Z
updated-at: 2026-12-30T08:31:17Z
updated-by: Berk
claimed-by: C1QSWR-worker
claimed-at: 2026-12-30T07:57:31Z
outcome-what: "A notification leaves by itself 3 days after it was looked at or 30 days after it arrived, on the board, in jaira inbox and in jaira web alike. Both times are rows in the settings, 0 is never. What is open stays until it is settled."
outcome-why: "Entries stayed until x was pressed, and nothing recorded when one was seen or came in."
outcome-resolves: "core/inbox/expiry.go (Current, Keep), used by Look and by jaira inbox; settings.NotificationLimits. Checked: concurrency (all writes under the inbox lock, three commands at once on a real board), error paths (read-only folder: error, nothing half written; a failed write is tried again), input (no times, times ahead, negative and huge numbers), permissions (file stays private)."
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "ForgetRead went into Keep, one write for all marks; the expiry of derived entries went out again"
test-verdict: "pass: see the next round"
hunt-verdict: "fail: the expiry of a board state came back in another worktree or outlived it (2 blockers, the same class as before)"
round: 3
back-from: testing
back-by: lane
back-count: 2
---

# Alte Notifications verschwinden von selbst, die Fristen stehen in den Settings

## Definition of Done

- [x] 3 Tage nach dem Ansehen oder 30 Tage nach dem Eintreffen verschwindet ein Eintrag, je nachdem, was zuerst kommt; Test mit gestellter Uhr
  proof: core/inbox/expiry_test.go TestCurrentLeavesOutWhatIsOver, TestAnEntryWithoutATimeStartsNow
- [x] Offene Fragen und Abnahmen bleiben, bis sie erledigt sind; danach gelten die Fristen; Test
  proof: core/inbox/expiry_test.go TestWhatIsOpenDoesNotExpire (everything the board implies); a settled question leaves by itself as before (core/inbox/derive.go)
- [x] Beide Fristen stehen in den Settings (S), in Tagen, 0 heisst nie; ungueltige Werte werden erklaert; Test
  proof: internal/tui/noteexpiry_test.go TestSettingsHaveHowLongNotificationsStay
- [x] Ein verschwundener Eintrag kommt nicht als neu zurueck, auch nicht nach jaira fetch; Test
  proof: core/inbox/expiry_test.go TestAnExpiredEntryDoesNotComeBack; internal/cli/web_messages_test.go TestWhatIsOverIsGoneEverywhere
- [x] Board, jaira inbox und jaira web zeigen dasselbe; Test
  proof: internal/cli/web_messages_test.go TestWhatIsOverIsGoneEverywhere; internal/tui/noteexpiry_test.go TestTheBoardDropsWhatIsOver
- [x] Tickets und Nachrichten selbst werden nie geloescht; Test
  proof: internal/cli/web_messages_test.go TestWhatIsOverIsGoneEverywhere (ticket and message are still there)
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/C1QSWR.md
- [ ] seen by a person: the two rows in the settings (S), and that the entry seen 4 days ago and the one arrived 31 days ago are not on the demo board

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] write down when an entry came in and when it was looked at, and one rule in core/inbox for what is over
- [x] board, jaira inbox and jaira web through that rule; expired is remembered apart from acknowledged
- [x] both times in the settings, explained when wrong
- [x] tests with a set clock, over fetches, over all three
- [x] help, docs, release note

## Progress
- **2026-12-30 08:02 · Berk** — found: read in inbox.json is the time of the entry, not of the look, and nothing said when an entry arrived. New there: since, looked, expired. What an older jaira recorded has no times: both start when this version first shows it, never backwards, so nothing unseen vanishes at the update.
- **2026-12-30 08:02 · Berk** — decision (worker 2026-12-30): what stays until settled is a question, a reject request, an acceptance, a step owed after done, a question from a chat, a key not confirmed and the reader's own line on the people list; the teamlead proposed questions and acceptances, the others are open in the same way. 'Pull request ready' and 'milestone done' follow the times.
- **2026-12-30 08:02 · Berk** — decision (worker 2026-12-30): an expired entry is not marked as acknowledged, because acknowledging takes the message it may be about off the remote after 7 days. Chat messages never expire here.
- **2026-12-30 08:02 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 08:02 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 08:03 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 08:06 · Berk** — bughunt: change: blocker: internal/cli/inbox.go:149, internal/cli/web_messages.go:57, internal/tui/inbox.go:103 - class: settings that cannot be read are taken as the default times, and the default then deletes for good (settings.Load drops the error; Keep removes the entry and remembers its key, so repairing the file brings nothing back); examples: both times set to 0 (never), an entry 40 days in the inbox, and settings.json is empty for a moment while an editor saves it, or has a trailing comma, or a wrong type in ANY other field ("fold-empty-lanes": "on"): one look takes the entry away without a word; ran: scratch test through 'jaira inbox' with the empty file and with the wrong type: 1 row before, 'Nothing waiting for you' with the bad file, 0 rows after the good file was back
- **2026-12-30 08:06 · Berk** — bughunt: change: blocker: core/inbox/expiry.go:67 (gone), core/inbox/expiry.go:81 (Keep), internal/cli/inbox.go:149 - class: the times of an entry outlive the state it was about, so when the same state comes again under the same key it is over at once and never shown; keys without a version: pr_ready:<ticket>, milestone_done:<milestone>; also mail:unreadable:<error> and control:failed:<error>, where Expired now stops what Settle promises (box.go:645 'the same thing happening again is news again'). Two ways: (a) gone looks only at Since and Read, never at Expired, on every surface; (b) 'jaira inbox' never fills Upkeep.Gone, so Since stays too for whoever only uses the CLI. Example: ticket done, pr_ready expired after 3 days, ticket sent back to in-progress, looked at, done again: no pr_ready. Before the change it was listed again unless acknowledged; ran: scratch test done -> in-progress -> look -> done: 0 rows with Expired set (looked at through the CLI and through Look), 0 rows with a 40 day old Since through the CLI, 1 row with that Since through Look. The mail/control keys: read only
- **2026-12-30 08:06 · Berk** — hunt report: 2 findings, both change and blockers, as notes here | read whole: core/inbox derive, expiry, inbox, look and their use in box, trust, answering; internal/cli inbox, web_messages; the inbox parts of core/refsync, core/remote, workers_remote; in core/settings, internal/tui settings, inbox and view only the changed parts and what they call | not a finding, for whoever knows the intent: pr_ready (no pull request yet) and unopened_message (still cannot be opened) are open until settled too, but are not in stays() and go after 3 days. Not fully blind: the session that started the hunt passed on the user's request for this feature, and a git show printed the commit subject and the start of the ticket's file name
- **2026-12-30 08:06 · Berk** — bughunt: done at c96d3d096 - first hunt, 2 findings (2 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/inbox/derive.go core/inbox/expiry.go core/inbox/expiry_test.go core/inbox/inbox.go core/inbox/inbox_test.go core/inbox/look.go core/release/notes/C1QSWR.md core/settings/settings.go docs/COMMANDS.md internal/cli/inbox.go internal/cli/web_messages.go internal/cli/web_messages_test.go internal/tui/inbox.go internal/tui/noteexpiry_test.go internal/tui/settings.go internal/tui/view.go
- **2026-12-30 08:07 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 08:12 · Berk** — fixed, two rules: (1) what cannot be read or is no number of days counts as never, because an entry that is over does not come back; (2) when a state the board implied has ended, all its times go, the expiry too, on the board, the page and in jaira inbox alike, so the same state is news when it comes again. 'mail cannot be read here' stays until that is over.
- **2026-12-30 08:12 · Berk** — note: known limit: a ticket sent back and finished again while nobody looked in between is not told apart from one that stayed done, because its key does not say when it was finished. 'What your other computers wrote cannot be read' goes away like the rest and comes back only 30 days after a fetch last met it, as after x.
- **2026-12-30 08:12 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 08:12 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 08:13 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 08:16 · Berk** — bughunt: change: blocker: core/inbox/expiry.go:75 (gone now covers Expired) and :86-92 (Keep deletes it) - class: the inbox file is shared by every worktree of the clone, but "gone for good" is judged from the one worktree that looks (ReadGone, core/inbox/derive.go:194), so one worktree forgets the expiry and the times of an entry another worktree still derives; example: pr_ready expired, the ticket is filed with jaira logbook in worktree A, worktree B still has it in done: a look in A deletes expired+since, the next look in B lists the expired notification again as new, with 30 fresh days, and this repeats with every look in A, so in B it never goes away; before this correction Expired was not dropped. The same path takes a ticket that is open again in one worktree and still done in the older copy of another (read, not run); ran: two worktrees of a scratch repo, jaira inbox in B (expired, "Nothing waiting"), jaira logbook + jaira inbox in A, jaira inbox in B -> "7YSH2D pull request ready: Probe"
- **2026-12-30 08:16 · Berk** — bughunt: change: blocker: core/inbox/expiry.go:71-79 with core/inbox/derive.go:194 - class: an expired key without a hash (pr_ready:<id>, milestone_done:<id>) is only forgotten when a look happens to see the board in between with a ticket changed after the local time of the expiry; otherwise the new event is swallowed for good and never listed; examples: (1) pr_ready expired, the ticket is sent back and done again while no board, page or jaira inbox looked (agents move it by CLI): the new pr_ready is never shown; (2) it was sent back before the expiry but that change is fetched after it: the look at in-progress does not count as gone, and done again shows nothing; the same for a milestone that gets an open ticket whose last change is older than the expiry (read, not run). Nobody acknowledged these. The new test covers only the case with a look in between and a later change. The new entry has a newer At than the expired one, nothing compares them; ran: scratch test in core/inbox with Current+Keep, Expired one hour ago: both cases list 0 entries, the control with a look after a later send-back lists 1
- **2026-12-30 08:16 · Berk** — bughunt: change: core/settings/settings.go:1152 - class: the file is read twice (load, then os.ReadFile) and the two readings can differ, so the guard against a file that is just being saved has a gap of its own; example: settings.json says 0/0 (never), an editor truncates and writes it: load reads it empty and returns the defaults, the second read sees the full text, and 3/30 days apply: what is older expires and does not come back. A save that moves the file away first and then writes it gives the defaults too, as "no file" (read, not run). Not a blocker: the gap is microseconds per save and jaira itself writes the file atomically; one read used for both closes the first case; ran: scratch test with a writer rewriting the same 0/0 file in a loop: 543 of 45156 calls of NotificationLimits returned the defaults
- **2026-12-30 08:16 · Berk** — bughunt: change: core/inbox/expiry.go:27 - class: a fault that every fetch finds again expires while it still lasts, and from then on it is silent; the correction exempts mail:unreadable: only. Same pattern: control:failed: (core/refsync/refsync.go:1894, what the other computers wrote cannot be read) and the RefusedCommand entry "unreadable:<from>" (core/remote/remote.go:448; read, its final key not followed); example: control:failed seen 3 days ago or 30 days old goes away, and RecordFetch keeps refreshing Expired with every failing fetch, so it is never said again. Not a blocker: it was listed for its time, and nothing of it is lost; ran: scratch test in core/inbox: a control:failed entry 31 days old expires, the next RecordFetch with the same key adds 0
- **2026-12-30 08:16 · Berk** — hunt report: 4 findings, all change, 2 of them blockers, as notes on C1QSWR | read whole: core/settings/settings_test.go, core/inbox/expiry.go, inbox.go, look.go, derive.go; read as a diff with callers and callees: core/settings/settings.go, internal/cli/inbox.go, web_messages.go, internal/tui/inbox.go, settings.go and the tests | not checked: the worktree case on a board whose tickets travel on refs (only run with ticket files in both worktrees, no remote); Windows; the package test suites were not run, only scratch tests
- **2026-12-30 08:16 · Berk** — bughunt: done at 8e96dad7b - fix check, 4 findings (4 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/inbox/derive.go core/inbox/expiry.go core/inbox/expiry_test.go core/inbox/inbox.go core/inbox/inbox_test.go core/inbox/look.go core/release/notes/C1QSWR.md core/settings/settings.go core/settings/settings_test.go docs/COMMANDS.md internal/cli/inbox.go internal/cli/web_messages.go internal/cli/web_messages_test.go internal/tui/inbox.go internal/tui/noteexpiry_test.go internal/tui/settings.go internal/tui/view.go
- **2026-12-30 08:17 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-30 08:17 · Berk** — decision (worker 2026-12-30): class: a state the board implies (pull request ready, milestone done) has a key without a version, so a remembered expiry can tell neither the old state from the same one coming again nor one worktree from another; found twice. Root fix: everything the board implies stays until it is settled, like questions and acceptances, and only what was recorded as an event expires. It takes the bookkeeping for derived entries out again. For the person: 'pull request ready' and 'milestone done' therefore leave when the pull request is there or the ticket or milestone is filed, or with x, not by age. The same for a lasting fault (mail or what other computers wrote cannot be read).
- **2026-12-30 08:22 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-30 08:22 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-30 08:22 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-30 08:27 · Berk** — bughunt: change: core/inbox/expiry.go:15 - class: a kind of fault that never expires but that nothing takes away once it is repaired (control:failed:, control:unreadable:; Received.over in core/inbox/box.go:629 answers false for RefusedCommand; mail:unreadable: is fine, Settle removes it). example: control:failed recorded, looked at, the fault is over, a clean fetch settles: the row is still listed 400 days later, until --ack; the comment ("for as long as they last") and docs/COMMANDS.md (an entry leaves 3/30 days after) say otherwise. Not a blocker: no data lost, --ack clears it, as before the change. ran: scratch test Record+MarkRead+Settle+Current at +400 days
- **2026-12-30 08:27 · Berk** — bughunt: change: core/inbox/inbox.go:354 - class: a recorded key that does not tell one occurrence from the next, so its expiry hides the next one (what the fix removed for derived keys). Among the pull request keys only pr_closed:<n> (core/refsync/prpoll.go:168) can repeat; review, assigned and comment keys carry a counter or time. example: PR 7 closed, notice looked at and expired after 3 days, PR reopened and closed again within 30 days of that: Record adds nothing and no row is shown. Not a blocker: the reader was told it is closed and a reopen is never announced; an acked key is hidden the same way since before the change. ran: scratch test Record+MarkRead+Current(+4d)+Keep+Record gives 0 new, 0 waiting; that the poll reports the second close: read
- **2026-12-30 08:27 · Berk** — hunt report: 2 findings, both change, none a blocker, as notes here | read as a diff since 8e96dad7b, plus whole core/inbox/expiry.go, derive.go, chatquestion.go, the state half of inbox.go, NotificationLimits, the callers in cli/tui/web and the writers of entries (refsync, prpoll, mentions, remote, box); tests of inbox, settings, remote pass, and the inbox/settings/mail ones of tui, cli, refsync | not checked: a real forge closing a pull request twice, and Windows. The start message carried user messages that mention notification auto-delete, so the purpose was partly known
- **2026-12-30 08:27 · Berk** — bughunt: done at 4684f75b4 - fix check, 2 findings (2 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/inbox/derive.go core/inbox/expiry.go core/inbox/expiry_test.go core/inbox/inbox.go core/inbox/inbox_test.go core/inbox/look.go core/release/notes/C1QSWR.md core/settings/settings.go core/settings/settings_test.go docs/COMMANDS.md internal/cli/inbox.go internal/cli/web_messages.go internal/cli/web_messages_test.go internal/tui/inbox.go internal/tui/noteexpiry_test.go internal/tui/settings.go internal/tui/view.go
- **2026-12-30 08:31 · Berk** — bughunt: change: core/inbox/expiry.go:25 - class: security notices that are said once expire although nobody ever looked at them, and never come back; stays() exempts new_key and own_line but not first_key and the forged/denied refused_command. core/inbox/box.go:629 still promises 'these are said once and stay until they are acknowledged'. example: the first_key entry 'the first key of eve counts from now on' (firstkey:..., and ownkeys:..., 'these keys count here as other computers of yours ... if one is not yours: distrust', trust.go:484) is written once by trust.go:446, since the key is recorded as known right after; 30 days after the fetch it is gone unread while the key goes on counting. Not a blocker: 30 days is the documented limit, and the keys stay listed in 'jaira people trust <name>'; ran: jaira inbox --json with a first_key and a control:forged entry, since 40 days ago, no looked mark (only new_key listed, both others moved to expired)
- **2026-12-30 08:31 · Berk** — bughunt: change: core/settings/settings.go:1156 - class: a settings file that is there but whose content is out of reach reads as 'no file' when the error is ENOENT, so the defaults 3/30 apply and delete for good, against the function's own rule that nothing is over while the file cannot be read; example: ~/.jaira/settings.json is a symlink (dotfiles) with both days 0 and its target is missing for a moment: one 'jaira inbox' expires every entry past 30 days, and they stay gone when the target is back. os.Lstat tells the two apart. Not a blocker: needs a dangling symlink at the moment of a look, and only entries already past the default age go; ran: jaira inbox with the link intact (3 entries), dangling (1), intact again (1)
- **2026-12-30 08:31 · Berk** — hunt report: secrets hunt, 2 findings, both change, no blocker, both notes on this ticket | read: core/inbox expiry, inbox, look, derive whole, box.go 300-712 and trust.go 440-560, internal/cli inbox and web_messages whole, writeAtomic/KeepOutOfGit/state directory in core/ticket, Path/Update/NotificationLimits in core/settings; internal/tui and docs as diff; tests of the change; inbox.json checked as 0600 under umask 000 | not checked: Windows file rights, the TUI by hand, no test suite run
- **2026-12-30 08:31 · Berk** — secrets hunt: done at 4684f75b4 - 2 findings (2 change, 0 of them blockers); all 12 questions answered
