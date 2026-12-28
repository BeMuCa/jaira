---
id: 01M67C1CS0YSRBA5PY8KCEYMK1
title: "Ein Board-Typ 'Projektidee': Idee rein, aehnliche Ideen recherchieren, Nutzen pruefen (abwaehlbar), weitere Schritte"
status: done
ready: true
creator: berkc
assignee: Berk
goal: "Eine Projektidee laeuft durch ein eigenes Board: Recherche nach Aehnlichem, optional eine Nutzen-Pruefung, und was sonst noetig ist, bevor gebaut wird."
context: |-
  Wunsch von berkc am 30.10.2026: 'We should create a Project Idea board ... take in a Projekt idea, then we do steps like researching similar ideas, validating the usefullness of the idea (this is a lane that we can skip, its asked while creating the ticket) and other steps necessary (start an agent to brainstorm this board idea a little)'.
  Werkzeug: Board-Typen aus Y2C9QN (core/lane/boardtypes/<typ>/: description, order, Lane-Dateien) - Ordner statt Go-Code.
  Abwaehlbare Lane = requires-option wie brainstorm/pre-process (core/lane/lane.go:120).
  Verwandt: P5ABVR (Ideen-Board fuer den Hackathon).
definition-of-done: "Brainstorm: Lanes mit Zweck, Prompt-Skizze und welche abwaehlbar sind"
tags:
  - cli
blocked-by: []
related:
  - 01M5659DPY9FK72XVMZFY2C9QN
  - 01M5GFB5KWABVZVWWDVNP5ABVR
commits:
  - 97d029035a0fb53ab3edc6e7c09d5820ad3d3636
  - cc497726e1579e85dcdbd5645c81d979e02ae610
  - 8a7f3b93e519344a66eb0ad73f051b36ae162ddf
  - 9b5c96c228ac1cbaeec660b46ae161fbcb67412a
  - 1946cfe4200d99035d3528103b2926d88634a714
  - d6f4944f0ce255a5c80f508e4eed967e42e350a1
  - 4acf67debc5033127a5976803b3f1aa1a91c76e9
created-at: 2026-10-30T21:39:15Z
updated-at: 2026-12-28T10:53:06Z
updated-by: Berk
claimed-by: merge-ceymk1
claimed-at: 2026-12-28T02:58:52Z
outcome-what: "Board type project-idea (ideas, sharpen, research, value, cut, human, signoff, done), an options file that pre-ticks value on its new tickets, a done lane without commits, and the gate rule that an agent cannot step over a lane only a person leaves, now also when it leaves a parking lane. After the merge of origin/master the ideas lane says that a new idea needs a context."
outcome-why: "Ideas need their own route to a go/no-go a person takes; the shipped done lane asks for commits an idea never has."
outcome-resolves: "Every item, proofs on the items; merge tried on a scratch board. Checked: concurrency (create writes file by file as on master; 4G07X9 makes it atomic), error paths, unusual input, permissions (the gate rule, unchanged)."
review-summary: "Full review at 4acf67deb (90 changed lines since the last review, too many for a delta). 'jaira boards create <name> --type project-idea' now builds a board for ideas: ideas, sharpen, research, value, cut, human, signoff, done. human and signoff are the shipped lanes; done is the shipped lane without the demand for commits, because an idea has none. A new plain-text file 'options' in a board's lanes directory names the Options a new ticket starts ticked; the type uses it to switch the value check on, and one command switches it off per ticket. 'jaira update --lanes' leaves the type's own done lane alone. The gate has a new rule for every board: a move that is not the accept key cannot step over a lane only a person leaves. Since the last review the rule also holds on the way out of a parking lane: it counts from the lane the ticket was parked from, that lane included, or from the front of the board when none is known. So blocked -> done is refused, and the detour over the default board that the last review found is closed; going back to work and on to signoff still works. A person accepts the idea in signoff and it lands in done without a commit."
review-gaps: |-
  note: edge: internal/cli/setfields.go:60 - jaira set refuses status and approved but not parked-from, which the gate now trusts (core/gate/gate.go:232). Ran: a ticket parked from backlog, 'jaira set <id> parked-from=done', then move --to done would be allowed without a person or --force. No blocker: it takes forging a field jaira writes itself, no ordinary move leaves that value. Fix: refuse parked-from in jaira set, as approved is
  note: edge: internal/cli/setfields.go:102 - set board= keeps the lane when the new board has one of that name, and no gate looks at it. In a repository whose default board has no signoff an agent runs set board=default, move --to done, set board=ideas, and the idea is in done on the ideas board; ran, no --force. With the shipped lanes the route is refused. Fix: a board change into a terminal lane behind a lane only a person leaves is refused or lands in the first lane - a new rule, so a choice
  note: edge: core/inbox/derive.go:92 announces an idea in done as "pull request ready", and internal/cli/logbook.go:340 asks for its commits by hand, although this board's done asks for none; ran the inbox. Fix: both skip a ticket whose terminal lane has no requires-commits
  note: edge: internal/cli/create.go:212 - with a .jaira/template.md the body comes from the template and the board's options file is not applied, so value is not ticked and is skipped, while the release note says every new ticket starts with it ticked; ran. Fix: add the resolved Options to a template body that has none, or say it in the note
  note: edge: core/lane/defaultboard.go:190 - a name in a board's options file that no lane requires is dropped without a word: with "vlaue" the value check starts unticked and jaira lanes --board says nothing; ran. Fix: warn in LoadBoard, as Validate does for the per-user default board
  note: limit: which boards the step-over rule in core/gate/gate.go:494 covers is Berk's decision. As built it covers every board and also a person who types jaira move at a terminal or uses the m key in the board; the refusal then still says "an agent". The accept key and --force pass
  note: limit: DoD 2 names the lanes without signoff; the order has it before done by the decision of 2026-11-30
  note: limit: isTypeLane (core/lane/boardtypes.go:182) knows only this release's type lanes; once a type lane changes, boards made from the old one read as edited
  note: limit: the options file acts on tickets created on the board; one moved there with set board= keeps its Options
  note: elsewhere: core/lane/order.go:385 counts the tickets of every board, so 'jaira lanes remove signoff' on the default board is refused because of an idea in signoff on another board; there before this change - new ticket
  note: elsewhere: core/validate/validate.go:342 says "cannot leave the backlog yet" on a board without a backlog - new ticket
  note: elsewhere: jaira lanes show has no --board - new ticket
