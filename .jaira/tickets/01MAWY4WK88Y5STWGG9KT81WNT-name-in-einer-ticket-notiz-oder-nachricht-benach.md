---
id: 01MAWY4WK88Y5STWGG9KT81WNT
title: "@Name in einer Ticket-Notiz oder Nachricht benachrichtigt die Person"
status: testing
ready: true
creator: alex
assignee: alex
goal: "Wer jemanden mit @Name nennt, erreicht die Person: sie sieht es in ihren Notifications und springt von dort an die Stelle."
context: |-
  Alex am 2026-12-27/28: '@Name' soll dazukommen, damit die Person eine Benachrichtigung bekommt.
  Heute zeigt @ in einer Nachricht nur auf ein Ticket oder einen Milestone (inbox.Mentions in core/inbox/chat.go, chatMentions in internal/tui/inbox.go); Taste m oeffnet es. In Ticket-Notizen bedeutet @ nichts.
  Eine Nachricht geht an genau eine Person; wer darin genannt wird, bekommt den verschluesselten Text nicht zu sehen und darf ihn auch nicht bekommen.
  Der Chat ist von Berk; Berk aendert gerade internal/tui/inbox.go (CN3SY9, BKHK32), darum erst danach.
  Der Repo-Text ist oeffentlich, wo das Repo es ist: auf GitHub loest '@name' in Commits und PRs eine Mail an fremde Konten aus.
definition-of-done: "'@Name' in einer Ticket-Notiz, mit dem jaira-Namen oder einem Alias der Person, gibt ihr nach dem naechsten Fetch genau einen Eintrag in Comms und 'jaira inbox', der das Ticket oeffnet; Test"
tags:
  - tui
  - cli
blocked-by: []
related:
  - 01M8MATJVWTNTWS8075FVX6N7V
  - 01MAWXXZJE43GEMB8F5XBDA5BZ
  - 01MAWXY73RWAJD8WH1M33RYR2E
commits: []
created-at: 2026-12-27T23:42:35Z
updated-at: 2026-12-28T07:28:31Z
updated-by: alex
claimed-by: NVV6MG-3990300
claimed-at: 2026-12-28T06:18:19Z
executed-by: opus-5-6 medium
outcome-what: "@Name in einer Ticket-Notiz gibt der Person beim naechsten Fetch genau einen Eintrag (Kind mentioned, Abschnitt MENTIONS), der das Ticket oeffnet. In einer Nachricht ist @Name farbig und m (im Web ein Klick) oeffnet die Unterhaltung. Beim Tippen schlaegt der Chat im Terminal nach @ Personen, Milestones und Tickets vor."
outcome-why: "Der Genannte erkennt sich selbst beim Fetch: kein neuer Ref, kein Text an Dritte. Verglichen wird mit dem zuletzt gesehenen Stand des Tickets, darum bleiben alte Notizen still. Geprueft: Nebenlaeufigkeit (Schluessel aus der Notiz, Schreiben unter der Inbox-Sperre), Fehlerpfade (People-Liste oder alter Stand nicht lesbar), ungewoehnliche Eingaben (Leerzeichen, CRLF, offene Code-Bloecke, Adressen, URLs), Rechte (im Web oeffnet nur eine gelistete Person eine Unterhaltung)."
outcome-resolves: "Wer mit @Name genannt wird, sieht es in Comms, jaira inbox und jaira web und springt zum Ticket."
review-summary: "none"
round: 5
back-from: testing
back-by: lane
back-count: "0"
review-gaps: "Runde 4: nichts zu entfernen. Die Regel, wo ein Name endet, steht in Go (nameEnds) und in text.ts (personAt), weil die Seite den Text selbst schneidet."
test-verdict: "pass: Runde 3: Tests zu core/inbox, core/refsync, internal/tui, internal/cli, wintrap, role RC=0; Web build, check und Tests RC=0. DoD 1-6 im Baum geprueft. Mit dem Binary an zwei Klonen: @Alias gibt eine Zeile, erneutes Lesen keine zweite; zwei gleichzeitige Notizen kommen beide an; Name in Liste nach Ueberschrift gefunden; Adresse, Unbekannte und eigener Name still; ohne Remote endet jaira inbox mit 1 und die Erwaehnung kommt nach. Offen: ganze Suite nicht gelaufen."
hunt-verdict: "fail: bughunt done at fc643a1ce, 3 change (1 Blocker: Notiz ohne ihren Listenpunkt gelesen)"
---

