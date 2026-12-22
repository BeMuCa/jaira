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
updated-at: 2026-12-22T19:32:31Z
updated-by: Sascha
claimed-by: NX2CFP-3858821
claimed-at: 2026-12-22T19:22:14Z
outcome-what: "Ein Druck schliesst nur das Acceptance-Fenster seines Tickets; nach einem Zeitlimit liest das Cockpit den Stand und sagt, ob der Move lief; eine Antwort geht per session.send an die fragende Session; Accept folgt next_lanes, das jaira neu liefert; das Lesen der Worker-Marke wird bis zum Erfolg wiederholt"
outcome-why: "Die Knoepfe verloren Eingaben, trafen die falsche Lane oder Session und meldeten Falsches"
outcome-resolves: "Fenster, Zeitlimit, Antwortweg, Ziel-Lane und Worker-Erkennung je mit Test; offen sind nur die beiden seen-by-a-person-Punkte"
review-summary: "Ein Druck auf Execute merkt sich, fuer welches Ticket er war, und schliesst am Ende nur dessen Fenster. Antwortet jaira auf einen Move nicht in 30 Sekunden, liest das Cockpit das Ticket nach und sagt: gelaufen (dann geht der Druck weiter), nicht gelaufen, oder unbekannt. Jede Frage traegt jetzt die volle Id der Session, die sie gestellt hat; die Antwort geht als Nachricht dorthin, und ist die Session nicht erreichbar, sagt das Cockpit es und behaelt die Antwort hier. jaira liefert neu next_lanes, den ganzen Weg voraus, und Accept nimmt daraus die Lane hinter einer Freigabe. Scheitert das Lesen der Worker-Marke, wird es beim naechsten Anlass wiederholt, und bis dahin gilt die Session als Worker."
review-gaps: |-
  note: edge: fix-now: register.tsx acceptWith - laeuft 'jaira dod ... --done' fuer einen Personen-Haken ins Zeitlimit, zeigt das Fenster 'was not accepted, nothing was changed' und direkt darunter 'unknown whether it did it'; der Haken kann gesetzt sein. Fix: bei isUnknown den Satz 'nothing was changed' weglassen, mit Test
  note: edge: fix-now: register.tsx refuse() - wird das Acceptance-Fenster mit Esc geschlossen, bleibt givingAtom stehen, und eine spaetere Absage landet ungesehen im geschlossenen Fenster. Fix: der Hook ui.close leert givingAtom auch fuer ACCEPTANCE, wie er es fuer die Overview tut, mit Test
  note: edge: register.tsx dialog() - scheitert das Lesen der Worker-Marke genau dann, wenn ein Worker per AskUserQuestion fragt, steht seine Frage auf der Projektliste wie die einer Personen-Session; nichts geht verloren, die Regel dafuer ist eine Entscheidung
  note: limit: ob $.session.send eine zweite laufende Session wirklich erreicht, zeigt kein Test, nur DoD 8 durch die Person
