---
id: 01MAHDXSJRV2D5F0MMPR54X6R6
title: "Der Worker entscheidet beim dritten Zuruecksenden selbst, solange sich am Produkt nichts aendert"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Der Teamlead wird nach drei Runden nur noch geweckt, wenn wirklich eine Entwurfsfrage offen ist, und Tickets drehen wegen Kleinigkeiten keine Extrarunde ueber signoff."
context: |-
  Was falsch ist: nach drei Ruecksendungen derselben Lane haelt der Worker an und fragt den Teamlead. Die Antwort ist fast immer dieselbe, der Worker wartet, und der Teamlead wird geweckt.
  Beleg: in einem anderen Projekt am 23.12.2026 in 6 von 6 Faellen dieselbe Antwort (Bericht der dortigen Sitzung): die Ursache der Befunde entfernen oder die Definition of Done auf das Ziel eingrenzen, eine letzte Korrektur, eine Jagd nur ueber diese Korrektur neben dem frischen Review, alles Weitere als Notiz.
  Echte Entwurfsfrage zum Vergleich: 'welche Symlinks bleiben erlaubt?'. Keine: 'keine Dateien mehr loeschen'.
  Das Zweite: ein Drittel der Meldungen dort waren Tickets, die wegen einer Kleinigkeit aus signoff zurueckkamen. Das Review kennt dafuer 'note: edge: fix-now:' und eine Runde vor signoff; eine offene Kleinigkeit aus der Jagd bekommt die Marke aber nie.
  Wo: core/role/builtin/jaira-worker/SKILL.md, core/role/builtin/jaira-dispatcher, core/role/builtin/jaira-teamlead ('Three rounds of one lane'), core/lane/builtin/40-review.md; der Zaehler ist back-count.
  Wunsch von Alex, 23.12.2026, ueberbracht von der dortigen Sitzung. 20VJQ3 aendert jaira-worker ebenfalls, deshalb danach.
definition-of-done: "Beim dritten Zuruecksenden einer Lane wendet der Worker die Standardantwort selbst an, schreibt sie als decision-Notiz und setzt back-count zurueck; hoechstens einmal je Ticket, danach fragt er den Teamlead"
tags:
  - roles
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T12:27:26Z
updated-at: 2026-12-23T14:28:11Z
updated-by: Sascha
claimed-by: NX2CFP-3140014
claimed-at: 2026-12-23T14:15:32Z
outcome-what: "The worker (and dispatcher) decides the third send-back of one lane itself, once per ticket: remove the cause or narrow the definition of done, a decision (worker) note, back-count=0. It asks when that is used up, the product would change, or a person's criterion would go. The review marks open small edges from the hunt and testing as fix-now."
outcome-why: "The teamlead's answer to a third send-back was nearly always the same, and small hunt edges came back from signoff as an extra round."
outcome-resolves: "The teamlead is woken only for a real design question, and small edges are closed in the one round before signoff."
review-summary: none
review-gaps: "none in the second round (fix of two dispatcher passages, read with both lists); first round: the rule stands once in jaira-worker, the dispatcher's long argument went"
test-verdict: "fail: DoD 5 - jaira-dispatcher 'How you ask' still sends every third round to the parent"
hunt-verdict: "fail: bughunt done at 11a6b3be1, 1 change (contradicts the new rule), 0 pre-existing"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Der Worker entscheidet beim dritten Zuruecksenden selbst, solange sich am Produkt nichts aendert

## Definition of Done

- [x] Beim dritten Zuruecksenden einer Lane wendet der Worker die Standardantwort selbst an, schreibt sie als decision-Notiz und setzt back-count zurueck; hoechstens einmal je Ticket, danach fragt er den Teamlead
  proof: core/role/builtin/jaira-worker/SKILL.md 'The third send-back' steps 1-3 and the first 'Ask instead' point; TestThirdSendBackRuleReadsTheSameEverywhere