# @Name in einer Ticket-Notiz oder Nachricht benachrichtigt die Person

## Definition of Done

- [x] '@Name' in einer Ticket-Notiz, mit dem jaira-Namen oder einem Alias der Person, gibt ihr nach dem naechsten Fetch genau einen Eintrag in Comms und 'jaira inbox', der das Ticket oeffnet; Test
  proof: core/refsync/mentions_test.go TestANoteThatNamesMeIsOneEntry; internal/tui/chatmention_test.go TestEnterOnAMentionOpensTheTicket
- [x] Wer sich selbst nennt, ein unbekannter Name, eine E-Mail-Adresse und ein @ in einem Code-Block loesen nichts aus; Test
  proof: core/inbox/mention_test.go TestNamedPeople; core/refsync/mentions_test.go TestWhatIsNoMentionRecordsNothing
- [x] In einer Nachricht ist @Name hervorgehoben und oeffnet die Unterhaltung mit der Person; der Text der Nachricht geht an niemand anderen; Test
  proof: internal/tui/chatmention_test.go TestANameInAMessageIsMarkedAndOpensTheChat, TestAMessageGoesToNobodyItNames; internal/cli/web_messages_test.go TestAMessageNamesAPerson
- [x] Beim Schreiben schlaegt der Chat nach @ die Personen, Tickets und Milestones vor; Test
  proof: internal/tui/chatmention_test.go TestTypingAnAtSuggests
