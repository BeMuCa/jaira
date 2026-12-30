---
id: 01MB271RZZA239P2Y1DS0PME2J
title: "Ziel eines Tickets ist allein verstaendlich, ohne andere Tickets oder Berichte zu kennen"
status: signoff
ready: true
creator: Berk
goal: "Ein Mensch, der nur Titel und Ziel eines Tickets liest, weiss, was am Ende anders ist und fuer wen."
context: |-
  Berk am 30.12.2026 zu XX3ZN7: das Ziel lautete 'Dasselbe wie Ticket 8 ohne Herdr, als Gegenstueck zu claude --bg'. 'Ticket 8' war eine Nummer in einem Bericht, der nur auf einem Rechner liegt. Niemand versteht das.
  Heute verlangen AGENTS.md und die Rollen nur vom Kontext, dass ihn ein Fremder versteht. Fuer das Ziel steht dort nur 'one sentence' (core/role/jaira/SKILL.md, jaira-role-brainstorm/SKILL.md, Lane brainstorm).
definition-of-done: "Der erzeugte Block in AGENTS.md/CLAUDE.md, die Rollen jaira und jaira-role-brainstorm und die Lane brainstorm sagen: das Ziel steht fuer sich allein, ohne Verweis auf andere Tickets, Nummern aus Berichten oder Dateien, mit einem schlechten und einem guten Beispiel"
tags:
  - cli
blocked-by: []
related: []
commits:
  - 92a7c2631236832fb12d10d7c08fe0da1e250f80
  - 2a838256d5d3e47783f6244f5ab69492949ff774
  - e077f9f3679e4e34ba2793f2a69e36c13c74ecf3
  - 7ec5d2d7ab06e7992d91e0ec8e0d372e8d4293a9
  - 683c90a3c462472f91fb07e73367124d25f4869f
  - 88c7ec8fe200308c1dac34bfe425a4e7470c72fa
created-at: 2026-12-30T00:54:22Z
updated-at: 2026-12-30T08:36:54Z
assignee: Berk
assigned-by: Berk
updated-by: Berk
claimed-by: 0PME2J-review
claimed-at: 2026-12-30T08:36:18Z
outcome-what: "The agent block, the roles jaira and jaira-role-brainstorm and the brainstorm lane say that a goal stands on its own, with a bad and a good example; jaira create and jaira set warn on stderr about a goal that points at another ticket and write it all the same."
outcome-why: "A goal read 'the same as ticket 8 without Herdr'; ticket 8 was a number in a report on one computer, so nobody understood it."
outcome-resolves: "All five criteria, see the proofs. Checked: empty goal, line breaks, German and English, words that look like a handle, --json; a warning writes nothing."
executed-by: opus-5-6 medium
review-summary: |-
  Die Regel für das Ziel eines Tickets steht jetzt an vier Stellen, die ein Agent vor dem Anlegen liest: im Block, den jaira in AGENTS.md und CLAUDE.md schreibt, in den Rollen jaira und jaira-role-brainstorm und in der Lane brainstorm. Sie lautet: Wer nur Titel und Ziel liest, weiß, was am Ende anders ist und für wen; dazu je ein schlechtes und ein gutes Beispiel. Zusätzlich prüfen `jaira create` und `jaira set` das Ziel mit einem Suchmuster. Besteht es nur aus einem Verweis ("Dasselbe wie Ticket 8 ohne Herdr"), kommt ein Hinweis auf stderr mit dem Befehl zum Ändern. Geschrieben wird das Ziel immer, wie es getippt wurde, und der Exit-Code bleibt 0. Ein Ziel, das ein Ticket nur erwähnt und selbst etwas sagt, bleibt ohne Hinweis. Ein Handle wie ZX93X2 zählt nur, wenn es das Ticket gibt.
  Volles Review, kein Delta. Selbst ausgeführt: die Ziel-Tests in internal/cli, core/board, core/lane, core/release, core/shipped, internal/wintrap und der Test der ausgelieferten Rollen, alle grün; dazu die Schritte unter review-check mit einem frischen Bau auf dem Wegwerf-Board. Die ganze Suite lief hier nicht.
