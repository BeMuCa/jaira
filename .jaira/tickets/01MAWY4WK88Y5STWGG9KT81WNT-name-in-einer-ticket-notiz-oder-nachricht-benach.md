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
updated-at: 2026-12-28T06:49:24Z
updated-by: alex
claimed-by: NVV6MG-3990300
claimed-at: 2026-12-28T06:18:19Z
executed-by: opus-5-6 medium
outcome-what: "@Name in einer Ticket-Notiz gibt der Person beim naechsten Fetch genau einen Eintrag (Kind mentioned, Abschnitt MENTIONS), der das Ticket oeffnet. In einer Nachricht ist @Name farbig und m (im Web ein Klick) oeffnet die Unterhaltung. Beim Tippen schlaegt der Chat im Terminal nach @ Personen, Milestones und Tickets vor."
outcome-why: "Der Genannte erkennt sich selbst beim Fetch: kein neuer Ref, kein Text an Dritte. Verglichen wird mit dem zuletzt gesehenen Stand des Tickets, darum bleiben alte Notizen still. Geprueft: Nebenlaeufigkeit (Schluessel aus der Notiz, Schreiben unter der Inbox-Sperre), Fehlerpfade (People-Liste oder alter Stand nicht lesbar), ungewoehnliche Eingaben (Leerzeichen, CRLF, offene Code-Bloecke, Adressen, URLs), Rechte (im Web oeffnet nur eine gelistete Person eine Unterhaltung)."
outcome-resolves: "Wer mit @Name genannt wird, sieht es in Comms, jaira inbox und jaira web und springt zum Ticket."
review-summary: "none"
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "Nichts entfernt. Gesucht nach vorhandenem Erkennen von Code-Bloecken und Namen: es gibt keins; inbox.Mentions bleibt fuer Tickets und Milestones, weil es keine Namen mit Leerzeichen kennt. personAt in text.ts wiederholt nameAt aus mention.go wie schon piecesOf die Regel von Mentions: die Seite schneidet den Text selbst. overChatList wird von beiden Listen benutzt."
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
