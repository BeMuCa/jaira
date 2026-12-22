---
id: 01MAFEK1AVF05V882NZBJ5PZMF
title: "Die Knoepfe im Cockpit tun und melden, was wirklich passiert ist"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Accept, Give back und Antworten im Cockpit verlieren nichts, treffen die richtige Lane und Session und sagen die Wahrheit ueber ihr Ergebnis."
context: |-
  Fuenf alte Fehler in den Knoepfen des Cockpits, am 22.12.2026 bei Bughunts und Reviews von AZ549X, W4KK5T und 2AYQY0 gefunden. Keiner ist ein Blocker, zusammen kosten sie Vertrauen in die Knoepfe.
  Alle in core/mod/builtin/jaira-cockpit/hooks/, Zeilennummern vom 22.12.2026:
  1. register.tsx closeAcceptance schliesst das gerade offene Acceptance-Fenster, auch wenn es zu einem anderen Ticket gehoert. Beispiel: Execute auf Ticket A, waehrenddessen Acceptance von B oeffnen; A schliesst B, Haken und Text sind weg.
  2. register.tsx jaira() bricht nach 30 s ab und meldet 'jaira did not run', auch wenn der Move schon gelaufen ist. Wer das liest, klickt noch einmal.
  3. register.tsx answerAsk: sind zwei Sessions desselben Projekts offen, geht die Antwort nur an die, in der geklickt wurde. Die fragende sieht nur, dass ihre Frage weg ist; ohne Ticket steht die Antwort sonst nur im Archiv.
  4. board.ts snapshotOf: hinter einer Freigabe-Lane nimmt der Lauf den Nachbarn statt der naechsten Lane des Tickets (lane.OnPath). Beispiel: draft-approval, voice-approval, human, voice - Accept zielt auf human, das Gate lehnt ab.
  5. register.tsx carries(): carryingRead wird gesetzt, bevor das Lesen gelang. Scheitert es einmal nach einem Reload, gilt eine Worker-Session als die einer Person.
definition-of-done: Der Move eines Tickets schliesst nur dessen eigenes Acceptance-Fenster; Haken und Text eines anderen bleiben; Test
tags:
  - cockpit
blocked-by: []
related: []
commits: []
created-at: 2026-12-22T18:00:33Z
updated-at: 2026-12-22T19:10:46Z
updated-by: Sascha
claimed-by: NX2CFP-1631129
claimed-at: 2026-12-22T18:51:53Z
outcome-what: "Ein Druck schliesst nur das Acceptance-Fenster seines Tickets; nach einem Zeitlimit liest das Cockpit den Stand und sagt, ob der Move lief; eine Antwort geht per session.send an die fragende Session; Accept folgt next_lanes, das jaira neu liefert; das Lesen der Worker-Marke wird bis zum Erfolg wiederholt"
outcome-why: "Die Knoepfe verloren Eingaben, trafen die falsche Lane oder Session und meldeten Falsches"
outcome-resolves: "Fenster, Zeitlimit, Antwortweg, Ziel-Lane und Worker-Erkennung je mit Test; offen sind nur die beiden seen-by-a-person-Punkte"
---

# Die Knoepfe im Cockpit tun und melden, was wirklich passiert ist

## Definition of Done

- [x] Der Move eines Tickets schliesst nur dessen eigenes Acceptance-Fenster; Haken und Text eines anderen bleiben; Test
  proof: board.test.ts: 'Accept/Give back on a ticket leaves another ticket's Acceptance pane open, its marks and words in it'; register.tsx closeAcceptance(of)
- [x] Nach einem Zeitlimit sagt das Cockpit, dass das Ergebnis unbekannt ist, liest den Stand des Tickets und meldet, ob der Move gelaufen ist; Test
  proof: board.test.ts: 'Accept/Give back: a move without an answer that went through is said and carried on from', '... did not go through ...', '... stays unknown'; register.tsx moveTo
- [x] Eine Antwort erreicht die Session, die gefragt hat, auch wenn in einer anderen geklickt wurde; ist sie zu, sagt das Cockpit das; Test
  proof: board.test.ts: 'a pick on a question another session asked goes to that session', 'that session closed: it is said, and the answer goes into this one'; register.tsx reach
- [x] Accept zielt hinter einer Freigabe-Lane auf dieselbe Lane wie next_lane von jaira; Test mit einer Frage-Lane dazwischen
  proof: board.test.ts: 'Accept past an approval lane goes where jaira says: past the question lane ...'; core/lane TestAheadListsEveryLaneOnThePath
- [x] Scheitert das erste Lesen nach einem Reload, wird es wiederholt, und eine Worker-Session bleibt eine Worker-Session; Test
  proof: board.test.ts: 'a worker stays one when the first reads after a reload fail', 'the line that starts a worker is heard while that read still fails'; register.tsx carries
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/J5PZMF.md
- [ ] seen by a person: im installierten Cockpit mit 'message-filter: haiku' nennt 'Held back:' Haiku als Grund, und /cockpit report nennt das Modell (aus DWWQMQ)
- [ ] seen by a person: zwei Sessions desselben Projekts offen; eine Frage der ersten im Cockpit der zweiten beantwortet - die Antwort kommt in der ersten an (die Tests stellen $.session.send nur nach)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-22 18:51 · Sascha** — start (teamlead 2026-12-22): Branch feat/j5pzmf sitzt auf feat/kg1xq3 (signoff) und darunter feat/dwwqmq. DoD 7 ist Sache der Person nach dem Einbau und haelt den Weg bis signoff nicht auf. Bughunt nur auf den eigenen Diff ab feat/kg1xq3. Findet eine Lane zum zweiten Mal einen Nachbarn derselben Regel, wird die Regel kleiner statt um eine Ausnahme laenger; was keine Daten verliert und nichts Falsches meldet, ist limit.
- **2026-12-22 18:52 · Sascha** — parent session: uds:/run/user/1000/cc-socks/9143.sock
- **2026-12-22 18:59 · Sascha** — design: (3) die Antwort geht ueber $.session.send an die volle Session-Id, die an der Frage steht (askedBy); isDelivered=false heisst Session zu -> Antwort bleibt in der klickenden Session, mit Hinweis. Kein eigener Briefkasten im Store. Beim Empfaenger kommt sie als Peer-Nachricht an, nicht als Wort der Person: der Absendername ist nur eine Behauptung (Typdoku), darauf wird nichts gestuetzt. (4) jaira liefert next_lanes (alle Lanes voraus nach Lane.OnPath), das Cockpit rechnet den Weg nicht nach. (2) nach Zeitlimit wird der Stand gelesen; steht das Ticket schon in der Ziel-Lane, laeuft der Rest des Drucks weiter. (5) solange das Lesen scheitert, gilt die Session als Worker: das Cockpit haelt dann nichts zurueck und weckt niemanden.
- **2026-12-22 19:08 · Sascha** — limit: hat eine andere Session waehrend des Zeitlimits denselben Move gemacht, gilt er als der eigene; in der Zeit zwischen Fragen und /clear gilt die alte Session-Id als zu, die Antwort bleibt dann beim Klickenden. Fragen aus einem Cockpit vor J5PZMF tragen keine Session-Id und gehen wie bisher an die klickende Session.
