---
id: 01M67RYCQZ131NH1BATCCZWKNY
title: "Release-Notes beginnen mit einer Hook-Zeile, und wer mehrere Versionen ueberspringt, sieht die Notes aller dazwischen"
status: done
ready: true
creator: berkc
assignee: berkc
goal: "Jede Release-Note-Datei hat als erste Zeile einen Einzeiler, der wie ein Instagram-Hook neugierig macht; jaira update und das Release-Notes-Popup zeigen ihn zuoberst. Wer von 0.5.4 auf 0.5.8 springt, sieht die Notes von 0.5.5, 0.5.6, 0.5.7 und 0.5.8, nicht nur die der neuesten."
context: |-
  Was fehlt: grosse Aenderungen (Modell pro Lane, Default-Worker, Teamlead-Default-Modelle) gehen zwischen vielen kleinen Zeilen unter.
  Ausloeser: Maintainer 31.10.2026, Punkt 13: 'die erste Linie eine Oneliner beschreibung wie eine instagram hook ... Und ausserdem wenn man nicht eine version, sondern mehrere ueberspringt sollte man trotzdem sehen welche notes bei den anderen relevant war.'
  Bekannt: Format ist ein Zeilenscan (CLAUDE.md, Abschnitt Release-Notes): '- ', '- ! ', MXMDFH bringt '- + ' fuer Features. Ein neues Praefix fuer die Hook-Zeile muss alte Leser nicht brechen. Ob update heute schon alle uebersprungenen Versionen zeigt: pruefen (GK1QGT blaettert pro Version).
definition-of-done: "Ein Praefix fuer die Hook-Zeile ist festgelegt, dokumentiert in CLAUDE.md und core/release, und alte Leser zeigen sie als normale Zeile"
tags:
  - release
blocked-by: []
related:
  - 01M67K70X843TBF0TYRPMXMDFH
commits:
  - a276fad1de32b6420f9b9f9e67bf347e3aabcfd0
  - 528a535a90a9e3fe67c59d7fbb18a72ce990fa6a
  - e6b1e8f113a481b583793ab80ef76a5b023897b0
  - 77fcc4a7f24e2a011dd88e03ed53b5d063cd1647
  - 2ac41e3d2a19ff07489511fb9469b656864c19e2
  - 8f95a2255316ad18d16858970946667c3df4aed0
created-at: 2026-10-31T01:24:49Z
updated-at: 2026-12-08T22:43:49Z
updated-by: Berk
claimed-by: berk-ca-512097
claimed-at: 2026-11-04T00:37:05Z
outcome-what: "A release note hook is an optional headline 'Headline: sentence'; the popup shows hooks, features and ! lines and folds plain changes under Others (key o); jaira update text output unchanged"
outcome-why: "Release notes read as a wall of text (0.5.7: 32 lines, about 214 characters each on average); headlines first and folded plain lines make a version scannable"
outcome-resolves: "Maintainer decision 04.11.2026: headline format, at most one hook per note file, 80-character cap enforced by TestHookLinesAreShortAndOnePerFile, plain changes folded by default"
review-summary: "Adds an optional release-note hook: a line '- > Headline: sentence' in a note file. core/release.Hook reads it; entryOf puts every hook of a release before its other changes, so jaira update (text '  > text', and --json with '> ' kept) and the TUI show it first. The release-notes popup shows the headline bold with the sentence dimmed below it, then Features, then Others where '!' lines always show and plain lines fold into 'N more · o shows them' until key o; a version with no hook or feature is not folded. TestHookLinesAreShortAndOnePerFile fails on a hook over 80 runes or a second hook in one note file. Skipped versions already worked (Since returns all of them); the change adds 3-versions-behind tests for release, update and popup. CLAUDE.md, AGENTS.md and the release.go package doc describe the marker; notes/CZWKNY.md carries the user note."
question: ""
round: 3
review-gaps: |-
  note: the goal still says every note file opens with a hook; the maintainer decision of 04.11.2026 made it optional, and the docs and diff follow the decision, not the goal text
  note: in a version with no hook or feature, lines marked ! now show above the plain lines instead of in file order (internal/tui/releasenotes.go lines()); the doc comment does not mention this reordering
  note: nothing rejects '- > ! text' or '- > + text'; the docs say a hook carries no ! or +, but Hook is checked first, so such a line shows as a headline starting with ! or +
  note: the footer hint 'o others' is shown on every page, including pages where o has nothing to unfold (already seen in critique pass 3)
