---
id: 01MAMHS19TA0PY979EXJRQ4TKC
title: "Handy-Seite: oben auf jeder Karte stehen Ticketnummer und Runde"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer ein Ticket am Handy annimmt, sieht auf den ersten Blick, welches es ist und zum wievielten Mal es vor ihm liegt."
context: |-
  Alex am 2026-12-24 bei der Abnahme am iPhone: man versteht nicht gleich, welches Ticket das ist und welche Runde.
  Heute steht oben die Ampel, dann der Titel, die Nummer erst darunter klein und grau (WaitingCard.svelte). Die Runde steht nirgends.
  Beispiel: DPRT1V lag zweimal zur Abnahme und wurde zweimal zurueckgegeben, die Karte sah jedes Mal gleich aus.
  Runde heisst: wie oft das Ticket bei einer Person zur Abnahme lag, das erste Mal ist Runde 1. back.count taugt dafuer nicht, es wird zurueckgesetzt und zaehlt auch die Lanes der Agenten.
definition-of-done: "Die erste Zeile jeder Karte zeigt die Ticketnummer gross und daneben die Runde, z.B. 'DPRT1V · round 3'; auch bei Fragen steht die Ticketnummer oben; Test"
tags:
  - web
  - acceptance
blocked-by: []
related: []
follows: 01MAKHBB6NQHJKNMGA72WKMZ1K
commits: []
created-at: 2026-12-24T17:32:28Z
updated-at: 2026-12-24T20:53:24Z
updated-by: Sascha
claimed-by: NVV6MG-599015
claimed-at: 2026-12-24T18:35:03Z
outcome-what: "Every card on /waiting and the cockpit's Acceptance window open with ticket number and round, below it why it last went back; every message of the page is a small card with a sign, a few words, the way and the full text under details; a second bare return at a terminal counts too"
outcome-why: "The person accepting on a phone could not tell which ticket a card was, how often it had come back, or what a long text wanted of them"
outcome-resolves: "Number, round and outcome are read at a glance; what is not known reads Unclear"
review-summary: "core/move/move.go lacksGivenBack: two bare returns at a terminal with no note between count once, because the first one's own 'no reason was typed' passes for the announcement of the second; that text is only ever written by a move, so let it not count as one"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# Handy-Seite: oben auf jeder Karte stehen Ticketnummer und Runde

## Definition of Done

- [x] Die erste Zeile jeder Karte zeigt die Ticketnummer gross und daneben die Runde, z.B. 'DPRT1V · round 3'; auch bei Fragen steht die Ticketnummer oben; Test
  proof: core/web/ui/src/pages/waiting/ui/WaitingCard.svelte first line, QuestionCard.svelte number on top; waiting.test.ts 'the round of a ticket ...'; screenshots at 390 px
- [x] Die Runde wird aus dem Ticket berechnet und stimmt fuer Rueckgaben aus Cockpit, Handy und CLI; ein Ticket, das ein Agent selbst zurueckholt, bevor eine Person entschied, zaehlt nicht weiter; Test
  proof: board.ts turnOf; waiting.test.ts 'the round of a ticket ...' (cockpit, phone, by hand, terminal, board, agent, question); loopbrake_test.go TestMoveBackOutOfSignoffSaysThePersonGaveItBack (once, twice in a row, after a note, through a pipe)
- [x] Ab Runde 2 steht darunter in einer Zeile, warum es zuletzt zurueckging, wenn ein Grund am Ticket steht
  proof: WaitingCard.svelte line 'Last given back:'; waiting.test.ts checks lastBack in every round case; register.tsx key last-back
- [x] Das Acceptance-Fenster des Cockpits zeigt Nummer und Runde ebenso oben
  proof: board.test.ts 'the first line names the ticket and its round, the next why it last went back'; register.tsx keys turn and last-back in the Acceptance pane
- [x] Bei 390 px lesbar ohne seitliches Scrollen, mit Screenshot geprueft; core/release/notes/<ID>.md
  proof: screenshots light and dark at 390 px: scrollWidth 390, no element past the edge; core/release/notes/RQ4TKC.md
