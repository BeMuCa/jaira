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
commits: []
created-at: 2026-12-26T16:52:53Z
updated-at: 2026-12-27T03:08:46Z
updated-by: Berk
claimed-by: 4PGXHM-worker
claimed-at: 2026-12-27T02:58:59Z
executed-by: opus-5-6 medium
---

# Der Chat im Board zeigt alle aktiven Personen des Repos und man kann jeder direkt schreiben

## Definition of Done

- [x] Der Chat listet alle aktiven Personen des Repos unter ihrem people-Namen, auch ohne Nachricht, dazu jeden, mit dem es schon Nachrichten gibt; jede Person einmal, trotz mehrerer Aliase; Test
  proof: internal/tui/inbox_test.go TestTheChatListsEverybodyActiveOnce; core/identity/active.go Active; internal/tui/inbox.go loadChatPeople
- [x] Man selbst und Bots wie github-actions stehen nicht in der Liste; Test
  proof: TestTheChatListsEverybodyActiveOnce (ada, github-actions); core/identity/active_test.go bots; internal/cli/people_active_test.go
- [x] Eine Person ohne Verlauf laesst sich waehlen und anschreiben, die erste Nachricht kommt bei ihr an; Test
  proof: internal/tui/inbox_test.go TestTheFirstMessageGoesOutFromTheChat
- [x] Wer ungelesene Nachrichten geschickt hat, ist in der Liste mit Anzahl erkennbar; Test
  proof: internal/tui/inbox_test.go TestSomebodyNewAppearsInTheOpenChat, TestTheNamesOfOnePersonAreOneConversation (2 new), TestALongNameDoesNotPushTheConversationOut
- [x] Release-Notiz in core/release/notes/<HANDLE>.md; Hilfe (?) stimmt
  proof: core/release/notes/4PGXHM.md; internal/tui/view.go help line i
- [ ] seen by a person: im Chat eine Person ohne Verlauf waehlen, schreiben, senden
- [x] Mehrere git-Namen mit derselben git-E-Mail, von denen einer auf der people-Liste steht, sind eine Person; Nachrichten auf dem Ref eines Alias stehen in derselben Unterhaltung; Test
  proof: core/identity/active_test.go TestActiveNamesEachPersonOnce; internal/tui/inbox_test.go TestTheNamesOfOnePersonAreOneConversation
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
