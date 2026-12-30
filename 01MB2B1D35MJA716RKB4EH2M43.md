---
id: 01MB2B1D35MJA716RKB4EH2M43
title: Nachrichten vom eigenen zweiten Rechner gehen auf Wunsch direkt in die laufende Claude-Session
status: optimize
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
updated-at: 2026-12-30T09:55:52Z
updated-by: Berk
claimed-by: EH2M43-worker
claimed-at: 2026-12-30T09:30:24Z
outcome-what: "Neuer Befehl 'jaira steer': eine Person gibt am Terminal genau einen Schluessel frei (erst fragen, oder mit --direct ohne Rueckfrage). Was sie an diesem Rechner mit 'jaira msg' oder im Chat-Tab tippt, bekommt hier genau eine Teamlead-Session, fuehrt es aus und schickt das Ergebnis nur an diesen Schluessel zurueck. Cockpit, Teamlead-Rolle, ADR 0084 und Doku ergaenzt."
outcome-why: Berk arbeitet an zwei Rechnern unter zwei Namen und will beide von einem aus steuern. Bisher legte die Session jede Bitte nur vor.
outcome-resolves: "Alle Punkte bis auf das Sicherheits-Review und den Blick in eine echte Session sind durch Tests belegt; siehe Nachweise. Selbst geprueft: Gleichzeitigkeit (eine Sperre, einmalige Vergabe), Fehlerwege (Pruefung scheitert: nichts wird vergeben), ungewoehnliche Eingaben (Zeilentrenner, Pfade, Schraegstrich), Rechte (Schluessel, Terminal, unterschriebene Freigabe)."
executed-by: opus-5-6 low
review-summary: none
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
