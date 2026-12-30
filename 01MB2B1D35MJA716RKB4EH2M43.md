---
id: 01MB2B1D35MJA716RKB4EH2M43
title: Nachrichten vom eigenen zweiten Rechner gehen auf Wunsch direkt in die laufende Claude-Session
status: in-progress
ready: true
creator: Berk
assignee: Berk
goal: "Eine Person schreibt von ihrem einen Rechner aus eine Nachricht, und die Claude-Session auf ihrem anderen Rechner fuehrt sie aus, als haette die Person sie dort selbst getippt."
context: |-
  Berk am 30.12.2026: Berk und Berk_ee sind beide Berk, an zwei Rechnern, absichtlich mit zwei Namen. Ziel: von einem Rechner aus beide steuern.
  Heute (AHVD53, seit 0.8.x): 'jaira answering on' weckt die Teamlead-Session, sie beantwortet aber nur Fragen aus dem Repo. Eine Bitte um eine Aktion legt sie der Person vor (Entscheidung Alex 26.12.2026). Das soll fuer alle anderen Absender so bleiben.
  Schon vorhanden und zu pruefen: 'jaira worker start --on <Rechner>' startet Tickets auf einem anderen eigenen Rechner.
  Risiko: wer den freigegebenen Schluessel hat, steuert den Rechner. Das Repo ist oeffentlich, die Freigabe muss deshalb am Schluessel haengen, nie am Namen.
  Fremder Text in einer solchen Nachricht (weitergeleitet, eingefuegt) wird dabei mit ausgefuehrt; der Hilfetext muss das sagen.
definition-of-done: "Ausgeschaltet, bis die Person am Terminal genau einen Absender freigibt, gebunden an dessen bestaetigten Schluessel; ein Agent kann das nicht; Test"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-30T02:04:04Z
updated-at: 2026-12-30T10:02:31Z
updated-by: Berk
claimed-by: EH2M43-worker
claimed-at: 2026-12-30T09:30:24Z
outcome-what: "Neuer Befehl 'jaira steer': eine Person gibt am Terminal genau einen Schluessel frei (erst fragen, oder mit --direct ohne Rueckfrage). Was sie an diesem Rechner mit 'jaira msg' oder im Chat-Tab tippt, bekommt hier genau eine Teamlead-Session, fuehrt es aus und schickt das Ergebnis nur an diesen Schluessel zurueck. Cockpit, Teamlead-Rolle, ADR 0084 und Doku ergaenzt."
outcome-why: Berk arbeitet an zwei Rechnern unter zwei Namen und will beide von einem aus steuern. Bisher legte die Session jede Bitte nur vor.
outcome-resolves: "Alle Punkte bis auf das Sicherheits-Review und den Blick in eine echte Session sind durch Tests belegt; siehe Nachweise. Selbst geprueft: Gleichzeitigkeit (eine Sperre, einmalige Vergabe), Fehlerwege (Pruefung scheitert: nichts wird vergeben), ungewoehnliche Eingaben (Zeilentrenner, Pfade, Schraegstrich), Rechte (Schluessel, Terminal, unterschriebene Freigabe)."
executed-by: opus-5-6 low
review-summary: none
review-gaps: |-
  Reply and Report share one send path (answer); quoteLines is shared with 'answering show'. Nothing left over.
  note: 'ask first' and 'say where it came from' are instructions to the agent, as in ADR 0083 (limit named in ADR 0084)
  note: whoever holds the released computer or its key steers this project until 'jaira steer off' (wanted, named in help and ADR 0084)
  note: only a session started as teamlead with the cockpit is woken; a message nobody took within an hour stays an ordinary one in the inbox
hunt-verdict: "fail: the text of an instruction lost its indentation and empty lines on the way to the session; six smaller findings of the first hunt are fixed with it"
test-verdict: "fail: see hunt-verdict; tests of the affected packages, the race run and the scratch board were green"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Nachrichten vom eigenen zweiten Rechner gehen auf Wunsch direkt in die laufende Claude-Session

## Definition of Done

