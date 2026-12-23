---
id: 01MAHEHMA3AYESF3Y59T6XM7R2
title: "jaira schreibt den Home-Pfad der Person nicht in Tickets, sondern ~"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Kein Ticket traegt den Benutzernamen eines Rechners nach aussen, weder auf seinem Ref noch in der Logbuch-Datei."
context: |-
  Was falsch ist: Agenten schreiben absolute Pfade wie /home/<name>/projects/... in Notizen, Belege und review-check. Damit steht der Benutzername im Ticket, sofort auf dem Ref und spaeter im Repo.
  Beleg: auf upstream/master nennen 121 Dateien unter .jaira einen solchen Pfad (git grep, 23.12.2026). In einem anderen Projekt hielt deshalb die Namenspruefung vor dem Push einen Pull Request auf.
  Erst bei 'jaira logbook' zu ersetzen ist zu spaet: der Ref ist mit dem Schreiben oeffentlich. Also beim Schreiben, an der einen Stelle, durch die alle Befehle gehen.
  Wunsch von Alex, 23.12.2026, ueberbracht von der Sitzung des anderen Projekts.
  Nicht Teil davon: die alten Dateien umschreiben; das braucht eine eigene Entscheidung.
definition-of-done: "Schreibt jaira ein Ticket (create, note, set, dod, move, reject), steht der Home-Pfad der Person darin als ~; Test je Befehl"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-23T12:38:16Z
updated-at: 2026-12-23T12:54:34Z
updated-by: Sascha
claimed-by: NX2CFP-1528310
claimed-at: 2026-12-23T12:41:24Z
outcome-what: "Create, Mutate und die Absage auf dem Ref ersetzen das Home der Person in neu geschriebenen Zeilen durch ~, in review-check durch $HOME, wo die Shell ~ nicht aufloest; Lanes und Rollen verlangen Pfade relativ zum Repo oder mit ~/"
outcome-why: "Der Ref ist mit dem Schreiben oeffentlich, und absolute Pfade tragen den Benutzernamen"
outcome-resolves: "DoD 1-6, je mit Test. Geprueft: gleichzeitige Schreiber (laeuft unter dem Ticket-Lock), Fehlerwege (ein Fehler verhindert das Schreiben), ungewoehnliche Eingaben (Tabelle im Test), Rechte (betrifft nicht)"
review-summary: |-
  1) core/ticket/hidehome.go inCommand (DoD 4): entscheidet nur nach dem Zeichen direkt vor dem Pfad und weiss nicht, ob er in Anfuehrungszeichen steht. Mit bash nachgestellt, der kopierte Befehl ist danach ein anderer: python3 -c "print(open('/home/ann/x'))" wird zu open("$HOME"'/x') und ist ein Syntaxfehler; "see /home/ann/x" wird zu "see ~/x" (die Shell loest ~ dort nicht auf); '{"p":"/home/ann/x"}' behaelt $HOME woertlich; /a,/home/ann/x wird zu /a,~/x. Stattdessen: den Anfuehrungszustand der Zeile bis zum Treffer mitfuehren. In "..." immer $HOME; in '...' die Klammer schliessen und wieder oeffnen: '"$HOME"'; ohne Anfuehrungszeichen ~ nur nach Zeilenanfang, Leerzeichen oder ;&|()<>`, sonst $HOME, also { und , aus wordStart streichen ({$HOME/a,$HOME/b} geht ebenso). Der Sonderfall mit CutSuffix faellt damit weg. Ein Apostroph im Wort (don't) oeffnet nichts. Diese Faelle in TestACommandInReviewCheckStaysRunnable aufnehmen.
  2) core/refsync/refsync.go Reject ruft HideHome selbst auf: ticket.StampRejection (core/ticket/store.go) ist laut eigenem Kommentar die eine Stelle, die eine Absage schreibt, fuer Store.Reject und fuer refsync. Dort why = HideHomeIn(...) setzen, den Aufruf in refsync.go streichen; HideHome wird dann hideHome, und der Satz "code that writes a ticket past the store has to call it itself" entfaellt. TestARejectionOnTheRefHidesTheHomeDirectory bleibt, wie er ist.
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# jaira schreibt den Home-Pfad der Person nicht in Tickets, sondern ~

## Definition of Done

- [x] Schreibt jaira ein Ticket (create, note, set, dod, move, reject), steht der Home-Pfad der Person darin als ~; Test je Befehl
  proof: core/ticket/store.go Create und Mutate rufen HideHome; internal/cli/hidehome_test.go TestEveryWritingCommandHidesTheHomeDirectory (ein Fall je Befehl)
- [x] Ersetzt wird nur ein ganzer Pfadanfang: /home/anna bleibt stehen, wenn das Home /home/ann ist; andere Homes bleiben; auch die Windows-Schreibweise; Test
  proof: core/ticket/hidehome_test.go TestHideHomeReplacesOnlyAWholePathStart
- [x] Ein altes Ticket wird durch einen neuen Schreibvorgang nicht im Ganzen umgeschrieben, nur was der Befehl schreibt; Test
  proof: core/ticket/hidehome_test.go TestAWriteLeavesWhatWasInTheTicketAlone
- [x] Ein Befehl in review-check bleibt ausfuehrbar, wenn man ihn kopiert; die Lanes und Rollen, die Pfade verlangen, zeigen ~/ oder Pfade relativ zum Repo
  proof: core/ticket/hidehome_test.go TestACommandInReviewCheckStaysRunnable (bash vor und nach der Ersetzung); core/lane/builtin/40-review.md, 15-pre-process.md, core/role/jaira/SKILL.md, jaira-role-brainstorm/SKILL.md
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/6XM7R2.md
- [x] Auch die Absage eines Tickets, das nur auf seinem Ref liegt (refsync.Reject, geht nicht durch den Store), schreibt ~; Test
  proof: core/ticket/store.go StampRejection; internal/cli/hidehome_test.go TestARejectionOnTheRefHidesTheHomeDirectory

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-23 12:41 · Sascha** — teamlead 2026-12-23: der Branch sitzt auf feat/20vjq3 (20VJQ3, signoff); kommt es zurueck, wird es nachgezogen. Die Person arbeitet an diesem Rechner: Tests mit nice -n 19 und GOMAXPROCS=4 go test -p 2, einzeln unter flock -o -w 1200 -E 75 /tmp/claude-1000/locks/heavy-tests.lock; der volle Lauf einmal am Ende.
- **2026-12-23 12:41 · Sascha** — parent session: uds:/run/user/1000/cc-socks/4072.sock
- **2026-12-23 12:44 · Sascha** — Entscheidungen vor dem Code (keine Frage an die Person offen): 1) Ersetzt wird in Store.Create und Store.Mutate, dazu in refsync.Reject: das schreibt am Store vorbei direkt auf den Ref. 2) 'Nur was der Befehl schreibt' heisst: Zeilen, die vorher nicht im Feld oder im Text standen; ein abgehakter Punkt mit altem Pfad bleibt wie er ist. 3) Ueberall ~, nur in review-check steht $HOME, wo die Shell ~ nicht aufloest (nach einem Anfuehrungszeichen, nach = oder :), sonst waere der kopierte Befehl kaputt. 4) Epics und Milestones sind nicht Teil davon.
- **2026-12-23 12:48 · Sascha** — Herausgefunden: 'jaira sync-tasks' vergleicht den Betreff der Aufgabe mit dem Titel; ohne Anpassung haette jeder Lauf ein Ticket mit Home-Pfad im Betreff neu geschrieben. Auch der Dateiname entsteht aus dem Titel und trug den Namen. Bekannte Grenzen: ein Home, das jaira nicht als das eigene kennt (Windows-Home aus WSL heraus), ein an einen Schalter geklebter Pfad (-I/home/...), der Name in einem Ordnernamen wie -home-<name>-projects; Epics und Milestones.
- **2026-12-23 12:50 · Sascha** — waiting: critique (unabhaengiger Agent, nicht der Autor), bughunt-Agent und der Testlauf ohne core/ since 13:50. core/ und scripts/ liefen vor dem Commit gruen (rc 0). Bughunt und Tests liefen schon vor der Lane testing an; aendert die critique Code, gilt fuer das Delta ein neuer Hunt.
- **2026-12-23 12:51 · Sascha** — critique: 1) core/ticket/hidehome.go inCommand (DoD 4): entscheidet nur nach dem Zeichen direkt vor dem Pfad und weiss nicht, ob er in Anfuehrungszeichen steht. Mit bash nachgestellt, der kopierte Befehl ist danach ein anderer: python3 -c "print(open('/home/ann/x'))" wird zu open("$HOME"'/x') und ist ein Syntaxfehler; "see /home/ann/x" wird zu "see ~/x" (die Shell loest ~ dort nicht auf); '{"p":"/home/ann/x"}' behaelt $HOME woertlich; /a,/home/ann/x wird zu /a,~/x. Stattdessen: den Anfuehrungszustand der Zeile bis zum Treffer mitfuehren. In "..." immer $HOME; in '...' die Klammer schliessen und wieder oeffnen: '"$HOME"'; ohne Anfuehrungszeichen ~ nur nach Zeilenanfang, Leerzeichen oder ;&|()<>`, sonst $HOME, also { und , aus wordStart streichen ({$HOME/a,$HOME/b} geht ebenso). Der Sonderfall mit CutSuffix faellt damit weg. Ein Apostroph im Wort (don't) oeffnet nichts. Diese Faelle in TestACommandInReviewCheckStaysRunnable aufnehmen.
- **2026-12-23 12:51 · Sascha** — critique: 2) core/refsync/refsync.go Reject ruft HideHome selbst auf: ticket.StampRejection (core/ticket/store.go) ist laut eigenem Kommentar die eine Stelle, die eine Absage schreibt, fuer Store.Reject und fuer refsync. Dort why = HideHomeIn(...) setzen, den Aufruf in refsync.go streichen; HideHome wird dann hideHome, und der Satz "code that writes a ticket past the store has to call it itself" entfaellt. TestARejectionOnTheRefHidesTheHomeDirectory bleibt, wie er ist.
- **2026-12-23 12:51 · Sascha** — critique: stehen gelassen: Ersetzen in Store.Create/Mutate und zeilenweiser Vergleich mit dem Stand davor (Notiz 12:44, 1 und 2), die bekannten Grenzen aus der Notiz 12:48, HideHomeIn im Vergleich von sync-tasks, der gleiche Satz ueber Pfade in den Lanes und Rollen (DoD 4). Zu tun sind nur die zwei Punkte oben.
- **2026-12-23 12:52 · Sascha** — bughunt: change: blocker: core/ticket/hidehome.go:141 (inCommand) - class: a home path in review-check inside a quoted word, but not directly behind the opening quote. inCommand looks only at the one character before the path and does not track whether a quote is open, so it writes ~ or $HOME where the shell expands neither, or closes a quote that is not the shell's. The command a person copies then fails or gives another answer. Examples, home /home/ann: python3 -c "print('/home/ann/x')" becomes python3 -c "print("$HOME"'/x')" (SyntaxError, exit 1); awk '$1 == "/home/ann/x"' becomes "$HOME/x" inside single quotes (no match); sed 's|/home/ann/x|OK|' becomes 's|~/x|OK|' (no match); echo "see /home/ann/x" becomes "see ~/x" (literal ~); echo a\ /home/ann/x becomes a\ ~/x (literal ~). TestACommandInReviewCheckStaysRunnable has none of these forms. ran: each command in bash before and after inCommand with HOME=/home/ann, 9 of 11 differ; the python form also through 'jaira set review-check=' with the built binary.
- **2026-12-23 12:52 · Sascha** — bughunt: change: core/ticket/hidehome.go:184 (startsPath) and :195 (endsName) - class: the home path stays in full when the character before it is a letter, digit, _, / or \, or the one behind it is $, @, + or -; so the user name still reaches the ref. Examples that stay unchanged, home /home/ann: a literal backslash-n before the path (a\n/home/ann/x, what "...\n..." in bash passes), vscode://file/home/ann/x, file://localhost/home/ann/x, //home/ann/x, -I/home/ann/inc, _/home/ann/x_, ^/home/ann$, /home/ann-Ordner; Windows \\?\C:\Users\ann\x. Related: ~/.claude/projects/-home-ann-projects keeps the name in the folder name. The release note promises without limits that the user name no longer reaches the ref. Not marked a blocker: some of these are ambiguous with a path that only contains /home/ann. ran: inText on each string.
- **2026-12-23 12:52 · Sascha** — bughunt: change: internal/cli/flow.go:934 (guardOutcome) - class: code that compares typed text with stored text; the store now holds ~ and the typed text the full path. sync.go:330 was adapted, this place was not. Example: outcome-what is stored as "wrote ~/p/x"; 'jaira move <id> --to todo --what "wrote /home/ann/p/x"' from a lane that does not produce the outcome is refused with outcome_not_yours, exit 3, although it is the same text. The same retry without a home path passes with exit 0 (val == have). ran: both moves with the built binary on a scratch board.
- **2026-12-23 12:52 · Sascha** — bughunt: change: core/ticket/hidehome.go:41 with internal/cli/tickets.go:1992 (keepVerdictGaps) and core/refsync/refsync.go:1644 (Pull) - class: old text that jaira itself copies into another place of the ticket. (1) review-gaps with an old home path stays, its copy review-verdict-gaps counts as new and gets ~: the two differ, 'jaira show' prints "gaps at verdict" as if a later round had rewritten the gaps, and the cockpit prompt (texts.ts:311) tells the agent the verdict is from an earlier round. (2) Pull of a ticket rejected on its ref copies the reason into a new note and does not call HideHome: the new note carries the full home path onto the ref. Pull's lines are older than the ticket; marked change because the rule they miss is new. ran: 'jaira set <id> review-verdict=approve' on a ticket with an old path in review-gaps; 'jaira pull' after a rejection whose reason names the home directory.
- **2026-12-23 12:52 · Sascha** — bughunt: pre-existing: core/refsync/refsync.go:1709 (Release) - class: a ref write that does not ask for a queued write first; Pull's refresh and Reject do ask (Pending, ErrUnsent). Example: 'jaira note' while the remote is unreachable, then 'jaira release' once it is back: exit 0, "is back on the board", the file is removed, and the note is neither on the ref nor in the working tree. It is left only in the outbox file in the state directory, with a lease that is out of date; the next 'jaira fetch' did not send it. blame: 19419ee230 (RFC7GA). ran: exactly this sequence on a scratch board, twice.
- **2026-12-23 12:52 · Sascha** — bughunt: pre-existing: core/ticket/store.go:1696 (Mutate), the same in core/refsync/refsync.go:1196 and :1218 (localPath, localIDs) - class: the id is taken from the file name although resolve takes it from the frontmatter, for a ticket file with a name of its own. Example: a ticket file renamed to foo.md; 'jaira note' exits 0, but the write goes to a new ref refs/jaira/tickets/foo, the ticket's own ref does not get the note, and 'jaira fetch' lists the ticket twice (its handle as ref-only, and foo). The lock is also taken under foo. blame: 29a6fbb83a, d66fcad478 (before the ticket). ran: mv, note, fetch, git for-each-ref on a scratch board.
- **2026-12-23 12:52 · Sascha** — hunt report: 6 findings, 4 change (1 blocker) and 2 pre-existing, all as notes on 6XM7R2 | read whole: hidehome.go, store.go, refsync.go, sync.go, both hidehome tests, and of core/ticket also frontmatter.go, checklist.go, body.go; the lane and role texts, release note and shipped.sha256 only as the diff; the other files of core/ticket and core/refsync (schema.go, trim.go, cache.go, epic.go, schedule.go and older tests) not read whole | not checked: Windows shells (cmd, PowerShell) with the replaced paths, only the replacement itself was run; the full test suite was not run; the hunter had seen the ticket's text before starting, by one 'jaira show' too many, so this was not a hunt without the ticket's story
- **2026-12-23 12:52 · Sascha** — bughunt: done at f8e797e1c - 6 findings (4 change, 1 of them a blocker, 2 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .jaira/lanes/pre-process.md .jaira/lanes/review.md core/lane/builtin/15-pre-process.md core/lane/builtin/40-review.md core/refsync/refsync.go core/release/notes/6XM7R2.md core/role/builtin/jaira-role-brainstorm/SKILL.md core/role/jaira/SKILL.md core/shipped/shipped.sha256 core/ticket/hidehome.go core/ticket/hidehome_test.go core/ticket/store.go internal/cli/hidehome_test.go internal/cli/sync.go
- **2026-12-23 12:54 · Sascha** — Runde 2: beide Punkte der critique und alle vier change-Befunde des bughunt behoben. inCommand fuehrt den Anfuehrungszustand mit; StampRejection versteckt das Home selbst; Pfadgrenzen (\n davor, file-URLs, -I, _..._, \\?\) als Tabelle im Test; guardOutcome vergleicht auch mit ~; review-verdict-gaps folgt review-gaps; Pull versteckt den kopierten Grund. Bleibt Grenze: /home/<name>-Wort und <name>@... gelten als anderes Home (DoD 2), https:// und ssh:// als fremder Pfad.