test-verdict: "pass: build/vet/full suite green (RC=0, 3 known hangers skipped), DoD 1-7 verified in tree by named tests, binary built as 0.5.8 on a scratch board stamped 0.5.5: update lists 0.5.6/0.5.7/0.5.8 + Unreleased with the '> ' hook first; popup exercised only through its model-render tests, not by hand"
review-verdict: "The diff meets all 7 DoD items. Each has a named test, and the tests pass (core/release, core/shipped, internal/tui NotesView/Popup, internal/cli TestUpdate; gofmt and vet are clean). I found no defects, only 4 notes. I did not drive the popup by hand."
review-round: 3
review-check: "1. cd /home/berkc/code/X_General/jaira-CZWKNY && go build -o /tmp/jz -ldflags '-X main.version=0.5.8' ./cmd/jaira  2. export JAIRA_HOME=$(mktemp -d); in a scratch repo run /tmp/jz init, then write 0.5.5 into the file $JAIRA_HOME/state/board-*/version  3. run /tmp/jz update: you should see the sections Unreleased, 0.5.8, 0.5.7 and 0.5.6, and the Unreleased section starts with '  > Shorter release notes: headlines first, the rest folds under Others'  4. run /tmp/jz in the same repo: the popup opens on Unreleased with 'Shorter release notes' in bold and the sentence dimmed below it, then Others, then 'N more · o shows them'  5. press o: the plain lines appear. Press o again: they fold away  6. press left to page to 0.5.8. It has no hook or feature, so all its lines show unfolded  7. without the TUI: go test ./core/release ./internal/tui ./internal/cli -run 'Hook|ThreeVersions|NotesView|TestUpdateNotes' -count=1"
---

# Release-Notes beginnen mit einer Hook-Zeile, und wer mehrere Versionen ueberspringt, sieht die Notes aller dazwischen

## Definition of Done

- [x] Ein Praefix fuer die Hook-Zeile ist festgelegt, dokumentiert in CLAUDE.md und core/release, und alte Leser zeigen sie als normale Zeile
  proof: CLAUDE.md + AGENTS.md '- > ' hook bullet (optional headline, max one per file); core/release/release.go Hook + package doc; TestHookLineStaysAPlainChange
- [x] jaira update und das Popup zeigen die Hook-Zeilen zuerst; Test
  proof: release.entryOf hooks first: TestEntryPutsEveryHookOfAReleaseFirst; TestUpdateNotesShowHooks; TestNotesViewPutsHooksFirst
- [x] Ein Board, das 3 Versionen zurueckliegt, sieht die Notes aller 3; Test
  proof: TestSinceThreeVersionsBehindReturnsAllThree; TestUpdateThreeVersionsBehindPrintsAllThree; TestPopupThreeVersionsBehindPagesAllThree
- [x] Release-Notiz unter core/release/notes/
  proof: core/release/notes/CZWKNY.md
- [x] Hook-Format '- > <Headline>: <ein kurzer Satz>'; das Popup zeigt die Headline fett, den Satz gedimmt darunter, eine Leerzeile zwischen Hooks; Test
  proof: internal/tui/releasenotes.go hookLines; TestNotesViewHookIsAHeadlineWithItsSentenceBelow
- [x] Popup: Hooks, Features und '!'-Zeilen immer sichtbar, einfache Zeilen unter 'Others' standardmaessig eingeklappt, Taste o klappt sie aus; jaira update zeigt weiter alles; Test
  proof: internal/tui/releasenotes.go lines() folds below a hook/feature, key 'o'; TestNotesViewFoldsPlainChangesUnderOthers; TestNotesViewDoesNotFoldAVersionWithoutHeadlines; jaira update unchanged: TestUpdateNotesShowHooks
- [x] Ein Test schlaegt fehl bei einer Hook-Zeile ueber 80 Zeichen oder mehr als einem Hook pro Note-Datei
  proof: core/release/notes_test.go TestHookLinesAreShortAndOnePerFile

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/release/release.go: Hook() (CutPrefix '> ') after Feature; entryOf stable-partitions hooks first; package doc paragraph on the three markers and old readers
- [x] core/release/release_test.go: TestHookMarker, TestHookLineStaysAPlainChange, TestEntryPutsEveryHookOfAReleaseFirst, TestSinceThreeVersionsBehindReturnsAllThree (fstest 0.5.4..0.5.7, stamp 0.5.4)
- [x] internal/cli/update.go writeNotes: hook line prints '  > text' first branch; tests TestUpdateNotesShowHooks, TestUpdateThreeVersionsBehindPrintsAllThree (stamp 0.5.5, current 0.5.8, real notes)
- [x] internal/tui/releasenotes.go: styHook bold; lines() emits hooks before Features header; changeLines bullet '> '; tests TestNotesViewPutsHooksFirst, TestPopupThreeVersionsBehindPagesAllThree (popupBoard 0.5.8/0.5.5)
- [x] CLAUDE.md and AGENTS.md: '- > ' hook bullet after the '- + ' bullet in the release-notes section (never NOTES.md, never notes/<version>/, never MXMDFH.md)
- [x] core/release/notes/CZWKNY.md: '- > ' hook line + json-order line
- [x] gofmt -l, go vet, go test ./core/release ./core/shipped, ./internal/cli -run TestUpdate, ./internal/tui -run 'NotesView|Popup|NotesBase'; tick DoD with proofs; move to critique; one commit code+ticket
- [x] R2 popup: notesView.others + key o; lines() buckets hooks/features/important/plain, plain folded to 'n more · o shows them'; hookLines (headline bold, sentence dim); changeLines drops hook case; hint 'o others'
- [x] R2 tui tests: v.key("o") in 4 existing tests; TestNotesViewHookIsAHeadlineWithItsSentenceBelow; TestNotesViewFoldsPlainChangesUnderOthers
- [x] R2 core/release/notes_test.go TestHookLinesAreShortAndOnePerFile over embedded notesFS (<=80 runes, <=1 per file); prove it fails on a long hook
- [x] R2 docs: release.go package doc + Hook doc; CLAUDE.md + AGENTS.md hook bullet (optional headline, max one, <=80, popup folds plain); CZWKNY.md rewritten with a headline hook
- [x] R2 gofmt/vet/tests; tick DoD 5-7, re-proof DoD 1; move to critique; one commit code+ticket

