---
id: 01MASMA07SK7MJ3G0NR74PGXHM
title: Der Chat im Board zeigt alle aktiven Personen des Repos und man kann jeder direkt schreiben
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Unter i > Chat stehen ohne Vorarbeit alle aktiven Personen des Repos mit ihrem jaira-Namen; man waehlt eine, sieht den Verlauf und schreibt ihr."
context: |-
  Heute listet der Chat nur Personen, mit denen es schon Nachrichten gibt (inbox.Partners in core/inbox/chat.go). Ohne Nachricht steht dort 'No messages yet.', und die erste Nachricht geht nur ueber den Befehl 'jaira msg'.
  Verlauf lesen und antworten geht im Board schon, sobald es eine Unterhaltung gibt.
  'jaira people' kennt die aktiven Personen (zugewiesen, angelegt oder committet in den letzten 30 Tagen). Dort steht auch 'github-actions', ein Bot.
  Ausloeser: Wunsch der Person am 26.12.2026. Wartet auf XW8KMC, damit jeder unter seinem selbst gewaehlten Namen erscheint.
  Bekannt: SA3BER (Kollege, in testing) verschluesselt Nachrichten und aendert dieselben Dateien; danach kann man nur Personen schreiben, deren Schluessel bekannt ist.
definition-of-done: "Der Chat listet alle aktiven Personen des Repos unter ihrem people-Namen, auch ohne Nachricht, dazu jeden, mit dem es schon Nachrichten gibt; jede Person einmal, trotz mehrerer Aliase; Test"
tags:
  - tui
blocked-by:
  - 01M9DDXBZQK4W0C3JZADXW8KMC
related: []
follows: 01M8MATJVWTNTWS8075FVX6N7V
commits:
  - d595e9fb9e6af847cdabf8feecb6593e4ec84296
  - 5841172f1d5b1291ed1241b31cd1037962e3f07e
  - 8cc16a057e24ea90b9fe4a9517556abfc8e51a24
  - f108dec042c3cb4f65c4d910a947550cb7aedfc0
created-at: 2026-12-26T16:52:53Z
updated-at: 2026-12-27T03:27:46Z
updated-by: Berk
claimed-by: 4PGXHM-worker
claimed-at: 2026-12-27T02:58:59Z
executed-by: opus-5-6 medium
outcome-what: "Der Chat-Tab listet Partner und alle aktiven Personen (identity.Active, dieselbe Regel wie 'jaira people'), je Person einmal ueber alle Namen der people-Liste; die erste Nachricht geht aus dem Board; die Historie wird erst beim Oeffnen von Comms im Hintergrund gelesen."
outcome-why: "Bisher stand dort nur, mit wem es schon Nachrichten gab; die erste ging nur ueber 'jaira msg'."
outcome-resolves: "DoD 1-5 und 7-9 mit Tests; 6 bleibt fuer die Person. Dritter Jagd-Befund behoben: gelistete Personen fallen nie ueber die E-Mail des Lesers heraus."
review-summary: "The Chat tab of Comms (i, then C) now lists everybody active on the board, not only people a message was already exchanged with: ticket assignees and creators plus commit authors of the last 30 days, each under the name on the people list. People with messages come first, the rest follow dimmed, both by name; the reader and bots are left out. Messages stored under several listed names of one person are read as one conversation and counted together, and an answer goes to the listed name. Names that only an email connects stay separate, because the other side reads its inbox by the people list and the answer would be lost. The rule for who is active moved from the CLI into core/identity.Active, so 'jaira people' follows it too. The git history is read in the background when Comms opens, never at start or reload. An open Chat tab refreshes with each reload, and the selection stays on its person."
review-gaps: |-
  note: edge: fix-now: internal/tui/inbox.go:271 - class: a filter that depends on the people list runs once, when the authors arrive, and drops them for good; somebody under the reader's git email whom a fetch adds to the people list while Comms is open stays missing until Comms is reopened. Fix: keep all authors in chatAuthors and filter in loadChatPeople, with a test that changes the list after the authors came in
  note: limit: an unlisted name under the reader's own git email counts as the reader, and an unlisted name on a ticket stays a second entry beside the listed person; both end with 'jaira people alias'
  note: elsewhere: internal/tui/inbox.go:403 (chatSent, and chatInput as a whole) - one draft serves all conversations, there before this change (8b2702f2f, VX6N7V): a line left with esc for A stands in the composer for B, and a send that lands clears what was typed for B meanwhile; new ticket
