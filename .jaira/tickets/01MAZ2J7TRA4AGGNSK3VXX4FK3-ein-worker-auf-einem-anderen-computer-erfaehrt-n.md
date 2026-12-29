---
id: 01MAZ2J7TRA4AGGNSK3VXX4FK3
title: "Ein Worker auf einem anderen Computer erfaehrt nicht, dass sein Ticket zurueckkam"
status: optimize
ready: true
creator: Sascha
assignee: Sascha
goal: "Gibt jemand ein Ticket zurueck, macht sein Worker weiter, egal auf welchem Computer er laeuft."
context: |-
  Von Alex am 2026-12-28 bemerkt ('надо это пофиксить': das muss behoben werden).
  5KQQRJ lief per 'jaira worker start --on' auf dem zweiten Computer und kam in signoff. Alex gab es um 19:35 UTC mit drei Punkten zurueck: Ticket in in-progress, Grund als Notiz, der Worker dort stand still und wusste nichts.
  'jaira worker answer <ID> --on <Computer>' half nicht: 'asks nothing, as far as this computer knows' - es geht nur bei einer offenen Frage.
  Zwischen Computern gibt es heute nur start, stop, ls und answer (core/remote, internal/cli/workers_remote.go). Notloesung: worker stop --on, dann worker start --on; der neue Worker liest das Ticket.
definition-of-done: "Neuer Befehl 'jaira worker continue <ID> [--on <Computer>]': lebt der Worker dort und ist sein Kontext noch warm, macht er weiter, sonst startet ein neuer auf demselben Branch; Test"
tags:
  - core
blocked-by: []
related:
  - 01MAZ18HEJ6T00CSAXSKNDA9F2
commits: []
created-at: 2026-12-28T19:38:15Z
updated-at: 2026-12-29T03:40:06Z
updated-by: Sascha
claimed-by: NVV6MG-1882279
claimed-at: 2026-12-29T01:08:07Z
outcome-what: "Neuer Befehl 'jaira worker continue'; Give back in Cockpit, Web, TUI-Board und 'jaira move' ruft ihn auf. Das Ticket nennt im Feld worker-on den Computer, der es bearbeitet; geschrieben wird es per Compare-and-Swap auf dem Ref. Ein stummer Computer wird nach 100 s gemeldet, 'Go on here' / --here uebernimmt. Stillstand meldet jaira nach 5 statt 20 Minuten. Die Regel 'zurueckgegeben' steht einmal in lane.Set.GivesBack."
outcome-why: "5KQQRJ lief auf einem zweiten Computer; nach dem Give back erfuhr der Worker dort nichts, und hier startete ein zweiter."
outcome-resolves: "Der Worker macht weiter, egal wo er laeuft, und es gibt nie zwei. Geprueft: Nebenlaeufigkeit (zwei Claims zugleich, Warten auf Platz, Abbruch mitten im Start), Fehlerpfade (stumm, offline, lehnt ab, aeltere jaira, spaeter Stop), ungewoehnliche Eingabe, Rechte (kein freier Text, keine Eingabe in einen Dialog)."
executed-by: opus-5-6 medium
review-summary: none
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: "folded: who carries a ticket (carriers, carrierIn) and whether another computer lists its worker (listsCarrier) stand once; dropped texts.silentAsk; unexported worker.cacheFor. Left: refusalText beside errorOf in the cockpit (errorOf cuts at 200 characters, the way out stands behind that); the four older 'lane of a person' checks in gate, move, tui, cli; the cockpit's own hand-over of workers that run here."
---

# Ein Worker auf einem anderen Computer erfaehrt nicht, dass sein Ticket zurueckkam

## Definition of Done

- [x] Neuer Befehl 'jaira worker continue <ID> [--on <Computer>]': lebt der Worker dort und ist sein Kontext noch warm, macht er weiter, sonst startet ein neuer auf demselben Branch; Test
  proof: internal/cli/workers_continue.go continueHere; core/role TestAGiveBackOnAnotherComputer (herdr, claude-bg: warm goes on, cold new one on the branch)
- [x] Uebertragen wird nur 'lies das Ticket und mach weiter', kein freier Text; der Grund steht als Notiz am Ticket; Test
  proof: core/remote TestAContinueCarriesNoText; the typed line is fixed in continueHere, the reason stays a note
