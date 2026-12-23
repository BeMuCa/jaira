---
id: 01MAJD1TCTD4ED6YSPC2V7Q8J5
title: "Das Cockpit zeigt nach einer Rueckgabe, was behoben, was geblieben und was neu ist"
status: in-progress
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
updated-at: 2026-12-23T21:54:41Z
updated-by: Sascha
claimed-by: NX2CFP-3568617
claimed-at: 2026-12-23T21:32:07Z
outcome-what: "The Acceptance pane shows for a ticket that was given back what became of each point (fixed, stays with the reason, unclear), marks new notes, folds limits accepted before into one line, and says when no review ran since. The review lane answers each point in a note of its own."
outcome-why: "After a give-back the pane listed the review notes without saying which the person had asked to fix, so fixed points looked as if they were still open."
outcome-resolves: "DoD 1-7 and 9-11 by board.ts returnedOf/markNew/isSeenLimit, the pane and the review lane text, with tests; DoD 8 is the person's: look at the pane of a ticket given back."
review-summary: none
review-gaps: none
test-verdict: "pass: cockpit 1236 tests green, real jaira notes read right on a scratch board; go test ./... runs again after the fix"
hunt-verdict: "fail: a give-back answered or accepted after it is read wrong, see bughunt: change notes"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
- **2026-12-23 21:49 · Sascha** — waiting: Bugjagd (Agent) und go test ./... auf 3155b8002 since 22:49
- **2026-12-23 21:51 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/board.ts:1270 - class: a point the person gave back disappears once they answer a question after it, because the answer is written as a "Given back from <lane>:" note too and returnedOf reads the newest one only. The answer note repeats the review notes still marked fix, but never the words the person typed. Examples: "Given back from signoff: the export loses the last row", then "Given back from human: answer to ...": the pane has no "What you gave back" at all, even with "review: given back 1: stays" on the ticket; with "beheben: - note: a / dazu: and the name" and then an answer, "and the name" is gone. core/lane/builtin/40-review.md:169 (and .jaira/lanes/review.md) has the same rule, so the review answers no such point either. Marked blocker because a request that was not fixed goes unseen; if an answer is meant to replace the give-back, it is an edge. ran: scratch copy of the plugin, claude plugin test . (pane texts hold no section, summary "Execute: done"), and returnedOf under node
- **2026-12-23 21:51 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/board.ts:1294 - class: a give-back in own words that does not come from the Explain pane lists no notes, yet tellsNew is true, so every note that stood there before is marked "new". Example: the line the signoff role hands the person (core/role/builtin/jaira-role-signoff/SKILL.md:178, "Given back from signoff: <rows by number>"), then a review that repeats "note: edge: old" word for word: shown as new. Same for a give-back noted by a teamlead by hand. ran: returnedOf + markNew under node (isNew: true)
- **2026-12-23 21:51 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/board.ts:1268 - class: a give-back is never over: an "Accepted from <lane>:" note after it is not looked at, and on a path without a review lane nobody can answer its points. Example: "Given back from draft-approval: shorten the intro", then accepted there; at the next person lane the pane still says "? unclear: shorten the intro". ran: returnedOf under node
- **2026-12-23 21:51 · Sascha** — bughunt: pre-existing: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2156 - class: openAcceptance writes the shared atoms (giving, choosing, seen, story) with awaits between them, and once() locks per ticket only, so two openings mix. Example: press Acceptance on A, whose jaira show is slow, then on B: B shows its blocker and "give back with 1 note to fix"; when A answers, choosing holds A, and the pane of B shows no notes, yellow, "Execute: done" - an Execute then would accept past the blocker unseen unless a gate refuses. blame: f0424c4580, 5ec947d514, 35c3539cb7 (before the ticket). ran: scratch test with A held, claude plugin test . (blocker row before, none after)
- **2026-12-23 21:51 · Sascha** — hunt report: 4 findings (3 change, 1 of them a blocker; 1 pre-existing), all notes on V7Q8J5 | read whole: hooks/board.ts, hooks/register.tsx, hooks/texts.ts, core/lane/builtin/40-review.md (.jaira/lanes/review.md is identical), the release note; only in part: types/index.d.ts, tests/board.test.ts (helpers and the give-back tests), README.md (the diff), core/shipped (hashes of the changed files and the review.md.gz match) | not checked: the full plugin test suite and go test were not run, the look in a real terminal was not seen; the other hooks files were not read; the hunter had seen the full ticket, its notes included, before starting, so this was not a blind read
- **2026-12-23 21:51 · Sascha** — bughunt: done at 3155b8002 - 4 findings (3 change, 1 pre-existing) in 11 modules, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/review.md README.md core/lane/builtin/40-review.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/V7Q8J5.md core/shipped/lanes/review.0c58717a818b1d78.md.gz core/shipped/shipped.sha256
- **2026-12-23 21:53 · Sascha** — testing: class: a give-back is read from its newest note alone, not from what follows; example: an answer to a question hides the points given back before; fix: read the notes in order in one pass, test over the sequences
- **2026-12-23 21:54 · Sascha** — bughunt-Fund openAcceptance (zwei Fenster mischen sich) ist ein anderes Thema: GD4CZA. decision (worker): eine Rueckgabe bleibt offen, bis sie in derselben Lane angenommen ist; eine Rueckgabe, die eine Frage beantwortet, ergaenzt die offenen Punkte nur. Freitext von Hand (ohne Liste) markiert nichts als neu, weil niemand weiss, welche Notizen damals dastanden.