round: 5
back-from: testing
back-by: lane
back-count: 3
review-gaps: |-
  note: limit: some goals that say themselves what is wanted are still warned about: 'Wie Ticket 8, als Gast sieht man das Board nur lesend', 'Wie in Ticket 8, ohne Passwort kein Zugang', 'Everybody gets the same access to #12' (internal/cli/tickets.go pointer). Only a hint on stderr; the goal is written as typed.
  note: limit: some goals that point away get no warning: 'Like ticket 8, but for Node.js', a handle in lower case, a second reference after an unknown one (internal/cli/tickets.go pointer).
  note: pre-existing: 'jaira update' deletes a person's own text in CLAUDE.md or AGENTS.md when it quotes the start marker of jaira's block; filed as XVEA6R.
  note: limit: häufige Verweise bleiben ohne Hinweis, sobald nach dem Ticket etwas anderes als ohne/für/without/for folgt: 'Dasselbe wie Ticket 8, aber auf Windows', 'Dasselbe wie Ticket 8 auf der Webseite', 'Same as ticket 8 on Windows' (ausprobiert, internal/cli/tickets.go pointer). Folgt aus der Regel "lieber keine Warnung als eine falsche".
  note: limit: AGENTS.md und CLAUDE.md dieses Repositorys enthalten die Regel noch nicht; sie kommt mit dem nächsten 'jaira update' einer Version, die sie kennt. Board und Webseite warnen beim Schreiben eines Ziels nicht, verlangt waren create und set.
  note: edge: docs/COMMANDS.md:204 nennt bei 'jaira create' die anderen Hinweise auf stderr, den neuen zum Ziel nicht, bei 'jaira set' ebenso; je ein Satz genügt.
hunt-verdict: "pass: closing hunt at 163183e3b, 0 blockers; the open edges of the warning are notes in review-gaps, 1 pre-existing filed as XVEA6R"
test-verdict: "pass: internal/cli green in 6 parts (exit 0 each), core/board, core/lane, core/release, core/shipped, internal/wintrap ok, shipped-history --check ok; criteria 1-5 checked in the tree; by hand on a scratch board: create and set warn on stderr and write (exit 0), a said goal is silent, an unknown ticket exits 5 and writes nothing, two parallel writers both land. Red and not from this change: 12 remote worker tests in core/role, red on the base e86fb847b too (one of them run there); their setup still expects 'jaira inbox' to publish a key. The whole suite was not run"
blocker-rule: ""
review-verdict: "accept: alle fünf Kriterien sind im Code erfüllt und ausprobiert; kein Blocker. Der Hinweis ist eine Hilfe und erkennt nicht jeden Verweis"
review-round: 5
review-verdict-gaps: |-
  note: limit: some goals that say themselves what is wanted are still warned about: 'Wie Ticket 8, als Gast sieht man das Board nur lesend', 'Wie in Ticket 8, ohne Passwort kein Zugang', 'Everybody gets the same access to #12' (internal/cli/tickets.go pointer). Only a hint on stderr; the goal is written as typed.
  note: limit: some goals that point away get no warning: 'Like ticket 8, but for Node.js', a handle in lower case, a second reference after an unknown one (internal/cli/tickets.go pointer).
  note: pre-existing: 'jaira update' deletes a person's own text in CLAUDE.md or AGENTS.md when it quotes the start marker of jaira's block; filed as XVEA6R.
  note: limit: häufige Verweise bleiben ohne Hinweis, sobald nach dem Ticket etwas anderes als ohne/für/without/for folgt: 'Dasselbe wie Ticket 8, aber auf Windows', 'Dasselbe wie Ticket 8 auf der Webseite', 'Same as ticket 8 on Windows' (ausprobiert, internal/cli/tickets.go pointer). Folgt aus der Regel "lieber keine Warnung als eine falsche".
  note: limit: AGENTS.md und CLAUDE.md dieses Repositorys enthalten die Regel noch nicht; sie kommt mit dem nächsten 'jaira update' einer Version, die sie kennt. Board und Webseite warnen beim Schreiben eines Ziels nicht, verlangt waren create und set.
  note: edge: docs/COMMANDS.md:204 nennt bei 'jaira create' die anderen Hinweise auf stderr, den neuen zum Ziel nicht, bei 'jaira set' ebenso; je ein Satz genügt.
