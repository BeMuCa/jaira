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
  - 2002c18cbb9602c60cf0421a0727e0ca972cdf91
  - 65063aad4ee41eeed0f287a5d0fdad75523ade42
created-at: 2026-12-23T21:31:24Z
updated-at: 2026-12-23T22:10:57Z
updated-by: Sascha
claimed-by: NX2CFP-3568617
claimed-at: 2026-12-23T21:32:07Z
outcome-what: "The Acceptance pane shows for a ticket that was given back what became of each point (fixed, stays with the reason, unclear), marks new notes, folds limits accepted before into one line, and says when no review ran since. The review lane answers each point in a note of its own. Words typed without any note go onto the ticket under beheben:/dazu:."
outcome-why: "After a give-back the pane listed the review notes without saying which the person had asked to fix, so fixed points looked as if they were still open."
outcome-resolves: "DoD 1-7 and 9-11 by board.ts returnedOf/markNew/isSeenLimit, the pane and the review lane text, with tests; DoD 8 is the person's: look at the pane of a ticket given back."
review-summary: none
review-gaps: none
test-verdict: "pass: 5593493a6 - cockpit 1238 tests green, go test core/lane core/shipped core/mod core/release internal/cli green; DoD 8 left for the person"
hunt-verdict: "fail: a give-back with an answer in it is skipped though it lists points to fix (board.ts:1286), third return from testing"
round: 4
back-from: testing
back-by: lane
back-count: 1
question: ""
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
  proof: test 'returnedOf reads the last give-back and only the review's own answers', table over the inputs, a line listed twice among them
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
- **2026-12-23 21:54 · Sascha** — critique: die drei bughunt-change-Funde sind an der Ursache behoben, ein Durchlauf ueber die Notizen in Reihenfolge; kein neuer Punkt.
- **2026-12-23 21:55 · Sascha** — waiting: Bugjagd (Agent) und Go-Tests auf 2002c18cb since 22:55
- **2026-12-23 21:59 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/board.ts:1308-1314 - class: the pane numbers the points by other rules than the review lane prompt does (core/lane/builtin/40-review.md:170-175, same text in .jaira/lanes/review.md), so an answer lands on the wrong point and an open one reads "fixed". Place 1, a line that stands twice under beheben: (gapItems does not drop duplicates): the pane merges it, the prompt counts every line; example: beheben: X, X, c with answers 1 fixed, 2 fixed, 3 stays shows c = fixed. Place 2, a give-back accepted in its lane and later one that answers a question: the pane starts at 1 (open is undefined), the prompt says to count the points of the give-back before it, accepted or not; example: Given back from human [a], Accepted from human, Given back from human [b + answer to], answers 1 fixed (a), 2 stays (b) shows b = fixed. Place 3, which lane ends it: the pane keeps the lane of the first give-back, the prompt takes the lane of the newest; example: Given back from signoff [a], Given back from human [b + answer to], Accepted from human - the review skips the part, the pane shows a and b as unclear. ran: returnedOf on these note lists with node --experimental-strip-types (all three as described); the prompt side read, not run with a model
- **2026-12-23 21:59 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/board.ts:1318 - class: isPanes takes the notes directly before and after the give-back as the cockpit's own, but other sessions write notes in between (register.tsx givingBack runs handOver between its two notes, deciding pulls and moves between its decision: and the give-back); example 1: a worker note between "Given back from signoff: the docs" and "cockpit: given back to ..." gives tellsNew false, so new notes lose their "new" mark; example 2: a note between "decision: 1) add it" and its give-back gives tellsNew true, so old notes read as new. Only the mark is wrong, no point or state; ran: returnedOf on both note lists with node --experimental-strip-types; the timing itself read, not reproduced live
- **2026-12-23 21:59 · Sascha** — hunt report: 2 findings, both change (1 blocker, 1 edge), notes on V7Q8J5 | read as a diff since 3155b8002: both review.md copies, board.ts, board.test.ts, shipped.sha256; read new: review.1eae105642ca7c23.md.gz (matches the lane file and its hash); no change since in the other files; claude plugin test: 1236 pass, 0 fail | not checked: the pane in a live session, and how a model numbers the points from the prompt
- **2026-12-23 21:59 · Sascha** — bughunt: done at 2002c18cb - 2 findings (2 change, 0 pre-existing) in 6 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/review.md README.md core/lane/builtin/40-review.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/V7Q8J5.md core/shipped/lanes/review.0c58717a818b1d78.md.gz core/shipped/lanes/review.1eae105642ca7c23.md.gz core/shipped/shipped.sha256
- **2026-12-23 22:00 · Sascha** — testing: class: two sides work out the points by rules that differ; example: a line listed twice shifts every later answer; fix: one simple rule for both - the lines of one note, no merging, no guess from neighbouring notes
- **2026-12-23 22:04 · Sascha** — decision (worker): Regel verkleinert statt ausgebaut: Fenster und review-Lane zaehlen die Zeilen einer einzigen Notiz, der letzten Rueckgabe ohne 'answer to'. Kein Zusammenfuehren, kein Ende durch Annahme, kein Raten aus Nachbarnotizen. Grenzen: Punkte, die mit der Antwort auf eine Frage zusammen zurueckgehen, stehen nicht in der Liste; nach einer Annahme bleiben die Punkte im naechsten Personen-Fenster stehen. Give back nur mit Worten schreibt sie jetzt unter 'beheben:' 'dazu:', damit neue Notizen sicher erkennbar sind; bei Freitext von Hand oder aus Explain sagt das Fenster, dass neue nicht markiert sind.
- **2026-12-23 22:04 · Sascha** — waiting: Bugjagd (Agent) auf 65063aad4 since 23:04
- **2026-12-23 22:08 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/board.ts:1286 (and GIVEN_FROM at :1258; same rule in core/lane/builtin/40-review.md:169-171 and .jaira/lanes/review.md) - class: the newest give-back is skipped without a word, and the pane shows an older one, or nothing, as "What you gave back". Example 1, the cockpit's own Execute with a note set to fix and the question answered: "Given back from human: beheben: - blocker: b / dazu: answer to "A?": A" after an older give-back [a] answered "1: fixed" shows only a = fixed, b nowhere; without an older one there is no section at all, and the review lane is told to answer no point. Example 2, the person's own words quote it: "beheben: / dazu: the answer to "how many" is wrong" is skipped too, and the review's answer to it lands on the older point. Example 3, by hand: "Given back from signoff (person, by hand): b" does not match GIVEN_FROM. Blocker because definition-of-done item 1 (each point of the last give-back stands there) is not met for example 1, reached by buttons alone; the notes themselves still show under the review notes if the review repeats them. ran: returnedOf on these note lists with node --experimental-strip-types
- **2026-12-23 22:08 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/board.ts:1294-1298 and :1268 - class: under "beheben:" the pane counts only "- " and "dazu:" lines and stops the note at a line starting "#", while the review lane text (core/lane/builtin/40-review.md:171-172) counts the lines as they stand; a list written by hand loses points or shifts them. Examples: "1. a / 2. b" gives no point at all; "- a / #79 too / - c" loses c; "- a long / second line / - c" with answers 1 fixed, 2 fixed, 3 stays shows c = fixed. Edge, not a blocker: the cockpit writes only one-line "- " and "dazu:" lines, so it needs a hand-written list, and the wrong "fixed" also needs a review that counts the wrapped line. core/ticket/body.go:127 keeps a "#79" line inside its note. ran: returnedOf on these note lists with node --experimental-strip-types; how a model counts was read, not run
- **2026-12-23 22:08 · Sascha** — hunt report: 2 findings, both change (1 blocker, 1 edge), notes on V7Q8J5 | read as a diff since 2002c18cb: both review.md copies (identical), board.ts, register.tsx, texts.ts, board.test.ts, shipped.sha256; new: review.47327bdb5e800bef.md.gz (matches the lane file); the other files unchanged; claude plugin test: 1238 pass, 0 fail | not checked: the pane in a live session, go test, how a model counts the points; not a blind read: the hunter printed the whole ticket, notes and decisions included, before starting, and example 1 of the blocker is a limit the worker had written down as a decision
- **2026-12-23 22:09 · Sascha** — bughunt: done at 5593493a6 - 2 findings (2 change, 0 pre-existing) in 7 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/review.md README.md core/lane/builtin/40-review.md core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/V7Q8J5.md core/shipped/lanes/review.0c58717a818b1d78.md.gz core/shipped/lanes/review.1eae105642ca7c23.md.gz core/shipped/lanes/review.47327bdb5e800bef.md.gz core/shipped/shipped.sha256
- **2026-12-23 22:09 · Sascha** — question an den Teamlead: testing schickt zum dritten Mal zurueck. Fund: eine Rueckgabe, die zugleich eine Frage beantwortet, wird uebersprungen, obwohl unter beheben: Punkte stehen; das Fenster zeigt dann eine aeltere oder gar keine (DoD 1). DoD ist richtig, die Regel war falsch gewaehlt: jede Runde traf dieselbe Frage, welche Notiz zaehlt. Noch eine Runde mit dieser Regel: es zaehlt die neueste Rueckgabe mit mindestens einem Punkt; Punkt = Zeile mit "- " oder "dazu:", die nicht mit answer to beginnt? 1) ja, diese Runde noch, danach Jagd (Recommended) 2) nein, so lassen und als bekannte Grenze der Person zeigen
- **2026-12-23 22:09 · Sascha** — decision (teamlead 2026-12-23): eine letzte Runde. Es zaehlt die neueste Rueckgabe, unter der mindestens ein Punkt steht. Ein Punkt ist nur, was das Cockpit selbst unter 'beheben:' schreibt; Schreiben und Lesen benutzen dieselbe Stelle im Code (decisionLines), damit nichts aus Prosa geraten wird. Eine frei geschriebene Rueckgabe ohne solche Punkte ergibt keine Liste, und das Fenster sagt, dass es sie nicht zuordnen kann, statt eine aeltere zu zeigen. Findet die Jagd danach nur noch Kanten ohne Datenverlust, werden sie 'note: limit:' und das Ticket geht weiter; nur ein Blocker haelt es noch an.
