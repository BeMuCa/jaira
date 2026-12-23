---
id: 01MAJD1TCTD4ED6YSPC2V7Q8J5
title: "Das Cockpit zeigt nach einer Rueckgabe, was behoben, was geblieben und was neu ist"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Wer ein Ticket nach einer Rueckgabe wieder ansieht, erkennt auf einen Blick, was von seinen Punkten behoben ist, was geblieben ist und was neu dazukam."
context: |-
  Kommt ein Ticket nach einer Rueckgabe wieder in signoff, zeigt das Cockpit die Notizen aus review-gaps, ohne zu sagen, welche davon die Person beheben lassen wollte. Eine Person am 2026-12-23: 'ich sehe wieder dieselben Fehler, auch wenn sie behoben sind'.
  Drei Faelle sehen heute gleich aus:
  - Die Liste ist alt: review-gaps schreibt nur ein neues Review. Kommt das Ticket ohne Review zurueck, stehen die alten Notizen da. So bei 1FV7AN: der offene Punkt war erledigt, die Notiz blieb, und das Ticket wurde ihretwegen noch einmal zurueckgegeben.
  - Grenzen (note: limit:) stehen bewusst in jeder Runde wieder da. So zwei bei W09T8X.
  - Eine neue Kante steht neben der behobenen und klingt aehnlich. So bei W09T8X und ZTP6AP.
  Was die Person beheben lassen wollte, steht heute nur als Text in der Notiz 'Given back from signoff: beheben: ...'.
  Code: core/mod/builtin/jaira-cockpit/hooks, gapItems und reviewGaps in board.ts, das Acceptance-Fenster in register.tsx.
definition-of-done: "Jeder Punkt, den die Person bei der letzten Rueckgabe beheben lassen wollte, steht als behoben oder als geblieben da; ein gebliebener nennt den Grund"
tags:
  - cockpit
blocked-by: []
related: []
commits:
  - d66f995277d589d05d1175b676a6f5f01d6df9d0
created-at: 2026-12-23T21:31:24Z
updated-at: 2026-12-23T21:48:06Z
updated-by: Sascha
claimed-by: NX2CFP-3568617
claimed-at: 2026-12-23T21:32:07Z
outcome-what: "The Acceptance pane shows for a ticket that was given back what became of each point (fixed, stays with the reason, unclear), marks new notes, folds limits accepted before into one line, and says when no review ran since. The review lane answers each point in a note of its own."
outcome-why: "After a give-back the pane listed the review notes without saying which the person had asked to fix, so fixed points looked as if they were still open."
outcome-resolves: "DoD 1-7 and 9-11 by board.ts returnedOf/markNew/isSeenLimit, the pane and the review lane text, with tests; DoD 8 is the person's: look at the pane of a ticket given back."
review-summary: none
review-gaps: none
---

# Das Cockpit zeigt nach einer Rueckgabe, was behoben, was geblieben und was neu ist

## Definition of Done

- [x] Jeder Punkt, den die Person bei der letzten Rueckgabe beheben lassen wollte, steht als behoben oder als geblieben da; ein gebliebener nennt den Grund
  proof: board.ts returnedOf, register.tsx section returned-head; test 'after a give-back each point stands as the review answered it'
- [x] Behoben heisst: das neue Review sagt es. Der Abgleich beruht nicht auf aehnlichem Wortlaut; ist es unklar, steht der Punkt als unklar da, nie als behoben
  proof: board.ts POINT_ANSWER/POINT_STATE: only the review's note 'review: given back <n>: fixed' makes a point fixed; test 'returnedOf reads the last give-back', board.test.ts (rows 'an unknown word', 'not fixed', 'another note that says fixed')
- [x] Eine Notiz, die in dieser Runde neu ist, ist als neu zu erkennen
  proof: board.ts markNew; test 'after a give-back each point stands ...' (new note)
- [x] Gab es seit der Rueckgabe kein Review, sagt das Fenster, dass die Liste von vor der Rueckgabe ist
  proof: board.ts returnedOf isStale; test 'no review since the give-back'
- [x] Grenzen, die die Person bei einer frueheren Runde schon gesehen hat, stehen zusammengefasst in einer Zeile und lassen sich aufklappen
  proof: board.ts isSeenLimit, register.tsx button limits-<id>; test 'only folded limits'
- [x] Ein Ticket ohne Rueckgabe sieht aus wie bisher
  proof: test 'a ticket never given back has no such section, no new mark and folds nothing'
- [x] Release-Note unter core/release/notes/<ID>.md
  proof: core/release/notes/V7Q8J5.md