test-verdict: "pass: at 4acf67deb gofmt, vet clean; core/gate, core/move, core/release, core/lane, internal/wintrap ok; internal/cli ProjectIdea ok, red without the gate change; TestAgentCannotStepOverAHumanExitLaneByParking red without it for all six refused cases. Built binary in a scratch repo: blocked -> done exit 3, -> signoff, -> in-progress, -> todo allowed, --force allowed. Full race suite runs before the push."
hunt-verdict: "pass: bughunt done at 4acf67deb, 1 change edge: 'jaira set <id> parked-from=done' forges the way round the gate; left, closing it is a second place (internal/cli/setfields.go) outside the agreed scope"
review-verdict: "accept: all six items hold, and the blocker of the last review is closed on both routes it named; no new blocker. Not beyond doubt on DoD 6: two deliberate detours remain (forging parked-from, or a default board without signoff). I read them as missing guards, not as a broken item, because no ordinary move on the shipped lanes gets an idea into done without a person"
review-round: 5
review-verdict-gaps: |-
  note: edge: internal/cli/setfields.go:60 - jaira set refuses status and approved but not parked-from, which the gate now trusts (core/gate/gate.go:232). Ran: a ticket parked from backlog, 'jaira set <id> parked-from=done', then move --to done would be allowed without a person or --force. No blocker: it takes forging a field jaira writes itself, no ordinary move leaves that value. Fix: refuse parked-from in jaira set, as approved is
  note: edge: internal/cli/setfields.go:102 - set board= keeps the lane when the new board has one of that name, and no gate looks at it. In a repository whose default board has no signoff an agent runs set board=default, move --to done, set board=ideas, and the idea is in done on the ideas board; ran, no --force. With the shipped lanes the route is refused. Fix: a board change into a terminal lane behind a lane only a person leaves is refused or lands in the first lane - a new rule, so a choice
  note: edge: core/inbox/derive.go:92 announces an idea in done as "pull request ready", and internal/cli/logbook.go:340 asks for its commits by hand, although this board's done asks for none; ran the inbox. Fix: both skip a ticket whose terminal lane has no requires-commits
  note: edge: internal/cli/create.go:212 - with a .jaira/template.md the body comes from the template and the board's options file is not applied, so value is not ticked and is skipped, while the release note says every new ticket starts with it ticked; ran. Fix: add the resolved Options to a template body that has none, or say it in the note
  note: edge: core/lane/defaultboard.go:190 - a name in a board's options file that no lane requires is dropped without a word: with "vlaue" the value check starts unticked and jaira lanes --board says nothing; ran. Fix: warn in LoadBoard, as Validate does for the per-user default board
  note: limit: which boards the step-over rule in core/gate/gate.go:494 covers is Berk's decision. As built it covers every board and also a person who types jaira move at a terminal or uses the m key in the board; the refusal then still says "an agent". The accept key and --force pass
  note: limit: DoD 2 names the lanes without signoff; the order has it before done by the decision of 2026-11-30
  note: limit: isTypeLane (core/lane/boardtypes.go:182) knows only this release's type lanes; once a type lane changes, boards made from the old one read as edited
  note: limit: the options file acts on tickets created on the board; one moved there with set board= keeps its Options
  note: elsewhere: core/lane/order.go:385 counts the tickets of every board, so 'jaira lanes remove signoff' on the default board is refused because of an idea in signoff on another board; there before this change - new ticket
  note: elsewhere: core/validate/validate.go:342 says "cannot leave the backlog yet" on a board without a backlog - new ticket
  note: elsewhere: jaira lanes show has no --board - new ticket
review-check: |-
  The rule that an agent cannot step over a lane only a person leaves holds on every board, and now also for blocked -> done; accepting this is Berk's decision.
  1. cd ~/git/.worktrees/jAIra-ceymk1 && export JAIRA_USER=tester T=$(mktemp -d) && export JAIRA_HOME=$T/home J=$T/jaira && go build -o $J ./cmd/jaira && mkdir $T/repo && cd $T/repo && git init -q && $J init && $J boards create ideas --type project-idea --description Ideas  -> the last lines show ideas → sharpen → research → value → cut → human → signoff → done
  2. $J create "an idea" --board ideas --context c --goal g --dod d --assignee tester ; then I=<the id it prints> ; $J show $I  -> under Options stands "- [x] value"
  3. $J dod $I 1 --done --proof p ; $J move $I --to cut ; $J move $I --to done --what w --why y --resolves r  -> the last move is refused and names signoff
  4. $J move $I --to signoff --what w --why y --resolves r ; then $J board, press b, choose ideas, go right to Human Review, press enter, then a  -> the idea is in Done, although it has no commit
  5. $J create "code" --context c --goal g --dod d --assignee tester ; then C=<its id> ; $J dod $C 1 --done --proof p ; git commit -q --allow-empty -m "$C" ; $J move $C --to in-progress ; $J move $C --to blocked --reason x ; $J move $C --to done --what w --why y --resolves r  -> the last move is refused and names signoff
  6. $J move $C --to in-progress  -> works: going back to work is still free. Then in $J board press m on it and choose Done  -> refused as well, though you are a person: decide whether you want that on your normal board
round: 5
back-from: review
back-by: lane
back-count: 1
executed-by: opus-5-6
given-back: 0 before round 5
---

# Ein Board-Typ 'Projektidee': Idee rein, aehnliche Ideen recherchieren, Nutzen pruefen (abwaehlbar), weitere Schritte

## Definition of Done

- [x] Brainstorm: Lanes mit Zweck, Prompt-Skizze und welche abwaehlbar sind
  proof: notes 2026-10-30 21:44 (brainstorm), 2026-10-30 23:45 (answers), 2026-11-30 02:39 (teamlead: names)
- [x] 'jaira boards create <name> --type project-idea' legt ein Board mit den Lanes ideas, sharpen, research, value, cut, human, done an; 'jaira boards types' listet den Typ; Test
  proof: core/lane/boardtypes/project-idea/order (now with signoff before done, teamlead decision 2026-11-30); TestProjectIdeaType (core/lane/boardtypes_test.go:109); 'boards types' in TestProjectIdeaRunsToSignoffWithoutCommits (internal/cli/boards_test.go:357)
- [x] Die Lane value ist abwaehlbar (requires-option) und auf einem neuen Board dieses Typs standardmaessig an; Test
  proof: project-idea/value.md requires-option: value; project-idea/options + core/lane/boards.go:105 + ResolveOptions (core/lane/defaultboard.go); TestProjectIdeaType, TestProjectIdeaRunsToSignoffWithoutCommits (value on and off)
- [x] Ein Ticket ohne Commits erreicht auf diesem Board die terminale Lane; done und human sind die vorhandenen Lanes, keine neue gleicher Art; Test
  proof: project-idea/done.md = built-in done minus requires-commits; human and signoff are the built-in files (byte-equal, TestProjectIdeaType); a person's signoff->done without commits passes the gate: TestAgentCannotStepOverAHumanExitLane (core/gate/humanexit_test.go:62)