test-verdict: "pass: internal/tui whole package, core/identity, core/release, internal/wintrap, the core/role check and internal/cli (people, msg, inbox, name) green; DoD 1-5, 7-9 verified; on a scratch board in a real terminal: first message to a person without history arrives, a send without the remote says 'not sent' and keeps the line, three parallel sends all arrive, a new writer appears in the open tab without a key. DoD 6 left for the person. Whole suite: not run yet"
hunt-verdict: "pass: bughunt done at f108dec04, 1 change, no blocker (shared email plus people list change while Comms is open; heals by reopening), 1 pre-existing from round 1 (one draft line for all conversations; note for the person)"
round: 5
back-from: review
back-by: lane
back-count: 1
review-verdict: "accept: DoD 1-5 and 7-9 are met by the code, the affected tests and a live run of the board; no blocker, one small edge to close (fix-now). DoD 6 is the person's to tick; the whole suite has not been run here"
review-round: 4
review-verdict-gaps: |-
  note: edge: fix-now: internal/tui/inbox.go:271 - class: a filter that depends on the people list runs once, when the authors arrive, and drops them for good; somebody under the reader's git email whom a fetch adds to the people list while Comms is open stays missing until Comms is reopened. Fix: keep all authors in chatAuthors and filter in loadChatPeople, with a test that changes the list after the authors came in
  note: limit: an unlisted name under the reader's own git email counts as the reader, and an unlisted name on a ticket stays a second entry beside the listed person; both end with 'jaira people alias'
  note: elsewhere: internal/tui/inbox.go:403 (chatSent, and chatInput as a whole) - one draft serves all conversations, there before this change (8b2702f2f, VX6N7V): a line left with esc for A stands in the composer for B, and a send that lands clears what was typed for B meanwhile; new ticket
review-check: |-
  1. cd ~/code/X_General/jaira-4PGXHM && go build -o ~/jaira-demo/jaira-4pg ./cmd/jaira && ~/jaira-demo/demo-4pg.sh - a throwaway board is built, and a line 'Afterwards, what Mia received: bash ...' is printed; copy it
  2. press enter, then i, then C - the chat lists Bob once, grace with '1 new', and Mia Müller dimmed; neither ada nor github-actions is there
  3. wait 40 seconds without a key - aaron appears with '1 new', and the selection is still on Bob
  4. move down to Mia Müller - the right side says 'No messages with this person yet.'
  5. (seen by a person) press enter twice, type hello, press enter - 'sent' shows, and hello stands in the conversation
  6. press esc three times, then q, and run the copied line - Mia's inbox shows hello from ada
stop-after-fix: "true"
---

# Der Chat im Board zeigt alle aktiven Personen des Repos und man kann jeder direkt schreiben

## Definition of Done

- [x] Der Chat listet alle aktiven Personen des Repos unter ihrem people-Namen, auch ohne Nachricht, dazu jeden, mit dem es schon Nachrichten gibt; jede Person einmal, trotz mehrerer Aliase; Test
  proof: internal/tui/inbox_test.go TestTheChatListsEverybodyActiveOnce; core/identity/active.go Active; internal/tui/inbox.go loadChatPeople
- [x] Man selbst und Bots wie github-actions stehen nicht in der Liste; Test
  proof: internal/tui/inbox_test.go TestTheChatListsEverybodyActiveOnce, TestTheReadersEmailHidesNoListedPerson; core/identity/active_test.go bots; internal/cli/people_active_test.go
- [x] Eine Person ohne Verlauf laesst sich waehlen und anschreiben, die erste Nachricht kommt bei ihr an; Test
  proof: internal/tui/inbox_test.go TestTheFirstMessageGoesOutFromTheChat