- [x] Was aus einer Entscheidung wurde, steht auf /waiting nicht als Fliesstext, sondern als kleine Karte: Zeichen und Farbe (angenommen, zurueckgegeben, laeuft noch, fehlgeschlagen), Ticketnummer, ein kurzes Wort, der Weg 'signoff -> in-progress' als Marken und die Uhrzeit; nie nur Farbe; Test (decision Alex 2026-12-24)
  proof: core/web/ui/src/pages/waiting/ui/MessageCard.svelte; message.test.ts 'a decision: head, way, time and the whole text for the details', 'the signs differ, so nobody has to tell colours apart'
- [x] Was die Person noch wissen oder tun muss, steht darunter als eigene kurze Zeile mit Warnzeichen, z.B. 'No worker started'; technische Einzelheiten wie Fehlertexte von gh oder Herdr nur beim Antippen; dasselbe fuer Antworten auf Fragen und fuer Bitten
  proof: MessageCard.svelte: line with a warning sign, full text under details; message.test.ts 'one line only: what matters most, and how many more'
- [x] Alle Arten von Meldungen auf /waiting, auch Fehler und Ablehnungen, folgen der Liste in der Notiz 'agreed with Alex': Kopf hoechstens 3 Worte, darunter hoechstens eine Zeile mit 8 Worten, der volle Text von heute unter 'details'; eine Tabelle im Test geht jede Art durch, eine neue Art ohne Kurztext macht ihn rot (decision Alex 2026-12-24)
  proof: message.test.ts 'every kind has a sign, at most three words and at most one line of eight', 'every kind named in the sources is in the table', 'nothing the cockpit says of a phone decision lacks its kind'
- [x] input classes: an outcome without parts (older cockpit), an unknown kind, several warnings at once, very long words, no reason on the ticket, a ticket never given back; acceptance rule: 'Unclear' wrongly shown is better than done or not done wrongly shown
  proof: message.test.ts 'what the page does not know is unclear, never done', 'one line only', 'a longer text is cut after its first words'; waiting.test.ts 'never given back', 'without a word'
- [ ] seen by a person: on the iPhone the first line of each card and the outcome of a decision are readable at a glance; the Acceptance pane shows number and round on top

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] round and last reason off the notes (board.ts), a bare terminal move writes the note, the page gets the TUI's note too
- [x] one table of kinds and short words, shared by cockpit and page (phone-words.ts)
- [x] Go: outcome with a decision and an ask, a kind on every refusal
- [x] cockpit: every say/fail a phone hears names its kind; Acceptance pane shows number and round first
- [x] page: Message component, cards' first line, every message through the table
- [x] tests over every kind, scan for calls without a kind, screenshots at 390 px light and dark, release note, build