- [x] Eine alte Notiz, die schon vor dem Update dastand, meldet sich nicht nachtraeglich; Test
  proof: core/refsync/mentions_test.go TestANoteFromBeforeTheUpdateStaysSilent
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/T81WNT.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 23:45 · alex** — Alex 2026-12-28: nicht auf Berk warten. Ist Berk mit CN3SY9/BKHK32/JAS3WT zuerst auf master, mischen wir ein, sonst Berk. Darum: Aenderungen an internal/tui/inbox.go klein halten, Neues in eigene Dateien.
- **2026-12-28 06:17 · alex** — Teamlead 2026-12-28: der Zweig steht auf feat/bda5bz (72ead247b), das in signoff auf Alex' eigenen Blick wartet; blocked-by ist darum geloest. Kommt erst nach BDA5BZ nach master. Seit 3RYR2E gibt es die Seite Messages in jaira web: der Eintrag fuer eine Erwaehnung kommt aus core/inbox und steht damit in Comms, 'jaira inbox' und im Web; Vorschlaege beim Tippen (DoD 4) nur im Terminal, das Web bekommt ein eigenes Ticket, falls es mehr als wenige Zeilen sind. Neues in eigene Dateien, Berk aendert internal/tui/inbox.go.
- **2026-12-28 06:18 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 06:22 · alex** — Keine offene Frage an eine Person. Selbst entschieden: (1) Erwaehnt wird, wer auf der People-Liste steht (Name oder Alias, auch mit Leerzeichen, laengster Name gewinnt) oder ein eigener Alias des Lesers ist. (2) Erkannt wird beim Fetch auf dem Rechner des Genannten (refsync), nicht beim Schreiben: kein neuer Ref, kein Text an Dritte. (3) Alte Notizen: verglichen wird mit dem Stand, den der Klon zuletzt sah; ohne diesen Stand gilt der Zeitpunkt des ersten Fetch nach dem Update (Seen-Schluessel mentions:since). (4) Quittierte Erwaehnungen werden nie vergessen, sonst meldet ein zurueckgeholtes Ticket sie nach 30 Tagen erneut. (5) @Name in einer Nachricht wird auch in jaira web zum Link; die Vorschlaege beim Tippen nur im Terminal (Teamlead).
- **2026-12-28 06:47 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 06:47 · alex** — critique: internal/tui/chatmention.go chatRefsOf: das Einfaerben in renderChat sucht bei jedem Tastendruck fuer jede Nachricht mit @ auch alle Tickets und Milestones ab und wirft sie weg; nur die Personen suchen, Tickets und Milestones erst in openMention dazunehmen
- **2026-12-28 06:47 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 06:48 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 06:49 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 06:49 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 06:49 · alex** — waiting: bug hunt (Agent bughunt T81WNT) since 06:49
- **2026-12-28 06:58 · alex** — bughunt: change: blocker: core/refsync/mentions.go:47 - class: a note with a markdown heading of level 2 is cut there, everything after it is never searched for names (ticket.Notes, core/ticket/body.go:144, ends the Progress section at the first "\n## "; that reader is older, the call that relies on it for mentions is new); example: jaira note <id> with text "status", blank line, "## Question", "@grace which one?" gives grace no entry, while the same @grace without the heading does; ran: go test -overlay probe in core/refsync, TestProbe (0 entries, control 1)
- **2026-12-28 06:58 · alex** — bughunt: change: blocker: core/inbox/mention.go:135 - class: withoutCode does not know markdown lists, so text of a list counts as code and the person named there is never told; (a) a line indented by 4 spaces after a blank line is an indented block even inside a list item, examples: "- one", blank line, "    - @grace which one?" and "1. one", blank line, "    @grace please look"; (b) one backtick nobody closes pairs with one in the next list item, example: "- set `x" newline "- @grace look at `y`"; all three are no code in markdown; ran: go test -overlay probe in core/refsync, TestProbe (0 entries each, control 1)
- **2026-12-28 06:58 · alex** — bughunt: change: core/inbox/mention.go:113 and :99 - class: a name with an underscore or a dash directly at it is no mention, also where that is markdown emphasis or a dash, not a word; the rule is repeated in core/web/ui/src/pages/messages/model/text.ts personAt; example: "_@grace_ look" and "-@grace" record nothing, "*@grace* look" does; ran: go test -overlay probe in core/refsync, TestProbe
- **2026-12-28 06:58 · alex** — bughunt: change: core/refsync/mentions.go:87 - class: a mention on a ticket this clone never saw is dropped when the note is older than the first fetch after the update (mentions:since), though core/release/notes/T81WNT.md says only notes fetched before the update stay silent; example: grace updates jaira after two days without a fetch, a ticket created yesterday with "@grace look" arrives with that first fetch and she is not told; the same for a note written offline before her first fetch and pushed after it; ran: go test -overlay probe in core/refsync, TestProbeOffline (note dated 5 minutes before the first fetch, 0 entries)
- **2026-12-28 06:58 · alex** — bughunt: change: internal/tui/chatmention.go:112 - class: chatPickOff is one position for all chats and is compared before anything is typed; example: esc closes the list for "@be" in the chat with grace, then in the chat with berk a draft with its @ at the same place opens without suggestions; read (chatPickOff is set in keySuggest and reset only in typedOn, neither loadChat nor openChatPartner touch it)
- **2026-12-28 06:58 · alex** — hunt report: 5 findings, 5 change (2 blockers), notes on T81WNT | read whole: core/inbox mention.go inbox.go look.go chat.go slug.go rows.go, core/refsync/mentions.go, internal/tui chatmention.go inbox.go (from the state part on), internal/cli inbox.go web_messages.go, web text.ts ChatView.svelte MessagesPage.svelte; core/refsync/refsync.go only the fetch, seen, pull and rewrite paths; internal/tui/model.go, core/web/messages.go, types.ts, the tests and docs/COMMANDS.md only as a diff | not checked: the rest of refsync.go and model.go; the built page in ui/dist was not compared with its sources; the existing test suites were started here but did not finish on the loaded machine, their result is not known to this hunt; the chatPickOff finding is read, not run
- **2026-12-28 06:58 · alex** — correction of line numbers in the hunt notes above, at 639dfbeab: the notes are read at core/refsync/mentions.go:48; the indented block is core/inbox/mention.go:184 and the backtick pairs :148; the underscore and dash rule is :117 and :102; the drop by mentions:since is core/refsync/mentions.go:77
- **2026-12-28 06:58 · alex** — bughunt: done at 639dfbeab - 5 findings (5 change, 2 of them blockers, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; core/refsync/refsync.go, internal/tui/model.go and core/web/messages.go were read only in part and are left out here; files: core/inbox/inbox.go core/inbox/look.go core/inbox/mention.go core/inbox/mention_test.go core/refsync/mentions.go core/refsync/mentions_test.go core/release/notes/T81WNT.md core/web/ui/src/entities/message/model/types.ts core/web/ui/src/pages/messages/model/messages.test.ts core/web/ui/src/pages/messages/model/text.ts core/web/ui/src/pages/messages/ui/ChatView.svelte core/web/ui/src/pages/messages/ui/MessagesPage.svelte docs/COMMANDS.md internal/cli/inbox.go internal/cli/web_messages.go internal/cli/web_messages_test.go internal/tui/chatmention.go internal/tui/chatmention_test.go internal/tui/inbox.go
- **2026-12-28 06:59 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 07:07 · alex** — Runde 2: Ueberschrift '## ' in einer Notiz wird beim Schreiben um zwei Leerzeichen eingerueckt (AppendNote), das heilt auch das Zerteilen der Notiz durch die naechste. Nur eingerueckter Text gilt nicht mehr als Code: von Listen nicht zu unterscheiden, und eine verlorene Nennung wiegt schwerer als eine zu viel. Unterstrich und Strich vor oder nach dem Namen sind Betonung, ausser ein Wort fuehrt darauf hin. chatPickOff gilt je Unterhaltung. Befund 4 (Ticket, das dieser Klon nie sah, mit Notiz von vor dem ersten Fetch nach dem Update) bleibt so: DoD 5 verlangt Stille, es betrifft nur diesen einen Fetch; die Release-Notiz sagt es jetzt genau.
- **2026-12-28 07:07 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 07:07 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 07:07 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 07:07 · alex** — waiting: second bug hunt (Agent bughunt T81WNT) since 07:07
- **2026-12-28 07:15 · alex** — bughunt: change: blocker: core/inbox/mention.go:131 and :174 - class: a code fence is read without the list item or quote it stands in, so valid markdown opens and closes blocks at the wrong place and the person named after it is never told; (a) inside an open fence a line that only looks like a fence behind "- ", "1. " or "> " closes it, though it is content; example: "```diff" newline "- ```" newline "```" newline "@grace which one?" gives no name, and "```md" newline "1. ```" newline "@grace" newline "```" names grace out of code; (b) a fence opened in a list item or quote ends with that item or quote, here it runs to the end of the note; examples: "- ```" newline "  code" newline "- @grace look" and "> ```" newline "> code", blank line, "@grace look" give no name; all four were right at 639dfbeab; ran: go test -overlay probe of NamedPeople in core/inbox, on 10b728d74 and with mention.go of 639dfbeab
- **2026-12-28 07:15 · alex** — bughunt: change: core/inbox/mention.go:132 - class: newBlock takes the wrong lines for the start of a block, so a backtick nobody closes pairs with one of another block, or a code span is cut in two; (a) the start of a quote is missing; example: "set `x" newline "> @grace look at `y`" gives no name (the same at 639dfbeab); (b) any line starting with # counts as a heading, also "#79"; examples: "see `foo" newline "#79` and @grace look at `x`" gives no name, "`a" newline "#79 @grace`" names grace out of code (both right at 639dfbeab); ran: the same go test -overlay probe
- **2026-12-28 07:15 · alex** — bughunt: change: core/inbox/mention.go:96 - class: a sign after the name is looked past by one character only, so a longer word that goes on after two signs counts as the name; the same rule is in core/web/ui/src/pages/messages/model/text.ts:15; example: "@grace__dev" names grace (it did not at 639dfbeab), "@grace--dev" does too (as before this round); ran: the same go test -overlay probe, text.ts read
- **2026-12-28 07:15 · alex** — hunt report: 3 findings, 3 change (1 blocker), notes on T81WNT | read whole: core/ticket/body.go, core/web/messages.go (new to the list); read as a diff since 639dfbeab: core/inbox/mention.go, mention_test.go, core/refsync/mentions_test.go, core/release/notes/T81WNT.md, web text.ts and messages.test.ts, internal/tui/chatmention.go, chatmention_test.go; the other listed files have no change since | not checked: core/refsync/refsync.go and internal/tui/model.go were read only in part (fetch, seen and pull paths; the chat fields) and are left out of files:; the built page in ui/dist was only checked to hold the new rule before the @; the core/refsync and core/ticket suites were started and stopped unfinished, another run of core/refsync was going on this machine, so their result is not known to this hunt
- **2026-12-28 07:15 · alex** — bughunt: done at 10b728d74 - 3 findings (3 change, 1 of them a blocker, 0 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; core/refsync/refsync.go and internal/tui/model.go were read only in part and are left out here; files: core/inbox/inbox.go core/inbox/look.go core/inbox/mention.go core/inbox/mention_test.go core/refsync/mentions.go core/refsync/mentions_test.go core/release/notes/T81WNT.md core/ticket/body.go core/web/messages.go core/web/ui/src/entities/message/model/types.ts core/web/ui/src/pages/messages/model/messages.test.ts core/web/ui/src/pages/messages/model/text.ts core/web/ui/src/pages/messages/ui/ChatView.svelte core/web/ui/src/pages/messages/ui/MessagesPage.svelte docs/COMMANDS.md internal/cli/inbox.go internal/cli/web_messages.go internal/cli/web_messages_test.go internal/tui/chatmention.go internal/tui/chatmention_test.go internal/tui/inbox.go
- **2026-12-28 07:16 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 07:16 · alex** — Runde 3, an der Ursache: das selbst geschriebene Erkennen von Markdown-Code (fence, newBlock, backticks) ist weg; core/inbox liest Code-Bloecke jetzt mit dem CommonMark-Parser github.com/yuin/goldmark (reines Go, keine weiteren Abhaengigkeiten, derselbe, den das in docs/STACK.md erwogene glamour benutzt). Jede eigene Regel brachte in zwei Runden die naechste Ausnahme. Neue Abhaengigkeit: bei der Abnahme ansehen. Eingerueckter Code gilt damit wieder als Code, aber nur, wo Markdown ihn so liest, nicht in Listen.
- **2026-12-28 07:20 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 07:21 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 07:21 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 07:21 · alex** — waiting: third bug hunt (Agent bughunt T81WNT) since 07:21
- **2026-12-28 07:24 · alex** — bughunt: change: blocker: core/refsync/mentions.go:50 - class: a note is parsed as markdown from n.Text, cut out of the list item "- **date · who** — " it stands in, so its continuation paragraphs indented by 4 or 5 spaces count as an indented code block, though in the ticket file they are plain paragraphs of that list item; the person named there is never told; example: note "so:", blank line, "    @grace which one?" gives grace no entry, without the indent it gives one; parsing n.Raw instead finds her; right at 10b728d74; ran: go test -overlay probe in core/refsync through Incoming (0 entries, control 1), and in core/inbox with Text and with the note head in front
- **2026-12-28 07:24 · alex** — bughunt: change: core/inbox/mention.go:102 - class: punctuation that joins the next word without a space is taken for part of a longer name, whatever its length, so the person is not named; the same rule is in core/web/ui/src/pages/messages/model/text.ts:15; examples: "I asked @grace...no answer" and "@grace--can you look" name nobody (both did at 10b728d74); "--" is the other side of the "@grace--dev" finding of the last hunt and cannot be told apart, an ellipsis can; not marked a blocker because the input is rare; ran: go test -overlay probe in core/refsync through Incoming (0 entries) and in core/inbox on both versions, text.ts read
- **2026-12-28 07:24 · alex** — bughunt: change: core/inbox/mention.go:146 - class: parse time grows at least with the square of the text for repeated nested or unclosed markdown, and a note has no length limit, so one note can hold up the fetch of everybody it reaches; example: "- " repeated, then "@alex": 4 KB 0.06 s, 16 KB 0.5 s, 64 KB 6.7 s; "[a](" and "**a_" repeated: 64 KB about 6 s; plain text of 64 KB takes 3 ms; a message is capped at 4000 characters, but is parsed again at each drawing of the chat; not marked a blocker because such text does not occur by accident; ran: go test -overlay timing probe of withoutCode in core/inbox
- **2026-12-28 07:24 · alex** — hunt report: 3 findings, 3 change (1 blocker), notes on T81WNT | read whole: none new; read as a diff since 10b728d74: core/inbox/mention.go, mention_test.go, web text.ts and messages.test.ts, docs/STACK.md, go.mod, go.sum; 855000 random markdown texts through withoutCode gave no panic; go mod verify and go mod tidy -diff are clean; the other listed files have no change since | not checked: core/refsync/refsync.go and internal/tui/model.go were read only in part and are left out of files:; ui/dist was only checked to hold the new rule after a name; the full test suites were not run, only TestNamedPeople (passes); jaira show T81WNT was printed whole before the rule against it was read, so this hunt saw the story of the ticket
- **2026-12-28 07:24 · alex** — bughunt: done at fc643a1ce - 3 findings (3 change, 1 of them a blocker, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/inbox/inbox.go core/inbox/look.go core/inbox/mention.go core/inbox/mention_test.go core/refsync/mentions.go core/refsync/mentions_test.go core/release/notes/T81WNT.md core/ticket/body.go core/web/messages.go core/web/ui/src/entities/message/model/types.ts core/web/ui/src/pages/messages/model/messages.test.ts core/web/ui/src/pages/messages/model/text.ts core/web/ui/src/pages/messages/ui/ChatView.svelte core/web/ui/src/pages/messages/ui/MessagesPage.svelte docs/COMMANDS.md docs/STACK.md go.mod go.sum internal/cli/inbox.go internal/cli/web_messages.go internal/cli/web_messages_test.go internal/tui/chatmention.go internal/tui/chatmention_test.go internal/tui/inbox.go
- **2026-12-28 07:25 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 07:25 · alex** — decision (worker 2026-12-28): die Notiz wird gelesen, wie sie in der Ticket-Datei steht (n.Raw samt Listenpunkt), nicht mehr als herausgeschnittener Text. Damit entscheidet allein der Markdown-Parser ueber dieselben Bytes, die auch jeder andere sieht, und die Befunde zu Code und Einrueckung enden. Dazu: ein Punkt verbindet nur einzeln, eine Ellipse beendet den Namen; Text ueber 16 KB wird nicht geparst und zaehlt ganz als Text. '@name--wort' bleibt ohne Nennung, weil es von einem laengeren Namen nicht zu unterscheiden ist. Was danach gefunden wird und kein Blocker ist, bleibt Notiz.
- **2026-12-28 07:28 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 07:28 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 07:28 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