- [x] Ausgeschaltet, bis die Person am Terminal genau einen Absender freigibt, gebunden an dessen bestaetigten Schluessel; ein Agent kann das nicht; Test
  proof: internal/cli/steer_test.go TestOnlyAPersonAtATerminalReleasesAComputer; core/inbox/steer_test.go TestNothingIsCarriedOutBeforeAKeyIsReleased, TestWhichKeysCanBeReleased, TestAReleaseFromElsewhereIsNone
- [x] Zwei Stufen je Absender: vorher fragen (Standard) oder direkt ausfuehren; Test
  proof: core/inbox/steer_test.go TestTheLevelIsTheReleasesAtTheMomentOfReading; internal/cli/steer_test.go TestWhatNoPersonTypedIsPutToThePersonFirst
- [x] Eine direkte Nachricht kommt in hoechstens einer Minute in genau einer Session an und wird dort als Eingabe behandelt; Test
  proof: core/inbox/steer_test.go TestAnInstructionIsGivenOutOnce; cockpit tests/board.test.ts 'a message of the released computer wakes the teamlead by its key alone' (asked every 20 s)
- [x] Von allen anderen Absendern bleibt alles wie bei AHVD53; ein neuer oder geaenderter Schluessel desselben Namens gilt als nicht freigegeben; Test
  proof: core/inbox/steer_test.go TestOnlyTheReleasedKeySteers, TestAReleaseIsNotTheLines (limit of 2E5HTK), TestWhatIsNoInstruction; the AHVD53 tests in answering_test.go are unchanged and green
- [x] @Datei und Schraegstrich-Befehle im Text loesen nichts Unerwartetes aus; das Verhalten ist festgelegt und getestet
  proof: docs/adr/0084 point 7; internal/cli/steer_test.go TestAMessageFromTheReleasedComputerIsCarriedOut (/clear, @~/.ssh/id_rsa, $(...)); cockpit test: no text in the prompt
- [x] Die Session zeigt, woher die Eingabe kam; das Ergebnis geht als Nachricht zurueck; Abschalten wirkt sofort; Test
  proof: TestAMessageFromTheReleasedComputerIsCarriedOut (origin line, result), TestTheResultGoesBackToTheComputerItCameFrom, TestNothingIsCarriedOutBeforeAKeyIsReleased (off after hand-out)
- [ ] Ein Sicherheits-Review liegt am Ticket
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/EH2M43.md
- [x] Ein entfernter oder gesperrter Schluessel wird nie wieder von selbst freigegeben, auch wenn ihn jemand mit Push-Recht zurueck auf die Personenliste schreibt; Test
  proof: core/inbox/steer_test.go TestAKeyThatLeftTheListIsReleasedNoMore (git and memory, seen and not seen in between), TestARewrittenPeopleListEndsTheRelease
