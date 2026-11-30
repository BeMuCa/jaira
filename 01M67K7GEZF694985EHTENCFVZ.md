---
id: 01M67K7GEZF694985EHTENCFVZ
title: "Neue Lane-Arten: eine Lane, die nur einen Skill startet, und Automations-Lanes (Artefakte, E-Mail, API-Aufrufe, Telegram senden/empfangen, Video-Upload)"
status: review
ready: true
creator: berkc
assignee: berkc
goal: "A lane can name a skill and a repository script for the agent working it, and can refuse to let a ticket leave until the ticket carries a receipt for this round, so a side effect such as a message or an upload happens at most once per round."
context: |-
  Wunsch von berkc am 31.10.2026 (Punkt 25): 'einen neuen Board/Lane-Typ, wo man nur einen Skill reinhaengt und der dann gestartet wird, wenn das Ticket da landet. z.B. Ponytail-Skill soll etwas zum Code optimieren sein. Eine Lane, die nur Ponytail + vllt einen Mini-Prompt hat.' Weitere Ideen: Artefakt-Lanes (Bilder, HTML als Output), Lanes, die E-Mails versenden, bestimmte APIs aufrufen, eine Telegram-Nachricht an ihn senden oder eine von ihm erwarten, Videos per API hochladen. 'Ich denk in Richtung N8N-Automation.'
  Heute: eine Lane ist Prompt + Tier + Ein-/Ausgabevertrag; Artefakte fehlen (eigenes altes Ticket zu .jaira/artifacts/). Eine Lane, die auf eine Nachricht wartet, waere eine menschliche Lane mit externem Kanal.
  Brainstorm durch ein starkes Modell gewuenscht.