- [x] Aendert die Korrektur, was das Produkt tut, oder faellt ein Kriterium der Person weg, fragt der Worker wie bisher; die Rolle nennt je ein Beispiel
  proof: core/role/builtin/jaira-worker/SKILL.md 'Ask instead': symlinks example (product) and old column names example (a person's criterion); same test
- [x] Das Eingrenzen der Definition of Done streicht nie ein Kriterium, das eine Person entschieden hat
  proof: core/role/builtin/jaira-worker/SKILL.md 'Never strike or reword such an item yourself', origin unknown counts as the person's; jaira-teamlead 'never by an item a person decided'; same test
- [x] Das Review markiert auch eine offene kleine Kante aus der Jagd als fix-now, nach denselben Regeln und weiter hoechstens eine Runde
  proof: core/lane/builtin/40-review.md, paragraph after the fix-now rule; TestReviewSignoffAndTeamleadShareTheFourNoteClasses
- [x] Teamlead und Dispatcher beschreiben dieselbe Regel, ein Test haelt die Texte zusammen
  proof: jaira-teamlead 'Three rounds of one lane', jaira-dispatcher 'When to stop', in-progress lane 'The third return'; TestThirdSendBackRuleReadsTheSameEverywhere in core/role/role_test.go
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/54X6R6.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-23 14:15 · Sascha** — teamlead 2026-12-23: der Branch sitzt auf feat/6xm7r2 (6XM7R2) und damit auf feat/20vjq3 (20VJQ3), beide in signoff. Weitere Belege von heute aus diesem Repo: 20VJQ3 und 6XM7R2 brauchten mehrmals dieselbe Antwort; bei 6XM7R2 half erst, die Regel zu verkleinern und eine blocker-rule zu setzen, die sagt, welcher der beiden Fehler der kleinere ist. Die Jagd lief dort einmal vor dem letzten Commit und deckte ihn nicht ab. Es geht um Rollentexte: kurz halten, eher ersetzen als anfuegen. Die Person arbeitet am Rechner: Tests mit nice -n 19, GOMAXPROCS=4 go test -p 2, einzeln.
- **2026-12-23 14:15 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 14:16 · Sascha** — decisions settled before the work (no plan lane on this ticket): (1) 'once per ticket' is read off the ticket itself, a note starting 'decision (worker <date>):' - no new field; a restarted worker sees it. (2) The full rule stands once, in jaira-worker; dispatcher and in-progress lane point at it, a test holds them together. (3) The last hunt stays in the testing lane, which already reads only the diff since the last hunt - not beside the review, because the gate wants hunt-verdict before the ticket leaves testing. (4) An item whose origin the ticket does not say counts as the person's: asking once too often is the lesser mistake. (5) max_rounds refusal text in core/gate unchanged: the worker decides on the third return, before that refusal can come.
- **2026-12-23 14:21 · Sascha** — waiting: bug hunt (background agent) and the full test suite since 15:21
- **2026-12-23 14:24 · Sascha** — bughunt: change: core/role/builtin/jaira-dispatcher/SKILL.md:225 - class: a passage of the same role still sends every third round upward, against the new once-per-ticket rule in "When to stop" (line 499); example: "A question that comes out of your own work — a worker that stopped, a third round of one lane — still goes to the parent", so a dispatcher that follows "How you ask" asks the teamlead where the new rule says it decides itself; the general rule above it (lines 211-217, a stopped worker's question goes up) names no exception either. The line is older (c2df8efbd), the contradiction came with this change. TestThirdSendBackRuleReadsTheSameEverywhere only checks that the new words are present and stays green. Not a blocker: the cost is one question too many; read, and ran: go test ./core/role (ok)
- **2026-12-23 14:24 · Sascha** — hunt report: 1 finding, 1 change (an edge, no blocker), noted on 54X6R6 | read whole: the three roles, the in-progress and review lanes, noteclass_test.go, the release note; read as a diff plus surroundings: role_test.go, shipped.sha256 (generated list); beside them the testing and critique lanes, the signoff role, gate.go and move.go where they count send-backs | not fresh eyes: the hunter ran a plain jaira show and saw goal, outcome and notes before reading its own rules; not checked: how an agent really behaves under the new texts, no live third send-back was run
- **2026-12-23 14:24 · Sascha** — bughunt: done at 11a6b3be1 - 1 finding (1 change, 0 pre-existing) in 11 modules, first hunt; concurrency, error paths, input, permissions checked; files: .jaira/lanes/in-progress.md .jaira/lanes/review.md core/lane/builtin/20-in-progress.md core/lane/builtin/40-review.md core/release/notes/54X6R6.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/noteclass_test.go core/role/role_test.go core/shipped/shipped.sha256
- **2026-12-23 14:25 · Sascha** — testing: class: another passage of a role still sends every third round up; example: jaira-dispatcher/SKILL.md:225; fix: every such passage names the exception, test over it. Suite RC=0; scratch board: count 3 in in-progress after the third send-back, back-count=0 frees the next one.