- [ ] seen by a person: das Acceptance-Fenster eines zurueckgegebenen Tickets ist verstaendlich
- [x] Abnahmeregel: ein Punkt zu Unrecht als unklar oder eine Notiz zu Unrecht als neu ist besser als ein Punkt zu Unrecht als behoben oder eine versteckte Notiz
  proof: test 'returnedOf reads the last give-back', board.test.ts: every unclear row; isSeenLimit keeps a limit turned to fix in sight
- [x] Eingaben, je ein Testfall: Rueckgabe mit Liste, mit dazu:, nur Freitext, als Antwort auf eine Frage; mehrere Rueckgaben (die letzte zaehlt); Antwort ohne Grund, mit unbekanntem Wort, mit Nummer ausserhalb der Liste, zweimal zum selben Punkt (die letzte zaehlt); Ticket nicht lesbar
  proof: test 'returnedOf reads the last give-back', board.test.ts, table over the inputs
- [x] Die review-Lane sagt, wie jeder zurueckgegebene Punkt beantwortet wird, im mitgelieferten Text und in .jaira/lanes gleich
  proof: core/lane/builtin/40-review.md and .jaira/lanes/review.md, 'After a person gave the ticket back', files identical

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] board.ts: letzte Rueckgabe, ihre Punkte und die Antworten des Reviews lesen
- [x] register.tsx, texts.ts, types: Abschnitt 'What you gave back', Marke new, Zeile fuer gesehene Grenzen, Hinweis auf alte Liste, Translate
- [x] core/lane/builtin/40-review.md und .jaira/lanes/review.md: Antwort je Punkt, alte Notizen woertlich
- [x] Tests ueber die Eingabeklassen, README, Release-Note
- [x] scripts/shipped-history.sh --write, Gates

## Progress
- **2026-12-23 21:31 · Sascha** — teamlead 2026-12-23: der Branch geht von feat/rwtd9g ab, der auf feat/2qx7ew sitzt; beide aendern dieselben Dateien und sind fast fertig. Vor signoff erst origin/feat/2qx7ew, dann origin/feat/rwtd9g hineinnehmen. Zuerst klaeren, woher der Zustand 'behoben' kommt: das Review muss es sagen, etwa in einer Zeile je zurueckgegebenem Punkt; das kann eine kleine Aenderung am Text der review-Lane bedeuten. Den kleinsten Weg waehlen, kein neues Feld, wenn eine vorhandene Form reicht. Findet die Jagd immer neue Faelle derselben Regel, die Regel verkleinern. Die Jagd laeuft nach dem letzten Code-Commit. Danach scripts/shipped-history.sh --write, normal pushen. Go-Tests mit nice -n 19 und GOMAXPROCS=4 go test -p 2 unter flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock.
- **2026-12-23 21:32 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 21:34 · Sascha** — offene Entscheidungen: keine fuer die Person. decision (worker): (1) Quelle fuer 'behoben' ist je Punkt eine Notiz des Reviews, 'review: given back <n>: fixed|stays|unclear - <text>', n = Stelle in der letzten Notiz 'Given back from'. Eine Notiz statt eines Feldes: aeltere jaira- und Cockpit-Versionen lesen sie als gewoehnliche Notiz; in review-gaps waere sie dort ein neuer Befund. (2) 'neu' = steht in keiner frueheren Entscheidung Wort fuer Wort; die review-Lane sagt, dass alte Notizen woertlich uebernommen werden. Umformuliert erscheint sie als neu, also zu viel gezeigt statt zu wenig. (3) alte Liste = Urteil aus frueherer Runde (review_round < round) und seit der Rueckgabe keine Notiz 'review: done at' oder 'review: given back'. (4) zugeklappt werden nur Grenzen, die angenommen waren und auf ok stehen; eine auf fix oder ticket bliebe sonst unsichtbar wirksam.
- **2026-12-23 21:47 · Sascha** — in-progress: Give back schreibt Freitext unveraendert; ein Versuch, ihn auch unter 'beheben:' zu stellen, brach 11 Tests und den Text an Worker und Teamlead, deshalb liest returnedOf beide Formen. Cockpit-Tests laufen in 4 Teilen in 1 min statt 2 (describe-Bloecke auf Kopien verteilt).
- **2026-12-23 21:47 · Sascha** — critique: nichts offen. decisionsOf und returnedOf lesen beide die Rueckgabe-Notiz, bleiben aber getrennt: die eine fragt 'letzte Entscheidung je Wortlaut' ueber alle Notizen, die andere die nummerierten Punkte der letzten Rueckgabe.