definition-of-done: "Brainstorm: Lane-Arten mit Format, Sicherheit (Secrets, Seiteneffekte), was im Binary bleibt und was ein Skill ist"
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-10-30T23:44:56Z
updated-at: 2026-11-30T20:06:56Z
updated-by: Berk
claimed-by: encfvz-worker
claimed-at: 2026-11-30T19:50:35Z
outcome-what: "Lanes may name a skill (skill:), a repository script (script:) and require a receipt (receipt: required). show --for-lane carries skill, skill_path, script, idempotency_key, receipt_required, receipt, script_done and a run line; new 'jaira receipt <id> <result>' writes the round's receipt; 'lanes show' and the generated lane note name them. README subsection and release note ENCFVZ.md added."
outcome-why: "A lane must hand an agent a skill and a script and refuse to let a ticket leave until its side effect is recorded, so a message or upload happens at most once per round. jaira itself runs nothing."
outcome-resolves: |-
  DoD 2: core/lane/lane.go parse, lane_test.go TestSkillLaneNeedsNoPromptBody. DoD 3: lane.go script checks, TestScriptIsParsed, TestScriptRefusesAPathOutsideTheRepository, TestScriptNeedsAnAgenticLane. DoD 4: gate.go receipt block, receipt_test.go four tests. DoD 5: flow.go laneRunFor, receiptlane_test.go ForLane tests. DoD 6: resume.go newReceiptCmd, TestReceiptEndsTheRunForThisRound, TestReceiptRefusedWhereTheLaneDoesNotRequireOne. DoD 7: announce.go marks, tickets.go lanes show, TestLanesShowNamesTheSkillScriptAndReceipt. DoD 8: README. DoD 9: core/release/notes/ENCFVZ.md. Green: go test core/lane gate role board shipped and internal/cli (with the three skips), go vet on them, gofmt clean.
  Round 4 (signoff give-back 30.11.): receipt race - writeReceipt rechecks lane+round under the lock, TestReceiptRefusedWhenTheTicketMovedBeforeTheWrite; blocked detour - parked-from + gate check, TestParkingDoesNotWalkAroundTheReceipt, TestBlockedIsNoWayAroundTheReceipt; unquoted script - shellQuote, TestForLaneRunLineQuotesTheScriptPath. Each test fails with its fix removed (checked). Four categories: concurrency (receipt under one lock; parked-from written inside the move's Mutate from the fresh status), error paths (refusals exit 3 with codes receipt_moved/needs_receipt, nothing written), input (path with space, quote, dollar; parked-from naming an unknown lane or missing on old tickets = no check), permissions (nothing new trusted from outside).
review-summary: "Full review of the six commits 0337461..2a2791bfa (round 4, after the signoff give-back). A lane file may now name skill: <name> (an agentic lane then needs no prompt body), script: <path> (must be a local path inside the repository, only on an agentic lane) and receipt: required. jaira runs nothing itself: show --for-lane hands the agent the skill's SKILL.md path, the script, a key <ticket-id>-<lane>-r<round> and a ready run line with JAIRA_IDEMPOTENCY_KEY (script path shell-quoted); once this round's receipt exists the run line is empty and script_done is true. The new 'jaira receipt <id> <result>' writes receipt-<lane> under the ticket lock and refuses (exit 3) when the lane needs no receipt, when this round already has one, or when the ticket changed lane or round since it was read (receipt_moved). The move gate refuses a forward move out of a receipt lane without this round's receipt; a move into blocked now writes parked-from, and the move out of blocked past that lane is judged against its receipt, which closes the blocked detour. lanes show, the generated lane note, the roles, README and the release note describe all of it. All three give-back findings (receipt race, blocked detour, unquoted script path) are fixed."
round: 4
review-gaps: |-
  note: edge: core/move/move.go:130 - parked-from is written on entry into blocked but never cleared on the way out, so a later park that does not write it (an older build, or --force from a lane this board does not know) leaves a stale lane and core/gate/gate.go:463 judges the exit against it; fix: clear parked-from when the ticket leaves the parking lane, so a missing field means unknown (found by the bughunt 30.11., needs an old build or --force, the refusal can be overridden)
  note: edge: internal/cli/tickets.go newSetCmd refuses only id and status, so 'jaira set <id> receipt-<lane>=...' or 'parked-from=' writes past both new checks; the gate guards against mistakes, not a deliberate write; refusing them in set needs a rule for which fields are jaira-owned
  note: limit: jaira never runs the script; a session that dies between the send and the receipt runs the script again with the same key, and only a provider that honours JAIRA_IDEMPOTENCY_KEY refuses the repeat (README says so)
  note: elsewhere: the output-produces check is still bypassed through blocked (pre-existing, filed as JRQQH4)
  note: elsewhere: the worktree holds uncommitted board regeneration (.jaira/lanes/*.md max-rounds and hunt-verdict, CLAUDE.md, AGENTS.md jaira:version 0.6.1) that has nothing to do with ENCFVZ; it must not ride along in this ticket's commits
test-verdict: "pass: build + vet green; go test -race -p 2 ./core/gate ./core/move ./core/lane ./internal/cli RC=0 (full suite left for before the PR, house rule); DoD 4/5/6/9 proofs opened and their tests run green; scratch board with script 'scripts/my send.sh': run line './scripts/my send.sh' quoted and bash ran it rc=0; send -> blocked -> human refused rc=3, back to send rc=0, after the receipt the same detour lands; two writers: 80 runs of 'jaira receipt' racing 'move --to in-progress' gave 71 receipts keyed r1 before the send-back, 9 refused, 0 receipts keyed to the new round"
review-verdict: "accept: all ten DoD items hold in the diff (H6CD33 max-rounds already filed via PR #159, M5ABXE wait-for, artifacts on FCMP17); the three give-back findings are fixed and confirmed by hand; gofmt and go vet clean; go test -race -p 2 core/gate core/move core/lane core/board core/role core/shipped and the internal/cli receipt/for-lane/lanes-show/blocked tests pass. No blocker; two edges and a limit left for the person"
review-round: 4
review-check: |-
  1. cd into a scratch git repo, run: jaira init
  2. mkdir scripts; printf '#!/bin/sh\necho sent $JAIRA_IDEMPOTENCY_KEY\n' > scripts/send.sh; chmod +x scripts/send.sh
  3. create .jaira/lanes/send.md with frontmatter id: send, name: Send, agentic: true, model-tier: cheap, script: scripts/send.sh, receipt: required, and body 'Send once.'
  4. add a line 'send' right after 'in-progress' in .jaira/lanes/order
  5. jaira lanes show send -> shows Script: and Receipt: required lines
  6. jaira create x --goal g --context c --dod d --assignee me; then jaira move <id> --to send --force
  7. jaira show <id> --for-lane send -> a '## Skill / script' block with a run line containing JAIRA_IDEMPOTENCY_KEY=<ULID>-send-r1
  8. jaira move <id> --to review -> refused: lane "send" needs a receipt for round 1
  9. jaira receipt <id> msg-1 -> 'Receipt for <id> in send: ...-send-r1 msg-1'; run it again -> refused, exit 3
  10. jaira show <id> --for-lane send -> says the script already ran, do not run it again
  11. jaira move <id> --to review -> succeeds
  12. jaira move <id> --to send, then jaira show <id> --for-lane send -> key now ends -r2 and the run line is back
back-from: signoff
back-by: person
back-count: 1
hunt-verdict: "pass: bughunt done at 2a2791bfa, 1 change (stale parked-from, not a blocker, note for review/person), 1 pre-existing filed as JRQQH4"
review-verdict-gaps: |-
  note: edge: core/move/move.go:130 - parked-from is written on entry into blocked but never cleared on the way out, so a later park that does not write it (an older build, or --force from a lane this board does not know) leaves a stale lane and core/gate/gate.go:463 judges the exit against it; fix: clear parked-from when the ticket leaves the parking lane, so a missing field means unknown (found by the bughunt 30.11., needs an old build or --force, the refusal can be overridden)
  note: edge: internal/cli/tickets.go newSetCmd refuses only id and status, so 'jaira set <id> receipt-<lane>=...' or 'parked-from=' writes past both new checks; the gate guards against mistakes, not a deliberate write; refusing them in set needs a rule for which fields are jaira-owned
  note: limit: jaira never runs the script; a session that dies between the send and the receipt runs the script again with the same key, and only a provider that honours JAIRA_IDEMPOTENCY_KEY refuses the repeat (README says so)
  note: elsewhere: the output-produces check is still bypassed through blocked (pre-existing, filed as JRQQH4)
  note: elsewhere: the worktree holds uncommitted board regeneration (.jaira/lanes/*.md max-rounds and hunt-verdict, CLAUDE.md, AGENTS.md jaira:version 0.6.1) that has nothing to do with ENCFVZ; it must not ride along in this ticket's commits
---

# Neue Lane-Arten: eine Lane, die nur einen Skill startet, und Automations-Lanes (Artefakte, E-Mail, API-Aufrufe, Telegram senden/empfangen, Video-Upload)

## Definition of Done

- [x] Brainstorm: Lane-Arten mit Format, Sicherheit (Secrets, Seiteneffekte), was im Binary bleibt und was ein Skill ist
  proof: Progress note 2026-10-30 23:49 (brainstorm), decisions in notes 2026-11-03 17:18 and 2026-11-04 00:36
- [x] A lane file may declare 'skill: <name>'; an agentic lane with a skill needs no prompt body (the body is then the extra instruction beside the skill). Parser test covers it.
  proof: core/lane/lane.go parse() Skill; core/lane/lane_test.go TestSkillLaneNeedsNoPromptBody, TestAgenticLaneNeedsPromptOrSkill, TestSkillRefusesAPath
- [x] A lane file may declare 'script: <path>' relative to the repository root; the loader refuses an absolute path, a path leaving the repository, and a script on a lane that is not agentic. Parser test covers it.
  proof: core/lane/lane.go parse() Script checks; lane_test.go TestScriptIsParsed, TestScriptRefusesAPathOutsideTheRepository, TestScriptNeedsAnAgenticLane
- [x] 'receipt: required' on a lane: a forward move out of it is refused (code needs_receipt, field receipt-<lane>) unless the ticket field receipt-<lane> is '<key> <result>' with key = <ticket-id>-<lane>-r<round>; a receipt from an earlier round does not count; any other receipt: value fails the load. Gate test covers it.
  proof: core/gate/gate.go CheckAdvance receipt block + parked-from check, HasReceipt, parkedFrom; core/move/move.go parksFrom; core/gate/receipt_test.go TestReceiptRequiredRefusesWithoutAReceipt, TestReceiptForThisRoundPasses, TestEarlierRoundReceiptIsRefused, TestSendBackNeedsNoReceipt, TestParkingDoesNotWalkAroundTheReceipt; internal/cli/receiptlane_test.go TestBlockedIsNoWayAroundTheReceipt
- [x] 'jaira show <id> --for-lane <lane> --json' carries skill, skill_path (found in the skills directories jaira roles installs into, else listed under missing), script, idempotency_key, receipt_required, receipt and a run line passing JAIRA_IDEMPOTENCY_KEY to the script; when the current key already has a receipt the run line is empty and script_done is true, so the script is not run again. The text output says the same. CLI test covers it.
  proof: internal/cli/flow.go laneRunFor (run line via shellQuote) + showForLane payload keys; internal/cli/receiptlane_test.go TestForLaneNamesTheSkillScriptAndKey, TestForLaneOfAPlainLaneHasNoSkillKeys, TestForLaneReportsAMissingSkillAndScript, TestForLaneRunLineQuotesTheScriptPath
- [x] 'jaira receipt <id> <result>' writes receipt-<lane> = '<key> <result>' for the ticket's current lane; it refuses with exit 3 when the lane does not require a receipt and when the current key already has one. CLI test covers it.
  proof: internal/cli/resume.go newReceiptCmd + writeReceipt (lane/round rechecked under the lock); receiptlane_test.go TestReceiptEndsTheRunForThisRound, TestReceiptRefusedWhereTheLaneDoesNotRequireOne, TestReceiptRefusedWhenTheTicketMovedBeforeTheWrite
- [x] 'jaira lanes show <id>' and the generated lanes block in CLAUDE.md/AGENTS.md name a lane's skill, script and receipt requirement.
  proof: core/board/announce.go laneSection marks; internal/cli/tickets.go newLanesShowCmd Skill/Script/Receipt; tests core/board/lanesection_test.go TestLaneSectionNamesSkillScriptAndReceiptOnlyWhereDeclared, internal/cli/receiptlane_test.go TestLanesShowNamesTheSkillScriptAndReceipt. CLAUDE.md/AGENTS.md lanes block is regenerated by jaira update, not hand-edited
- [x] README 'Lanes are pipeline stages' documents skill, script and receipt: required in the lane file format, including that jaira never runs the script itself.
  proof: README.md '### A lane that runs a skill or a script' (under 'Lanes are pipeline stages')
- [x] Release note core/release/notes/ENCFVZ.md, one line per client-facing change.
  proof: core/release/notes/ENCFVZ.md, six lines: skill, script, receipt: required, jaira receipt (incl. receipt_moved), --for-lane and lanes show, parked-from and the blocked detour
- [x] Follow-up tickets created with 'jaira create' (follows ENCFVZ, full context): max-rounds per lane, wait-for: reply lanes, lane artifacts (output-artifacts/input-artifacts).
  proof: follow-ups H6CD33 (max-rounds), M5ABXE (wait-for: reply); artifacts already ticket FCMP17, noted there instead of a duplicate

## Options

- [x] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/lane/lane.go: add Lane fields Skill, Script string and ReceiptRequired bool; parse 'skill', 'script', 'receipt' in parse(); agentic needs prompt body OR skill; script must be relative, filepath.Clean must not start with '..', lane must be agentic; receipt: only 'required' (case-insensitive) or absent, anything else an error; add the three to lanesEquivalent. Tests in core/lane/lane_test.go.
- [x] core/gate/gate.go: add CodeNeedsReceipt = "needs_receipt", exported ReceiptField(laneID) = "receipt-"+laneID and ReceiptKey(t, laneID) = t.ID+"-"+laneID+"-r"+CurrentRound(t), and HasReceipt(t, laneID) (raw field's first space-separated word == key). In CheckAdvance, beside the OutputOwed block (to > from, !parking, lane not skipped): cur.ReceiptRequired && !HasReceipt -> violation naming 'jaira receipt <handle> <result>'. Tests in core/gate (new receipt_test.go): no receipt refused, current-key receipt passes, round-1 receipt refused in round 2, send-back not refused.
- [x] core/role: add FindSkill(root, name string) string returning the first <dir>/<name>/SKILL.md that exists, over every agent's ProjectTarget(root) + also-dirs, then GlobalTarget + also-dirs (target.go). Test with t.TempDir and HOME set to a temp dir.
- [x] internal/cli/flow.go showForLane: JSON keys only when the lane declares them: skill, skill_path (missing entry 'skill <name> (no SKILL.md found in ...)' when FindSkill returns empty); script, idempotency_key, receipt_required, receipt (current field value), script_done (HasReceipt), run = 'JAIRA_IDEMPOTENCY_KEY=<key> JAIRA_TICKET=<id> JAIRA_LANE=<lane> ./<script>' or empty when script_done; missing entry when the script file does not exist under s.Root. Text output: a '## Skill / script' section with the same facts and, when script_done, 'already ran for this key: do not run it again'. Tests in internal/cli.
- [x] internal/cli: new 'jaira receipt <id> <result...>' command (copy the shape of newNoteCmd in resume.go, register in root.go AddCommand): loads env, refuses ExitValidation when the ticket's lane lacks receipt: required or HasReceipt already true; else SetScalar(ReceiptField, key+" "+result) via s.Mutate. Prints 'Receipt for <handle> in <lane>: <key> <result>'. --json emits ticketJSON. Tests: write, double write refused, lane without receipt refused. Add it to docs/COMMANDS.md if that file lists every command.
- [x] jaira lanes show (internal/cli/tickets.go ~1440): JSON keys skill, script, receipt_required; text lines Skill:/Script:/Receipt:. core/board/announce.go LaneFact gets Skill, Script, Receipt; per-lane marks 'runs skill <name>', 'runs script <path> (JAIRA_IDEMPOTENCY_KEY from --for-lane)', 'leaving needs a receipt: jaira receipt <id> <result>'; core/lane/facts.go fills them. Test that the marks appear only for lanes that declare them.
- [x] README.md 'Lanes are pipeline stages': a short subsection with an example lane file using skill, script and receipt: required, the key format, that jaira never runs the script (the agent does, from --for-lane's run line), and that the script must hold no secrets.
- [x] core/release/notes/ENCFVZ.md: one line each for skill:, script:, receipt: required + 'jaira receipt'.
- [x] Run go vet and go test for ./core/lane ./core/gate ./core/role ./core/board ./internal/cli (with the -skip of the three hanging tests) and ./core/shipped; fix what fails.

## Progress
- **2026-10-30 23:49 · berkc** — Brainstorm (starkes Modell, 31.10.2026). Gelesen: .jaira/lanes/*.md, core/lane/lane.go (parse), core/lane/template.go, core/lane/share.go, core/hook/hook.go, core/settings/settings.go, jaira-worker SKILL.md, --for-lane JSON, FCMP17 (Artefakte), ATDG74 (Schwarm).

Ausgangslage heute:
- Eine Lane ist Frontmatter + Prompt-Body. lane.go verlangt fuer agentic: true einen Prompt-Body und ein model-tier.
- input-requires / output-produces meinen Ticket-Felder; das Gate verweigert den Move, solange ein Output fehlt.
- jaira fuehrt nichts aus: ein Agent liest --for-lane und arbeitet. Einzige Ausnahme: der Hook (core/hook) - ein Skript aus ~/.jaira/settings.json, pro Person, 5 s Timeout, bei move/claim. Das ist das Vorbild fuer alles unten.
- Geteilte Lanes (.jaira/shared/) sind absichtlich inert, weil committeter Prompt fremder Text ist (T-5-02). Dieselbe Regel muss fuer alles gelten, was etwas ausfuehrt.

(1) Skill-Lane
- Neues Feld: skill: ponytail. Der Prompt-Body wird optional und ist dann der Mini-Prompt, der zusaetzlich gilt.
- lane.go: agentic verlangt Prompt-Body ODER skill. model-tier bleibt Pflicht.
- jaira loest den Namen auf (.claude/skills/<name>/SKILL.md, dann ~/.claude/skills/<name>/SKILL.md) und gibt im --for-lane JSON skill und skill_path aus. So kann auch ein Agent ohne Skill-Tool die Datei lesen - die CLI bleibt fuer jeden bash-faehigen Agenten nutzbar.
- Nicht gefunden: jaira lanes / validate warnt; --for-lane setzt missing: [skill ponytail]; die Lane wird nicht still uebersprungen.
- Worker/Dispatcher/role-lane: ein Schritt mehr in "Read the lane's brief": steht skill im Payload, den Skill mit Ticket-ID + Mini-Prompt + bounded input starten, dann wie immer output-produces setzen und moven.
- Ausgabevertrag: unveraendert output-produces. Ein Skill kennt jaira-Felder nicht - der Mini-Prompt sagt, wohin das Ergebnis gehoert (z.B. "schreib die Befunde nach review-gaps"). Ohne output-produces faellt der Default auf note: mindestens eine jaira note der Lane, sonst Move verweigert.
- Kombinierbar mit rejects-to: ponytail findet etwas -> zurueck nach in-progress, wie optimize heute.

(2) Automations-Lanes
Was in jaira gehoert und was nicht:
- Ins Binary: nur das Benennen, das Ausloesen, die Quittung. Kein HTTP-Client, kein SMTP, kein Telegram-SDK, kein Secret-Speicher, kein Scheduler.
- Alles, was nach aussen spricht, ist ein Skript oder ein Skill der Person.
Format: die Lane nennt eine Absicht, nicht ein Programm: action: telegram-ask. Welches Skript dahinter steht, steht pro Person in ~/.jaira/settings.json unter actions: {"telegram-ask": "~/bin/tg-ask.sh"} - genau wie der Hook heute. Grund: ein committetes Skript, das jaira beim Move ausfuehrt, ist Code-Ausfuehrung per Pull Request auf dem Rechner jedes Teammitglieds. Die Repo-Datei sagt "hier wird eine Telegram-Frage gestellt", der Rechner der Person entscheidet, ob und womit.
Fehlt die Zuordnung bei einer Person: die Lane ist fuer sie nicht ausfuehrbar; next --per-lane zeigt sie als "nicht eingerichtet", das Ticket wartet (nicht still durchreichen - eine E-Mail, die nie rausging, darf nicht wie gesendet aussehen).
Ausfuehren: kein Daemon, also loest ein Agent oder eine Person aus: jaira run <id>. jaira ruft das Skript mit Umgebungsvariablen wie beim Hook (JAIRA_TICKET, JAIRA_LANE, ...) plus nur den Feldern aus input-requires (JAIRA_FIELD_GOAL usw.) und den Artefakt-Pfaden. Nur was die Lane deklariert, verlaesst den Rechner.
Secrets:
- Nie im Repo, nie in der Lane-Datei, nie im Ticket, nie in einer Note. jaira kennt keinen Token und reicht keinen weiter.
- Das Skript liest seine eigenen Secrets (Umgebung, ~/.config, pass, OS-Keychain). jaira kann das nicht pruefen, nur dokumentieren.
- jaira run gibt stdout des Skripts nicht ungefiltert ins Ticket: nur eine Zeile JAIRA_RESULT=... bzw. eine Datei als Artefakt. Sonst landet ein versehentlich geloggter Token im Ticket und damit in git.
Seiteneffekte und Idempotenz:
- Quittung auf dem Ticket: action-<lane>: pending <key> vor dem Aufruf, action-<lane>: done <key> <ergebnis> danach. key = ticket-id + lane + Durchlauf-Nummer (wie oft das Ticket die Lane betreten hat).
- jaira run verweigert (Exit 3), wenn fuer denselben key schon done steht; --again nur mit Absicht.
- pending ohne done (Absturz zwischen Senden und Quittung): jaira weiss nicht, ob gesendet wurde -> keine automatische Wiederholung, sondern Frage an die Person. Ehrlich: genau-einmal ist ohne Server unmoeglich; jaira garantiert hoechstens-einmal pro key, das Skript bekommt JAIRA_IDEMPOTENCY_KEY und kann ihn beim Anbieter mitschicken (Message-ID bei E-Mail, Idempotency-Key bei APIs).
- Ein Ruecksprung (critique -> in-progress -> wieder hier) ist ein neuer Durchlauf und darf wieder senden - das ist gewollt, z.B. eine neue Demo.
- Die Quittung ist ein Ticket-Feld, wird also mit git geteilt: ein Teammitglied sieht, dass schon gesendet wurde, und sendet nicht doppelt.
Warte-Lane (Telegram-Antwort) gegen heutige human-Lane:
- Heute: human verlangt --question und requires-human-exit; die Person liest im Board und moved selbst.
- Vorschlag: keine neue Lane-Art, sondern eine human-Lane mit action: telegram-ask. Beim Betreten (oder per jaira run) schickt das Skript die offene Frage.
- Rueckweg: jaira pollt nicht. Ein Listener der Person (Telegram-Bot, cron, systemd) ruft auf ihrem Rechner jaira note <id> "<antwort>" und jaira move <id> --to <rejects-to> auf. Damit handelt die Person selbst (ihr Rechner, ihre Identitaet) und requires-human-exit bleibt wahr.
- Pflicht im Beispielskript: nur Nachrichten aus der eigenen chat-id annehmen, sonst kann jeder, der den Bot findet, Tickets bewegen.
- Unterschied zur heutigen human-Lane also nur: wie die Frage hinausgeht und von wo die Antwort kommt. Der Gate-Vertrag bleibt gleich.

(3) Artefakte (baut auf FCMP17 auf)
- Ablage: .jaira/artifacts/<handle>/<ticket-kurz>/<lane>-<name>.<ext> fuer geteilte, .jaira/artifacts/local/... gitignoriert fuer grosse oder private.
- Die Lane deklariert output-artifacts: [demo.html]; das Gate prueft beim Move, dass die Datei existiert.
- Die Folge-Lane deklariert input-artifacts: [demo.html]; --for-lane gibt Pfade, nie Inhalte (bounded input bleibt bounded).
- Groessengrenze fuer geteilte Artefakte (Vorschlag 1 MB, Text/HTML/PNG/SVG). Videos und alles Grosse nur local/ oder extern; dann steht auf dem Ticket nur ein Link-Feld (artifact-url-<name>).
- Geteiltes Artefakt = fremder Text, der als Eingabe in ein Modell laeuft; dieselbe Warnung wie bei shared/ Lanes.
- Eine action-Lane bekommt Artefakt-Pfade als JAIRA_ARTIFACT_<NAME>; so laedt ein Upload-Skript das Video hoch, ohne dass jaira je davon weiss.

(4) Weitere Lane-Ideen, nach Nutzen sortiert
1. Skill-Lanes fuer vorhandene Skills: ponytail/simplify nach in-progress, security-review mit requires-option. Hoechster Nutzen, fast keine Kosten.
2. Research-Lane vor pre-process mit skill: jaira-role-research (requires-option: research) - die Rolle gibt es schon.
3. Telegram/ntfy-Frage aus der human-Lane (action + Listener) - die Person kann unterwegs entscheiden; heute schlaeft ein Ticket, bis jemand ins Board schaut.
4. Demo-Artefakt-Lane vor signoff: Screenshot oder HTML-Seite, die zeigt, was gebaut wurde; signoff liest sie statt des Diffs. Passt zu jaira-role-acceptance.
5. Release-Notes-Lane (projektspezifisch): schreibt core/release/notes/<TICKET>.md, wenn die Aenderung client-facing ist - heute vergisst man das am leichtesten.
6. PR-Lane mit skill: jaira-role-pr: pusht den Branch und gibt die gh-Zeile zurueck (oeffnet nie selbst, wie CLAUDE.md verlangt).
7. CI-Warte-Lane: wartet auf gruene GitHub Actions; der "Listener" ist ein gh run watch, der jaira move ausfuehrt. Selbes Muster wie die Telegram-Warte-Lane.
8. Docs-Lane: aktualisiert docs/ und README fuer client-facing Aenderungen, requires-option: docs.
9. Benachrichtigung bei Ankunft in signoff (action: notify). Ueberschneidet sich mit dem Hook - nur bauen, wenn der Hook pro Lane filtern koennen soll.
10. Schwarm-Lane (ATDG74) als Variante der Skill-Lane: swarm: 5 an critique/review. Nur lesende Lanes. Eigenes Ticket, nicht hier.
11. Upload-Lane (Video/Bild per API) - geringster Nutzen fuer ein Code-Board; geht mit action + Artefakt ohne Extra-Code, also kein eigenes Feature.

(5) Was draussen bleibt, damit es kleiner als paca bleibt
- Kein Daemon, kein Scheduler, kein Polling in jaira. Ausloeser ist immer eine Session, ein jaira run oder das Skript der Person.
- Keine Netzwerk-Clients und keine Anbieter-Integrationen im Binary (kein SMTP, Telegram, YouTube, OpenAI).
- Kein Secret-Speicher, keine verschluesselten Felder.
- Keine Ablauf-Sprache: keine Bedingungen, Verzweigungen, Schleifen, Variablen in Lane-Dateien ausser dem, was rejects-to schon kann. Das waere N8N nachgebaut.
- Kein grafischer Ablauf-Editor, kein Marketplace fuer Actions.
- Keine Skripte aus dem Repo, die jaira ausfuehrt. Repo nennt, Person fuehrt aus.
- Keine Binaerdateien ueber der Grenze in git.

Format-Skizze einer Lane-Datei
Skill-Lane:
---
id: ponytail
after: in-progress
agentic: true
model-tier: strong
skill: ponytail
rejects-to: in-progress
input-requires: [goal, diff, notes]
output-produces: [review-gaps]
---
# Prompt
Nur den Diff dieses Tickets optimieren. Befunde nach review-gaps, je Zeile einer. Nichts gefunden: review-gaps="keine".

Automations-Lane (Frage per Telegram):
---
id: ask-phone
after: in-progress
agentic: false
requires-question: true
requires-human-exit: true
action: telegram-ask
input-requires: [title, question]
---
Dazu pro Person in ~/.jaira/settings.json: "actions": {"telegram-ask": "~/bin/jaira-tg-ask.sh"}

Artefakt-Lane:
---
id: demo
after: testing
agentic: true
model-tier: cheap
output-artifacts: [demo.html]
---
# Prompt
Baue eine HTML-Seite, die zeigt, was dieses Ticket geaendert hat ...

Folge-Tickets in Bau-Reihenfolge
1. skill-Feld: lane.go (Prompt ODER skill), Aufloesung skill_path, --for-lane-Feld, lanes template, validate-Warnung, jaira-worker/dispatcher/role-lane lesen es, Release-Note. Klein, sofort nuetzlich, keine Sicherheitsfrage (Skill liegt ohnehin lokal).
2. Artefakte = FCMP17 mit den Ergaenzungen oben (Pfadschema pro Ticket, Groessengrenze, local/ vs. Handle-Ordner, Pfade statt Inhalte).
3. action-Feld + actions-Zuordnung in ~/.jaira/settings.json + jaira run <id> + Quittung (pending/done, key, Exit 3 bei Wiederholung) + "nicht eingerichtet" in next --per-lane.
4. Warte-Muster: human-Lane mit action; Doku + Beispielskript (Telegram, chat-id-Pruefung) unter docs/, nicht im Binary. Kein neuer jaira-Code ausser vielleicht action beim Betreten automatisch ausloesen (offene Frage).
5. Beispiel-Lanes (ponytail, research, demo, release-notes) als shared/-Vorlagen zum Adoptieren.

Zwei Alternativen mit Kosten
A) "Alles ist ein Skill": nur Schritt 1 + 2. Automation (Mail, Telegram, Upload) macht ein Skill, der eigene Skripte aufruft; jaira weiss nichts davon. Kosten: klein (ein Feld, ein JSON-Feld, Skill-Text, Artefakte aus FCMP17). Schwaeche: keine Quittung - ob die Mail doppelt rausgeht, haengt an der Disziplin des Agenten; ein abgebrochener Lauf wiederholt sie. Kein Lauf ohne Agent (ein Agent muss die Lane oeffnen, Tokens fuer eine Mail).
B) "Action-Lanes im Binary" (Schritte 1-4): zusaetzlich action-Feld, Zuordnung pro Person, jaira run mit Quittung. Kosten: mittel - ein neuer Befehl, Settings-Erweiterung, Gate-Regel, Tests fuer Wiederholung/Absturz, Doku; geschaetzt ein Vielfaches von A. Gewinn: hoechstens-einmal pro Durchlauf, laeuft ohne Modell (cron, Listener), Quittung im git sichtbar fuer das Team.
(Verworfen: eine N8N-artige Ablauf-Engine in jaira - widerspricht git-only, kein Daemon, kleiner als paca.)

Empfehlung
A jetzt bauen (Schritt 1, dann FCMP17). Ponytail als erste echte Skill-Lane benutzen. B erst, wenn eine konkrete Automation (vermutlich die Telegram-Frage) laeuft und eine doppelte oder verlorene Nachricht wirklich wehgetan hat - dann Schritt 3 in kleinster Form (Quittung + jaira run, sonst nichts). Die Warte-Lane braucht in beiden Faellen keinen neuen Lane-Typ, nur ein Skript der Person, das jaira note + jaira move aufruft.

Offene Fragen an berkc
1. Was ist "Ponytail" genau - ein vorhandener Skill (bei dir nicht in .claude/skills oder ~/.claude/skills gefunden) oder einer, der erst geschrieben werden soll? Soll er nur Befunde liefern (wie optimize, zurueck nach in-progress) oder selbst Code aendern?
2. Darf eine Lane eine action beim Betreten automatisch ausloesen (jaira move ruft das Skript, wie heute der Hook), oder immer nur explizit per jaira run? Automatisch ist bequemer, aber dann sendet jeder Move eines Teammitglieds mit derselben Zuordnung.
3. Fehlt einer Person die actions-Zuordnung: Ticket wartet (Vorschlag) oder Lane wird fuer sie uebersprungen?
4. Sollen Artefakte ueberhaupt in git (Handle-Ordner) oder grundsaetzlich nur local/ + Link? Groessengrenze 1 MB ok?
5. Telegram-Antwort: reicht "Antwort wird Note, Ticket geht nach rejects-to", oder soll eine Antwort wie "ok" auch weiter nach vorne moven duerfen (dann entscheidet ein Bot, was heute nur eine Person darf)?
6. A oder B - oder A jetzt und B als Ticket im Backlog?
- **2026-10-31 01:25 · berkc** — Antworten Maintainer 31.10.2026: Ponytail = github.com/DietrichGebert/ponytail, ein Skill 'lazy senior dev' (minimaler Code, /ponytail-review, -audit, -debt) - passt als Skill-Lane neben optimize. Skript pro Person: der Maintainer will ein mitgeliefertes Skript (z.B. Telegram-API-Aufruf), das der Agent nutzt - keine Zuordnung pro Person noetig, solange das Skript keine Secrets enthaelt (Token aus lokalem Speicher, CMN1YT). Quittung gegen Doppelsenden: entfaellt vorerst, der Text auf dem Ticket soll ohnehin weg (eigenes Ticket). Entscheidung: Variante A (alles ist ein Skill, der Agent ruft die API).
- **2026-10-31 01:25 · berkc** — Korrektur zur Notiz davor: A oder B ist NICHT entschieden - der Maintainer hat nur gefragt, was A/B bedeuten. Unklar auch, welcher 'Text auf dem Ticket' weg soll (sein Hinweis zu 'No double sends'); nachfragen.
- **2026-11-03 17:18 · berkc** — Maintainer 03.11.2026: Entscheidung Variante A (alles ist ein Skill; der Agent ruft die API per mitgeliefertem Skript). Keine Quittung, kein jaira run. Offen bleibt nur, welcher 'Text auf dem Ticket' weg soll.
- **2026-11-04 00:36 · berkc** — Maintainer 04.11.2026: Variante A (Skill-Lane, der Agent ruft ein mitgeliefertes Skript) PLUS Quittung als Gate: wer eine solche Lane verlaesst, braucht eine Quittung auf dem Ticket, sonst verweigert der Move - wie die anderen Lane-Gates. Vorschlag Lane-Attribute (Brainstorm): skill: <name>; script: <Pfad im Repo>; receipt: required (Gate prueft Feld receipt-<lane> = '<key> <ergebnis>'); key = Ticket+Lane+Durchlauf, ans Skript als JAIRA_IDEMPOTENCY_KEY, gleicher key mit Quittung -> Skript laeuft nicht nochmal; max-rounds: <n> (heute fest 3 Ruecksendungen); wait-for: reply (Lane wartet auf Antwort, z.B. Telegram, Antwort als Note); output-artifacts / input-artifacts (aus FCMP17); vorhandene: rejects-to, requires-option, model-tier, input-requires, output-produces.
- **2026-11-04 21:28 · berkc** — Brainstorm 04.11.2026 (worker). Direction is the maintainer's: Variant A + receipt gate. Scope here: skill, script, receipt: required, --for-lane hand-over, 'jaira receipt', docs. Out: max-rounds, wait-for, artifacts (follow-ups). Sub-decisions I settled, disagree here: (1) jaira never runs the script - the agent working the lane does, from the 'run' line in --for-lane; that keeps 'no daemon, nothing runs by itself' true. (2) key = <full ticket id>-<lane>-r<round>, round = the existing 'round' field (counts send-backs, core/move/move.go:126), so a lane re-entered after a send-back is a new key and may run again; full id, not the 6-char handle, because providers dedupe on it across boards. (3) The gate only accepts a receipt whose key is the current one: a stale round-1 receipt does not let round 2 leave. (4) 'jaira receipt <id> <result>' computes the key itself so nobody types it; refuses exit 3 if the key already has a receipt or the lane requires none. (5) script path relative to repo root, must stay inside it, lane must be agentic (nobody else would run it). (6) skill resolved to a SKILL.md in the same directories 'jaira roles install' uses (core/role/target.go), so a non-Claude agent can read the file; not found -> listed in missing, the lane is not silently skipped. (7) Agents learn of it from the per-lane line in the generated CLAUDE.md/AGENTS.md block, not from edits to the hash-pinned role skills.
- **2026-11-04 21:29 · berkc** — Pre-process: plan written. Artifacts follow-up is the existing FCMP17 (note added there), not a new duplicate. Follow-ups H6CD33, M5ABXE have no assignee yet - the maintainer assigns.
- **2026-11-04 21:31 · berkc** — Step 1 done: Lane.Skill/Script/ReceiptRequired in core/lane/lane.go, parse checks (skill not a path, script relative and inside repo, script only on agentic, receipt required|absent). Decision: an agentic lane may now have no body if it names a skill; the old 'no prompt body' error text changed to 'no prompt body or skill'. Tests appended to core/lane/lane_test.go.
- **2026-11-04 21:33 · berkc** — Step 2 done: gate.CodeNeedsReceipt, ReceiptField/ReceiptKey/HasReceipt in core/gate/gate.go; check placed after OutputOwed block in CheckAdvance. Decision: key uses the full ticket ID (plan says t.ID) not the 6-char handle. Dead end: in-memory tickets have no Doc(), so HasReceipt reads false for them; tests build the ticket from ParseDoc+Decode in core/gate/receipt_test.go.
- **2026-11-04 21:33 · berkc** — Step 3 done: role.FindSkill in core/role/target.go, searches project then home skills dirs incl. also-dirs; test TestFindSkillSearchesTheProjectThenTheHome in target_test.go. Decision: missing HOME skips the global search rather than failing.
- **2026-11-04 21:37 · berkc** — Steps 4-5 done: show --for-lane keys/text section in flow.go (laneRunFor); 'jaira receipt' in resume.go, registered in root.go, listed in docs/COMMANDS.md. Decisions: key uses full ticket id; run line only while no receipt for this round, and script_done is reported for any script lane; a receipt-only lane still gets idempotency_key. Dead end: the test helper needed lane.Load(dir) first, otherwise the project lane dir is authoritative and drops the built-ins.
- **2026-11-04 21:39 · berkc** — Step 6 done: LaneFact Skill/Script/Receipt (board/announce.go), facts.go fills them, lanes show text+json (tickets.go). Decision: marks and text lines only for lanes that declare them, so existing boards' generated note and lanes show output are unchanged. The repo's own CLAUDE.md/AGENTS.md block is NOT hand-edited: it is generated (jaira update), and this board's lanes declare no skill, so it stays current.
- **2026-11-04 21:40 · berkc** — Steps 7-8 done: README subsection under 'Lanes are pipeline stages' (skill/script/receipt, key format, send-twice caveat after a crash); release note core/release/notes/ENCFVZ.md. Plan step 9 is test + vet, next.
- **2026-11-04 21:46 · berkc** — Tests: core/* all green; internal/cli had one failure, TestEveryCommandIsDocumented: README '## Commands' lacked a 'jaira receipt' line. Added it to README (Commands block); rerun of that test passes. Re-running the full internal/cli suite.
- **2026-11-04 21:50 · berkc** — critique (pass 1): internal/cli/flow.go showForLane + core/role/builtin/jaira-role-lane/SKILL.md:35, jaira-worker/SKILL.md:139: a skill-only lane hands the agent an empty 'prompt', and no shipped role reads the new keys skill_path, run or receipt_required — an agent following jaira-role-lane/jaira-worker 'follows the prompt' and never starts the skill, runs the script or writes the receipt, so the feature only works for a reader of the text output. Do instead: add one step where those two skills (and core/role/jaira/SKILL.md 'Working a ticket') read the --for-lane payload: skill_path set -> read and follow that SKILL.md with prompt as the extra instruction; run non-empty -> run it from the repository root; receipt_required -> 'jaira receipt <id> <result>' after the side effect, before the move. Append the new hashes to core/shipped/shipped.sha256 as its test demands. Rest of the diff (lane.go parse, gate receipt block reusing Doc().Scalar like fieldFilled, role.FindSkill, jaira receipt, lanes show, announce marks) fits existing patterns; nothing speculative beyond the script_done-without-receipt decision recorded in note 21:37, which stands.
- **2026-11-04 21:56 · berkc** — Critique round 2 fix: the three shipped role skills now say what to do with the --for-lane side-effect keys. jaira-role-lane and jaira-worker (after the lane-brief step) and core/role/jaira 'Working an agentic lane': skill -> start it with the prompt as extra instruction (no skill tool: read skill_path); non-empty run -> run once from repo root unless script_done; receipt_required -> jaira receipt <id> <result> before the move. core/role/jaira/SKILL.md copied over .claude/skills/jaira/SKILL.md (the test demands identical copies). Three new hashes appended to core/shipped/shipped.sha256 (old lines kept). Tests: go test ./core/shipped ./core/role ./internal/cli -count=1 with the three hangers skipped: all ok.
- **2026-11-04 21:58 · berkc** — critique (pass 2): pass-1 finding (shipped roles did not read skill/skill_path/run/script_done/receipt_required) is addressed in 5a661c61: jaira-role-lane, jaira-worker and core/role/jaira each gained one paragraph naming exactly the keys flow.go:780-794 emits; jaira-dispatcher hands lanes to role-lane workers, so it needs none. Per the lane rules no other part of the diff reopened. review-summary=none.
- **2026-11-05 09:26 · berkc** — optimize: (1) internal/cli/flow.go laneRun: fields skill, script, receiptRequired only copy l.Skill/l.Script/l.ReceiptRequired, and showForLane has l in scope - drop the three fields and read l directly (keep skillPath, key, receipt, run, scriptDone, missing). (2) core/lane/lane.go:436 script check: filepath.IsAbs + Clean + ".." prefix is hand-rolled filepath.IsLocal (go 1.26 in go.mod) - use !filepath.IsLocal(l.Script) and drop the clean variable. (3) core/gate/gate.go HasReceipt: `first != "" &&` is dead, ReceiptKey is never empty. (4) internal/cli/resume.go newReceiptCmd computes ReceiptKey+result twice (Mutate and the print) - keep the written value in one variable. Left as is: the near-identical side-effect paragraph in jaira-role-lane, jaira-worker and core/role/jaira (separate shipped skills, each read alone; critique accepted it); FindSkill vs InstalledIn (different question); HasReceipt vs fieldValue default branch (gate cannot import cli); pre-existing hand-rolled inside-dir check in core/selfupdate/install.go:110 (not this ticket). No behaviour change in any of the four. Sent back to in-progress: this lane run was told to change no code, so the four simplifications go to the implementing lane; run go test ./core/lane ./core/gate ./internal/cli after them.
- **2026-11-05 09:30 · berkc** — optimize send-back applied, no behaviour change: (1) flow.go laneRun drops skill/script/receiptRequired, showForLane reads l.Skill/l.Script/l.ReceiptRequired (keeps skillPath, key, receipt, run, scriptDone, missing); (2) lane.go script check is !filepath.IsLocal(l.Script), clean var gone; (3) gate.go HasReceipt drops dead first != ""; (4) resume.go newReceiptCmd builds the receipt value once (var receipt) for Mutate and the print. Checked: no DoD --proof names a file:line, all proofs name functions/tests, so none moved. Tests: go vet clean; core/lane, core/gate ok; internal/cli ok with the three hangers skipped. gofmt flow.go (struct alignment only).
- **2026-11-05 09:31 · berkc** — critique (pass 3): read only 5b1bf715, the answer to the optimize send-back (note 09:26); critique passes 1-2 (notes 21:50, 21:58) stay closed. (1) flow.go: showForLane reads l.Skill/l.Script/l.ReceiptRequired directly; l is already dereferenced by laneRunFor at flow.go:722, so no new nil path; JSON keys and text lines unchanged. (2) lane.go: !filepath.IsLocal(l.Script) is equivalent to the old IsAbs/Clean/.. check for the non-empty script it guards (go 1.26.5); the only extra refusal is Windows reserved names. (3) gate.go HasReceipt: an empty first token can never equal the non-empty ReceiptKey, so dropping the guard changes nothing. (4) resume.go: one receipt variable for Mutate and the print. No defect breaks the DoD. review-summary=none, on to optimize.
- **2026-11-05 09:33 · berkc** — optimize (pass 2): verified 5b1bf715 applied all four pass-1 findings (flow.go laneRun has only skillPath/run/key/receipt/scriptDone/missing; lane.go uses !filepath.IsLocal; gate.go HasReceipt has no first!="" guard; resume.go one receipt var). Re-read whole Go diff (gate, lane, role/target, flow, resume, tickets, announce, facts): no duplication, dead code, fluff or hot-path cost left. go vet on touched pkgs clean, gofmt -l empty. review-gaps=none, on to testing.
- **2026-11-05 09:39 · berkc** — testing: touched packages green on 5b1bf715 (go test -count=1: core/lane core/gate core/role core/board core/shipped ok; internal/cli ok with the three hangers skipped). Not run: the full suite and -race (only touched packages, per the brief). DoD 1-9 checked against the tree: brainstorm notes present on the ticket; each named proof test run and PASS (lane, gate, role FindSkill, board lanesection, cli ForLane/Receipt/LanesShow); README subsection, release note ENCFVZ.md (5 single-line '- ' entries), lanes show and generated AGENTS.md/CLAUDE.md lane line all name skill/script/receipt. Function on a scratch board ($S/scratch-encfvz, HOME temp, binary built from this tree): lane with skill+script+receipt: show --for-lane names skill_path, run line with JAIRA_IDEMPOTENCY_KEY=<id>-send-r1; move to human refused exit 3 needs_receipt; receipt written; second receipt refused exit 3; after send back, round 2 key -r2 refused old receipt, new receipt accepted; script_done True and empty run line once the round has its receipt; receipt on a lane without receipt: required refused exit 3. Claim was refused (claimed by berk-ca-1989860, 2m ago); not stolen, verdict written without it.
- **2026-11-05 09:43 · berkc** — review (fresh): pass, no blocker. Verified: go vet + tests core/lane gate role board shipped, internal/cli receipt/for-lane/lanes-show tests green; hand run on scratch board (refuse without receipt, receipt, duplicate refused exit 3, script_done, new key r+1 after send-back). Pitfall found while checking: a new lane file is not placed by after: when .jaira/lanes/order exists - without adding it to order the receipt lane sits last and its gate never fires (pre-existing ordering, logged as note in review-gaps).
- **2026-11-23 22:48 · BeMuCa** — bughunt: change: blocker: internal/cli/resume.go:90-110 (jaira receipt) - class: the receipt is written from a lane and round read before the lock; the Mutate callback at :104 rechecks only HasReceipt, never that the fresh ticket is still in that lane and still in the round the script ran in; example: a send-back from the receipt lane landing between Load (:90) and Mutate bumps round to n+1, the receipt is then stamped with key ...-r(n+1), and when the ticket re-enters the lane in round n+1 --for-lane says script_done=true with an empty run line and the gate lets it leave, so that round's side effect never happens; ran: scratch board, loop of 'jaira receipt X m$i & jaira move X --to in-progress & wait' (2/60 and 1/69 runs ended in in-progress with receipt key = current round), then 'move --to send --force; show --for-lane send --json' gave run "", script_done true, and 'move --to human --question q' exit 0 without any receipt for that round
- **2026-11-23 22:48 · BeMuCa** — bughunt: change: core/gate/gate.go:452 - class: the receipt gate, like the output-produces check above it, only fires on a direct forward move out of the lane, and a move out of the parking lane (blocked) is checked against blocked, not against the lane the ticket parked from; example: send (receipt: required) -> blocked --reason x -> human --question q leaves the receipt lane with no receipt, no --force; ran: scratch board, direct 'move --to human' exit 3 needs_receipt, then 'move --to blocked --reason x' exit 0 and 'move --to human --question q' exit 0. The produces check has the same hole (pre-existing); not marked blocker because it needs a deliberate detour, but it is a gate an agent can walk around
- **2026-11-23 22:48 · BeMuCa** — bughunt: change: internal/cli/flow.go:603 (also printed at :852) - class: the lane's script path is interpolated into the run line unquoted, and core/lane/lane.go:435 accepts any filepath.IsLocal name, including spaces and shell metacharacters ($, ;, quotes); example: script: "scripts/my send.sh" gives run ".../my send.sh" and bash -c on it fails with './scripts/my: No such file or directory' (exit 127); ran: scratch board, show --for-lane send --json | json get run, then bash -c on it
- **2026-11-23 22:48 · BeMuCa** — bughunt: done at 5b1bf7156 - 3 findings (3 change, 1 of them blocker, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; master conflicts in announce.go/gate.go/lanesection_test.go/jaira-worker SKILL.md are textual (both sides append) and hide no defect; files: .claude/skills/jaira/SKILL.md README.md core/board/announce.go core/board/lanesection_test.go core/gate/gate.go core/gate/receipt_test.go core/lane/facts.go core/lane/lane.go core/lane/lane_test.go core/release/notes/ENCFVZ.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/jaira/SKILL.md core/role/target.go core/role/target_test.go core/shipped/shipped.sha256 docs/COMMANDS.md internal/cli/flow.go internal/cli/receiptlane_test.go internal/cli/resume.go internal/cli/root.go internal/cli/tickets.go
- **2026-11-30 19:49 · Berk** — Given back from signoff: Berk 30.11. will ENCFVZ drin haben - (1) Blocker aus dem Bughunt vom 23.11.: internal/cli/resume.go:90-110 Quittung wird aus Lane/Runde geschrieben, die vor dem Lock gelesen wurden; (2) core/gate/gate.go:452 Receipt-Gate laesst sich ueber blocked umgehen; (3) internal/cli/flow.go:603/:852 Skriptpfad unquotiert in der run-Zeile.
- **2026-11-30 19:53 · Berk** — in-progress round after signoff give-back: fix 1 - jaira receipt now writes through writeReceipt (internal/cli/resume.go), which refuses with receipt_moved (exit 3) when the fresh copy under the lock is in another lane or round than the copy read before; chose refuse over recompute-under-lock because recomputing would still stamp the new round, which is exactly the bug. fix 3 - run line quotes ./<script> with shellQuote (flow.go), plain paths stay unquoted so the existing output is unchanged.
- **2026-11-30 19:56 · Berk** — fix 2: nothing recorded the lane a ticket parked from (core/lane/next.go says so), so the gate could not judge the move out of blocked. Added frontmatter field parked-from, written by move.Move on entry into a parking lane (only from a non-parking lane), and gate.CheckAdvance checks that lane's receipt when the move out of the parking lane goes past it. Rejected the field-less alternative (check every receipt lane before the target): it falsely refuses a ticket sent back into a lane after the receipt lane, which bumps the round. Tickets parked by older builds carry no parked-from and pass as before. The produces check has the same blocked detour (pre-existing, bughunt 23.11.) and is left as it is - not part of this give-back.
- **2026-11-30 19:57 · Berk** — critique (round 4, read the fix since 5b1bf7156 only): none. Let stand on purpose - (a) parked-from is read off the document in gate.parkedFrom, not decoded into the Ticket struct: same as the receipt-<lane> fields beside it in gate.go, and only the gate reads it; (b) the parked-from receipt check is a second block beside the direct one rather than one block choosing the lane: the messages differ (move it back to the lane vs write the receipt here), which is what tells an agent what to do; (c) writeReceipt refuses instead of recomputing the key under the lock, see the in-progress note. Diff is over 50 lines and touches the receipt lock, so optimize runs as its own lane.
- **2026-11-30 20:01 · Berk** — waiting: bughunt round 4 (background agent, worker session encfvz-worker) since 21:01
- **2026-11-30 20:01 · Berk** — bughunt: change: core/move/move.go:130 with core/gate/gate.go:463 - class: parked-from is written on a park and never cleared on the way out, so any park that does not write it leaves the previous park's lane in place and the new gate judges the exit against that old lane; other ways in: a pre-ENCFVZ build moving into blocked, a forced move into blocked from a lane this board does not know (parksFrom needs the from-lane installed); example: in-progress with receipt: required, round 1 parked from in-progress, back, receipt written, on to signoff, sent back to review (round 2, in-progress never re-entered), parked from review by jaira 0.6.10, then the ENCFVZ build refuses blocked->review with needs_receipt for in-progress round 2 and tells the agent to move back to in-progress and run its script, which repeats the send under a new key (-r2) the provider cannot dedupe; not a blocker: needs an older build or --force to trigger, and the refusal can be overridden; one fix: clear parked-from when the ticket leaves the parking lane, so a missing field means unknown, not stale; ran: scratch board, old binary parks, new binary move exit 3 with the r2 message
- **2026-11-30 20:01 · Berk** — bughunt: pre-existing: core/gate/gate.go:439 - class: every leaving-lane check that needs to > from never fires on a move out of blocked, because blocked is drawn last so every exit from it counts as backward; ENCFVZ closed this for the receipt (gate.go:463) but the output-produces check is still bypassed by going through blocked; example: in-progress -> review is refused for empty outcome-what/why/resolves (exit 3), in-progress -> blocked --reason x -> review lands with all three empty (exit 0); blame: 610e33a41a and 29a6fbb83 (before the ticket); ran: scratch board with the ENCFVZ build, both moves, exit codes checked; parked-from from this ticket gives the lane to check against
- **2026-11-30 20:01 · Berk** — hunt report: 2 findings, 1 change (not a blocker: stale parked-from after a park that does not write it), 1 pre-existing (produces check bypassed through blocked), both as notes on ENCFVZ; the three findings of round one (receipt race, receipt bypass via blocked, unquoted script path) are fixed at this commit, and the fixes were run on a scratch board (needs_receipt on blocked->review, script path quoted, lane ids limited to [a-z0-9-]) | follow-up hunt since 5b1bf7156: read as a diff core/gate/gate.go internal/cli/flow.go internal/cli/resume.go core/release/notes/ENCFVZ.md with the surrounding CheckAdvance; read whole core/move/move.go; core/ticket/schema.go new to the list but only its added constant read (the rest is unrelated field constants); uncommitted .jaira/lanes/*.md, AGENTS.md, CLAUDE.md read as a diff, board regeneration, no receipt/script/skill field, no defect | not checked: the receipt_moved race in writeReceipt was read, not run (no hook to land a move between Load and Mutate); core/gate/receipt_test.go and internal/cli/receiptlane_test.go read only as a diff stat, tests not run, as instructed
- **2026-11-30 20:01 · Berk** — bughunt: done at 2a2791bfa - 2 findings (1 change, 1 pre-existing) in 8 modules, follow-up hunt since 5b1bf7156; concurrency, error paths, input, permissions checked; files: .claude/skills/jaira/SKILL.md .jaira/lanes/critique.md .jaira/lanes/in-progress.md .jaira/lanes/optimize.md .jaira/lanes/pre-process.md .jaira/lanes/review.md .jaira/lanes/testing.md AGENTS.md CLAUDE.md README.md core/board/announce.go core/board/lanesection_test.go core/gate/gate.go core/gate/receipt_test.go core/lane/facts.go core/lane/lane.go core/lane/lane_test.go core/move/move.go core/release/notes/ENCFVZ.md core/role/builtin/jaira-role-lane/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/role/jaira/SKILL.md core/role/target.go core/role/target_test.go core/shipped/shipped.sha256 core/ticket/schema.go docs/COMMANDS.md internal/cli/flow.go internal/cli/receiptlane_test.go internal/cli/resume.go internal/cli/root.go internal/cli/tickets.go
- **2026-11-30 20:02 · Berk** — testing: note: edge: bughunt 20:01 change finding - parked-from is never cleared when the ticket leaves the parking lane, so a later park that does not write it (an older build, or --force from a lane this board does not know) leaves a stale lane and the gate judges the exit against it; not a blocker (needs an old build or --force, refusal can be overridden); fix: clear parked-from in move.Move when the ticket leaves a parking lane, a few lines. Pre-existing produces detour (bughunt 20:01) filed as JRQQH4, follows ENCFVZ.
- **2026-11-30 20:02 · Berk** — waiting: fresh review agent (lane review) since 21:02