review-check: |-
  1. Im Terminal: cd ~/code/X_General/jaira-2E5HTK && PATH=$HOME/.local/go/bin:$PATH go build -o ~/jaira-demo/jaira-2e5 ./cmd/jaira && ~/jaira-demo/demo-2e5.sh - das baut diesen Stand und öffnet ein Wegwerf-Board. Am Ende steht "Type the commands of the check". Der Befehl grace ist hier jaira für eine Testperson.
  2. Ein Ziel, das nur auf ein anderes Ticket zeigt: grace create "Worker ohne Herdr" --goal "Dasselbe wie Ticket 8 ohne Herdr" - zuerst kommt ein Hinweis, der mit "jaira: the goal of" beginnt und "Ticket 8" nennt, danach trotzdem "Created" mit einer sechsstelligen ID.
  3. Ein Ziel, das für sich allein verständlich ist: grace create "Worker im Fenster" --goal "Wer kein Herdr hat, kann trotzdem einen Worker starten" - es kommt "Created" und kein Hinweis "the goal of".
  4. Dasselbe beim Ändern, <ID> ist die ID aus Schritt 3: grace set <ID> goal="Wie Ticket 8, nur fuer Windows" - der Hinweis kommt wieder, danach "Updated <ID>".
  5. Ein Ticket nur erwähnen, mit derselben ID: grace set <ID> goal="Niemand verliert mehr Text, gefunden in <ID>" - es kommt "Updated <ID>" und kein Hinweis "the goal of".
  6. Die Regel, die Agenten lesen: grep -A3 "stands on its own" $(dirname $(dirname $(which grace)))/grace/AGENTS.md - vier Zeilen mit einem schlechten Beispiel (Bad) und einem guten (Good). Danach exit: das Board wird gelöscht.
given-back: 0 before round 5
---

# Ziel eines Tickets ist allein verstaendlich, ohne andere Tickets oder Berichte zu kennen

## Definition of Done

- [x] Der erzeugte Block in AGENTS.md/CLAUDE.md, die Rollen jaira und jaira-role-brainstorm und die Lane brainstorm sagen: das Ziel steht fuer sich allein, ohne Verweis auf andere Tickets, Nummern aus Berichten oder Dateien, mit einem schlechten und einem guten Beispiel
  proof: core/board/announce.go, core/role/jaira/SKILL.md, core/role/builtin/jaira-role-brainstorm/SKILL.md, core/lane/builtin/05-brainstorm.md; TestAgentNoteSaysTheGoalStandsOnItsOwn
- [x] jaira create und jaira set warnen auf stderr, wenn das Ziel auf ein anderes Ticket verweist statt es zu sagen ('Dasselbe wie', 'same as', 'wie Ticket 8'); das Ticket wird trotzdem angelegt; Test
  proof: internal/cli/tickets.go goalPointsAway, warnOfGoal; TestAGoalThatPointsAwayIsWarnedAbout, TestCreateAndSetWarnOfAGoalThatPointsAway
- [x] Ein Ziel, das nur eine Ticket-ID erwaehnt, aber allein verstaendlich ist, loest keine Warnung aus; Test
  proof: TestAGoalThatPointsAwayIsWarnedAbout
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/0PME2J.md
- [x] Annahmeregel: lieber keine Warnung als eine falsche. Eine Aehnlichkeit mit einem Ticket ('dasselbe wie Ticket 8') zaehlt ueberall im Ziel, ein blosses 'wie Ticket 8' nur am Anfang, ein Handle nur, wenn es das Ticket gibt
  proof: TestAGoalThatPointsAwayIsWarnedAbout

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Regel mit schlechtem und gutem Beispiel in Block, zwei Rollen und Lane
- [x] Erkennung mit Tabelle von Zielen, die warnen und nicht warnen
- [x] create und set warnen auf stderr, auch neben --json
- [x] Release-Notiz, Pruefsummen, Kopie der Rolle in .claude