- [x] Prompts englisch; research sucht auch in .jaira/logbook und den eigenen Repos; Release-Note
  proof: core/lane/boardtypes/project-idea/research.md ('.jaira/logbook/', 'jaira projects'); core/release/notes/CEYMK1.md
- [x] An agent cannot move an idea into done: it passes signoff, which only a person leaves forward; Test (decision teamlead 2026-11-30)
  proof: core/gate/gate.go CheckAdvance and parkedFrom; TestAgentCannotStepOverAHumanExitLane, TestAgentCannotStepOverAHumanExitLaneByParking, TestProjectIdeaRunsToSignoffWithoutCommits (board=default round trip)

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] type folder core/lane/boardtypes/project-idea: description, order, options, ideas/sharpen/research/value/cut lanes, done.md without requires-commits
- [x] options file: CreateBoard copies it, LoadBoard reads it, ResolveOptions ticks it
- [x] tests: create the type, value pre-ticked and deselectable, idea without commits reaches done
- [x] release note, scratch-board walk-through

## Progress
- **2026-10-30 21:42 · berkc** — Brainstorm YCVW0X (Agent, 30.10.2026) - Abgrenzung, Quellen, Ergebnisform, Empfehlung.

Kurz: Ein Skill /jaira-role-fit. Er liest lokal Spuren der Arbeitsweise (git log, jaira-Metriken, Struktur der Claude-Code-Sitzungen), stellt dann wenige Interviewfragen und endet mit einem von drei Urteilen: passt so / passt mit diesen Boards und Lanes / passt nicht. Geschrieben wird nichts ohne Ja.