- [x] Wer ungelesene Nachrichten geschickt hat, ist in der Liste mit Anzahl erkennbar; Test
  proof: internal/tui/inbox_test.go TestSomebodyNewAppearsInTheOpenChat, TestTheNamesOfOnePersonAreOneConversation (2 new), TestALongNameDoesNotPushTheConversationOut
- [x] Release-Notiz in core/release/notes/<HANDLE>.md; Hilfe (?) stimmt
  proof: core/release/notes/4PGXHM.md; internal/tui/view.go help line i
- [ ] seen by a person: im Chat eine Person ohne Verlauf waehlen, schreiben, senden
- [x] Ein Name, der nur auf Commits mit der GitHub-noreply-Adresse einer Person der people-Liste steht, erscheint nicht als zweite Person; Nachrichten auf den Refs aller people-Aliase einer Person stehen in einer Unterhaltung; was nur eine E-Mail verbindet, wird nicht zusammengelegt (verlorene Nachricht schlimmer als doppelter Name); Test
  proof: core/identity/active_test.go TestActiveNamesEachPersonOnce; internal/tui/inbox_test.go TestTheNamesOfOnePersonAreOneConversation, TestAnAnswerGoesToTheNameThatWrote
- [x] Eine neue Person mit erster Nachricht erscheint im offenen Chat-Tab mit dem naechsten Reload, ohne Taste, und die Auswahl bleibt wo sie war; Test
  proof: internal/tui/inbox_test.go TestSomebodyNewAppearsInTheOpenChat
- [x] Start und Reload des Boards lesen keine git-Historie; gemessen
  proof: internal/tui/inbox_test.go TestTheHistoryIsReadWhenCommsOpens; Messung in der Notiz

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] activePeople aus internal/cli/people.go nach core/identity ziehen (Active), Bots und gleiche E-Mail darin loesen, cli darauf umstellen
- [x] Historie per tea.Cmd beim Oeffnen von Comms lesen
- [x] loadChat: Personenliste aus Partnern und Aktiven, je Person ein Eintrag ueber alle Alias-Slugs; Reload im offenen Chat frischt die Liste auf
- [x] Darstellung: Name, Anzahl, gedimmt ohne Unterhaltung, Spaltenbreite begrenzt
- [x] Tests, Release-Notiz, Hilfe, README, COMMANDS
- [x] Start und Reload messen