test-verdict: "pass: go test ./... -race RC=0, vet (auch windows) RC=0, Cockpit 1078/0 auf Claude Code 2.1.355 und 2.1.356; DoD 1-6 gegen den Baum geprueft; next_lanes auf einem Wegwerf-Board gesehen (planning an/aus, human leer, fehlendes Ticket Exit 5); Fehlerwege: Zeitlimit mit gelaufenem, nicht gelaufenem und nicht lesbarem Move, zuer Empfaenger; zwei Schreiber: bestehender Test der Fragenliste, die Aenderung fuegt keinen Schreibweg hinzu; DoD 7 und 8 bleiben der Person"
hunt-verdict: "pass: bughunt done at 6e189682f, 2 change (beide Randfaelle, kein Blocker: Worker-Frage auf der Liste, solange das Lesen scheitert; Absage in ein per Taste geschlossenes Fenster), 0 pre-existing"
review-verdict: "accept: DoD 1-6 erfuellt und getestet, kein Blocker; zwei kleine Raender (fix-now) gehen vorher einmal zurueck"
review-round: 1
review-verdict-gaps: |-
  note: edge: fix-now: register.tsx acceptWith - laeuft 'jaira dod ... --done' fuer einen Personen-Haken ins Zeitlimit, zeigt das Fenster 'was not accepted, nothing was changed' und direkt darunter 'unknown whether it did it'; der Haken kann gesetzt sein. Fix: bei isUnknown den Satz 'nothing was changed' weglassen, mit Test
  note: edge: fix-now: register.tsx refuse() - wird das Acceptance-Fenster mit Esc geschlossen, bleibt givingAtom stehen, und eine spaetere Absage landet ungesehen im geschlossenen Fenster. Fix: der Hook ui.close leert givingAtom auch fuer ACCEPTANCE, wie er es fuer die Overview tut, mit Test
  note: edge: register.tsx dialog() - scheitert das Lesen der Worker-Marke genau dann, wenn ein Worker per AskUserQuestion fragt, steht seine Frage auf der Projektliste wie die einer Personen-Session; nichts geht verloren, die Regel dafuer ist eine Entscheidung
  note: limit: ob $.session.send eine zweite laufende Session wirklich erreicht, zeigt kein Test, nur DoD 8 durch die Person
review-check: |-
  1. Im Terminal: cd /home/alex/projects/.worktrees/jaira-j5pzmf && mkdir -p ~/.cache/j5pzmf && go build -o ~/.cache/j5pzmf/jaira ./cmd/jaira - endet ohne Fehler.
  2. ~/.cache/j5pzmf/jaira show J5PZMF --json | grep -A6 next_lanes - eine Liste von Lanes, die erste ist dieselbe wie next_lane.
  3. Zwei Terminals oeffnen, in beiden: cd /home/alex/projects/.worktrees/jaira-j5pzmf && PATH=~/.cache/j5pzmf:$PATH claude --plugin-dir core/mod/builtin/jaira-cockpit
  4. (seen by a person, zwei Sessions) In Terminal A schreiben: Stelle mir genau diese Frage und sonst nichts: 'needs you: J5PZMF | Testfrage?' mit '1. Ja' und '2. Nein'. Eine Minute warten.
  5. In Terminal B die Fragenliste im Cockpit-Band oeffnen (Taste q) und bei 'Testfrage?' 'Ja' druecken. In B steht 'Your answer went to the session that asked.', in A kommt 'the person answered your question in another session: J5PZMF Testfrage?: Ja' an. Die Antwort steht danach auch als Notiz auf J5PZMF.
  6. Schritt 4 wiederholen, dann A beenden und in B antworten: B sagt 'The session that asked could not be reached' und die Antwort erscheint in B.
  7. (seen by a person, Haiku) In ~/.jaira/settings.json "message-filter": "haiku" eintragen, im installierten Cockpit mit laufenden Workern arbeiten, bis im Band 'Held back:' steht: als Grund steht dort Haiku. Dann /cockpit report <Ticket-Id> - der Bericht nennt das Modell.
  8. Fenster, Zeitlimit und Worker-Marke lassen sich von Hand kaum ausloesen: cd core/mod/builtin/jaira-cockpit && claude plugin test . - 0 fail, etwa 80 Sekunden.