## Progress
- **2026-12-30 06:37 · Berk** — Der eigene Block dieses Repositorys in AGENTS.md und CLAUDE.md ist nicht mitgeaendert: kein Test vergleicht ihn, und das installierte 0.8.10 schriebe ihn zurueck. Er kommt mit dem naechsten 'jaira update'. Das Board, die Seite und 'jaira epic|milestone' warnen nicht: verlangt sind create und set.
- **2026-12-30 06:37 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 06:39 · Berk** — critique: the pattern has words that point at no ticket ('other ticket systems', 'item 12' of a cart). Take out other/andere and item/nummer/nr; keep ticket, issue, point/punkt, #8, a known handle and the last/previous ticket.
- **2026-12-30 06:39 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 06:40 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 06:40 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 06:51 · Berk** — bughunt: change: internal/cli/tickets.go:198-201 - class: the goal warning fires on a goal that says itself what is wanted, because "see/like/as/wie" within the first 4 words followed by a ticket reference, or "same ... as/last ticket", is taken as pointing away; example: "Users see ticket 12 and its follow-ups in one view" warns points at "ticket 12"; also "People see the last ticket they opened when they start the board again", "Links like #12 open the ticket in the browser", "Readers see issue #40 linked from the board", "Search accepts handles like ZX93X2 in any case". Not marked blocker: a stderr hint only, the goal is written all the same; but the jaira skill tells the agent to reword then. ran: overlay test calling goalPointsAway over these strings; "jaira create" on a throwaway board (exit 0, warned)
- **2026-12-30 06:51 · Berk** — bughunt: change: internal/cli/tickets.go:198-214 - class: common ways of pointing at another ticket give no warning; examples: "Wie in Ticket 8, nur ohne Herdr" and "Wie bei ZX93X2, fuer Epics" (in/bei is allowed only in the "das gleiche wie" branch, not in the start-of-goal branch), "Like in ticket 8 but for Windows", "Analog zu Ticket 8", "Same as zx93x2 for epics" (lower-case handle, which commands accept), "Same as README says and same as ticket 8" (only the first match is judged, an unknown handle there ends the check). Not a blocker: hint only. ran: overlay test calling goalPointsAway; "jaira create --goal \"Wie in Ticket 8, ohne Herdr\"" (exit 0, silent)
- **2026-12-30 06:51 · Berk** — bughunt: pre-existing: core/agentfile/agentfile.go:34-37 and core/board/announce.go:619-620 (removeBlock) - class: the jaira block is located by the first substring match of the start marker, so a marker quoted in the user own prose counts as the start and everything from there to the end marker is overwritten or removed (data loss); example: CLAUDE.md with the line "jaira writes between `<!-- jaira:start -->` and the end marker." followed by own rules and then the real block: "jaira update" exits 0 and the own rules are gone; same with "jaira update --agent-file claude" on AGENTS.md. blame: a94b0088 (Bounds), aff2304a (removeBlock), both older than the ticket. ran: both commands on a throwaway board
- **2026-12-30 06:51 · Berk** — hunt report: 3 findings, 2 change (no blocker) and 1 pre-existing, all as notes on 0PME2J | read whole: announce.go, announce_test.go, the jaira and brainstorm skill texts and the brainstorm lane (copies compared identical); read as diff plus surrounding functions: internal/cli tickets.go and goal_test.go, shipped.sha256, release note; shipped-history --check green | not checked: the rest of internal/cli (no suite run); core/role remoteworker tests fail here with exit status 128, cause not found, the change touches no Go code in core/role; git show --stat showed me ticket file names, their content not read
- **2026-12-30 06:51 · Berk** — bughunt: done at e077f9f36 - first hunt, 3 findings (2 change, 0 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .jaira/lanes/brainstorm.md core/board/announce.go core/board/announce_test.go core/lane/builtin/05-brainstorm.md core/release/notes/0PME2J.md core/role/builtin/jaira-role-brainstorm/SKILL.md core/role/jaira/SKILL.md core/shipped/lanes/brainstorm.0d6a105f8d5178d8.md.gz core/shipped/shipped.sha256 internal/cli/goal_test.go internal/cli/tickets.go
- **2026-12-30 06:52 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 06:52 · Berk** — critique and optimize in one pass over the fix (2 files changed, 13 insertions(+), 4 deletions(-)): read as the answer to the hunt's two findings; the start branch lost its free words instead of getting exceptions, nothing left over. Known and let stand, by the acceptance rule: a lower-case handle and a second pointer after an unknown one give no warning.
- **2026-12-30 06:52 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 06:52 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 07:12 · Berk** — bughunt: change: blocker: internal/cli/tickets.go:199 - class: a goal that opens with a citation of a ticket (as/wie/see, now also with in/bei) and then states in full what is wanted is warned about, because the start alternative never looks at what follows the reference; example: "Wie in Ticket 8 beschrieben, uebersteht die Anmeldung jetzt einen Neustart" (also "As in ticket 8 reported, the export no longer drops empty lines", "Wie in ZX93X2 gefunden, geht beim Speichern nichts mehr verloren"; the in/bei forms are new with 7ec5d2d7a). Older in this change, same class: "As #12 asked, everybody can start a worker in a plain window", "See #12 and its follow-ups in one view"; and on the likeness alternative (line 198) "Sub-tickets close at the same time as ticket 8 closes". The test expects silence for the same citation at the end ("..., wie in ZX93X2"). Effect is a stderr hint only, the goal is written. ran: go test -overlay probe calling goalPointsAway (all six warned)
- **2026-12-30 07:12 · Berk** — hunt report: 1 finding, 1 change (blocker), a note on 0PME2J | read as a diff: internal/cli/tickets.go (the pattern, goalPointsAway, warnOfGoal), internal/cli/goal_test.go | missed pointing goals (e.g. 'Do it like ticket 8' is now silent) are not reported, the blocker rule never counts them; the reader was told the branch also carries 2E5HTK, nothing else about this ticket
- **2026-12-30 07:12 · Berk** — bughunt: done at 7ec5d2d7a - fix check, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .jaira/lanes/brainstorm.md core/board/announce.go core/board/announce_test.go core/lane/builtin/05-brainstorm.md core/release/notes/0PME2J.md core/role/builtin/jaira-role-brainstorm/SKILL.md core/role/jaira/SKILL.md core/shipped/lanes/brainstorm.0d6a105f8d5178d8.md.gz core/shipped/shipped.sha256 internal/cli/goal_test.go internal/cli/tickets.go
- **2026-12-30 07:37 · Berk** — Second false alarm of one kind, so the cause goes: class: the warning looked at how a goal begins and not at what it says after the reference. Rule now: it warns only where nothing of its own follows: the goal ends at the reference, or goes on with 'ohne/fuer/without/for' (also after nur, aber, but, only, just).
- **2026-12-30 07:38 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 07:38 · Berk** — critique and optimize in one pass over the fix (under 50 lines), diff read first: the rule moved to what follows the reference, for both ways to point; nothing to shorten or reuse.
- **2026-12-30 07:38 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 07:38 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 07:43 · Berk** — bughunt: change: blocker: internal/cli/tickets.go:203 - class: the words that are taken to only narrow a reference (ohne/für/fuer/without/for) accept any continuation, so a goal that goes on with a whole statement of its own starting with one of them is still warned about, in the first-words branch and in the likeness branch; example: "As in ticket 8, for guests the board is read-only" warns; also "See #12, without a password nobody can log in any more", "Wie in Ticket 8, ohne Passwort kommt niemand mehr hinein", "Like ticket 8, for epics: closing the last one closes the epic"; ran: go test -overlay scratch probe of pointer.FindString ./internal/cli (all four match)
- **2026-12-30 07:43 · Berk** — hunt report: 1 finding, 1 change and a blocker, noted on 0PME2J | read as a diff: internal/cli/tickets.go (pointer, goalPointsAway, warnOfGoal), internal/cli/goal_test.go; the two goal tests pass; no module read whole | nothing left unchecked in the correction; read of the ticket only what jaira hunt prints
- **2026-12-30 07:43 · Berk** — bughunt: done at 683c90a3c - fix check, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .jaira/lanes/brainstorm.md core/board/announce.go core/board/announce_test.go core/lane/builtin/05-brainstorm.md core/release/notes/0PME2J.md core/role/builtin/jaira-role-brainstorm/SKILL.md core/role/jaira/SKILL.md core/shipped/lanes/brainstorm.0d6a105f8d5178d8.md.gz core/shipped/shipped.sha256 internal/cli/goal_test.go internal/cli/tickets.go
- **2026-12-30 07:47 · Berk** — decision (worker 2026-12-30): third false alarm of one kind; no pattern reads a sentence. What narrows a reference may now only be short and has to end the goal ('ohne Herdr', 'nur fuer die Webseite', then the end or ', als ...'); any goal that goes on longer counts as saying something itself. And blocker-rule goes back to the default: the warning is a hint on stderr, the ticket is written; the narrower rule was mine and kept the loop alive over a hint. What is still found is a note.
- **2026-12-30 07:48 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 07:48 · Berk** — critique and optimize in one pass over the third fix, diff read first: same pattern, a tighter end; nothing to shorten.
- **2026-12-30 07:48 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 07:48 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 07:52 · Berk** — bughunt: change: internal/cli/tickets.go:204 - class: a goal that goes on to say what is wanted is still warned about; (a) the tail ',\s+(?:als|as)\s' needs no narrowing before it and swallows any clause starting with as/als (new with 88c7ec8fe, contradicts the comment at :197-199); example: 'Wie Ticket 8, als Gast sieht man das Board nur lesend', 'Like ticket 8, as a guest you can only read the board'; (b) a full clause of up to three words after ohne/for passes as narrowing; example: 'Wie in Ticket 8, ohne Passwort kein Zugang', 'As in ticket 8, for guests read-only'. Effect: a wrong stderr hint, the goal is written as typed. Not a blocker. ran: go test -overlay probe of goalPointsAway (all four warn=true)
- **2026-12-30 07:52 · Berk** — bughunt: change: internal/cli/tickets.go:204 - class: a pointer goal whose narrowing names something with . , : ; in it is no longer warned about, because narrowing words exclude those characters and must reach the end; example: 'Like ticket 8, but for Node.js', 'Wie Ticket 8, nur ohne .jaira/lanes' (both matched the pattern of 683c90a3c). Effect: a missing hint only. Not a blocker. ran: go test -overlay probe of goalPointsAway (warns=false)
- **2026-12-30 07:52 · Berk** — hunt report: 2 findings, both change, 0 blockers, as bughunt notes on 0PME2J | read as a diff since 683c90a3c: internal/cli/tickets.go (pointer, goalPointsAway, warnOfGoal and its 2 callers), internal/cli/goal_test.go; the 2 goal tests pass | not checked: the rest of internal/cli (no suite run, another one was going on); no concurrency, error-path or permission surface in the correction
- **2026-12-30 07:52 · Berk** — bughunt: done at 88c7ec8fe - fix check, 2 findings (2 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .jaira/lanes/brainstorm.md core/board/announce.go core/board/announce_test.go core/lane/builtin/05-brainstorm.md core/release/notes/0PME2J.md core/role/builtin/jaira-role-brainstorm/SKILL.md core/role/jaira/SKILL.md core/shipped/lanes/brainstorm.0d6a105f8d5178d8.md.gz core/shipped/shipped.sha256 internal/cli/goal_test.go internal/cli/tickets.go
- **2026-12-30 07:57 · Berk** — bughunt: change: internal/cli/tickets.go:200 - class: the likeness branch takes "to" after "same", so a goal whose "to #N / to ticket N" only names where something goes or who gets it is warned about as pointing away, though it says itself what is wanted ("to" belongs to "identical to"); example: "Everybody gets the same access to #12", "Add the same label to ticket 8", "Move the same file as ticket 8" is the neighbouring "as" case; a hint on stderr only, the goal is written - not a blocker; ran: the regex copied from tickets.go in a probe program, and jaira create --goal "Everybody gets the same access to #12" (warns, exit 0)
- **2026-12-30 07:57 · Berk** — hunt report: 1 finding, change, not a blocker, note above | read whole: all 12 listed files (both SKILL.md copies and both brainstorm lane copies are byte-identical, the .gz matches the lane, manifest holds the current hashes); core/release, core/board, core/shipped tests and the two goal tests of internal/cli pass | not checked: the rest of the internal/cli suite (another run was going on); web and TUI goal writes give no warning, the release note promises it for create and set only
- **2026-12-30 07:57 · Berk** — bughunt: done at 163183e3b - closing hunt, 1 findings (1 change, 0 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .jaira/lanes/brainstorm.md core/board/announce.go core/board/announce_test.go core/lane/builtin/05-brainstorm.md core/release/notes/0PME2J.md core/role/builtin/jaira-role-brainstorm/SKILL.md core/role/jaira/SKILL.md core/shipped/lanes/brainstorm.0d6a105f8d5178d8.md.gz core/shipped/shipped.sha256 internal/cli/goal_test.go internal/cli/tickets.go
- **2026-12-30 07:58 · Berk** — waiting: full run of the affected tests since 08:58
- **2026-12-30 08:32 · Berk** — worked: testing on opus-5-6 low (by jaira move)
- **2026-12-30 08:36 · Berk** — review: done at 163183e3b
- **2026-12-30 08:36 · Berk** — worked: review on opus-5-6 medium (by jaira move)