## Progress
- **2026-12-24 17:39 · Sascha** — teamlead 2026-12-24: Alex on the iPhone about the line 'WKMZ1K Done: WKMZ1K back in in-progress; Herdr's tab list could not be read, so it is unknown whether its worker still runs - no worker started. ...': just text, not quick to read, make it look better. Today: decidedText in core/web/ui/src/pages/waiting/model/decide.ts and <p class=decided> in WaitingPage.svelte; the text comes whole from the cockpit (texts.ts), so the outcome has to arrive in parts, not be cut out of a sentence. Also: 'Done' beside 'back in in-progress' contradicts itself. Screenshots in light and dark go to the teamlead before the review.
- **2026-12-24 17:40 · Sascha** — agreed with Alex 2026-12-24: every message on /waiting has the same three parts. Head: sign, ticket and round, at most 3 words, time. Below only where the person has something to know or do: one line of at most 8 words. Everything else (why, paths, error texts of gh, Herdr, jaira) under 'details'.
ON ITS WAY (grey, turning): waiting = 'Sent' | waiting, no cockpit = 'Sent' + 'Open a cockpit in <project>' | taken = 'Working on it' | moved, rest still runs = the result head at once, + 'Finishing the rest'
GOOD (green): accepted = 'Accepted', signoff -> done | answer delivered = 'Answer sent' | noted on the ticket too = same | Explain/Discuss started = 'Chat opened'
BACK (blue): backIn, returnedTo = 'Given back', signoff -> in-progress, + 'New worker started' or 'Same worker goes on'
GOOD OR BACK, BUT LOOK (sign of the result, plus an amber line): noWorker, tabsUnreadable, lookFirst = 'No worker started' | notReached = 'Tell its worker yourself' | workerBlocked, dialogBeforeEnter = 'Worker waits for your approval' | prUnchecked = 'Pull request not checked' | prStarted = 'Pull request is being opened' (no warning) | prWaits, prWaitsSignoff, landWaits = 'Waits for <IDs>' | afterDone = 'Still to do: <n>' | acceptNoteLost, followUpsLost = 'Note not saved' | noForge, noRemoteFor, cannotLand, prNeedsHerdr = 'No pull request possible here' | phoneAskHere = 'Went to the open cockpit instead'
NOT DONE, PRESS AGAIN (amber): phoneBusy, phoneChatBusy = 'Busy' + 'Press again in a moment' | phoneAskBroke, 'no cockpit took it in time', phoneNoTranslation, noReason, signed at another time = 'Not done' + 'Press again' | locked, session over = 'Locked' + 'Unlock with Face ID'
CHANGED MEANWHILE (amber): phoneGone, phoneAskGone, alreadyIn, movedMeanwhile, phoneNoQuestion = 'Already decided', now in <lane> | phoneOther, phoneNoteGone, phoneAskChanged = 'Text has changed' + 'Reload and look again'
REFUSED (red): refused, refusedTicked, stoppedBefore = 'Not accepted' + the first open item in 8 words | blockerNeedsWhy, blockerNeedsTyping = 'Not accepted' + 'A blocker needs a reason' | nothingToFix = 'Nothing marked to fix' | prOpensInSignoff, notSettled = 'Not yet' + 'Pull request review still open' | phone not registered = 'Phone unknown' + 'Register it again'
UNCLEAR (red): unclear, phoneSilent, phoneBroke, moveUnread, phoneAnswerLost, phoneAskNowhere = 'Unclear' + 'Look at the ticket first'. Never say done or not done where it is not known.
A kind missing here follows the same pattern; details keep today's full sentence, so nothing is lost.
- **2026-12-24 18:35 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 18:38 · Sascha** — decisions (worker 2026-12-24): (1) the round is 1 + the give-backs a person made, read off the ticket's notes in board.ts: 'Given back from <lane>:' (cockpit, phone, jaira-role-signoff) and the TUI's 'sent back to <x> from <lane>:'. Not a new frontmatter counter: the cockpit moves without a terminal, so core/move cannot tell its press from an agent's pull-back; the note can, and old tickets such as DPRT1V count too. An answer to a question is no acceptance and does not count. (2) A bare 'jaira move' back typed at a terminal wrote no such note, so the move now writes it. (3) An outcome travels as kind + parts (kind, what, from, to, round, notes); the page holds the words in one table shared with the cockpit. A kind the page does not know reads 'Unclear', never done. (4) One line only: the most important, with (+n more); the rest is in details. (5) The word 'round' already meant the work loop in the cockpit; there it becomes 'pass', or one window shows two rounds.
- **2026-12-24 19:01 · Sascha** — waiting: full plugin tests and internal/cli tests in the heavy queue (this session) since 19:01
- **2026-12-24 19:14 · Sascha** — answer: Создать эти три тикета для 0.7.0 и начать с первого сразу после RQ4TKC? -> Да, все три в 0.7.0 (Recommended)
- **2026-12-24 19:32 · Sascha** — decision (teamlead 2026-12-24): no more CSS polish, N5Q921 moves the page to shadcn-svelte; words, outcome parts and round stay. Go and page tests green; plugin tests: board.test.ts not run to its end yet, load makes tests hit their 5 s limit
- **2026-12-24 19:36 · Sascha** — waiting: all plugin tests in 9 parts, 40 s limit per test, in the heavy queue (this session) since 19:36
- **2026-12-24 20:37 · Sascha** — waiting: refs and fetch tests of internal/cli after the merge of upstream/master, in the heavy queue (this session) since 20:37; all 9 plugin test parts passed, 4 load or outdated failures after a second run
- **2026-12-24 20:48 · Sascha** — critique: core/move/move.go lacksGivenBack: two bare returns at a terminal with no note between count once, because the first one's own 'no reason was typed' passes for the announcement of the second; that text is only ever written by a move, so let it not count as one. Looked at and let stand: a kind on every refusal (the words live in phone-words.ts alone); the cockpit moves from no terminal, so its return is not counted twice
- **2026-12-24 20:49 · Sascha** — waiting: move tests after the critique's fix, in the heavy queue (this session) since 20:49
