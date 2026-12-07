---
id: 01M8598M4P91E6PQCSYBFSPJP9
title: "Eine Lane-Datei kann mit agents: N sagen, dass N Agenten die Lane laufen; show --for-lane reicht es weiter"
status: done
ready: true
creator: BeMuCa
assignee: Berk
goal: "Eine lesende Lane laesst sich in ihrer Lane-Datei mit agents: N besetzen; jaira prueft den Wert, reicht ihn an den Agenten weiter, und die Rollen-Skills sagen, wie N Ergebnisse zu einem werden."
context: |-
  Heute laeuft jede Lane mit genau einem Agenten; es gibt keinen Schluessel dafuer (ATDG74, Idee von Berk: 5x Haiku in critique).
  jaira startet selbst keine Agenten. Der Schwarm ist deshalb: ein Schluessel in der Lane-Datei, den 'jaira show <id> --for-lane <lane> --json' ausgibt, und ein Absatz in den Skills jaira-worker und jaira-role-lane (core/role/builtin/).
  Entschieden im Brainstorm zu ATDG74 (Teamlead, 2026-11-23):
  - Schluessel 'agents: N' im Frontmatter, ganze Zahl 1 bis 9, fehlt er, gilt 1 und nichts aendert sich.
  - Erlaubt nur auf lesenden Lanes. agents > 1 auf einer Lane, deren output-produces outcome-what oder plan enthaelt, ist ein Fehler beim Laden - N Agenten im selben Worktree kollidieren.
  - Zusammenfuehren: Vereinigung der Befunde; der tragende Agent prueft jeden Befund am Code, streicht Doppelte und falsche, und schreibt EIN Ergebnis und EIN Verdict. Keine Mehrheit (verliert den Befund, den nur einer fand), kein eigener Zusammenfasser (prueft nichts).
  - Speicher: vor jedem Start free -h; unter 2 GiB verfuegbar nacheinander statt parallel; nie mehr als 4 zugleich. Das steht im Skill-Text, das Binary startet nichts.
  Code: core/lane/lane.go (Lane-Struct, Parser um Zeile 333-440, max-rounds ist das Muster fuer einen Zahlen-Schluessel; Gleichheit um Zeile 960), core/lane/facts.go, die Ausgabe von show --for-lane in internal/cli (dort wo model_tier gesetzt wird), 'jaira lanes show'.
  Achtung: der Zweig origin/feat/ENCFVZ-skill-lane (nicht gemergt) aendert dieselben Stellen in lane.go; klein halten, damit der Konflikt klein bleibt. Aendert sich eine Datei unter core/role/, verlangt ein Test eine neue core/shipped/shipped.sha256 - nachlesen, wie die erzeugt wird.
definition-of-done: "agents: N in einer Lane-Datei wird gelesen; 0, negative Werte, mehr als 9 und Nicht-Zahlen werden beim Laden mit einer Meldung abgelehnt, die Datei und Schluessel nennt; Test in core/lane"
tags:
  - concurrency
  - cli
blocked-by: []
related: []
follows: 01M67K72RDJY2N2R2KQGATDG74
commits:
  - 71f812811bd997015ae675670c35cb4dbceefa15
  - f1ee778db036daa4b03eb05e47b93c9bf6dfbd9e
  - 5d76bb5ea6ef5d9938c6b51bbca759b8f04db33b
  - 89e0e828c5a17825aea40058084893155812fefd
