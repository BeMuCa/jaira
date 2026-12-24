---
id: 01MAKHB897AB16X4MQ13KTASHP
title: "jaira web: am Handy auf offene Fragen antworten, Explain und Discuss zum Ticket, vom Cockpit ausgefuehrt"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Person beantwortet am Handy alles, was im Cockpit unter 'Waiting for you' steht, und die Antwort kommt dort an, wo sie vom Rechner aus ankaeme."
context: |-
  Offene Fragen aus den Chats ('Waiting for you') sieht und beantwortet man nur im Cockpit am Rechner. Wer unterwegs ist, haelt damit die Agenten auf.
  Entschieden von Alex am 2026-12-24:
  - Die Seite weiss nichts selbst: sie legt eine Bitte ab, ein offenes Cockpit fuehrt sie mit seinem eigenen Code aus und schreibt die Antwort zurueck, die Seite zeigt sie. So wie Execute heute (KZ1CGZ).
  - Bitten und ihre Antworten gibt es nur nach Face ID (Sitzung aus KZ1CGZ, core/phone); ohne laufendes Cockpit sagt die Seite das.
  - Teil von Release 0.7.0. Reihenfolge: erst Uebersetzen/Erklaeren samt Weg, dann Antworten, dann Overview; alle drei aendern register.tsx und core/web.
  Was es gibt: das Fenster ASKS und die Antwort an die fragende Session in core/mod/builtin/jaira-cockpit/hooks/register.tsx und asks.ts; die Fragen liegen als Dateien in ~/.jaira/questions; openChat() startet Explain und Discuss zum ganzen Ticket.
  Abgrenzung: PB664F (Berk) ist fuer PMs ohne Cockpit und schreibt nur eine Notiz. Hier fuehrt das Cockpit aus.
  Eine Antwort startet Arbeit von Agenten, deshalb ein eigenes Ticket nach dem lesenden.
definition-of-done: "Die Seite listet die offenen Fragen des Projekts wie das Cockpit: Frage, Text dazu, Optionen als Knoepfe, die empfohlene erkennbar; Test"
tags:
  - web
  - cockpit
blocked-by: []
related:
  - 01M6H737KDSDZK78K4KRPB664F
follows: 01MAJKK1Q0EMA70YNV2QKZ1CGZ
commits: []
created-at: 2026-12-24T08:05:42Z
updated-at: 2026-12-24T12:11:32Z
updated-by: Sascha
claimed-by: NVV6MG-2365730
claimed-at: 2026-12-24T11:49:58Z
outcome-what: "Die entsperrte Seite /waiting zeigt die offenen Fragen der Chats, schickt eine Option oder eigenen Text unterschrieben ans Cockpit und startet Explain all und Discuss zum Ticket; das Cockpit fuehrt alles mit dem Code seines Fensters aus und sagt der Seite, was daraus wurde."
outcome-why: Fragen aus den Chats liessen sich nur am Rechner beantworten; unterwegs standen die Agenten still.
outcome-resolves: "DoD 1-7 mit Tests und Doku; beide Befunde der critique behoben. Offen fuer eine Person: DoD 8 am echten Handy."
review-summary: "core/mod/builtin/jaira-cockpit/hooks/texts.ts: phoneAskSent sagt wortgleich, was askSent schon sagt - askSent nehmen; hooks/asks.ts: shownAsk braucht ausserhalb der Datei niemand - nicht exportieren"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# jaira web: am Handy auf offene Fragen antworten, Explain und Discuss zum Ticket, vom Cockpit ausgefuehrt

## Definition of Done

- [x] Die Seite listet die offenen Fragen des Projekts wie das Cockpit: Frage, Text dazu, Optionen als Knoepfe, die empfohlene erkennbar; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': 'the open questions, as the pane lists them'; core/web/ui/src/pages/waiting/model/question.test.ts; ui/QuestionCard.svelte
- [x] Eine Option oder ein eigener Text geht den Weg des Cockpits: Antwort an die fragende Session, 'answer:' am Ticket, Frage erledigt; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': 'goes to the session that asked, onto the ticket, and off the list'
- [x] Jede Antwort ist unterschrieben, gilt einmal und nur fuer die Frage, wie sie angezeigt wurde; am Rechner schon beantwortet: nichts geschieht und die Seite sagt es; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': 'nothing is done, and the phone hears why'; question.test.ts 'what is signed is the question as shown'; core/phone/ask_test.go (Unterschrift, einmal)
- [x] Explain und Discuss zum ganzen Ticket starten vom Handy denselben Chat wie der Knopf im Cockpit, und die Seite sagt, was daraus wurde; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': 'opens the chat the button in the cockpit opens', 'without Herdr', 'a chat that does not open'
- [x] Ist die fragende Session zu, sagt die Seite, wohin die Antwort ging; keine Antwort geht still verloren; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': 'that session closed', 'no session takes it'
- [x] docs/PHONE.md und core/release/notes/<ID>.md beschreiben das Antworten
  proof: docs/PHONE.md 'The questions of your chats'; core/release/notes/KTASHP.md
