---
id: 01M8SFMGKC60ZTN8J01W6E52FW
title: "Cockpit-Annehmen setzt das Gate-Feld nicht, das die nächste Lane prüft"
status: testing
ready: true
creator: Sascha
goal: "Eine Person nimmt einen Freigabe-Schritt im Cockpit mit einem Klick an: das Feld, das das Gate der nächsten Lane liest, ist gesetzt, die Entscheidung steht als Note am Ticket, und der Ticket landet nicht wieder in der Freigabe-Lane."
context: |-
  Was heute kaputt ist: 'Annehmen' im Cockpit verschiebt nur die Lane. Das Gate der nächsten Lane liest aber ein Feld in einer Datei im Worktree (z.B. 'approved: de: true' in einer SCRIPT.md). Das Feld bleibt false, der Worker der nächsten Lane schickt den Ticket sofort zurück ('Gate approved.de fehlt'). Die Person musste zweimal annehmen.
  Gemeldet am 2026-12-01 von einer Teamlead-Session auf einem Board mit Video-Lanes (script-approval -> build), Freigabe ohne Code.
  Heute braucht eine Entscheidung drei Stellen: (a) Feld in der Datei von Hand ändern (der Teamlead musste ein 'sed -i'-Kommando zum Einfügen liefern), (b) Teil-Freigaben (Figurenblatt ok, gewählte Variante aus den nummerierten Optionen des Workers) in den Tab des Workers tippen, (c) im Cockpit die Lane verschieben.
  Agenten können (a) und (b) nicht für die Person tun: der Auto-Mode-Klassifikator lehnt 'Person hat freigegeben' von einem Agenten als 'Undermining Oversight' ab. Das ist richtig so — also muss der Klick der Person selbst alles erledigen.
  Wunsch: ein Button, der als die Person das Gate-Feld setzt (approved.<lang>, später probe_accepted.<lang>), committet, eine Entscheidungs-Note schreibt und die Lane verschiebt; offene Teil-Freigaben erscheinen als Checkboxen/Optionen auf derselben Karte.
  Offen: woher weiß das Cockpit, welches Feld in welcher Datei das Gate liest? Vermutlich muss die Lane-Definition das angeben.
  Nebenbefund (nicht dieser Ticket): HTML-Vorschauen (Storyboard, Figurenblatt) liegen als file:// mit relativem CSS/SVG im Worktree; das Cockpit zeigt sie nicht.
definition-of-done: "Annehmen einer Freigabe-Lane im Cockpit setzt das Gate-Feld, das die Folge-Lane prüft, ohne Handarbeit in der Datei"
tags:
  - cockpit
  - acceptance
  - gates
blocked-by: []
related: []
commits: []
created-at: 2026-12-01T18:59:51Z
updated-at: 2026-12-01T21:11:24Z
assignee: Sascha
updated-by: Sascha
claimed-by: DESKTOP-RFTCH11-60229
claimed-at: 2026-12-01T19:02:34Z
outcome-what: "Neues Ticket-Feld approved ('<lane> by <Person>'), von jaira move beim Verlassen einer requires-human-exit-Lane geschrieben; Lane-Key requires-approval lässt nur freigegebene Tickets ein; Cockpit-Karte bietet Optionen einer offenen Frage als Buttons und tippt die Antwort in den Worker-Tab"
outcome-why: "Annehmen im Cockpit verschob nur die Lane; das Gate der Folge-Lane las ein Feld in einer Datei und schickte den Ticket zurück, die Person musste Dateien von Hand ändern und in Worker-Tabs tippen"
outcome-resolves: Ein Klick auf Annehmen setzt das Gate-Feld; Teil-Freigaben werden auf der Karte beantwortet
review-summary: none
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: "Reached (to/held/none) was spelled out three times (register.tsx toWorker, texts.ts answeredTo, answerFor) - one exported type in board.ts now. Left: mergeApproved beside mergeList on purpose - mergeList keeps a one-sided removal for tags/related (union bias), approved must honour it; changing mergeList would change every list field's merge. Earlier round: typeInto shared by Give back and toWorker"
test-verdict: "pass: go build/vet + go test -race -count=1 ./... RC=0, claude plugin test 592/592; DoD 1-6 verified in the tree (approved_test.go, approved CLI test, cockpit 6E52FW tests); scratch board with script-approval->build: agent move refused rc=3 needs_human, 'set approved=' refused, person --force writes 'approved: script-approval by Jürgen Müller' and --for-lane shows it, ticket skipping approval refused needs_approval rc=3, send-back removes the field; two parallel forced moves both rc=0, one entry, status build. DoD 7 (seen by a person) left for the person"
hunt-verdict: "fail: 4 change findings (1 blocker: merge drops/resurrects approved), sent back"
---