created-at: 2026-11-23T22:43:41Z
updated-at: 2026-12-07T10:42:05Z
updated-by: Berk
claimed-by: worker-fspjp9
claimed-at: 2026-11-30T02:39:14Z
outcome-what: "agents: N (1..9, default 1) is read from lane files on every lane and carried in show --for-lane and lanes show; above 1 the text output, both role skills, README and the lane template say: a lane that changes code runs the N agents one after another (1, then 2, then 3), each on the previous one's result; a lane that only reads runs them in parallel and unites the findings into one result and one verdict. The load refusal on outcome-what/plan lanes is gone."
outcome-why: "Berk's answer 30.11.: allowed on every lane, sequential where the lane changes code, the person judges whether it makes sense; jaira cannot tell whether a lane writes (optimize produces only review-gaps), so it states both rules instead of guessing."
outcome-resolves: "DoD 1, 3-6 met, DoD 2 superseded by Berk's answer; TestParseAgents, TestParseAgentsOnEveryLane, TestShowForLaneCarriesAgents, TestLanesShowCarriesAgents; shipped.sha256 two lines appended"
review-summary: "Full review of 71f812811 and f1ee778db. A lane file may now say agents: N. core/lane/lane.go parses it as a whole number from 1 to 9, defaults to 1 and refuses anything else at load, naming the file and the key. The round-2 commit removed the earlier refusal of agents above 1 on lanes that write: Berk decided on 30.11. that every lane may have it. lanesEquivalent compares Agents, so an adopted lane with a different agents value counts as changed. show --for-lane --json always carries agents, and so does lanes show --json. Their text outputs print a line only above 1, and that line says both rules: if the lane changes code, run the agents one after another, each on the previous one's result; if it only reads, run them in parallel and unite the findings into one result and one verdict. jaira starts no agents itself. jaira-worker and jaira-role-lane each get a section saying the same. Readers also get free -h, at most 4 at once, check every finding against the code and write one verdict with no majority vote, and the person judges whether N makes sense. README, the lane template comment and two release-note lines say the same. shipped.sha256 only gains 4 lines at the end: the two skill files as of each commit, and the HEAD hashes match the files."
question: ""
round: 2
back-from: human
back-by: person
back-count: 1
review-gaps: |-
  note: limit: jaira cannot tell whether a lane changes code, so the agent decides from the lane prompt which of the two rules applies - Berk's decision of 30.11., stated in every place agents is shown
  note: limit: shipped.sha256 also records the skill hashes of the unreleased intermediate commit 71f812811 - append-only and harmless, no build shipped them
  note: elsewhere: a lane file the loader refuses (e.g. agents: 0) makes jaira lanes show <lane> say only 'no lane ... is installed' without the reason (lane loading in internal/cli/tickets.go lanes show, pre-existing for every bad key) - new ticket
test-verdict: "pass: go vet + go test -race ./core/lane ./core/shipped and ./internal/cli -run 'Agents|Template|Roles|Lanes' green; ./core/role green without -race, one -race run failed TestCloseTab* on a timing line ('cache warm for 1 more min') unrelated to this change, rerun green; targeted only per house rule. DoD 1,3-6 verified, 2 superseded. Scratch board: agents: 3 on the adopted in-progress lane loads; show --for-lane text and lanes show name it with both rules, --json agents 3; agents: 0 refused naming file and key. The change writes nothing, so no two-writer case."
hunt-verdict: "pass: bughunt done at f1ee778db, 0 change, 1 pre-existing (note for the person); run by the worker itself, not a fresh reader"
review-verdict: "accept: DoD 1, 3-6 met, DoD 2 superseded by Berk's decision of 30.11. and marked so; targeted tests pass (core/lane, core/shipped, core/role, internal/cli -run Agents); on a scratch board agents: 3 on in-progress loads and lanes show prints the one-after-another/in-parallel line; manifest only appended, HEAD hashes match"
review-round: 2
review-verdict-gaps: |-
  note: limit: jaira cannot tell whether a lane changes code, so the agent decides from the lane prompt which of the two rules applies - Berk's decision of 30.11., stated in every place agents is shown
  note: limit: shipped.sha256 also records the skill hashes of the unreleased intermediate commit 71f812811 - append-only and harmless, no build shipped them
  note: elsewhere: a lane file the loader refuses (e.g. agents: 0) makes jaira lanes show <lane> say only 'no lane ... is installed' without the reason (lane loading in internal/cli/tickets.go lanes show, pre-existing for every bad key) - new ticket