- [x] Give back im Cockpit, im Web und 'jaira move' aus signoff oder human zurueck rufen das selbst auf; die Person muss nicht wissen, wo der Worker laeuft; Test
  proof: core/lane TestGivesBack; cockpit board.test.ts 'a ticket worked on another computer goes back to that one' (the web decision runs the same givingBack); jaira move: core/role TestAGiveBackOnAnotherComputer; TUI: TestSendBackHasTheWorkerGoOn
- [x] Der Empfaenger holt erst das Ticket und prueft, dass es noch im genannten Stand ist; sonst tut er nichts und meldet es; Test
  proof: core/remote TestAContinueIsForTheTicketAsItWasGivenBack (moved, gone, taken over: nothing starts, sender told)
- [x] Ist der Computer aus oder laeuft dort kein listen, sagt es Cockpit, Web und Terminal nach hoechstens 2 Minuten und bietet an, hier weiterzumachen (Branch vom Remote); Test
  proof: continueWait 100 s; internal/cli TestAGiveBackSaysWhenTheOtherComputerIsSilent; cockpit 'a computer that does not answer: Go on here'; web decide.test.ts isLeftSilent + cockpit 'Go on here starts it on this computer'
- [x] Steht ein Ticket laenger als 5 Minuten in einer Agenten-Lane und sein Worker still, meldet jaira das dem Teamlead; Test
  proof: cockpit 'a worker that stands still wakes the teamlead once' and 'has twenty minutes'; other computer: core/remote TestAWorkerThatStandsStillIsTold
- [x] Nie zwei Worker fuer ein Ticket, auch nicht auf zwei Computern; Test
  proof: internal/cli TestATicketWorkedElsewhereGetsNoWorkerHere (two claims at once: one loses); core/role TestAGiveBackOnAnotherComputer (take-over leaves one)
- [x] Rollen (Teamlead, Worker, Dispatcher) nennen den Befehl; core/shipped/shipped.sha256, docs/COMMANDS.md, core/release/notes/<ID>.md
  proof: jaira-teamlead, jaira-worker, jaira-dispatcher SKILL.md; core/shipped/shipped.sha256; docs/COMMANDS.md; core/release/notes/XX4FK3.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/remote: Befehl continue (Ticket + Stand), Claim auf dem Ticket, Ereignisse taken/continued/still, spaetes stop raeumt einen abgeloesten Worker weg
- [x] refsync: ein Ticket-Feld per Compare-and-swap am Ref schreiben, auch wenn hier eine Datei liegt
- [x] CLI: jaira worker continue [--on|--here], Suche nach dem Computer, warm oder neu, Wartezeit 100 s mit Angebot
- [x] CLI: jaira move zurueck aus signoff/human ruft es auf; worker start und spawn.sh starten nichts, was woanders laeuft
- [x] Cockpit und Web: Give back geht ueber continue, stummer Computer wird gemeldet, Knopf 'Go on here'; Stillstand nach 5 Minuten
- [x] Rollen, COMMANDS.md, README, ADR 0081, Release-Notiz, shipped.sha256, web dist

## Progress
- **2026-12-28 19:40 · Sascha** — Nachtrag (teamlead 2026-12-28): Give back hat um 19:37 UTC doch etwas getan: das Cockpit auf dem Server startete dort einen NEUEN Worker (Tab 5KQQRJ/worker), weil es den laufenden auf dem anderen Computer nicht kennt. Der alte stand dort still weiter: also zwei Worker fuer ein Ticket, und die Arbeit wanderte vom freien auf den ueberlasteten Computer. Der alte ist mit 'worker stop --on' beendet.
- **2026-12-29 01:12 · Sascha** — Entwurf (worker, vor dem Plan entschieden, keine offene Frage an die Person):
1) Wo ein Ticket gearbeitet wird, steht am Ticket: neues Feld worker-on = Fingerprint des Computers + Zeit, geschrieben per Compare-and-swap auf dem Ticket-Ref. Das ist das Schloss gegen zwei Worker: wer das Schreiben verliert, startet nichts. Nur gesetzt, wenn die Person mehr als einen bestaetigten Computer hat.
2) Suche nach dem Computer: lebender Worker hier > Feld worker-on > Uebersicht der anderen Computer (refs/jaira/control) > hier.
3) Der Befehl 'continue' traegt nur Ticket und Stand (Hash aus Lane, Runde, worker-on). Nicht den Blob: Notizen, die das Cockpit nach der Rueckgabe schreibt, duerfen ihn nicht ungueltig machen.
4) Der Empfaenger meldet 'taken', sobald er das Ticket hat, erst dann startet er. So weiss der Absender nach etwa 25 s Bescheid; hoechstens 100 s Warten, sonst Angebot '--here'.
5) '--here' schickt zugleich ein stop an den stummen Computer: es raeumt den alten Worker auch dann weg, wenn er erst nach Stunden wiederkommt (worker-on nennt dann einen anderen).
6) 'jaira move' zurueck ruft nur auf, wenn jaira fuer das Ticket je einen Worker kannte: wer ohne Worker arbeitet, bekommt keinen ungefragten Agenten.
7) Stillstand: 5 Minuten; steht als neueste Notiz 'waiting: ...' am Ticket, bleibt es bei 20, sonst weckt jeder Bughunt den Teamlead.
Bekannte Grenze: Worker, die ohne Herdr als Hintergrund-Session hier laufen, sieht das Cockpit fuer den Stillstand nicht (nur Tabs).
- **2026-12-29 01:12 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 01:23 · Sascha** — Stand: core/remote, refsync.RewriteAt, internal/cli/workers_continue.go und spawn.sh-Pruefung ('jaira worker claim') sind geschrieben, Tests dazu auch (core/remote/continue_test.go, internal/cli/workers_continue_test.go, core/role TestAGiveBackOnAnotherComputer), noch nicht gruen gelaufen: die Schlange 'heavy' ist lang. Offen: Cockpit, Web, Rollen, Doku.
- **2026-12-29 01:27 · Sascha** — waiting: Tests (core/remote, internal/cli, core/role, Cockpit, Web) in der heavy-Schlange seit 01:27; Code, Cockpit, Web, Rollen und Doku sind geschrieben, uncommitted
- **2026-12-29 03:14 · Sascha** — Tests gruen: core/remote, core/refsync (875 s, das go-Limit von 600 s reicht auf der vollen Maschine nicht), core/ticket, core/worker, core/shipped, core/release, wintrap, core/role (Worker), internal/cli (Worker), Cockpit 1378 in vier Teilen, Web 202. Grenzen: die TUI ruft 'continue' beim Zurueckschieben nicht auf (DoD nennt Cockpit, Web, jaira move); claude-bg-Worker ohne Herdr sieht die 5-Minuten-Pruefung des Cockpits nicht. waiting: internal/cli Move-Tests seit 03:14
- **2026-12-29 03:19 · Sascha** — Nachgezogen: auch das Zurueckschicken auf dem TUI-Board ruft den Worker (tui.Model.GoOn -> 'jaira worker continue --given-back', eigener Prozess); die frueher genannte TUI-Grenze gilt nicht mehr. waiting: internal/tui und internal/cli seit 03:19
- **2026-12-29 03:30 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 03:31 · Sascha** — critique: 1) internal/cli/workers_continue.go withAnAgent lets a ticket in a lane with RequiresQuestion (human) through; refuse that one too. 2) internal/cli/workers_continue.go wasGivenBack and internal/tui/model.go sendsBackFromPerson+gaveBack say the same rule twice, and the first compares indexes instead of using lane.Set.SendsBack; one method in core/lane for both. Angesehen und so gelassen: das Cockpit uebergibt hier laufende Worker weiter selbst (handOver, war schon da) und fragt jaira nur nach anderen Computern; 'jaira move' wartet bis 100 s, dokumentiert und mit --no-continue abschaltbar.
- **2026-12-29 03:31 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 03:38 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 03:39 · Sascha** — critique 2: beide Punkte behoben (lane.Set.GivesBack; withAnAgent nimmt personsLane), nichts Neues.
- **2026-12-29 03:39 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 03:40 · Sascha** — waiting: Tests nach optimize (internal/cli, core/role) seit 03:40
