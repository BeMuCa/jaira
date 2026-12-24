---
id: 01MAKHB897AB16X4MQ13KTASHP
title: "jaira web: am Handy auf offene Fragen antworten, Explain und Discuss zum Ticket, vom Cockpit ausgefuehrt"
status: backlog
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
blocked-by:
  - 01MAKHB58TD8E4RGFN9Y362RRT
related:
  - 01M6H737KDSDZK78K4KRPB664F
follows: 01MAJKK1Q0EMA70YNV2QKZ1CGZ
commits: []
created-at: 2026-12-24T08:05:42Z
updated-at: 2026-12-24T08:05:42Z
---

# jaira web: am Handy auf offene Fragen antworten, Explain und Discuss zum Ticket, vom Cockpit ausgefuehrt

## Definition of Done

- [ ] Die Seite listet die offenen Fragen des Projekts wie das Cockpit: Frage, Text dazu, Optionen als Knoepfe, die empfohlene erkennbar; Test
- [ ] Eine Option oder ein eigener Text geht den Weg des Cockpits: Antwort an die fragende Session, 'answer:' am Ticket, Frage erledigt; Test
- [ ] Jede Antwort ist unterschrieben, gilt einmal und nur fuer die Frage, wie sie angezeigt wurde; am Rechner schon beantwortet: nichts geschieht und die Seite sagt es; Test
- [ ] Explain und Discuss zum ganzen Ticket starten vom Handy denselben Chat wie der Knopf im Cockpit, und die Seite sagt, was daraus wurde; Test
- [ ] Ist die fragende Session zu, sagt die Seite, wohin die Antwort ging; keine Antwort geht still verloren; Test
- [ ] docs/PHONE.md und core/release/notes/<ID>.md beschreiben das Antworten

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress

