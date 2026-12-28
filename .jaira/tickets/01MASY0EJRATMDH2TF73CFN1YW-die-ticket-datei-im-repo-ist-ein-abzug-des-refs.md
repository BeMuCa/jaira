---
id: 01MASY0EJRATMDH2TF73CFN1YW
title: "Die Ticket-Datei im Repo ist ein Abzug des Refs: jaira schreibt sie beim Commit, die CI prueft sie"
status: in-progress
ready: true
creator: Sascha
goal: "Commits und PRs zeigen das Ticket neben dem Code, ohne dass jemand die Datei pflegt oder sie vom Ref abweicht."
context: |-
  Heute ist die Ticket-Datei Schreibort und Kopie zugleich. Kopien bleiben in git status liegen, und eine alte Kopie sieht aus wie der gueltige Stand.
  Zu bauen: jaira erzeugt die Datei beim Commit aus dem Ref, logbook und archive ebenso. Von Hand schreibt niemand hinein. Die CI prueft das.
  Rahmen (Entscheidung Alex 2026-12-26, Weg B, Ticket AMJB8G): geschrieben wird ein Ticket nur auf seinem Ref, einer git-Referenz unter refs/jaira/. Die Datei unter .jaira/tickets/ ist nur noch ein Abzug davon.
  Zwei Refs je Ticket: refs/jaira/tickets/<ID> ist der vom Remote bestaetigte Stand, refs/jaira-local/tickets/<ID> der sofortige (kommt mit MHERA9).
  Die CI darf nicht 'Datei gleich Ref' pruefen: der Ref laeuft nach dem Commit weiter (Notizen, Lanes), das waere fast immer rot. Pruefbar ist, ob die Datei ein Stand ist, den der Ref einmal hatte; das kann gitref.Had in core/gitref/gitref.go. So faellt eine von Hand geaenderte Datei auf, eine nur aeltere nicht.
  Im Plan zu klaeren:
  - Wer schreibt die Datei: ein git-Hook oder ein jaira-Befehl. Hooks kommen mit git clone nicht mit.
  - PRs aus einem Fork: das CI-Token darf dort nicht in den Branch schreiben, die CI kann nur pruefen. Die Refs muss sie vom Remote des Boards holen.
  - Refs gelandeter Tickets loescht 'jaira snapshot'. Ohne Ref darf die Pruefung nicht rot werden.
  Loest ab: DPSFGE (Ticket-Kopien in git status) und JDFAGN (Idee, Datei erst ab signoff; diese Regel hat Alex am 2026-12-26 ersetzt).
  Nicht ohne das Migrations-Ticket ausliefern, das diesem folgt: sonst gehen Aenderungen verloren, die nur in vorhandenen Dateien stehen.
definition-of-done: "Ein Commit mit Code traegt die Ticket-Datei im Stand des Refs, ohne Handarbeit; Test"
tags:
  - concurrency
  - ci
blocked-by:
  - 01MASY0ABFWQ2FWCFGXXJ1ZPNG
related:
  - 01M4TRC37SNBER05X090DPSFGE
  - 01MAFVBRSS1BA83MVN84JDFAGN
follows: 01M5GFB0CEC5NVDXHQWSAMJB8G
commits:
  - faf9694dce1e033fe2c515132f6419790308e119
  - 2a3c70d7cd673a652e273745908a3298a4493aea
  - c277aa221004704abc45e898a983ecc40d322a01
  - 8da150002a59d5bb9061a6b10377acab5350bd98
  - 98cba1f178728b89e524e972cd43e284bf8f2d81
created-at: 2026-12-26T19:42:26Z
updated-at: 2026-12-28T05:47:33Z
assignee: alex
assigned-by: alex
updated-by: alex
claimed-by: NVV6MG-3136959
claimed-at: 2026-12-28T05:41:11Z
executed-by: opus-5-6 medium
outcome-what: "Schreibbefehle schreiben das Ticket auf seinen Ref und lassen die Datei im Checkout liegen. Ein pre-commit- und ein post-commit-Hook, die claim, pull, take und share je Klon einrichten, legen die Ticket-Datei im Stand des Refs in jeden Commit mit Code; 'jaira export <id>' tut es von Hand. logbook, archive und reject schreiben aus dem Ref. Die CI (scripts/check-ticket-refs.sh) lehnt eine Ticket-Datei ab, die nie ein Stand ihres Refs war."
outcome-why: "Datei und Ref waren zwei Stellen fuer dasselbe Ticket und liefen auseinander; jemand musste die Datei pflegen und mitcommitten. Jetzt gibt es eine Stelle, und die Datei ist ein Abzug davon."
outcome-resolves: "Ein PR zeigt das Ticket neben dem Code, ohne dass jemand die Datei anfasst, und git status bleibt nach jaira-Befehlen sauber."
review-summary: "none"
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: "Runde 1: hadText, WriteAtomicExecutable, --show-prefix zusammengelegt. Runde 2: doppelte Bedingung beim Hook-Text entfernt. Gelassen: gitrepo.sameDir (kein passender Helfer vorhanden)."
test-verdict: "fail: Lauf fuer den Fix abgebrochen"
hunt-verdict: "fail: bughunt done at 98cba1f17, 1 change (Blocker: restore ueberschreibt neuere Staende), 1 Rest der Uhrzeit-Klasse mit CRLF"
---

# Die Ticket-Datei im Repo ist ein Abzug des Refs: jaira schreibt sie beim Commit, die CI prueft sie

## Definition of Done

- [x] Ein Commit mit Code traegt die Ticket-Datei im Stand des Refs, ohne Handarbeit; Test
  proof: internal/cli/export_test.go:75 TestACommitWithCodeCarriesTheTicketFile
- [x] logbook und archive schreiben ihre Datei aus dem Ref; Test
  proof: internal/cli/export_test.go:370 TestLogbookAndArchiveWriteTheRefsState
- [x] Die CI wird rot, wenn eine Ticket-Datei nie ein Stand ihres Refs war, und bleibt gruen, wenn der Ref nur weitergelaufen oder schon geloescht ist; die Faelle sind getestet, auch fuer einen PR aus einem Fork
  proof: scripts/check_ticket_refs_test.go:14 TestCheckTicketRefs (je Fall auch aus einem Fork); Job ticket-refs in .github/workflows/ci.yaml
- [x] In einem Checkout, der das Ticket nicht bearbeitet, hinterlaesst kein jaira-Befehl eine Ticket-Datei in git status; Test
  proof: internal/cli/export_test.go:348 TestNoCommandTouchesTheTicketFileOfAnotherCheckout, internal/cli/export_test.go:401 TestCreateWithoutANetworkLeavesNoFile
- [x] CLAUDE.md (Satz 'Storage: Markdown with frontmatter, inside the repo'), der Agenten-Block und die Rollen beschreiben den neuen Weg
  proof: CLAUDE.md:14, core/board/announce.go:135, core/role/builtin/jaira-role-lane/SKILL.md:99; core/board TestAgentNoteNamesProofAndTheUnsharedBoardCaveat
- [ ] go test fuer die beruehrten Pakete gruen, mit -race; Release-Notiz unter core/release/notes/<ID>.md
- [x] Der Hook schreibt nie ueber einen fremden pre-commit-Hook und haelt keinen Commit auf: ohne jaira, ohne Ref, auf einem privaten Board und bei Fehlern geht der Commit durch; Test
  proof: internal/cli/export_test.go:272 TestAForeignHookIsLeftAlone, internal/cli/export_test.go:233 TestTheHookNeverStopsACommit, internal/cli/export_test.go:493 TestHuskysOwnFolderIsNotNamed
- [x] Auch 'git commit <pfad>' und 'git commit -a' tragen die Ticket-Datei, und danach ist git status sauber; auch in einem verknuepften Worktree und mit Leerzeichen im Pfad; Test
  proof: internal/cli/export_test.go:75 TestACommitWithCodeCarriesTheTicketFile, internal/cli/export_test.go:120 TestTheHookWorksInALinkedWorktreeWithASpaceInItsPath
- [x] Was nur in einer Ticket-Datei steht, geht nicht verloren: der naechste Schreibbefehl nimmt es auf den Ref, der Hook hebt die Datei vorher auf; Test
  proof: internal/cli/export_test.go:309 TestWhatOnlyTheFileHoldsIsNotLost, internal/cli/export_test.go:430 TestACopyStampedAheadIsNoBase

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/refsync Base: liefert den Ref-Stand auch, wenn die Datei ihm gleicht; nur eine Datei mit etwas, was der Ref nie hatte, bleibt Grundlage. core/ticket mutate: schreibt dann nur den Ref, die Datei bleibt liegen; fileAway schreibt aus dem Ref
- [x] Die uebrigen Schreiber von Ticket-Dateien durchgehen: takeMerged, TakeRefused (fetch), create ohne Netz, sendFile; keiner aendert eine Kopie in einem fremden Checkout
- [x] Befehl 'jaira export [id...]': schreibt Ticket-Dateien aus dem Ref und stellt sie in den Index; --hook waehlt selbst: Ticket des Branches und Ticket-Dateien im Index; nur wenn der Commit Code traegt
- [x] pre-commit- und post-commit-Hook je Klon einrichten (claim, pull, take, move, share), fremde Hooks und core.hooksPath ausserhalb von .git nie anfassen; Fehler halten keinen Commit auf
- [x] scripts/check-ticket-refs.sh mit Test und CI-Job: rot bei einem Stand, den der Ref nie hatte; gruen bei altem Stand, fehlendem Ref, Fork; an den letzten echten PRs dieses Repos gegenpruefen
- [x] CLAUDE.md, core/agentfile, Rollen, README, docs/COMMANDS.md, docs/AGENTS.md, Release-Notiz, shipped.sha256

## Progress
- **2026-12-28 04:13 · alex** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-28 04:16 · alex** — Offene Entscheidungen vor dem Plan: keine fuer eine Person. Aus dem Code entschieden: (1) Wer schreibt die Datei: ein pre-commit-Hook, den jaira je Klon selbst einrichtet (bei claim/pull/take/move/share), nach dem Vorbild des Merge-Treibers (internal/cli/share.go bindDriverIfShared, meldet sich laut); commit-msg geht nicht, git hat den Baum da schon geschrieben. Ein fremder Hook wird nie angefasst, jaira nennt dann die Zeile. Dahinter liegt ein Befehl, der auch von Hand geht. (2) Schreibbefehle fassen eine vorhandene Datei auf einem Ref-Board nicht mehr an; nur wenn sie etwas haelt, was der Ref nie hatte, bleibt es beim alten Weg, damit nichts verloren geht (Rest: MRBFRQ). (3) CI-Pruefung als Shell-Skript neben check-ticket-commits.sh, Refs vom Repo des PR-Ziels, ohne Schreibrecht, also auch fuer Forks. (4) pull und take legen weiter eine Datei an: sie sagen, dass dieser Checkout das Ticket bearbeitet.
- **2026-12-28 04:17 · alex** — worked: pre-process on opus-5-6 medium (by jaira move)
- **2026-12-28 04:37 · alex** — Stand 04:38: Kern, 'jaira export', beide Hooks und scripts/check-ticket-refs.sh stehen, mit Tests. Herausgefunden: (a) 'git commit <pfad>' nimmt einen eigenen Index, darum der zweite Hook post-commit; (b) ein Worktree eines geteilten Boards ohne Ticket-Datei nutzt das Board des Haupt-Checkouts, pull schrieb die Datei dorthin - jetzt in den Worktree (Store.InTree); (c) die CI-Pruefung an den letzten 14 gemergten PRs und 12 Branches: alles gruen; auf master hat sie 3 alte Dateien ohne Ref-Stand gefunden (01M11YYQ, 01M11YYR, 01M263PX), das ist MRBFRQ. Verworfen: Tickets des Hooks ueber claimed-by finden - die Session-ID enthaelt die ppid und ist je Bash-Aufruf eine andere. Offen: Texte, Suite.
- **2026-12-28 05:02 · alex** — in-progress: alles gebaut. Von der vollen cli-Suite fielen 9 Tests; 2 davon waren echte Fehler dieser Aenderung und sind behoben: 'jaira reject' mit Datei hier lehnte sich selbst ab (Store.holdWhere), und die Webseite meldete ein verlorenes Rennen als gesendet, weil sendFile die Datei statt des Geschriebenen verglich. Neu dazu: 'jaira create' ohne Netz laesst keine Datei mehr liegen (newOnRef). Grenze, dokumentiert: ein zweites Ticket auf demselben Branch braucht einmal 'jaira export <id>'.
- **2026-12-28 05:02 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 05:03 · alex** — critique (Runde 1), 3 Funde: (1) beim Commit eines Merges mit Konflikt nahm der Hook alle Ticket-Dateien aus master mit und hob sie auf ihren neuesten Stand - fremde Tickets im Diff des Branches; nur noch das Ticket des Branches. (2) Die Zeile fuer einen fremden Hook hielt unter husky oder ohne jaira auf dem Rechner den Commit auf und fand ein Board im Unterordner nicht. (3) Die CI-Meldung nennt den Fall 'offline committet, nie gesendet' nicht. Stehen gelassen: Hook nennt den Pfad des Programms, wie beim Merge-Treiber, mit jaira aus dem PATH als Ersatz.
- **2026-12-28 05:03 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 05:05 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 05:05 · alex** — critique (Runde 2): alle drei Funde behoben (ticketsOfCommit/Merging, Zeile mit -C und || true, CI-Meldung); nichts Neues.
- **2026-12-28 05:05 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 05:07 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 05:11 · alex** — waiting: Bug-Hunt (Agent) und voller Lauf von internal/cli since 05:11
- **2026-12-28 05:26 · alex** — testing: note: voller Lauf internal/cli: 1 Test zeigt die alte Annahme 'create ohne Netz laesst eine Datei liegen' (lostraces_test.go:270, release) - Test anpassen; TestQueueStopped* nur rot, weil mein Lauf unter nohup SIGHUP ignorierte, ohne nohup gruen. -race der neuen Tests gruen. waiting: Bug-Hunt (Agent) since 05:26
- **2026-12-28 05:30 · alex** — bughunt: change: blocker: core/ticket/store.go:2137 (with core/refsync/refsync.go isStale/Base) - class: a write leaves the ticket file as an old copy, but whether that copy is old is still decided by updated-at first, so any copy stamped later than the next write here (a teammate or another computer whose clock runs ahead, by seconds or more, file written by the commit hook, jaira export, a refresh or a checkout) counts as newer than the ref; the read then shows the old state and the next write is made on it and drops the write before it. Nothing is kept, exit 0. Before this change the write brought the file up, so it could not fall behind. A file the ref already had (hadText) is a copy whatever its stamp says. example: ref stamped 10 min ahead, code commit writes the file, then jaira note ALPHA, BETA, GAMMA: all exit 0, the ref on the remote holds BETA and GAMMA, ALPHA is gone; ran: scratch repo, git show refs/jaira/tickets/<id>
- **2026-12-28 05:30 · alex** — bughunt: change: core/refsync/refsync.go:2595 (Export) and scripts/check-ticket-refs.sh:61 - class: line endings: jaira compares file and ref with CRLF = LF, the CI check compares blobs byte for byte. Two examples: (1) ticket file saved with CRLF, no autocrlf: the hook and jaira export both say staged and leave the CRLF file, CI refuses it, and the advice CI prints (jaira export) changes nothing; (2) core.autocrlf=true, a file edited by hand and then jaira note: the ref gets CRLF, git add makes LF of it, CI refuses. Way out for (1): delete the file, then export; ran: check-ticket-refs.sh master HEAD origin (exit 1 before and after jaira export)
- **2026-12-28 05:30 · alex** — bughunt: change: scripts/check-ticket-refs.sh:61 and core/refsync/refsync.go Export (ErrRejected) - class: a restored file that jaira has not written to the ref yet; example: jaira reject, jaira restore, commit with code: restore takes the rejection off the file only, the hook passes the ticket by because its ref is still rejected, CI says the file was never a state of its ref, and the advised jaira export exits 3 "rejected, and off the board". A jaira note after the restore puts it right, nothing says so; ran: reject --force, restore, commit, check script (exit 1), jaira export (exit 3)
- **2026-12-28 05:31 · alex** — bughunt: change: internal/cli/export.go:253 (ensureCommitHooks) - class: the hook has one place per clone but carries one board folder; a second board in the same repository overwrites it without a word, and commits of the first board stop carrying their ticket; example: jaira share in one/ and then in two/: .git/hooks/pre-commit holds only -C ./two/, claim in one/ would turn it round again. Refs on a board in a subfolder are broken today anyway (see the pre-existing finding on IsDeletion), so it bites once that is fixed; ran: share in both, grep -C .git/hooks/pre-commit
- **2026-12-28 05:31 · alex** — bughunt: change: internal/cli/export.go:261 - class: core.hooksPath names a generated folder; example: husky 9 sets it to .husky/_, whose files husky writes anew at every install: jaira tells the person to add the line to .husky/_/pre-commit, where it is lost, and a line added in the right place, .husky/pre-commit, is not seen, so every claim repeats the message; ran: core.hooksPath=.husky/_ with the line in .husky/pre-commit, jaira claim (that husky rewrites the folder is known from husky, not run here)
- **2026-12-28 05:31 · alex** — bughunt: pre-existing: core/gitref/local.go:173 (IsDeletion) - DATA LOSS. class: git ls-tree without --full-tree lists relative to the folder it runs in, so on a board that is not at the top of its repository every ticket state looks like a deletion; same call in core/gitref/gitref.go:337 and :426 for milestones (read, not run). example: board in one/, jaira create says "On its ref, no file here", exit 0, but jaira pushes a deletion: no ref here or on the remote, no file, the ticket is gone. Same with the released 0.8.1; blame: 92538c4fd1 (before the ticket); ran: jaira create in one/, git ls-remote origin (no refs/jaira/tickets), GIT_TRACE shows push origin :refs/jaira/tickets/<id>
- **2026-12-28 05:31 · alex** — hunt report: 6 findings, 5 change (1 blocker: a write lost under clock skew) and 1 pre-existing (data loss on a board in a subfolder), all as notes here | read whole: internal/cli/export.go, core/gitrepo/index.go, core/refsync/local.go and send.go, scripts/check-ticket-refs.sh, uncommitted.sh; read in the parts the change touches and their callers: core/refsync/refsync.go, core/ticket/store.go, internal/cli claim, handover, pull, refs, release, tickets, web_write | not read whole: the milestone half of refsync.go, the rest of tickets.go, the tests, README, docs and the role and skill texts (diff list only); not run: Windows, a real husky, a real CI run, go test
- **2026-12-28 05:31 · alex** — bughunt: done at c277aa221 - 6 findings (5 change, 1 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .github/workflows/ci.yaml AGENTS.md CLAUDE.md README.md core/board/announce.go core/board/announce_test.go core/gitrepo/index.go core/refsync/base_test.go core/refsync/local.go core/refsync/local_test.go core/refsync/refsync.go core/refsync/refsync_test.go core/refsync/send.go core/refsync/send_test.go core/refsync/symlink_test.go core/release/notes/CFN1YW.md core/role/builtin/jaira-dispatcher/scripts/uncommitted.sh core/role/builtin/jaira-role-acceptance/SKILL.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/schema.go core/ticket/store.go docs/AGENTS.md docs/COMMANDS.md internal/cli/claim.go internal/cli/export.go internal/cli/export_test.go internal/cli/handover.go internal/cli/handover_test.go internal/cli/pull.go internal/cli/refs.go internal/cli/root.go internal/cli/share.go internal/cli/stalefile_test.go internal/cli/tickets.go internal/cli/web_phone_test.go internal/cli/web_waiting_test.go internal/cli/web_write.go scripts/check-ticket-refs.sh scripts/check_ticket_refs_test.go
- **2026-12-28 05:32 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-28 05:39 · alex** — in-progress (Runde 2): alle 5 change-Funde behoben. Blocker: refsync.isStale fragt jetzt immer die Historie, wenn die Datei nicht aelter gestempelt ist (TestACopyStampedAheadIsNoBase). Dazu: CI-Pruefung vergleicht ohne Zeilenenden; restore nimmt die Ablehnung auch vom Ref; Hook haelt eine Zeile je Board; bei husky wird .husky/<hook> genannt; export lehnt ein privates Board ab. Die aeltere Ursache (Board im Unterordner loescht Tickets) ist KWD5WJ.
- **2026-12-28 05:39 · alex** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-28 05:39 · alex** — critique (Runde 2, nur der Fix): alle Funde beantwortet, keine neuen.
- **2026-12-28 05:39 · alex** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-28 05:41 · alex** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-28 05:41 · alex** — waiting: zweiter Bug-Hunt (Agent) und Tests der beruehrten Pakete since 05:41
- **2026-12-28 05:46 · alex** — bughunt: change: blocker: core/ticket/store.go:1134 (RestoreFrom) - class: restore of a rejected ticket records the archived file on the ref without asking whether the ref has gone on since (no Base/isStale, no ticket lock, lease on whatever the ref is now), so every write made after the rejection is dropped; exit 0, nothing said, nothing kept. example: clone A has the file, rejects and archives it; clone B pulls the ticket (takes the rejection off), adds a note and sets a new goal; A fetches and runs jaira restore <file>: the ref on the remote has the old goal again and B's note is gone. Without the fetch in A the note survived. New in 8da150002: the same steps with c277aa221 and with the merge base b43a09bb4 keep the ref as B left it; ran: two scratch clones, git show refs/jaira/tickets/<id> on the remote, with all three builds
- **2026-12-28 05:46 · alex** — bughunt: pre-existing: core/refsync/refsync.go:2214 (hadText, asked by isStale) - DATA LOSS, rest of the clock-skew class. class: the history is asked for the file's bytes and for its LF form, never for a CRLF state that differs from an LF file only in line endings; so an LF copy of a state the ref held as CRLF counts as never had, and stamped ahead it is the base of the next write. example: the ref holds a CRLF state stamped 10 min ahead, clone A has the same text with LF, clone B writes a note, A fetches (show does not have B's note) and writes a note: B's note is gone from the remote, exit 0. The same steps with LF on the ref keep it. CRLF gets onto the ref by jaira note after a hand edit saved with CRLF. In one checkout alone nothing is lost, only the false message 'held something the ref never had'. Marked pre-existing because the merge base b43a09bb4 loses the note in the same steps; but the lines are this ticket's (c277aa221, 8da150002) and its fix for a file stamped ahead does not cover this; scripts/check-ticket-refs.sh had_text compares both sides without CR and is right; ran: two scratch clones, builds of HEAD, c277aa221 and b43a09bb4
- **2026-12-28 05:46 · alex** — hunt report: 2 findings, 1 change (blocker: restore overwrites newer writes on the ref) and 1 pre-existing (data loss with CRLF on the ref and a clock ahead), both as notes here | read as a diff since c277aa221 with callers: core/refsync/refsync.go, core/ticket/store.go, internal/cli/export.go, scripts/check-ticket-refs.sh, docs/COMMANDS.md, the tests; read whole: internal/cli/lostraces_test.go (new in the list) | not checked: Windows, a real husky, a real CI run, go test
- **2026-12-28 05:46 · alex** — bughunt: done at 98cba1f17 - 2 findings (1 change, 1 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .github/workflows/ci.yaml AGENTS.md CLAUDE.md README.md core/board/announce.go core/board/announce_test.go core/gitrepo/index.go core/refsync/base_test.go core/refsync/local.go core/refsync/local_test.go core/refsync/refsync.go core/refsync/refsync_test.go core/refsync/send.go core/refsync/send_test.go core/refsync/symlink_test.go core/release/notes/CFN1YW.md core/role/builtin/jaira-dispatcher/scripts/uncommitted.sh core/role/builtin/jaira-role-acceptance/SKILL.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/schema.go core/ticket/store.go docs/AGENTS.md docs/COMMANDS.md internal/cli/claim.go internal/cli/export.go internal/cli/export_test.go internal/cli/handover.go internal/cli/handover_test.go internal/cli/lostraces_test.go internal/cli/pull.go internal/cli/refs.go internal/cli/root.go internal/cli/share.go internal/cli/stalefile_test.go internal/cli/tickets.go internal/cli/web_phone_test.go internal/cli/web_waiting_test.go internal/cli/web_write.go scripts/check-ticket-refs.sh scripts/check_ticket_refs_test.go
- **2026-12-28 05:47 · alex** — worked: testing on opus-5-6 medium (by jaira move)