Was heute da ist (geprueft mit jaira 0.5.7):
- Rollen sind Markdown unter core/role/builtin/<name>/SKILL.md, teils mit Python-Helfer (logbook-summary/collect.py, acceptance/build.py); 'jaira roles install' schreibt sie in den Skills-Ordner. Ein Helfer-Skript braucht also keine neue Runtime.
- 'jaira boards create' gibt es in 0.5.7 NICHT. Ein Board ist heute ein Verzeichnis .jaira/boards/<name>/ mit Lane-Dateien, order und description. 'jaira boards create <name> --type' bringt erst Y2C9QN (steht in signoff, nicht auf master).
- Vorhandene Bausteine fuer den Vorschlag: 'jaira lanes add|remove|move|use', 'jaira lanes market', 'jaira lanes default --lanes', 'jaira lanes template --board'. 'jaira lanes add --help' zeigt kein --board (nicht geprueft, ob es vom Elternbefehl geerbt wird).
- Sitzungsprotokolle: ~/.claude/projects/<cwd mit - statt />/<uuid>.jsonl, eine JSON-Zeile pro Eintrag (type, timestamp, cwd, gitBranch, message.content[] mit tool_use name/input). Subagenten liegen in .../<uuid>/subagents/*.jsonl.
- Auf diesem Rechner: 107 Dateien in 14 Projekten, davon 97 Subagenten-Dateien. Claude Code raeumt alte Sitzungen weg -> die Datenlage ist duenn, das Interview ist kein Extra, sondern Pflicht.
- Nur die Namen ausgezaehlt (kein Text gelesen): Skill-Aufrufe disciplined-implementation 9, exploration-router 7, jaira-worker 5, rigorous-reasoning 4; Agent-Aufrufe meist ohne subagent_type (80). Der Lane-Zweck steckt also eher in Skill-Namen und Agent-'description' als im Agententyp.
- ~/.jaira/metrics.csv hat pro Lauf lane, loops, verdict, tool_uses - zeigt, welche Lanes wirklich gelaufen sind und welche Schleifen sich drehen.
- ~/.claude/settings.json: Hooks (PreToolUse, Stop, SubagentStop ...) und ~97 Skills - Namen sagen viel (gsd-*, quality-run = critique/optimize/test).
- Vorbild ausserhalb: gsd-profile-user / gsd-user-profiler bauen ein Profil aus Sitzungsnachrichten - genau das, was wir NICHT wollen (liest Text).

Ablauf des Skills:
1. Einwilligung pro Quelle einholen: "Darf ich git log dieses Repos lesen? Die Struktur deiner Claude-Sitzungen fuer dieses Repo? Fuer alle Repos?" Ohne Ja wird die Quelle uebersprungen.
2. Repo-Spuren: git log (Praefixe feat/fix/refactor/docs, Anteil Commits mit Ticket-Id, Branch-Namen, PR-Merges ja/nein, wie viele Autoren), CLAUDE.md/AGENTS.md, ob .jaira/ schon da ist, 'jaira boards', 'jaira lanes'.
3. Sitzungs-Spuren ueber ein mitgeliefertes collect.py: liest NUR type, timestamp, gitBranch, tool_use.name, input.subagent_type, input.skill. Agent-'description' nur per Stichwortabgleich gegen Lane-Ids (critique, review, test, optimize, plan ...) zu einer Zahl verdichtet, nie ausgegeben. Ergebnis: Folgen wie "implementieren -> Kritik -> Optimieren -> Test" mit Haeufigkeit.
4. jaira-Spuren: metrics.csv (welche Lanes laufen, Schleifenzahl, Abbrueche), Tickets die lange in einer Lane stehen.
5. Befund zeigen: 5-8 Zeilen, nur Muster und Zahlen, jede mit Quelle ("in 9 von 12 Sitzungen nach Implementierung ein Review-Skill").
6. Interview, eine Frage pro Runde (Technik aus PP24H1): nur die Luecken, die die Spuren offen lassen - arbeitest du allein oder im Team, gibt es Arbeit ausser Code (Video, Recherche, Doku) die ein eigenes Board braucht, wo soll ein Mensch zwingend drauf schauen.
7. Urteil, eins von drei: (a) jaira passt nicht - z.B. ein Mensch, ein Kurzprojekt, keine mehrstufige Arbeit, oder schon ein anderes System (GSD .planning/) das dasselbe tut; Begruendung in einer Zeile, Ende. (b) passt mit Standard-Board. (c) passt mit diesen Aenderungen.
8. Vorschlag als fertige Befehle, die die Person bestaetigt oder streicht, z.B.:
   jaira init
   jaira lanes add critique; jaira lanes add optimize; jaira lanes add testing
   jaira lanes remove pre-process
   jaira lanes default --lanes backlog,todo,in-progress,critique,testing,signoff,done   (wenn es fuer alle Repos der Person gelten soll)
   jaira boards create research --type research   (erst nach Y2C9QN; bis dahin: "lege .jaira/boards/research/ an" als Schritt mit 'jaira lanes template --board')
   jaira roles install
9. Nach Ja: Befehle ausfuehren, 'jaira lanes' und 'jaira boards' zur Kontrolle zeigen. Nichts committen (Lane-Dateien reisen mit dem naechsten Code-Commit bzw. per 'jaira share').

Datenschutz-Grenzen (gehoeren woertlich in die SKILL.md):
- Nur lokal, nichts verlassen den Rechner ausser der Zusammenfassung im eigenen Chat.
- Nie Gespraechstext, Prompts, Tool-Ein-/Ausgaben, Dateiinhalte aus Sitzungen zitieren oder speichern - nur Namen, Zeitstempel, Zaehlungen, Reihenfolgen.
- Standard nur das Projektverzeichnis des aktuellen Repos; andere Projekte nur nach eigenem Ja, und dann nur aggregiert ohne Projektnamen.
- Der Befund landet nicht auf dem Board und nicht in einer Datei, ausser die Person verlangt es.
- Andere Agenten (Codex, opencode ...): kein Transkript-Format bekannt -> Schritt 3 entfaellt, git + Interview reichen. Damit bleibt die CLI-Regel "jeder bash-faehige Agent" gewahrt.

Verhaeltnis zu den anderen Tickets - Empfehlung: zusammenlegen, ein Skill.
- 7BWHCN und YCVW0X sind dieselbe Idee; YCVW0X fuegt nur das Urteil "passt nicht" hinzu. 7BWHCN in YCVW0X aufgehen lassen; sein DoD-Punkt "an diesem Repo findet er critique/optimize/testing nach in-progress" wird Abnahmetest von YCVW0X.
- PP24H1 aufteilen: der Board/Lane-Teil ist Schritt 6-8 hier (gleiche Interviewtechnik). Was bleibt - Milestones, Epics, Roadmap fuer ein neues Vorhaben - ist ein anderer Moment (Planung eines Vorhabens, nicht Einrichtung eines Arbeitsablaufs) und bleibt als kleinerer PP24H1, der den Fit-Skill am Ende aufrufen kann oder umgekehrt.
- Abhaengigkeit: Y2C9QN (boards create --type) zuerst mergen, sonst muss der Skill Board-Verzeichnisse von Hand beschreiben.

Alternative 1: Alles (YCVW0X + 7BWHCN + PP24H1) in eine Rolle mit Modi board/milestone.
- Kosten: eine SKILL.md von ~250+ Zeilen, zwei Ausloeser in einem Prompt; Milestone-Fragen stoeren jemanden, der nur seinen Ablauf einrichten will. Spart eine Rolle, verliert Schaerfe.
Alternative 2: Kein Skill, sondern 'jaira suggest' im Go-Binary, das Transkripte selbst parst.
- Kosten: hoch - bindet das Binary an das interne JSONL-Format von Claude Code (aendert sich ohne Ankuendigung), widerspricht "jeder bash-faehige Agent", waechst gegen "kleiner als paca". Vorteil nur: deterministisch und testbar. Ablehnen.
(Billigste Variante, falls gar kein neuer Skill: 3 Fragen im jaira-teamlead, wenn das Board frisch ist. Kosten fast null, aber ohne Spuren - nur Interview.)

Empfehlung: Eigener Skill /jaira-role-fit (Name offen), SKILL.md ~120 Zeilen im Ton der anderen Rollen + collect.py (~80 Zeilen, nur Strukturfelder), ausgeliefert unter core/role/builtin. 7BWHCN darin aufgehen lassen, PP24H1 auf Milestones/Epics verkleinern, nach Y2C9QN bauen.

Offene Fragen an berkc:
1. Darf der Skill Agent-'description'-Felder per Stichwort abgleichen, oder strikt nur Tool-/Skill-Namen? (Ohne description sind 80 von ~120 Agent-Aufrufen stumm.)
2. Nur dieses Repo oder alle Projekte unter ~/.claude/projects (mit Ja)? Alle zeigt den persoenlichen Stil, ein Repo den Projektstil.
3. Soll ein Ergebnis auch 'jaira lanes default' (fuer alle kuenftigen Repos) setzen duerfen, oder nur dieses Board?
4. 7BWHCN als Duplikat schliessen und PP24H1 verkleinern - einverstanden?
5. Ausliefern (core/role/builtin) oder erst als persoenlicher Skill ausprobieren?
6. Name: jaira-role-fit, jaira-role-onboard oder jaira-role-setup?
7. Soll "passt nicht" auch fremde Systeme erkennen (GSD .planning/, GitHub Issues) und dann zur Koexistenz raten statt Ersatz?
- **2026-10-30 21:44 · berkc** — KORREKTUR: Die Notiz von 21:42 direkt davor ('Brainstorm YCVW0X ... /jaira-role-fit') gehoert zu YCVW0X, nicht hierher - zwei parallele Agenten haben dieselbe Scratch-Datei benutzt. Sie steht auf YCVW0X auch richtig. Fuer CEYMK1 ignorieren; es gilt die folgende.

Brainstorm CEYMK1 (Agent, 30.10.2026): Vorschlag Board-Typ 'projektidee' - eine Idee rein, am Ende Go/No-Go mit einseitigem Brief.

Dateien: core/lane/boardtypes/projektidee/ mit description, order und je einer eigenen Lane-Datei (keine eingebaute Lane passt, siehe unten).
order: idee, schaerfen, recherche, nutzen, zuschnitt, entscheidung, abgelegt - 7 Lanes, davon 4 agentisch.

1. idee - Mensch, kein Agentenschritt.
Zweck: Rohidee festhalten, eine Zeile reicht. Hier wird auch die Option 'nutzen' an- oder abgewaehlt.
Liefert: title, context (kommen von create).

2. schaerfen - agentisch, Tier strong, output-produces: goal.
Zweck: aus dem Satz eine pruefbare Idee machen.
Prompt-Skizze: Schreib die Idee in drei Zeilen: welches Problem, fuer wen, was danach anders ist. Liste die drei Annahmen, an denen sie scheitert, die riskanteste zuerst. Ist die Notiz zu duenn, frag per human-Frage statt zu raten. Das goal ist ein Satz.

3. recherche - agentisch, Tier strong, output-produces: prior-art. Nicht abwaehlbar.
Zweck: gibt es das schon (Produkte, Open-Source, aufgegebene Versuche)?
Prompt-Skizze: Arbeite nach /jaira-role-research mit der Frage 'Gibt es das schon, und was fehlt den vorhandenen?'. Nenne 3-5 echte Projekte, je: was es kann, was fehlt, Quelle, Datum, Konfidenz. Schluss in einer Zeile: existiert schon / Luecke ist X / unklar. Kein Projekt gefunden ist ein Befund, keine Erlaubnis.

4. nutzen - agentisch, Tier strong, output-produces: nutzen-urteil, requires-option: nutzen. ABWAEHLBAR.
Zweck: Nutzen pruefen, bevor Zeit hineingeht.
Prompt-Skizze: Pruefe die riskanteste Annahme aus schaerfen gegen Belege: wer hat das Problem, wie oft, was tut er heute stattdessen (ein Workaround ist der beste Beleg fuer echten Schmerz). Belege aus Issues, Foren, Bewertungen der Konkurrenz aus recherche - keine erfundenen Interviews. Urteil stark/schwach/unbelegt, dazu der Beleg, der es am ehesten kippen wuerde.

5. zuschnitt - agentisch, Tier strong, output-produces: plan (eingebautes Feld, Checkliste).
Zweck: der kleinste baubare Schnitt, der die riskanteste Annahme testet.
Prompt-Skizze: 3-7 Plan-Schritte; jeder wird spaeter ein Backlog-Ticket, also je Titel, goal und ein dod-Satz in einer Notiz. Was ausdruecklich NICHT gebaut wird. Aufwand S/M/L und ein Abbruchkriterium. Stack nur nennen, wenn recherche ihn nahelegt. Die Gegenrede (warum es scheitert) gehoert hier hinein, nicht in eine eigene Lane.

6. entscheidung - Mensch, requires-human-exit: true, output-produces: entscheidung.
Zweck: Go / No-Go / zurueck (zu recherche oder schaerfen mit neuer Frage).
Der Mensch setzt 'jaira set <id> entscheidung="go: <ein Satz>"'. Ein Agent kann hier nicht weiter, nur hineinlegen.

7. abgelegt - terminal, kein Agentenschritt. Eigene Datei, weil die eingebaute done-Lane requires-commits und requires-outcome hat (.jaira/lanes/done.md) - eine Idee hat keine Commits. Go und No-Go landen beide hier; ein No-Go mit Begruendung ist genauso wertvoll (man prueft dieselbe Idee nicht zweimal).

Endprodukt: das Ticket selbst ist der einseitige Brief - goal + prior-art + nutzen-urteil + plan + entscheidung, lesbar mit 'jaira show <id>'. Keine eigene Datei, kein neues Format. Bei Go legt der Teamlead oder die Person je Plan-Schritt ein Ticket auf dem Bau-Board an: 'jaira create --board <code-board> --follows <idee-id> --goal ... --dod ...'. Das ist Handarbeit, weil es keine boarduebergreifende Weitergabe gibt (8NHD8Q, P5ABVR); zuschnitt kann die fertigen create-Zeilen als Notiz liefern.

Technisch geprueft (Code gelesen, nicht ausgefuehrt):
- Eigene output-Felder (prior-art, nutzen-urteil, entscheidung) gehen ohne Go-Code: core/gate/gate.go fieldFilled faellt bei unbekannten Feldern auf das Frontmatter-Skalar zurueck; geschrieben mit 'jaira set <id> prior-art=...'.
- Keine Lane des Typs darf requires-specified tragen (wie todo), sonst verlangt das Board dod und assignee, die eine Idee nicht hat.
- Id ohne eigene Datei = eingebaute Lane (core/lane/boardtypes.go auf origin/feat/Y2C9QN-boards-create); hier passt keine, also 7 eigene Dateien.

Verworfen:
A) Das Code-Board mit Option brainstorm plus /jaira-role-research benutzen. Spart den Typ, aber: keine Nutzen-Pruefung, done verlangt Commits, und Ideen verstopfen das Board, auf dem gebaut wird.
B) Volle Startup-Pipeline (Markt, Wettbewerb, Monetarisierung, Tech-Spike, Pitch, Kritik als je eigene Lanes, 10+). Jede Lane ist eine Uebergabe mehr; fuer eine Person zu schwer und groesser als paca. Wettbewerb steckt in recherche, Kritik in zuschnitt.

Offene Fragen an berkc:
1. 'nutzen' standardmaessig an oder aus? Und wie wird beim Anlegen gefragt: heute hat 'jaira create' kein --option; es gibt nur 'jaira dod <id> --option nutzen' danach und 'jaira lanes --options' als Board-Vorgabe. Braucht create ein --option-Flag bzw. eine Frage im TUI-Dialog (Code-Aenderung, eigenes Ticket)?
2. Wohin geht ein Go: Tickets auf das Code-Board (per Teamlead, von Hand) oder baut man auf demselben Board weiter?
3. No-Go eigener Terminal-Lane 'verworfen' oder nur das Feld entscheidung in 'abgelegt'? (Ob zwei terminale Lanes erlaubt sind, nicht geprueft.)
4. Mit P5ABVR zusammenlegen? Das Hackathon-Ideen-Board waere dann nur eine Stufe davor: Thema -> N Tickets auf einem projektidee-Board.
5. Soll recherche auch die eigenen Repos und alten Ideen/Logbuecher durchsuchen, nicht nur das Web?
6. Lane-Prompts auf Englisch wie die eingebauten, oder Deutsch?
- **2026-10-30 23:45 · berkc** — Antworten berkc 31.10.2026: Der Board-Typ gefaellt. Vorhandene Lanes wiederverwenden statt neuer gleicher Art: done statt 'abgelegt', HITL (human) statt 'entscheidung' (siehe CNARZN, Duplikate vermeiden). Frage 1: nutzen per Default AN. Frage 5: Recherche auch ueber die eigenen Logbooks und Repos. Frage 6: Lane-Prompts auf Englisch. Frage 4/Kette: Uebergang Idee -> Mini-MVP auf anderen Boards ist CDGJV3.
- **2026-11-30 02:39 · Berk** — Teamlead 2026-11-30: wird jetzt gebaut. Berk hat am 31.10. zugestimmt (Typ gefaellt; done und human wiederverwenden; nutzen Standard AN; Recherche auch in eigenen Logbooks und Repos; Prompts englisch). Entscheidung Teamlead: der Typ heisst project-idea und die Lane-Ids sind englisch wie alle ausgelieferten (ideas, sharpen, research, value, cut, human, done) - der deutsche Name war nur der Arbeitstitel. Basis: feat/ceymk1 von origin/master plus Merge von origin/feat/Y2C9QN-boards-create (Board-Typen als Ordner core/lane/boardtypes/<typ>/; merge-tree sauber). Offen fuer die Plan-Lane: die eingebaute done-Lane verlangt Commits und Outcome, eine Idee hat keine - loesen ohne eine zweite Lane gleicher Art zu erfinden (CNARZN), sonst Frage in human. Was bei 'go' passiert, ist CDGJV3.
- **2026-11-30 03:36 · Berk** — worker 2026-11-30: open decisions counted - all closed by the notes of 30.10./31.10./30.11. except two I settle from the code: (1) done without commits: the type ships its own done.md, the built-in done lane (same id, terminal, requires-outcome, requires-nonmodel-signal) with only requires-commits dropped. Not a second lane: the board has one done. The outcome is produced by 'cut' (what=recommendation, why=evidence, resolves=riskiest assumption); the DoD by 'sharpen' (one item per assumption to check). human is the built-in file, untouched; cut always moves there with the go/no-go question. Rejected: Go code in the gate (e.g. skip commits when no lane produces code) - invents a rule for one type. (2) value on by default: jaira has only a per-user default for pre-ticked options (~/.jaira/default-board.md), nothing per board. Smallest Go change: a type folder may hold an 'options' file; boards create copies it into the board's lanes dir, and a new ticket on that board starts with those options ticked (filtered to options a lane of the board requires). Deselect per ticket: 'jaira dod <id> --option value --todo'; per board: delete or edit .jaira/boards/<name>/lanes/options.
- **2026-11-30 03:42 · Berk** — critique (worker, own diff read cold): left standing, with reasons - (a) options file beside order/description follows the existing plain-text pattern of a lanes dir (core/lane/boards.go descriptionFileName, order.go); a lane frontmatter field 'option-default' was the alternative and needs a parser field for one type. (b) Preticked is read only by LoadBoard (named boards); today's board keeps the per-user ~/.jaira/default-board.md - nothing creates today's board from a type. (c) open for the person: on this board nothing but the cut prompt makes an agent stop in human - next_lane from cut is done (human only takes a question), and done's gate is DoD + outcome. Enforcing it would need requires-human-exit on human, i.e. a changed human lane, which the 31.10. answer ruled out. (d) future: when a later release changes a type's lane file, boards made with the old one read as 'edited here' in update --lanes (isTypeLane compares with the current version only); hash the type lanes into core/shipped then.
- **2026-11-30 03:43 · Berk** — report: project-idea board type + per-board options file + refresh treats type lanes as unchanged | testing (not moved on: teamlead runs the hunt/review), context unknown | open: hunt-verdict, fresh review; person to weigh critique note (c): only the cut prompt stops an agent in human before done
- **2026-11-30 03:46 · Berk** — bughunt: change: core/lane/boardtypes/project-idea/cut.md:5 - class: two lanes of one board share a precedence (merge rank), so core/merge/merge.go:351 (pt > po, a tie keeps ours) cannot tell which is further along; example: cut and human both rank 40 on a project-idea board - one branch moves an idea research->cut, another research->cut->human, the ticket-file merge keeps 'cut' and the move to human is lost; also sortByProgress (internal/cli/flow.go:567) cannot order them. Not a blocker: needs both branches to change the status differently. Fix: cut precedence 35 (between value 30 and human 40); a test that a type's lanes have distinct precedences would cover the class. read (merge.go:351-357, lanes --board ideas shows RANK 40 for both)
- **2026-11-30 03:46 · Berk** — bughunt: pre-existing: core/validate/validate.go:342 - class: validate words the requires-specified warning as 'cannot leave the backlog' on any board; example: 'jaira validate' on a project-idea board says SD96MR 'cannot leave the backlog yet' for a ticket in lane ideas on a board with no backlog lane. ran: jaira validate on a scratch board (exit shows 1 problem). Not this ticket's code; belongs to board types (Y2C9QN) or its own ticket - for the person to file
- **2026-11-30 03:46 · Berk** — bughunt: pre-existing: internal/cli (lanes show) - class: 'jaira lanes show <id>' has no --board, so a named board's lane cannot be shown; example: 'jaira lanes show done --board ideas' -> 'unknown flag: --board' (exit non-zero), while 'jaira lanes --board ideas' works. Not this ticket's code - for the person to file
- **2026-11-30 03:46 · Berk** — hunt report: 3 findings (1 change edge, 2 pre-existing), all notes on CEYMK1, nothing filed | read whole: core/lane/boardtypes.go, refresh.go, the project-idea type folder; read around the change: boards.go LoadBoard/consts, defaultboard.go ResolveOptions, lane.go Set + lanesEquivalent/droppedProtections, callers tickets.go:395, tui/model.go:2450, merge.go mergeStatus; lane.go not read whole (1231 lines) | ran on a scratch board: default done still requires commits (refused), options never leak to the default board, junk options file (CRLF, blank, unknown, control char, 100k line, path-like) ticks only value, a missing options file ticks nothing, create twice exit 3, Project-Idea and ../project-idea exit 2, hand-edited type done.md still 'skipped (edited here)', value on/off both reach done without commits; merge tie not executed, read only
- **2026-11-30 03:46 · Berk** — bughunt: done at cc497726e - 3 findings (1 change, 2 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/lane/boards.go core/lane/boardtypes.go core/lane/defaultboard.go core/lane/lane.go core/lane/refresh.go core/lane/boardtypes/project-idea
- **2026-11-30 03:47 · Berk** — review: done at cc497726e
- **2026-11-30 03:47 · Berk** — review: fix-now: core/lane/boardtypes/project-idea/cut.md:5 precedence 40 -> 35 so cut and human no longer tie in merge rank (core/merge/merge.go:351 keeps ours on a tie and loses a move to human); and in TestProjectIdeaType assert that every lane of the type has a distinct precedence. Verdict stays accept; after this one round the ticket goes on to signoff.
- **2026-11-30 03:48 · Berk** — decision (teamlead 2026-11-30): an agent must not be able to take an idea from cut to done without a person's go. The board type gets the existing signoff lane, unchanged, between human and done: order ideas, sharpen, research, value, cut, human, signoff, done. Go/no-go is an acceptance, which is what signoff is for; human stays for open questions and is passed by without one. No new lane of the same kind (the person's answer of 2026-10-31), human and done stay as they are. The person sees this in the report and can take it back.
- **2026-11-30 03:53 · Berk** — round 2 (worker, after review fix-now + teamlead decision): (1) cut precedence 40 -> 35, TestBoardTypesRankEveryLaneOnce checks every shipped type. (2) signoff added to the type's order; it resolves through typeLanes' fallback to the built-in lane of that id (core/lane/boardtypes.go typeLanes, builtinByID) - no own copy, byte-equal asserted. FOUND: signoff alone did not stop an agent - the gate only refused moves OUT of a requires-human-exit lane, so 'move --to done' from cut stepped over signoff (exit 0 on a scratch board, and the same on the default board: in-progress -> done with commits went through). Added a gate rule (core/gate/gate.go, 'Stepping over that lane'): an agent's forward move past a requires-human-exit lane on the ticket's path is refused (CodeNeedsHuman); parking and option-skipped lanes excepted; the TUI's Interactive move is not affected. This changes the DEFAULT board too - release note line marked '- !'. Whole core/move, core/gate, core/lane, internal/tui, internal/cli packages pass with it, so no existing test relied on skipping signoff. Separate from the type, can be reverted on its own if the person disagrees.
- **2026-11-30 03:53 · Berk** — left as notes, not fixed (teamlead 2026-11-30): a typo in an 'options' file is dropped silently by ResolveOptions; isTypeLane compares with the current release's type lane only, so an older type lane reads as 'edited here' after a change; a ticket moved onto a project-idea board with 'jaira set board=' keeps its Options as they were (value not ticked); the two pre-existing hunt findings (validate wording 'cannot leave the backlog' on a board without backlog; 'jaira lanes show' has no --board).
- **2026-11-30 03:54 · Berk** — critique + optimize round 2 (worker, own diff, review fields left as the review wrote them per teamlead): the step-over rule sits beside the existing out-of-lane rule in core/gate/gate.go and reuses CodeNeedsHuman, skipped() and parking - no new code path or helper. Its one real question is scope: it applies to every board, not only project-idea - a type-only rule would need a lane field naming where done may be entered from, which is more and narrower. Left for the teamlead/person. Nothing removed in optimize: the change adds one loop and three tests.
- **2026-11-30 03:58 · Berk** — bughunt: change: core/gate/gate.go:462 - class: the step-over check measures from the lane a ticket is in now, so a move out of a parking lane ordered after done (blocked on the shipped board) is 'backward' and steps over signoff unchecked; example: an agent moves in-progress -> blocked --reason w -> done and lands in done without signoff (ran on a scratch default board: '4G6CG8 -> blocked', '4G6CG8 -> done'). Not a regression (yesterday in-progress -> done went straight through) and not on a project-idea board (no parking lane there), so DoD 6 holds; the same unchecked return already lets blocked -> signoff skip review's outputs (gate.go:534, pre-existing). Fix at the cause: record the lane a ticket was parked from and check a return from parking from there - a new field, so a design choice
- **2026-11-30 03:58 · Berk** — bughunt: change: core/gate/gate.go:462 - class: the rule exempts only req.Interactive, but a person's plain move is ByPerson (internal/tui/model.go:2231 move key, internal/cli/flow.go:196 at a terminal); example: Berk in the TUI moving a ticket review -> done (or in-progress -> done) with the move key was allowed yesterday and is now refused with 'an agent cannot move past it'; he has to move it into signoff and press a (accept is bound only at a checkpoint, model.go:1699) or press f. read; no TUI test covers it (84 TUI tests touching done pass). The '- !' release line says only 'an agent's move'. Consistent with the older exit rule (gate.go:449 also exempts only Interactive), so a decision, not a defect
- **2026-11-30 03:58 · Berk** — hunt report: 2 findings, both change edges (park-and-return bypass, persons refused too), notes on CEYMK1, nothing filed | follow-up hunt from cc497726e: read as a diff core/gate/gate.go (+ CheckAdvance whole around it, skipped(), move.go gate call, TUI move/accept sites, flow.go), core/lane/boardtypes/project-idea/{cut.md,order,done.md,description}, boardtypes_test.go, humanexit_test.go | ran on scratch boards: agent in-progress->done and review->done refused, review->signoff path ok, parking allowed, signoff exit still refused, idea board cut->done and human->done refused, cut->signoff ok, next_lane cut=signoff, signoff=done; 'set status=' refused; set board= keeps lane; tests: gate/move whole-package test lists, internal/cli donecommits/holdcap/stalefile, 84 TUI tests with done, all pass. Not checked: a person's TUI move live (no TTY; read only); signoff->done by a person run live (no --force allowed here; covered by TestAgentCannotStepOverAHumanExitLane Interactive case); full suite
- **2026-11-30 03:58 · Berk** — bughunt: done at 8a7f3b93e - 2 findings (2 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/lane/boards.go core/lane/boardtypes.go core/lane/defaultboard.go core/lane/lane.go core/lane/refresh.go core/lane/boardtypes/project-idea core/gate/gate.go
- **2026-11-30 03:58 · Berk** — review: done at 8a7f3b93e
- **2026-12-28 02:59 · Berk** — Merged origin/master (9b5c96c22): unions only, Y2C9QN's duplicate files dropped. Two things of master act on this type now: a new ticket in 'ideas' needs a context (ZTP6AP, exit 3 without), so ideas.md says so; and 'cut' runs fresh, as the last agentic lane before a person's (16XR9K). The step-over rule in core/gate/gate.go is unchanged and still Berk's decision; on the shipped board it refuses in-progress -> done, allows -> signoff, and blocked -> done still passes it.
- **2026-12-28 02:59 · Berk** — worked: in-progress on opus-5-6 (by jaira move)
- **2026-12-28 02:59 · Berk** — critique after the merge: read the union resolutions and the text change only; the rest stands as reviewed at 8a7f3b93e.
- **2026-12-28 03:04 · Berk** — The step-over rule refuses what master's TestMoveToDoneWithCommitsFromASecondRepository does: an agent moving todo -> done on the shipped board. The test now removes signoff from its board first, so it still proves --commits-from. If the rule is narrowed or dropped, that line can go.
- **2026-12-28 03:04 · Berk** — worked: in-progress on opus-5-6 (by jaira move)
- **2026-12-28 03:23 · Berk** — bughunt: change: blocker: core/gate/gate.go:484 - class: the step-over check only looks at the lanes between the current lane and the target, so a move by way of a parking lane that stands after the terminal lane goes backwards (to < from) and is never checked; example: on the shipped board an agent runs move --to blocked --reason waiting, then move --to done from in-progress, and the ticket is done without a person having seen it in signoff; the receipt check in line 575 closes the same route by reading parked-from, this one does not; ran: move in-progress to blocked to done, no --force (exit 0, status done), while in-progress straight to done is refused (exit 3)
- **2026-12-28 03:23 · Berk** — bughunt: change: core/inbox/derive.go:92 - class: code that takes every finished ticket for one that carries code, on a board whose done asks for no commits; also internal/cli/logbook.go:340; example: an idea in done on a project-idea board stands in the inbox as "pull request ready" until it is acked or filed, and jaira logbook then tells the reader to record its commits by hand; the inbox line is older, but only this change ships a board whose done has requires-commits off; edge; ran: idea without commits to done, jaira inbox --json (kind pr_ready), jaira logbook
- **2026-12-28 03:23 · Berk** — bughunt: change: core/lane/defaultboard.go:190 - class: a ticket whose body comes from .jaira/template.md never passes ResolveOptions (internal/cli/create.go:207), so the options file of the board is not applied; example: in a repository with a template that has no Options section, a new idea has value unticked and next_lane after research is cut, while the release note says every new ticket starts with it ticked; edge; ran: jaira create --board pi with a template, show --json (next_lane cut)
- **2026-12-28 03:23 · Berk** — hunt report: 3 findings, 3 change, 1 of them a blocker, notes on CEYMK1 | read as a diff: the branch against origin/master, the conflict resolutions of merge 9b5c96c22, and where they meet new code on master (new-ticket rule, lane origin and lanes diff, inbox, logbook, web and board callers of the gate) | not checked: jaira web on a project-idea board in a browser, the accept key in a running board, a full idea run after the merge without --force, Windows, anything only master brought
- **2026-12-28 03:23 · Berk** — bughunt: done at d6f4944f0 - 3 findings (3 change, 0 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/gate/gate.go core/gate/humanexit_test.go core/lane/boards.go core/lane/boardtypes.go core/lane/boardtypes/project-idea/cut.md core/lane/boardtypes/project-idea/description core/lane/boardtypes/project-idea/done.md core/lane/boardtypes/project-idea/ideas.md core/lane/boardtypes/project-idea/options core/lane/boardtypes/project-idea/order core/lane/boardtypes/project-idea/research.md core/lane/boardtypes/project-idea/sharpen.md core/lane/boardtypes/project-idea/value.md core/lane/boardtypes_test.go core/lane/defaultboard.go core/lane/lane.go core/lane/refresh.go core/release/notes/CEYMK1.md docs/COMMANDS.md internal/cli/boards_test.go internal/cli/commitsfrom_test.go
- **2026-12-28 03:24 · Berk** — The hunt at d6f4944f0 calls in-progress -> blocked -> done past signoff a blocker (core/gate/gate.go:484). Not fixed on purpose: the step-over rule as a whole waits for Berk's decision, and the gap was on the ticket before the merge. If he keeps the rule, close it by reading parked-from, as the receipt check at gate.go:584 does. A project-idea board has no parking lane, so DoD 6 holds there.
- **2026-12-28 03:42 · Berk** — review: done at d6f4944f0
- **2026-12-28 03:42 · Berk** — review: DoD 6 - an agent gets an idea into done past signoff without --force: set board=default, blocked, done, set board=ideas; the default board alone has the same hole (in-progress -> blocked -> done). Close it in core/gate/gate.go:484 by measuring from parked-from when the ticket leaves a parking lane, with a test for both routes. Which boards the rule applies to stays the maintainer's decision: do not change that in this round.
- **2026-12-28 03:49 · Berk** — Gate gap closed, narrow, as the coordinator approved: the way out of a parking lane is judged from parked-from, that lane included (parkedFrom in core/gate/gate.go, shared with the receipt check). No parked-from, or a lane this board does not have: judged from the front of the board, so done is refused and everything up to signoff is open. The board round trip needs no rule of its own: 'set board=default' puts the idea in backlog, from there -> done was refused already, and only the detour through blocked got past. Which boards the rule covers is unchanged and Berk's decision. Limit: 'jaira set <id> parked-from=done' would still talk the gate round; the field is not protected.
- **2026-12-28 03:49 · Berk** — worked: in-progress on opus-5-6 (by jaira move)
- **2026-12-28 03:53 · Berk** — bughunt: change: core/gate/gate.go:232 (used at :502) - class: the checkpoint guard trusts parked-from, a field an agent can write itself: internal/cli/setfields.go:50-61 refuses status and approved but not parked-from, so any recorded lane behind the person's lane lets a parked ticket past it; example: ticket parked from in-progress, 'jaira set <id> parked-from=done', then 'jaira move <id> --to done' lands in done without a person and without --force; edge, not a blocker: it takes a deliberate write of an internal field, no normal command leaves that value behind; ran: scratch build of 4acf67deb in a throwaway repo - forged move rc 0, status done; same ticket with parked-from=in-progress rc 3 'human checkpoint on the way'; 'jaira set approved=x' rc 2
- **2026-12-28 03:53 · Berk** — hunt report: 1 finding, 1 change (edge, no blocker), noted on CEYMK1 | read whole: none; read as a diff since d6f4944f0: core/gate/gate.go core/gate/humanexit_test.go core/release/notes/CEYMK1.md internal/cli/boards_test.go, with CheckAdvance, move.go and setfields.go around them; the other 17 listed files are unchanged since | not checked: the TUI, cockpit and web by hand (only the callers read), a merge of two versions of a parked ticket, custom boards with a parking lane in the middle or a person's lane before the work (read, not run), no full suite
- **2026-12-28 03:53 · Berk** — bughunt: done at 4acf67deb - 1 finding (1 change, 0 pre-existing) in 2 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: core/gate/gate.go core/gate/humanexit_test.go core/lane/boards.go core/lane/boardtypes.go core/lane/boardtypes/project-idea/cut.md core/lane/boardtypes/project-idea/description core/lane/boardtypes/project-idea/done.md core/lane/boardtypes/project-idea/ideas.md core/lane/boardtypes/project-idea/options core/lane/boardtypes/project-idea/order core/lane/boardtypes/project-idea/research.md core/lane/boardtypes/project-idea/sharpen.md core/lane/boardtypes/project-idea/value.md core/lane/boardtypes_test.go core/lane/defaultboard.go core/lane/lane.go core/lane/refresh.go core/release/notes/CEYMK1.md docs/COMMANDS.md internal/cli/boards_test.go internal/cli/commitsfrom_test.go
- **2026-12-28 03:59 · Berk** — review: done at 4acf67deb
- **2026-12-28 10:52 · Berk** — accepted by Berk in the chat, 2026-12-28, verbatim: 'CEYMK1: Frage 1: Die regel ist doch lane spezifisch, wenn wir eine human review lane haben dann soll nur ein human das ticket da rausbewegen koennen. Das sollte aber schon in der definition der human review lane stehen oder nicht? Frage 2: Ja ich wuerds annehmen.' The rule is lane-specific already: it reads requires-human-exit from the lane file (core/lane/builtin/45-signoff.md:8).