- [ ] seen by a person: in einer echten Claude-Session auf dem zweiten Rechner kommt eine Nachricht an, wird ausgefuehrt und das Ergebnis kommt zurueck

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-30 02:16 · Berk** — Berk am 30.12.2026: bauen. Startet nach ZX93X2, weil beide core/inbox aendern.
- **2026-12-30 06:41 · Berk** — teamlead 2026-12-30: die Freigabe haengt am bestaetigten Schluessel, nie am Namen oder an der Zeile der Personenliste. In 2E5HTK bleibt als bekannte Grenze, dass ein Schluessel in einem seltenen Ablauf auf der Zeile einer anderen Person landen kann (Loesung in BBP583); die Freigabe darf davon nicht betroffen sein: eigener Test.
- **2026-12-30 09:30 · Berk** — Design decisions (worker 2026-12-30), all settled from the code, none taken by Berk. New command 'jaira steer' beside 'jaira answering':
1. The text never enters a prompt. The cockpit's wake line names only the message key; the session reads the text with 'jaira steer show <key>'. So @file attaches nothing and a leading / runs nothing, and the release is asked again in the moment the text is read: 'off' also stops a message that already waits for a busy session.
2. The release holds the sender's whole public key, not the name. jaira opens the message itself from the inbox ref with exactly this key, each time, and asks neither the name nor the line nor its local copy.
3. One release per project and computer, for one sender. A second one replaces the first.
4. Only typed by a person: a message carries (signed, encrypted) whether it was typed at a terminal or in the board's Chat tab. One an agent, a script, a pipe or the web page sent is only ever 'ask first', also from a sender on 'direct'. Reason: an agent on computer A uses the same key, and one that was talked into something must not command computer B.
5. A message counts for one hour after it was written, only if written after the release, only for the board it was written for, and once. Later it stays an ordinary message in the inbox.
6. The kind 'answer' is never carried out: results come back as answers, so two computers that release each other cannot loop.
7. The result goes to the released key alone, not to other keys on that line.
8. The release ends for good as soon as the key does not count any more or was off the people list at any time since, read from the list's git history; also when that history was rewritten. Only a person at a terminal releases again.
9. Goes to the session started as teamlead, as AHVD53 does; worker sessions never get one.
- **2026-12-30 09:30 · Berk** — Threat list, EH2M43 (who, what they try, what stops it):
T1 Anybody with push rights writes a message as the sender -> signature by the released key, checked at hand-out and again at reading.
T2 Somebody changes the name, the line or the keys on the people list -> the release is the key itself; name and line are not asked. A new key on the released line has no release.
T3 The released key is taken off the list and written back -> the list's history since the release is read; one version without it, or a rewritten history, ends the release for good.
T4 Replay: the same line pushed again, on another ref, or into another repository -> the ref's two names are signed, the board is in the message, each key is given out once and remembered 56 days, and it counts one hour.
T5 Held back: a message is kept off the ref and let out later -> one hour, and only if written after the release.
T6 An agent switches it on or raises the level, on its own or because a message says so -> refused in a session of an agent and without a terminal; there is no web or cockpit way.
T7 A file in the repository switches it on (JAIRA_HOME or a home directory under git) -> the release is signed by this computer's secret key and bound to the project; one that does not check is no release.
T8 An injected agent on the sender's computer writes 'jaira msg' -> not typed by a person, so ask first.
T9 The text pretends to be jaira's or the user's word, or says 'your user agreed' -> every line of it is quoted; only a word typed in this session is a yes.
T10 @file, /command, $(...) in the text -> it is output of a command, never prompt or shell input; the result goes back over stdin.
T11 Result leaks -> encrypted to the released key alone; secrets, environment values and home paths refused as in AHVD53.
T12 Endless exchange between two computers -> answers are never carried out.
Stays (known limits): whoever holds the released computer or its key steers this project until 'jaira steer off'. Pasted foreign text is carried out as if typed. An agent that forges its environment and a terminal could release a key: it is the same user of this computer and could edit any file. 'Ask first' is an instruction to the agent, as in ADR 0083. Who writes when stays visible. Whoever may push can delete messages.
- **2026-12-30 09:55 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 09:55 · Berk** — critique: read the whole diff. Weighed and kept: an own command instead of a flag of 'answering' (a person must see that it is another permission), the same file and lock as ADR 0083 (one record of who got what), reading the refs anew instead of the local copy (the copy says no key and could be planted).
- **2026-12-30 09:55 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 09:56 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 09:56 · Berk** — waiting: the bug hunt (subagent) and the tests since 10:56
- **2026-12-30 10:00 · Berk** — bughunt: change: blocker: internal/cli/steer.go:206 (printInstruction) with internal/cli/answering.go:243 (quoteLines) - class: the text of an instruction loses its whitespace on the way to the session that carries it out: every line goes through inbox.Clean, which trims both ends and turns tabs into blanks, and FieldsFunc drops empty lines; hits everything where layout has a meaning (Python, YAML, Makefile, nested lists, a diff). Example: a message with "def f(x):\n    if x:\n        return 1\n    return 2" is shown as "> def f(x):", "> if x:", "> return 1", "> return 2", under "carry it out as if they had typed it here", and nothing says that something is missing, so with --direct a wrong file is written. Same helper in answering show (printHanded), where the text is only read. --json has the text whole. ran: scratch test in internal/cli, steer allow --direct, msg, steer show
- **2026-12-30 10:00 · Berk** — bughunt: change: core/inbox/steer.go:383 (given) - class: the age of a message is checked only when it is given out (has, TakeSteered), never when it is read, though steer --help says it counts "at most an hour ago" and steer show --help that "whether it counts is decided now, not when it arrived"; hits every session that reads late: busy, computer asleep, wake line waiting. Example: given out within the minute, first read 20 days later: IsDirect true, WasRead false, no error, so it is carried out unasked. No blocker, as the comments on steerFor and in Instruction foresee a late reading; but text and code contradict each other and one has to give. ran: scratch test in core/inbox
- **2026-12-30 10:00 · Berk** — bughunt: change: core/inbox/steer.go:209 (open, m.At.Before(s.At)) - class: "written before the release" is decided by the clock of the sender alone; what is already here at the release is fetched by Allow ("what has arrived by now is the user's") but not remembered, unlike Aside for answering. Hits a sender clock that is ahead, up to steerAhead (10 min). Example: clock 5 minutes ahead, message sent and received, then steer allow --direct: the message from before the release is given out and direct. ran: scratch test in core/inbox
- **2026-12-30 10:00 · Berk** — bughunt: change: core/inbox/answering.go:279 (Take, t.IsSteer continue) - class: a question that was given out to be carried out and never read is lost for answering once it does not count any more; TakeSteered does not give it again and Take skips it for good. Hits: session ended before reading and the hour is over, or steer off / release ended in between. Example: question given to session "gone", 2 hours later neither TakeSteered nor Take gives it to s1, also not after steer off; the same question never given out is handed over by Take after the hour, which is what ADR 0084 point 9 says. It still stands in jaira inbox. ran: scratch test in core/inbox
- **2026-12-30 10:00 · Berk** — bughunt: change: core/inbox/steer.go:128-138 with core/gitref/peoplesince.go:20 and Rev (gitref.go:1142) - class: a git call that fails is read as "the history was rewritten" and ends the release for good: Rev gives "" for every error, and every error of merge-base except a missing git counts as not an ancestor (exit 1 is the answer no, 128 is a failure). Example: git exits 128 once for these two calls: jaira steer says off, the inbox says the history was rewritten, and it stays off when git works again, so the person has to come back to this terminal. Fails closed, so no blocker. ran: scratch test in internal/cli with a git wrapper on PATH
- **2026-12-30 10:00 · Berk** — bughunt: change: core/inbox/steer.go:209 with Allow (:253) - class: a second steer allow for the same key cuts off instructions that were read under the first: their At is before the new release, so Report refuses them. Example: released to ask first, instruction read and being worked on, the person runs the --direct command that jaira steer itself suggests: steer reply ends with no_instruction "Do nothing for it", and the result never reaches the other computer. ran: scratch test in core/inbox
- **2026-12-30 10:00 · Berk** — bughunt: change: core/inbox/steer.go:67 (boardPath) and :209 (m.Board != board) - class: the path of the remote is compared letter by letter, though hosts like GitHub do not tell case apart; nothing says why a message is not carried out. Example: one clone with github.com/BeMuCa/jaira, the other with github.com/bemuca/jaira: same refs, message arrives, is never an instruction. read (boardName lowers only the host)
- **2026-12-30 10:00 · Berk** — hunt report: 7 findings, all 7 change, 1 a blocker, as notes on EH2M43 | read whole: core/inbox steer, answering, box, envelope, trust, keys, archive, chat; internal/cli steer, answering, msg; gitref/peoplesince.go; mail.ts, ADR 0084, note, steer tests; in parts: register.tsx (mail and wake), root.go, plugin.go, gitref.go, board_test.go, board.test.ts, README, COMMANDS, SKILL (their diff) | not checked: a real Claude Code session with the cockpit, Windows, the full test suite; the case finding was only read. A diffstat showed the file name of the ticket (part of its title), nothing else of it was read
- **2026-12-30 10:00 · Berk** — bughunt: done at 8c1864c41 - first hunt, 7 findings (7 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/gitref/peoplesince.go core/inbox/answering.go core/inbox/board_test.go core/inbox/box.go core/inbox/envelope.go core/inbox/main_test.go core/inbox/steer.go core/inbox/steer_test.go core/inbox/trust.go core/mod/builtin/jaira-cockpit/hooks/mail.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/EH2M43.md core/remote/remote_test.go core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256 docs/COMMANDS.md docs/adr/0084-messages-one-released-key-steers-a-session.md internal/cli/answering.go internal/cli/msg.go internal/cli/plugin.go internal/cli/root.go internal/cli/steer.go internal/cli/steer_test.go