round: 2
back-from: review
back-by: lane
back-count: 1
stop-after-fix: ""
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
- **2026-12-22 19:11 · Sascha** — critique: Diff als Fremder gelesen. Kein Briefkasten im Store, weil $.session.send es kann; keine zweite Wegregel im Cockpit, weil jaira next_lanes liefert. Nichts zurueckzugeben.
- **2026-12-22 19:11 · Sascha** — waiting: Bughunt (Subagent) und Testlauf mit -race seit 20:11
- **2026-12-22 19:21 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2692 - class: carries() now answers true while the carrying read fails, but code that then reads 'carrying' itself still takes the session for a person's; also metrics core/mod/builtin/jaira-cockpit/hooks/register.tsx:3018-3020 (row says 'teamlead', no ticket) and writeRecord core/mod/builtin/jaira-cockpit/hooks/register.tsx:2222 (no record). example: a worker after a reload, store read of carrying:<id> failing, asks through AskUserQuestion: its question is filed on the project's list as a person's session's would be (before the change carries() threw there and nothing was filed). Edge: needs a store read that fails just then. ran: scratch test in a copy of the mod, storeFailsGets=50 + AskUserQuestion -> questions:/repo holds the worker's question; metrics and record: read
- **2026-12-22 19:21 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2010 - class: refuse() takes givingAtom === ticket for 'the Acceptance pane is on screen', but only the pane's own Close clears it; the ui.close hook (core/mod/builtin/jaira-cockpit/hooks/register.tsx:3824), which hears the person closing a pane, handles the Overview alone. example: press Execute, close the pane with the keyboard while the gates run, a gate refuses: the refusal goes into the closed pane, no message pane, and the next opening clears it - what the comment above the line says must not happen. Edge: nothing is moved or lost, and it was unseen before the change as well; marked change because the check is new. read (the test kit cannot raise the person's ui.close)
- **2026-12-22 19:21 · Sascha** — hunt report: 2 findings, both change, both edges, no blocker: notes on J5PZMF | not read whole: board.ts, register.tsx, threads.ts, texts.ts, tickets.go and their tests were read as this change's diff plus the functions it meets (the pane/overview/drawing parts of register.tsx, most of board.ts and tickets.go were not opened); next.go whole; cockpit suite 1078 pass, go tests of core/lane, core/shipped, core/mod, core/release pass, internal/cli only -run 'Ahead|Next' | not checked: a real $.session.send between two running sessions, a real 30 s time limit on jaira move, closing a pane by key. The hunter had printed the whole ticket before loading the skill, so this was not a hunt blind to the story
- **2026-12-22 19:21 · Sascha** — bughunt: done at 6e189682f - 2 findings (2 change, 0 pre-existing) in 5 modules, first hunt, large files read around the change and not whole; concurrency, error paths, input, permissions checked; files: core/lane/next.go core/lane/next_test.go core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/threads.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/tests/cockpit.test.ts core/mod/builtin/jaira-cockpit/tests/triage.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/J5PZMF.md core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/json_test.go internal/cli/tickets.go
- **2026-12-22 19:21 · Sascha** — waiting: review (neuer Agent) seit 20:21
- **2026-12-22 19:27 · Sascha** — review: done at 6e189682f
- **2026-12-22 19:27 · Sascha** — review: fix-now: (1) acceptWith: Zeitlimit bei 'jaira dod' eines Personen-Hakens - nicht 'nothing was changed' sagen, das Ergebnis ist unbekannt; Test. (2) ui.close-Hook: givingAtom auch fuer ACCEPTANCE leeren, damit eine Absage nach Esc im Nachrichtenfenster steht; Test. Neue shipped.sha256-Zeile fuer register.tsx nicht vergessen.
- **2026-12-22 19:28 · Sascha** — stop-after-fix gesetzt: nur die zwei fix-now-Raender, unter 50 Zeilen, weder Lock noch Parser.
- **2026-12-22 19:32 · Sascha** — stop-after-fix wieder leer: der Fix hat 54 geaenderte Zeilen (49+5), nicht unter 50; der Bughunt laeuft also noch einmal. Fix-now (1) texts.ts refusedUnsure: ohne Antwort auf 'jaira dod' nennt das Fenster den Punkt, der nachzusehen ist, statt 'nothing was changed'. Fix-now (2) ui.close leert givingAtom fuer die Acceptance. Das Testkit kann kein ui.close einer Person ausloesen ($.ui.close fehlt dort), deshalb ruft der Test den Hook direkt; ohne die Zeile wird er rot.