- [x] Eingaben: leere Antwort, sehr langer Text, Sonderzeichen und Zeilenumbrueche, Frage ohne Ticket und ohne Optionen, zwei gleichzeitige Antworten auf dieselbe Frage: genau eine zaehlt, die andere sagt warum nicht; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': die vier Antwortarten, 'a question on no ticket and without options', 'two answers at once', 'an empty answer'
- [ ] seen by a person: am echten Handy eine offene Frage beantworten und Discuss oder Explain druecken; die Seite sagt, was daraus wurde

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Cockpit: die Frage, wie sie das Handy zeigt und unterschreibt (asks.ts), und reach() sagt, wohin eine Antwort ging
- [x] Cockpit: neue Bitten questions, answer, explain-ticket, discuss in phoneAnswer; Tests in board.test.ts
- [x] Seite: Liste der Fragen mit Optionen, eigenem Text und Ausgang; Explain und Discuss auf der Karte; Wartezeiten fuer Bitten, die etwas ausloesen; Tests, Build
- [x] docs/PHONE.md, README falls betroffen, Release-Note

## Progress
- **2026-12-24 11:49 · Sascha** — teamlead 2026-12-24, rules on this server: stacked on feat/p2kee6 (projects, one phone for all), which is still in its loop: read the notes of 362RRT, P0HR0G and P2KEE6 first and merge feat/p2kee6 in again when it gets commits. The blocker 362RRT was taken off on purpose: its code is reviewed and in this branch, only the person's try is open. Push to origin (the fork) after every commit, never to upstream; no pull request. Only tests of what the change touches (nice -n 10 go test -p 2, TMPDIR=$HOME/.cache/go-tmp); ./internal/cli, -race and anything whole only through 'heavy go test ...', never as a test binary built under another name (XP80GG: it restarts itself without end); after a run look with pgrep for leftovers of your own. The live page is the user service jaira-web on port 7420 behind tailscale 443, the preview is jaira-web-preview on 7421: leave both alone, own port and own JAIRA_HOME for tests. The real files in ~/.jaira/questions are the person's: test on copies. Never install into ~/.local/bin.
- **2026-12-24 11:50 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 11:54 · Sascha** — Entscheidungen des Workers (offen fuer Widerspruch): 1) Fragenliste, Antwort, Explain und Discuss sind neue Arten der Bitte aus 362RRT, keine neue Schlange: Unterschrift, einmal und Projekt pruefen core/phone schon. 2) Unterschrieben wird die Frage selbst, wie angezeigt (Text, Optionen, Ticket, Zeit), nicht nur ihre Nummer; das Cockpit vergleicht sie mit der offenen. 3) Am Handy waehlt ein Tippen auf eine Option sie nur aus, 'Send answer' schickt sie: ein Fingertipp beim Scrollen soll keine Agenten starten, und zuruecknehmen geht nicht. 4) Discuss gibt es am Handy nur, wo das Cockpit es zeigt: am Ticket mit offener Frage; Explain an jedem. Das Gespraech selbst laeuft im Tab am Rechner. 5) Eine Bitte, die etwas ausloest, meldet erst nach 75 s 'kein Cockpit': jaira gibt sie bis 60 s noch aus, vorher waere die Meldung falsch. 6) $.prompt.submit kehrt erst zurueck, wenn die Sitzung frei ist: das Handy wartet darauf hoechstens 5 s.
- **2026-12-24 12:09 · Sascha** — Tests des Cockpits laufen hier unter Last in die 5-s-Grenze je Test; in einer Kopie mit test(name, { timeoutMs: 60_000 }, body) und nur den betroffenen describe-Bloecken sind sie gruen (166).
- **2026-12-24 12:09 · Sascha** — critique: core/mod/builtin/jaira-cockpit/hooks/texts.ts: phoneAskSent sagt wortgleich, was askSent schon sagt - askSent nehmen; hooks/asks.ts: shownAsk braucht ausserhalb der Datei niemand - nicht exportieren