review-check: |-
  1. cd /home/berk/git/.worktrees/jAIra-fspjp9 && go build -o /tmp/jf ./cmd/jaira
  2. mkdir /tmp/fs && cd /tmp/fs && git init && git commit --allow-empty -m init && /tmp/jf init
  3. cp /home/berk/git/.worktrees/jAIra-fspjp9/core/lane/builtin/*in-progress*.md .jaira/lanes/in-progress.md and add a line agents: 3 to its frontmatter
  4. /tmp/jf lanes show in-progress - you see a line 'Agents:      3 - one after another on a lane that changes code, each on the previous one's result; in parallel on a lane that only reads, findings united into one result'
  5. /tmp/jf create t --goal g --context c --dod d ; /tmp/jf show <handle> --for-lane in-progress - the header has 'agents: 3 - if this lane changes code, run them one after another (1, then 2, then 3) ...; if it only reads, run them in parallel ...'; with --json you see "agents": 3
  6. Change the line to agents: 0 and run /tmp/jf show <handle> --for-lane in-progress - a warning names the file and 'agents must be a whole number from 1 to 9'
  7. Read the section 'A lane with several agents' in core/role/builtin/jaira-role-lane/SKILL.md and 'A lane that runs several agents' in core/role/builtin/jaira-worker/SKILL.md - both say one after another for code-changing lanes, parallel plus one united verdict for reading lanes
  Wrong if: step 3/4 refuses agents: 3 on in-progress, step 4 or 5 lacks the one-after-another wording, a lane without the key prints an agents line, or step 6 loads the lane silently.
---

# Eine Lane-Datei kann mit agents: N sagen, dass N Agenten die Lane laufen; show --for-lane reicht es weiter

## Definition of Done

- [x] agents: N in einer Lane-Datei wird gelesen; 0, negative Werte, mehr als 9 und Nicht-Zahlen werden beim Laden mit einer Meldung abgelehnt, die Datei und Schluessel nennt; Test in core/lane
  proof: core/lane/agents_test.go TestParseAgents; core/lane/lane.go Agents parser
- [-] agents > 1 auf einer Lane, die outcome-what oder plan liefert, wird beim Laden abgelehnt; Test
  proof: Berk 30.11.: agents: N allowed on every lane; refusal removed from core/lane/lane.go, TestParseAgentsOnEveryLane loads agents 3 on outcome-what and plan lanes
- [x] jaira show <id> --for-lane <lane> --json traegt agents (1 ohne Schluessel); die Textausgabe und jaira lanes show nennen es nur, wenn es groesser als 1 ist; Test in internal/cli
  proof: internal/cli/agents_test.go TestShowForLaneCarriesAgents, TestLanesShowCarriesAgents; internal/cli/flow.go, tickets.go
- [x] jaira-worker und jaira-role-lane sagen, was bei agents > 1 zu tun ist: N Agenten, Speicherregel, Befunde vereinigen und am Code pruefen, ein Verdict
  proof: core/role/builtin/jaira-worker/SKILL.md 'A lane that runs several agents'; core/role/builtin/jaira-role-lane/SKILL.md 'A lane with several agents' (reading lanes: free -h, max 4, unite findings, one verdict)
- [x] docs und Release-Notiz in core/release/notes/<ID>.md
  proof: README.md 'A lane can run several agents'; core/release/notes/FSPJP9.md; core/lane/template.go
- [x] Auf einer Lane, die Code aendert, sagen show --for-lane und die Rollen-Skills: die N Agenten laufen nacheinander (1, dann 2, dann 3), jeder auf dem Stand des vorigen; lesende Lanes weiter parallel
  proof: internal/cli/flow.go showForLane text line + internal/cli/tickets.go lanes show (TestShowForLaneCarriesAgents, TestLanesShowCarriesAgents check 'one after another' and 'in parallel'); core/role/builtin/jaira-worker/SKILL.md 'A lane that runs several agents', jaira-role-lane/SKILL.md 'A lane with several agents'

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] read the max-rounds path end to end: lane.go parser 422-431, flow.go 750 and 815, tickets.go lanes show 1523 and 1536
- [x] failing tests in core/lane: default 1, 1 to 9 accepted, 0 -1 10 x 2.5 refused with file and key named, agents>1 refused on an outcome-what or plan lane
- [x] failing test in internal/cli: show --for-lane json agents 1 without key and 3 with key; text line only above 1; lanes show
- [x] implement agents in core/lane/lane.go: field next to MaxRounds, parser, equality; no change to facts.go (the board note never shows lane agents)
- [x] implement show --for-lane payload and text in internal/cli/flow.go; lanes show in internal/cli/tickets.go
- [x] skill paragraphs in core/role/builtin/jaira-worker/SKILL.md and jaira-role-lane/SKILL.md, then add the new shipped.sha256 lines with scripts/shipped-history.sh --write
- [x] template.go comment line, README paragraph beside max-rounds, release note core/release/notes/FSPJP9.md
- [x] gofmt, go vet -p 2 on touched packages, targeted tests only, then move to in-progress

## Progress
- **2026-11-23 22:57 · BeMuCa** — pre-process: agents has no runtime effect in jaira; facts.go left alone because the board note never shows lane agents. Default 1 is set in the parser so show prints 1 for an absent key. Lanes that write (outcome-what, plan) reject agents>1 at load, because N agents in one worktree collide.
- **2026-11-23 23:01 · BeMuCa** — critique: agents above 1 is only refused where output-produces names outcome-what or plan. optimize (core/lane/builtin/26-optimize.md) produces review-gaps and edits code ('Make the changes. This lane edits'), so the rule lets agents: N through on it. review and critique produce review-gaps/review-summary and only read, so output-produces cannot tell optimize apart from them. Left alone: the choice is a person's (see question). Everything else in the diff read and found sound: parser, equality, show JSON and text, lanes show, shipped manifest only appended.
- **2026-11-23 23:01 · BeMuCa** — Teamlead zur offenen Frage: die Luecke ist echt (optimize liefert review-gaps und aendert trotzdem Code). Empfehlung (a) - im Schluessel-Text und in beiden Skills steht, dass agents > 1 nur fuer Lanes gilt, die keinen Code aendern; kein neuer Schluessel 'writes', solange nur optimize betroffen ist. Entscheidung liegt bei Berk.
- **2026-11-30 02:32 · Berk** — Antwort Berk 30.11.2026 (woertlich): 'Koennte man nicht sagen dass bei nicht lesenden Lanes multiple agenten genutzt werden koennen, nur dass sie dann in loop einzeln laufen, erst agent 1 dann 2 dann 3.. Der User muss selber aufpassen ob es sinn macht.' Also: agents: N ist auf jeder Lane erlaubt (keine Sperre wie b/c). Auf einer Lane, die Code aendert, laufen die N Agenten nacheinander statt parallel; ob das Sinn ergibt, entscheidet die Person.
- **2026-11-30 02:40 · BeMuCa** — decision for DoD 6 (worker 30.11.): jaira cannot tell whether a lane changes code (optimize produces only review-gaps), so it does not guess. Every place that names agents above 1 - show --for-lane text, lanes show text, both role skills, README, template - states both rules side by side: a lane that changes code runs the N agents one after another (1, then 2, then 3), each on the previous one's result; a lane that only reads runs them in parallel and unites the findings. The JSON keeps only agents: N (no new field) - the skills tell the agent how to read it. Also: the load refusal on outcome-what/plan lanes is removed (Berk: allowed on every lane); DoD 2 is marked superseded, not reworded, so his original criterion stays readable.
- **2026-11-30 02:43 · BeMuCa** — critique (round after Berk's answer, read f1ee778db): none. Let stand: the rule is stated in six places (show text, lanes show text, two skills, README, template) - each is a place a reader meets agents: N, DoD 6 names two of them; the example '(1, then 2, then 3)' is Berk's own and is printed for agents: 2 as well - an illustration, not a count; no JSON field for the order - jaira cannot know it, the skills tell the agent.
- **2026-11-30 02:43 · BeMuCa** — testing: note: edge: pre-existing - a lane file the loader refuses (here agents: 0) makes 'jaira lanes show <lane>' say only 'no lane "in-progress" is installed' (exit 2) without the reason; 'jaira show <id> --for-lane' prints the warning naming file and key. Loader behaviour for every bad lane key, not this ticket's.
- **2026-11-30 02:43 · BeMuCa** — bughunt: done at f1ee778db - 0 change, 1 pre-existing (the lanes show edge above, left as a note for the person: same subject - lane loading - but not this ticket's goal; not filed). Run by the worker itself (brief forbids subagents), not a reader without the ticket. Read core/lane/lane.go agents parse, internal/cli/flow.go showForLane text, internal/cli/tickets.go lanes show. Concurrency: the change writes nothing. Error paths: agents 0 refused at load with file and key. Input: agents 3 on in-progress (outcome-what) now loads.
- **2026-11-30 02:43 · BeMuCa** — report: agents: N allowed on every lane; show --for-lane, lanes show, skills, README, template say: one after another where the lane changes code, in parallel where it only reads | review, not run (brief: stop at review) | review needs a fresh agent; merge into feat/wfhpzt later
- **2026-11-30 02:55 · BeMuCa** — review: done at f1ee778db
- **2026-12-07 10:42 · Berk** — Berk accepted in the chat on 07.12.2026, Claude executed the move