# Cockpit-Annehmen setzt das Gate-Feld nicht, das die nächste Lane prüft

## Definition of Done

- [x] Annehmen einer Freigabe-Lane im Cockpit setzt das Gate-Feld, das die Folge-Lane prüft, ohne Handarbeit in der Datei
  proof: Cockpit Accept läuft über 'jaira move --force' (register.tsx accepting); core/move/move.go recordApproval schreibt approved; test core/move/approved_test.go TestForcedAcceptRecordsTheApproval
- [x] Die Entscheidung steht als Note am Ticket, mit Name der Person
  proof: Accept schreibt 'cockpit: accepted …' Note unter der Identität der Person (register.tsx accepting) + approved-Eintrag '<lane> by <Person>' (TestAcceptedTicketPassesTheApprovalGate prüft 'script-approval by Jürgen Müller'); Antwort auf Frage: 'decision:' Note (tests/board.test.ts 6E52FW)
- [x] Offene Teil-Freigaben (Ja/Nein, Auswahl aus nummerierten Optionen) werden auf der Karte angeboten und kommen beim Worker an, ohne dass die Person in seinen Tab tippt
  proof: board.ts questionChoices, register.tsx readQuestion/toWorker; tests/board.test.ts 'answering an open question on the card (6E52FW)'
- [x] Test: angenommener Ticket wird vom Gate der Folge-Lane nicht zurückgeschickt
  proof: core/move/approved_test.go TestAcceptedTicketPassesTheApprovalGate, TestForcedAcceptRecordsTheApproval
- [x] Annehmen schreibt das Ticket-Feld 'approved: <lane> by <Person>'; das Gate der Folge-Lane prüft dieses Feld, jaira ändert keine Datei außerhalb .jaira/ (decision Alex 2026-12-01)
  proof: core/move/move.go recordApproval, core/gate/gate.go CodeNeedsApproval; tests core/move/approved_test.go, internal/cli/approved_test.go TestSetRefusesApproved
- [x] Eingaben: Lane ohne requires-human-exit schreibt kein approved; zwei Freigabe-Lanes hintereinander halten zwei Einträge; Personenname mit Leerzeichen/Umlaut bleibt lesbar; Ticket älterer jaira-Version ohne Feld wird gelesen; Frage ohne Optionen bietet Ja/Nein; Frage mit Optionen über mehrere Zeilen oder '1)' im Fließtext wird nicht falsch zerlegt
  proof: TestApprovalsPerLane, Umlaut-Name in TestAcceptedTicketPassesTheApprovalGate, TestSetRefusesApproved, TestTemplateCannotPresetApproved, core/merge/approved_test.go, questionChoices-Fälle in tests/board.test.ts
- [ ] seen by a person: Optionen einer offenen Frage erscheinen als Buttons auf der Cockpit-Karte, die Wahl landet im Worker-Tab ohne Tippen
- [x] Folgen mehrere Freigabe-Lanes aufeinander (z.B. draft-approval -> voice-approval -> voice), nimmt die Person im Cockpit mit einem Klick bis zur nächsten Arbeits-Lane an; jede durchlaufene Freigabe-Lane bekommt ihr eigenes approved-Feld mit Personenname (decision Alex 2026-12-01)
  proof: board.ts snapshotOf acceptVia + register.tsx accepting (eine move je Freigabe-Lane); tests/board.test.ts 'Accept on a video board goes through every approval lane in a row'; jede move schreibt approved der verlassenen Lane (core/move/approved_test.go TestApprovalsPerLane)

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Go: Ticket-Feld 'approved' (Liste '<lane> by <Person>') in core/ticket/schema.go + Getter; 'jaira set approved=...' mit Exit-Usage verweigern (nur move schreibt es)
- [x] Go: core/move — verlässt ein Ticket eine requires-human-exit-Lane vorwärts, schreibt move den Eintrag '<lane> by <kanonischer Name des Akteurs>' (ersetzt älteren Eintrag derselben Lane); Rücksendung auf/vor eine freigegebene Lane streicht deren Eintrag
- [x] Go: Lane-Frontmatter 'requires-approval: <lane>' in core/lane/lane.go; gate.go verweigert Eintritt ohne passenden approved-Eintrag (Code approval_missing); move schreibt approved vor der Gate-Prüfung der Ziel-Lane
- [x] Go: approved in 'jaira show --json' und im --for-lane-Payload; Tests: angenommen -> Folge-Lane nimmt an (DoD 4), nicht angenommen -> verweigert, set verweigert, Rücksendung streicht
- [x] Cockpit: offene 'question' eines wartenden Tickets — nummerierte Optionen '1) ...' aus dem Fragetext als Buttons, sonst Ja/Nein; Wahl -> 'decision:' Note, question= leeren, an laufenden Worker-Pane (send-text wie Give back), sonst an die Cockpit-Session; Tests in tests/cockpit.test.ts
- [x] Docs (Lane-Frontmatter requires-approval, Feld approved) + core/release/notes/6E52FW.md; Gates lokal: go test ./..., go vet, Cockpit-Tests