## Progress
- **2026-12-27 02:09 · Berk** — Aus 571PM3 mitnehmen: die erste Nachricht einer neuen Person erhoeht den Chat-Zaehler, aber ein schon offener Chat-Tab listet sie erst nach einer Pfeiltaste oder C. Hier mit loesen, die Liste wird ohnehin umgebaut. Seit 27.12. gilt: gelesen ist, wessen Unterhaltung die Auswahl zeigt; die Auswahl beim Oeffnen darf deshalb nicht unbemerkt Ungelesenes schlucken.
- **2026-12-27 02:59 · Berk** — Offene Entscheidungen, selbst geklaert: (1) Reihenfolge: zuerst Personen mit Unterhaltung, dann die uebrigen gedimmt, je alphabetisch. (2) Bots und doppelte git-Namen werden in der einen gemeinsamen Regel (identity.Active) aussortiert, also auch in 'jaira people'. (3) Die git-Historie wird erst beim Oeffnen von Comms im Hintergrund gelesen, nie beim Start oder Reload. (4) Wer beim offenen Chat gewaehlt ist, bleibt in der Liste stehen, damit die Auswahl nie von selbst auf eine Person mit Ungelesenem rutscht.
- **2026-12-27 03:08 · Berk** — Gemessen an einem Klon dieses Repos (290 Tickets, 803 Commits in 30 Tagen): Start 228 ms und Reload 20 ms lesen keine Historie; Historie im Hintergrund beim Oeffnen von Comms 10 ms; Reload mit offenem Chat 27 ms (+6,5 ms fuer die Personenliste); ein Pfeiltastendruck 7 ms.
- **2026-12-27 03:08 · Berk** — Grenze: wer unter einem fremden git-Namen MIT fremder E-Mail committet, bleibt eine zweite Person, bis 'jaira people alias <name> <git-name>' ihn zuordnet. In diesem Repo betrifft das 'Alex Sacharov' (GitHub-Merges von Sascha). 'Berk Calabakan' faellt dagegen von selbst auf Berk, weil dieselbe E-Mail auch unter BeMuCa committet.
- **2026-12-27 03:08 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 03:09 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 03:09 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 03:09 · Berk** — waiting: bug hunt (Subagent) since 04:09
- **2026-12-27 03:11 · Berk** — bughunt: change: blocker: core/identity/active.go:38 - class: only commit authors are resolved to a person by email; the same unlisted name coming from a ticket (active.go:38-41, assignee and creator) or from an inbox ref (internal/tui/inbox.go:618-636, chatPerson holds only names on the people list) is not, so one person stands in the list twice and their messages in two conversations. Examples, list "Berk: BeMuCa", commits by BeMuCa and "Berk C" under one email: (a) a ticket created by "Berk C" gives active [Berk, Berk C, guest], without the ticket [Berk, guest]; (b) messages on the refs of "Berk C" and BeMuCa give chat [Berk, berk-c], two conversations; (c) a ticket assigned to an email, b@x.test, gives [b@x.test, Berk] although commits with it belong to Berk, and for an unlisted author [g@x.test, guest]. By reading, not run: with the reader being Berk, (a) lists the reader themselves. (a) and (c) reach "jaira people", too. Blocker: the definition of done asks for git names of one email to be one person, messages included. ran: scratch tests on Active and on the chat model (go test ./core/identity, ./internal/tui) in a copy of d595e9fb9
- **2026-12-27 03:11 · Berk** — bughunt: pre-existing: internal/tui/inbox.go:406 - class: one draft (chatInput) and one status serve all conversations, and the end of a send clears whatever stands there; example: send to A, esc esc, move to B and type while the send is still on its way: when it lands the text typed for B is gone and "sent" shows under B. Also, a draft for A left with esc stands in the line for B after moving, and enter sends it to B (read). blame: 8b2702f2f (VX6N7V, before the ticket); ran: scratch test on the chat model (input "hello for second" is "" after chatSentMsg)
- **2026-12-27 03:11 · Berk** — hunt report: 2 findings, 1 change (blocker) and 1 pre-existing, both as notes here | read whole: core/identity/active.go, internal/cli/people.go, internal/tui/inbox.go, their callees in core/identity, core/people and core/inbox/chat.go, and the two active tests; read only as diff and call path: internal/tui/model.go, internal/tui/view.go, internal/tui/inbox_test.go, README.md, docs/COMMANDS.md (not in files: below, so not read whole) | not checked: a real send over a network remote, and a live terminal. The hunter saw the ticket text before the hunt, by a jaira show run too early, so the eyes were not quite fresh
- **2026-12-27 03:11 · Berk** — bughunt: done at d595e9fb9 - 2 findings (1 change, 1 pre-existing) in 3 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/identity/active.go core/identity/active_test.go core/release/notes/4PGXHM.md internal/cli/people.go internal/cli/people_active_test.go internal/tui/inbox.go
- **2026-12-27 03:12 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 03:14 · Berk** — Warum Known: die Zuordnung ueber die E-Mail liegt jetzt in einer angereicherten Kopie der people-Liste (identity.Known), die Tickets, Commits und Nachrichten-Refs gleich benutzen. Vorher loeste nur die Commit-Schleife E-Mails auf. Die Kopie wird nie zurueckgeschrieben.
- **2026-12-27 03:14 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 03:14 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 03:14 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 03:14 · Berk** — waiting: bug hunt Runde 2 (Subagent) since 04:14
- **2026-12-27 03:16 · Berk** — bughunt: change: blocker: internal/tui/inbox.go:619 (identity.Known, core/identity/active.go:29) - class: only the chat list resolves a name to a person by commit email; the inboxes a computer reads and the name it acts under (identity.Aliases/Current, used by refsync and the chat's own 'mine') do not, so wherever only the commit email ties two names together, messages get lost. Examples: (a) list 'Sascha: alexander', commits by alexander and 'Alex Web' under one email; 'Alex Web' writes, the board shows it under Sascha, the answer says 'sent' but goes to Sascha's inbox only, and the computer of 'Alex Web' reads just 'Alex Web' and its email: 0 messages. At d595e9fb9 the answer went to 'Alex Web' (read). (b) reader ada, unlisted 'guest' commits under an email ada-laptop also uses (shared container, or a second computer); guest's message folds into ada, who is never listed: the conversation vanishes and Chat stays at 1 with no way to read it. (c) reader acts as unlisted 'Berk C', list 'Berk: BeMuCa', same email: the list shows the reader themselves as Berk. Hits people without a listed name on that computer. ran: scratch tests on the chat model and on Known/Active in a copy of 5841172f1 (a: received 0; b: people [aaron berk], block C1; c: [Berk, Berk C])
- **2026-12-27 03:16 · Berk** — hunt report: 1 finding, change (blocker), as a note here; no pre-existing one | nothing read whole: follow-up hunt, all changed files read as the diff since d595e9fb9, plus their callees in core/people, core/identity and core/inbox | not checked: a send over a network remote, a live terminal, two real computers (the second one was a scratch git config with the same people list). The hunter saw the full ticket text before the hunt, by a jaira show run too early, so the eyes were not fresh
- **2026-12-27 03:16 · Berk** — bughunt: done at 5841172f1 - 1 finding (1 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/identity/active.go core/identity/active_test.go core/release/notes/4PGXHM.md docs/COMMANDS.md internal/cli/people.go internal/cli/people_active_test.go internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-27 03:17 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 03:17 · Berk** — decision (worker 2026-12-27): Eine verlorene Nachricht ist schlimmer als ein doppelter Name. Was nur eine Commit-E-Mail verbindet, wird deshalb nie zu einer Unterhaltung zusammengelegt, und ein Name auf einem Ticket bleibt stehen: unter ihm liest vielleicht ein Computer. Verbunden wird nur ueber die people-Liste, dieselbe Quelle, nach der der Empfaenger liest. Die E-Mail blendet nur noch reine Commit-Namen aus, und nur bei GitHubs noreply-Adresse (gehoert genau einem Konto). identity.Known faellt weg. Damit gilt der Befund der ersten Jagd (Tickets und Refs ueber E-Mail aufloesen) als bewusst nicht gemacht.
- **2026-12-27 03:19 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 03:19 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 03:19 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 03:19 · Berk** — waiting: bug hunt Runde 3 (Subagent) since 04:19
- **2026-12-27 03:20 · Berk** — bughunt: change: blocker: internal/tui/inbox.go:269 - class: every recent commit carrying the reader's git email is taken for the reader's own, without looking at the name on it, so somebody else who commits under a shared email (container, shared machine) is missing from the chat, even when the people list names them; example: reader ada, git email dev@container.test, list 'Sascha: alexander', commits by alexander and unlisted 'guest' under that email: 'jaira people' (identity.Active) gives [ada guest mia Sascha], the chat lists mia but neither Sascha nor guest. Hits only people without a ticket on the board and without messages with the reader; they cannot be written to from the board. Blocker because the definition of done asks for all active people. Contradicts active.go:73-76 and its test 'an email others may share says nothing'. blame: 8cc16a057; ran: scratch test on the chat model in a copy of 8cc16a057 (go test ./internal/tui)
- **2026-12-27 03:20 · Berk** — hunt report: 1 finding, change (blocker), as a note here; no pre-existing one | nothing read whole: follow-up hunt, the changed files read as the diff since 5841172f1 (README.md, docs/COMMANDS.md, internal/cli/people_active_test.go, internal/tui/model.go and internal/tui/view.go have none), plus their callees in core/people, core/identity, core/inbox and core/gitrepo | not checked: a send over a network remote, a live terminal, two real computers. The hunter saw the full ticket text before the hunt, by a jaira show run too early, so the eyes were not fresh
- **2026-12-27 03:20 · Berk** — bughunt: done at 8cc16a057 - 1 finding (1 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/identity/active.go core/identity/active_test.go core/release/notes/4PGXHM.md docs/COMMANDS.md internal/cli/people.go internal/cli/people_active_test.go internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-27 03:21 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 03:21 · Berk** — Zur decision oben: ein Name, den die people-Liste kennt, steht immer im Chat, auch unter der git-E-Mail des Lesers. Bewusst so gelassen: ein UNBEKANNTER Name unter der eigenen git-E-Mail gilt als man selbst (anderer Rechner). Wer sich mit Fremden eine E-Mail teilt und auf keiner Liste steht, fehlt im Chat, bis er schreibt, ein Ticket hat oder seinen jaira-Namen waehlt; 'jaira msg' erreicht ihn.
- **2026-12-27 03:22 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 03:22 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 03:22 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 03:22 · Berk** — waiting: bug hunt Runde 4 (Subagent) since 04:22
- **2026-12-27 03:23 · Berk** — bughunt: change: internal/tui/inbox.go:271 - class: the recent authors are filtered once, when they arrive, by the people list of that moment, and the dropped ones are gone for as long as Comms stays open, while the list itself is read again on every fetch (internal/tui/model.go:1336); example: reader and alexander commit under dev@container.test, Comms is open, a fetch brings "Sascha: alexander" - Sascha stays missing from the chat, also after a reload, until Comms is closed and opened again. An edge, not a blocker: it needs a shared email plus a list change while Comms is open, heals by reopening, and somebody who writes shows up through their message anyway. Filtering in loadChatPeople instead of on arrival would cover it. blame: f108dec04 (the list check); ran: scratch test on the chat model in a copy of f108dec04 (after the list change [berk], after reopening [berk Sascha])
- **2026-12-27 03:23 · Berk** — hunt report: 1 finding, change, not a blocker, as a note here; no pre-existing one | nothing read whole: follow-up hunt, only internal/tui/inbox.go and internal/tui/inbox_test.go changed since 8cc16a057, read as the diff plus the callees in core/people, core/identity and internal/tui/model.go | not checked: a send over a network remote, a live terminal, two real computers. The hunter saw the full ticket text before the hunt, by a jaira show run too early, so the eyes were not fresh
- **2026-12-27 03:23 · Berk** — bughunt: done at f108dec04 - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/identity/active.go core/identity/active_test.go core/release/notes/4PGXHM.md docs/COMMANDS.md internal/cli/people.go internal/cli/people_active_test.go internal/tui/inbox.go internal/tui/inbox_test.go internal/tui/model.go internal/tui/view.go
- **2026-12-27 03:24 · Berk** — Vorfuehrung fuer die Abnahme: ~/jaira-demo/demo-4pg.sh (Wegwerf-Board, Binary ~/jaira-demo/jaira-4pg aus f108dec04). Enter oeffnet das Board, dann i, C. Bob (zwei git-Namen) steht einmal da, github-actions nicht, Mia Mueller gedimmt ohne Verlauf. 40 Sekunden nach dem Oeffnen schreibt aaron zum ersten Mal und erscheint von selbst. Das Skript druckt den Befehl, der zeigt, was bei Mia ankam.
- **2026-12-27 03:24 · Berk** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 03:24 · Berk** — waiting: review (frischer Subagent) since 04:24
- **2026-12-27 03:27 · Berk** — review: done at f108dec04
- **2026-12-27 03:27 · Berk** — review: fix-now: internal/tui/inbox.go:271 - filter the reader's own unlisted names out of the recent authors in loadChatPeople instead of once on arrival, so a people-list change that a fetch brings while Comms is open takes effect; add a test for it
- **2026-12-27 03:27 · Berk** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 03:27 · Berk** — stop-after-fix gesetzt: der fix-now-Punkt der Review ist ein kleiner Umzug eines Filters, ohne Lock und ohne Parser.