## Progress
- **2026-11-03 17:20 · berkc** — teamlead 03.11.2026: baut auf MXMDFH (Popup, Praefix '- + ') auf, das noch nicht auf master ist. Branch feat/CZWKNY-release-hook startet von origin/feat/MXMDFH-release-notes-popup; der PR geht nach MXMDFH.
- **2026-11-03 17:23 · berkc** — pre-process findings: skipped versions ALREADY work. release.Since(stamp) (core/release/release.go selectSince) returns every entry newer than the stamp; jaira update (internal/cli/update.go writeNotes) prints all of them; the popup (internal/tui/releasenotes.go openReleaseNotes, GK1QGT) pages one version per page through all of them. Only missing: a deterministic test for '3 versions behind' (the existing popup test reads real notes and t.Skips under 3). DoD 3 = tests only, no code.
- **2026-11-03 17:23 · berkc** — decisions settled without asking (disagree at review): (1) hook prefix is '- > ' — any '- X ' line is still one plain change to changeLines, so older readers show '> text'; (2) a hook does not combine with + or !; (3) hooks go first PER VERSION, done once in release.entryOf (stable partition), so update text, update --json and popup all get the order from one place; the popup additionally puts them above the Features header; (4) 'every note file opens with a hook' is documented in CLAUDE.md/AGENTS.md, NOT enforced by a test — a test would fail every in-flight branch's note file; (5) MXMDFH.md (another ticket's unreleased note) is left alone; (6) NOTES.md is closed history, so 'core/release docs' = the package doc of core/release/release.go.
- **2026-11-03 17:27 · berkc** — DEVIATION (test only): plan's TestPopupThreeVersionsBehindPagesAllThree failed: the popup title reads 'What is new since 0.5.5 · 4 unread', so strings.Contains("0.5.5 · ") matched the title, not a page. Also Since(0.5.5) returns 4 entries here (Unreleased(2) + 0.5.8 + 0.5.7 + 0.5.6), since notes/ holds unreleased files; the test already counts n dynamically. Fix: match the page header in its box, '│ <v> · ' (rendered as '│   │ 0.5.8 · 2/4'). Plan code otherwise kept.
- **2026-11-03 17:28 · berkc** — claim: 'jaira claim CZWKNY' refused (exit 3): claimed by berk-ca-130447 (4m before start). Did not pass --steal; ticket writes (dod, note, move) went through under assignee berkc. Teamlead should confirm the holder is the dispatching session.
- **2026-11-03 17:30 · berkc** — critique (pass 1): one design question, no code finding. CLAUDE.md:274 / AGENTS.md:227 make the hook MANDATORY ('Every note file opens with one'), which the goal asks for, but it works against the context ('big changes drown among many small lines'). Releases hold one file per ticket: 0.5.7 = 9 files, 0.5.5 = 8 files, so the popup and 'jaira update' would print 8-9 bold hooks above Features, the same pile one level up. For a file with a single change (most of them) the hook either repeats that change or is the only line, so most changes end up in the hook block and MXMDFH's Features section empties out. Question: is a hook required in every note file? Options: (1) RECOMMENDED: hook optional, written only for a change worth pitching; change only the two doc bullets to 'A note file may open with one'; code and tests stay as they are. Cost: relies on the author's judgement, nothing enforces it. (2) Keep it mandatory, as the goal says. Cost: N hooks per release, hooks repeat one-line files, and the drowning comes back. (3) One hook per release, written when the release is cut (release-notes workflow / Cut), not per ticket. Cost: new machinery in Cut plus a per-version file, more than this ticket's scope. Left standing, settled by the 17:23 note: prefix '- > ' (1), no combining (2), ordering in entryOf plus the popup's hooks bucket (3), not enforced by test (4). Rest of diff: no finding.
- **2026-11-03 23:05 · berkc** — Maintainer 04.11.2026: 'Hook' heisst eine Ueberschrift neben '- > ', z.B. 'Neuer Skill: /interreview' plus kurze Beschreibung 'Nuetzlich zum Durchgehen von Tickets in review'. Release-News sollen kurz und knackig sein; Zeilen wie die zu 'jaira roles install --project ... --force' (0.5.7/PWAF22) gehoeren nicht in die News. Heute: 0.5.7 hatte 32 Zeilen mit im Schnitt 214 Zeichen - eine Textwand. Format-Entscheidung steht aus.
- **2026-11-04 00:37 · berkc** — Maintainer decision 04.11.2026 (via coordinator): hook = HEADLINE. (1) format '- > <Headline>: <one short sentence>'; popup shows headline bold, sentence dimmed on the line below, blank line between hooks. (2) optional, at most one hook per ticket note file, only for changes a user really notices (new command, skill, view); docs say so. (3) popup: hooks and '!' lines always visible; plain lines under 'Others' collapsed by default, one key expands; jaira update terminal output keeps showing everything. (4) a test fails when a hook line is longer than ~80 chars.
- **2026-11-04 00:39 · berkc** — round 2 plan choices: plain = no marker; '!' non-feature lines stay visible under Others; 'Others' header only below a hook or feature (keeps a plain-only version a plain list); fold state is one bool on the view that survives paging, 'o' toggles; length cap counts the whole line incl. '- > ' in runes; test also enforces at most one hook per file since the maintainer asked for that; jaira update text output untouched.
- **2026-11-04 00:42 · berkc** — round 2 step D proof: TestHookLinesAreShortAndOnePerFile FAILED on the round-1 note (146 chars), as planned it bites on real content. Temporarily lengthened the hook line of notes/CZWKNY.md to 119 chars: test FAILED (exit 1); restored from a backup, byte-identical, test passes (exit 0). Claim: 'jaira claim CZWKNY' refused, claimed by berk-ca-512097; did not pass --steal, all writes went through under berkc.
- **2026-11-04 00:44 · berkc** — critique (pass 2, judged only commit 528a535a, which answers pass 1 via the maintainer decision of 04.11.2026; that decision is settled and not reopened): round 2 covers the decision's points 1-4 (headline+dimmed sentence, optional with one hook per file in docs and test, ! and hooks visible, o toggles, jaira update text untouched, 80-rune cap). One finding: internal/tui/releasenotes.go lines(): the plain-change fold applies to every version, including one with no hook and no feature. Every released version (0.5.3-0.5.8 hold 0 hooks, 0 features) therefore opens as an empty page reading "N more · o shows them" (0.5.7: one ! line plus "31 more"), both in the upgrade popup and in the launcher w view of all history. That contradicts the 00:39 plan note (Others header only below a hook or feature keeps a plain-only version a plain list). Fold only when the page has a hook or a feature, i.e. the same len(out)>0 condition that already gates the Others header (folded only matters when an Others header is drawn); add a test that a plain-only version shows its lines unfolded. Rest of 528a535a: no finding. The worktree_diff is unrelated untracked .jaira/milestones files, not judged.
- **2026-11-04 00:45 · berkc** — worker decision on critique pass 2: fold plain changes only on a page that has a hook or a feature above them (same condition as the 'Others' header). A page with neither shows its plain changes unfolded, because folding it would leave nothing but 'N more'. Reading of the maintainer's 'collapsed by default'; the maintainer can overrule at signoff.
- **2026-11-04 00:46 · berkc** — in-progress round 3 (critique finding, plain-only version folded): lines() now folds plain changes only when a hook or feature heads the page (headed := len(out) > 0; case v.others || !headed). Doc comment reworded. New TestNotesViewDoesNotFoldAVersionWithoutHeadlines. Mutation check: reverting '|| !headed' made it FAIL (shows '2 more · o shows them'); restored byte-identical, PASS. gofmt/vet/tui targeted/core/release all exit 0.
- **2026-11-04 00:47 · berkc** — critique (pass 3, judged only e6b1e8f1 against the pass-2 finding; pass 1/2 notes and the maintainer decision of 04.11.2026 stand and were not reopened): addressed. internal/tui/releasenotes.go lines() folds plain changes only when a hook or feature heads the page (headed := len(out) > 0, case v.others || !headed), same condition as the Others header, as pass 2 proposed; TestNotesViewDoesNotFoldAVersionWithoutHeadlines covers it. Seen and let stand (not introduced by the repair, breaks no DoD item): the footer hint 'o others' (releasenotes.go:194) is static and also shows on a page where o has nothing to unfold. worktree_diff = unrelated untracked .jaira/milestones files, not judged. review-summary=none.
- **2026-11-04 00:50 · berkc** — optimize: one cleanup, bulletLines in internal/tui/releasenotes.go now carries the bullet+wrap loop that hookLines (twice) and changeLines each spelled out; no behaviour change. Looked for and found nothing: an existing stable partition or notes walker to reuse (none in core/release), dead code (folded counter and the 'case folded > 0' branch are both reachable), hot loops (popup renders one version). Claim refused (held by berk-ca-512097, same session's worker), not stolen.
- **2026-11-04 00:53 · berkc** — testing: full suite (go test ./... -count=1 minus the 3 known hangers) exit 0, go build/vet ./... exit 0. Scratch run: binary -X main.version=0.5.8, JAIRA_HOME scratch, stamp at $JAIRA_HOME/state/board-*/version set to 0.5.5 -> 'jaira update' prints Unreleased, 0.5.8, 0.5.7, 0.5.6 and the Unreleased block opens with '  > Shorter release notes: ...'; --json keeps '> ' text first. Popup not driven interactively; covered by TestPopupThreeVersionsBehindPagesAllThree and the NotesView tests.
- **2026-11-04 00:55 · berkc** — review (fresh context): judged 4 commits a276fad1..77fcc4a7 against origin/feat/MXMDFH-release-notes-popup. No blocker; all 7 DoD items are backed by existing tests, and all of them pass when re-run (core/release, core/shipped, tui NotesView/Popup, cli TestUpdate; gofmt and vet clean). The 4 notes are in review-gaps. The worktree_diff holds only untracked .jaira/milestones files, which have nothing to do with this ticket, so I did not judge them. Claim refused (held by berk-ca-512097); did not steal. Popup not driven by hand.
- **2026-12-08 22:43 · Berk** — Berk accepted in the chat on 08.12.2026, Claude executed the move