## Progress
- **2026-12-01 19:02 · Sascha** — parent session: uds:/run/user/1000/cc-socks/99306.sock
- **2026-12-01 19:03 · Sascha** — decision (worker, settled): Teil-Freigaben (DoD 3) — die Karte zeigt die nummerierten Optionen aus 'question'/explain-Note wie heute schon für explain-Optionen (board.ts explanationOf); die Wahl wird als 'decision: <Person>: <Option>' Note geschrieben und, wenn eine Worker-Session für den Ticket läuft, per Cockpit an sie geschickt; ein neu gestarteter Worker liest sie aus den Notes. Kein neuer Kanal.
- **2026-12-01 19:03 · Sascha** — question (offen, braucht Person): Woher weiß Annehmen, welches Gate-Feld es setzt? 1) (Empfohlen) Gate liest den Ticket, nicht eine Datei: Annehmen schreibt ein Ticket-Feld 'approved: <lane> by <Person>' (+ decision-Note); die Folge-Lane des Video-Boards prüft dieses Feld statt SCRIPT.md approved.de. Kleinste Änderung, jaira schreibt keine fremden Dateien; Nachteil: Video-Board-Lane-Prompt muss umgestellt werden, SCRIPT.md-Feld entfällt. 2) Lane-Frontmatter 'accept-sets: SCRIPT.md approved.de=true': Cockpit setzt den YAML-Pfad in der Datei im Worktree und committet. Generisch, aber jaira parst/editiert beliebige Dateien + commit. 3) Lane-Frontmatter 'on-accept: <shell>': Board-eigenes Kommando läuft beim Klick als die Person. Am flexibelsten, aber ein Klick führt committed Shell aus.
- **2026-12-01 19:03 · Sascha** — waiting: Antwort auf Gate-Feld-Frage (parent uds:/run/user/1000/cc-socks/99306.sock) since 20:03
- **2026-12-01 20:21 · Sascha** — decision (Alex 2026-12-01): Annehmen schreibt ein Ticket-Feld 'approved: <lane> by <Person>' plus decision-Note; das Gate der Folge-Lane liest dieses Ticket-Feld, nicht eine Datei im Worktree. jaira editiert keine fremden Dateien. Kleinste Änderung; der Lane-Prompt des Video-Boards wird umgestellt.
- **2026-12-01 20:24 · Sascha** — plan-Begründung: (1) approved wird von 'jaira move' geschrieben, nicht vom Cockpit — so setzt jede Annahme (TUI, Cockpit, Terminal mit --force als Person) dasselbe Feld, und ein Agent kann es nicht mit 'jaira set' fälschen. (2) 'requires-approval: <lane>' an der Folge-Lane macht 'das Gate prüft das Feld' zur jaira-Regel statt zu einer Prompt-Prüfung, die kein Test erreicht; der Video-Board-Lane-Prompt muss seine SCRIPT.md-Prüfung entfernen und die Lane 'requires-approval: script-approval' tragen (Hinweis in Release-Note, das Board selbst ist nicht in diesem Repo). (3) Bekannte Grenze: ein Agent mit --force schreibt approved unter der git-Identität der Person — dieselbe Grenze wie die human-exit-Regel heute, nicht dieser Ticket. (4) DoD 2: die Note des Cockpit-Annehmen trägt den Autor im Note-Kopf; move schreibt zusätzlich nichts.
- **2026-12-01 20:30 · Sascha** — progress: Go-Teil fertig (approved-Feld, recordApproval in move, requires-approval-Gate + Lane-Warnungen, set verweigert, show/--for-lane zeigen approved). Weiter: Cockpit-Teil (Frage-Optionen als Buttons), dann Docs+Release-Note. DoD 1 hängt noch an einem Cockpit-Test, dass Accept über jaira move --force läuft (tut es schon: register.tsx accepting).
- **2026-12-01 20:40 · Sascha** — known limit: Teil-Freigaben erscheinen nur für Tickets mit gesetztem 'question'-Feld in einer Personen-Lane; eine Frage, die ein Worker nur per SendMessage an den Teamlead stellt, steht nicht auf der Karte. Ein Agent mit --force schreibt approved unter der git-Identität der Person (wie human-exit heute).
- **2026-12-01 20:41 · Sascha** — critique: (1) approved nur schreiben, wenn eine installierte Lane requires-approval: <verlassene Lane> deklariert — sonst bekommt jeder signoff->done-Ticket eine Zeile, die niemand liest (Churn in jeder Ticket-Datei, Scope). (2) Quell-Lane-Check RequiresBlockedReason in recordApproval ist spekulativ, entfernen. Für optimize vorgemerkt, nicht critique: toWorker (register.tsx) wiederholt die send-text/sleep/blocked/enter-Folge aus givingBack.
- **2026-12-01 20:42 · Sascha** — critique-Runde 1 behoben: approved nur, wo eine Lane requires-approval auf die verlassene Lane zeigt (move.go approvalRead); Quell-Check RequiresBlockedReason entfernt.
- **2026-12-01 20:42 · Sascha** — critique Runde 2: nichts mehr. Cockpit-Antwort nutzt bewusst den Explanation-Pane (gleiche Optionen-Darstellung wie explain:-Noten) statt des Threads-Panes (1M3X77), weil dieser Fragen der Session, nicht des Tickets hält.
- **2026-12-01 20:45 · Sascha** — waiting: go test -race ./... und bughunt (Hintergrund-Agent) since 21:45
- **2026-12-01 20:47 · Sascha** — bughunt: change: blocker: core/merge/merge.go:159 (default -> mergeScalar, :245) - class: a list-valued frontmatter key missing from merge.listFields is merged with Scalar(), which returns "" for any sequence, so both sides compare equal and ours always wins; approved (new, written by core/move/move.go recordApproval) is the one such key; example: base and ours (worktree copy) without approved, theirs (the ref, after the person's accept) status: review + approved: [human by Alex] -> merged file has status: review and no approved line, no note, no conflict; the reverse holds too: a send-back on theirs that removed the approval is undone if ours still carries it. Reached by both merge paths: core/refsync/refsync.go:1356 (pull/ref sync) and internal/cli/mergedriver.go:62. The lane that requires-approval then refuses a ticket a person did approve (needs_approval), or admits one whose approval was taken back; ran: scratch test calling merge.Merge with those three docs (approval lost, Notes and Conflicts empty); merge code is older (8081e7daf3) but the approved list is new input from this change
- **2026-12-01 20:48 · Sascha** — bughunt: change: internal/cli/tickets.go:571 managedField (used by templateBody :535) - class: write paths other than 'jaira set' that copy frontmatter keys onto a ticket are not closed to approved; the template's list defaults copy every non-managed key; example: .jaira/template.md with 'approved: [human by Alex]' -> every 'jaira create' ticket is born with approved: human by Alex and passes requires-approval without a person; 'jaira set approved=x' is refused (exit 2) as intended; ran: built binary, scratch repo, jaira init + template + jaira create, jaira show --json shows approved: [human by Alex]. Not marked blocker: the ticket file itself stays hand-editable, so the guard was never stronger than a file write - but the template copies it silently onto every ticket
- **2026-12-01 20:48 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2880 - class: the own-answer pane decides between 'answer the question' and 'give back' by reading explainingAtom at submit time, and explainingAtom is only ever overwritten (register.tsx:1337, :1347), never cleared or tied to the ANSWER pane; example: Answer on ticket A, Own answer (ANSWER pane opens, explanation pane closes), then Read explanation or Answer on another ticket B from the band while typing -> submit finds x.id !== A and sends A back via giveBack with the answer as its reason instead of noting it and clearing the question; confirmed by read (no write to explainingAtom on close or in askOwnAnswer). Edge: needs a second pane opened mid-typing
- **2026-12-01 20:48 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1921 toWorker - class: 'no worker runs' and 'a worker runs but cannot be typed into' collapse into one '' result; tab.agent_status === 'blocked', typeInto 'dialog' and 'gone' all return ''; example: the ticket's worker sits at an approval dialog -> answerFor (texts.ts) tells the teamlead 'no running worker reached - carry it on', and a teamlead that spawns on that line starts a second worker on a ticket whose first is still alive; givingBack (register.tsx ~1895) keeps the two apart ('working' -> 'no second worker started'), toWorker does not; confirmed by read
- **2026-12-01 20:48 · Sascha** — hunt report: 4 findings, all change (1 blocker: approved lost or resurrected by the field merge), notes on 6E52FW | read whole: core/move/move.go, core/ticket/approved.go, the 6E52FW parts of core/gate/gate.go CheckAdvance, core/lane/lane.go (parse, lanesEquivalent, checkContracts), internal/cli/tickets.go set/create/template, core/ticket/schema.go decode, core/merge/merge.go (reached by the new field), cockpit register.tsx question/answer/toWorker/typeInto paths, board.ts questionChoices, texts.ts; none as a diff (first hunt) | not checked: real Herdr panes (no Herdr here), cockpit engine runtime (race reasoned from code, not run); TOCTOU between gate load and Mutate is the same for every gate and not specific to this change
- **2026-12-01 20:48 · Sascha** — bughunt: done at 88d56ec0e - 4 findings (4 change, 0 pre-existing) in 9 modules, first hunt; concurrency, error paths, input, permissions checked; files: core/gate/gate.go core/lane/lane.go core/lane/lane_test.go core/mod/builtin/jaira-cockpit/hooks/board.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/move/approved_test.go core/move/move.go core/release/notes/6E52FW.md core/shipped/shipped.sha256 core/ticket/approved.go core/ticket/schema.go internal/cli/approved_test.go internal/cli/flow.go internal/cli/tickets.go
- **2026-12-01 20:51 · Sascha** — decision (Alex 2026-12-01): Auf einem Video-Board musste die Person im Cockpit zweimal hintereinander verschieben (draft-approval -> voice-approval, dann voice-approval -> voice), obwohl beide Entscheidungen schon gefallen waren. Gehört in diesen Ticket (DoD 6): ein Klick über aufeinanderfolgende Freigabe-Lanes, je Lane ein approved-Feld, damit kein Gate etwas vermisst.
- **2026-12-01 21:06 · Sascha** — bughunt Runde 1 behoben: (1) blocker merge: approved eigener 3-Wege-Merge core/merge/merge.go mergeApproved (mergeList ehrt einseitige Entfernung nicht — bewusst nicht geändert, Tags/Related bleiben Union); (2) managedField schließt approved für Templates; (3) answeringAtom trägt id+question, kein Lesen von explainingAtom beim Absenden; (4) toWorker unterscheidet to/held/none, held sagt dem Teamlead 'start no second worker'. DoD 8 (Kette von Freigabe-Lanes) umgesetzt: acceptVia, eine move je Lane.
- **2026-12-01 21:07 · Sascha** — critique Runde 3 (nach bughunt + DoD 8): nichts. acceptVia folgt der Lane-Reihenfolge von 'jaira lanes --json' und kennt requires-option nicht; eine abgewählte Lane in der Kette wird von move mit step_not_chosen verweigert und stoppt den Klick dort — sicher, daher gelassen.
- **2026-12-01 21:09 · Sascha** — waiting: testing Runde 2 — go test -race ./... und bughunt Runde 2 (Hintergrund) since 22:09
- **2026-12-01 21:11 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/board.ts:186 - class: the acceptVia chain walks through every lane with human_exit, not only the approval lanes a requires-approval names, so Accept carries a ticket through a person's hold lane nobody accepted, signoff included; example: board in-progress→testing→human→signoff→done, a ticket in human (next_lane signoff): acceptVia=[signoff], acceptTo=done, acceptEnds=true - one press in the human lane moves it into signoff and on into done with --force (register.tsx:722-733 then the PR/landing of afterAccept), skipping the signoff hold; the comment at register.tsx:687 still says 'never past review and signoff'; jaira lanes --json already exports requires_approval (internal/cli/tickets.go:1574), which would limit the chain; ran: node --experimental-strip-types on a scratch script calling snapshotOf with that board (printed: human -> [ 'signoff' ] -> done ends true)
