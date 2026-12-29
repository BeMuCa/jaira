---
id: 01M263NF0BXGQ95YVR1E48QE0E
title: "Der DoD-Gate greift schon vor der menschlichen Lane, nicht erst bei done"
status: backlog
ready: true
creator: BeMuCa
assignee: BeMuCa
goal: "Ein Ticket mit unabgehakter Definition of Done kommt nicht kommentarlos in eine Lane, aus der nur ein Mensch herausfuehrt"
context: |-
  Auf dem Board eines anderen Projekts liegen NE23SW, 19PN17 und 022SGY mit 'DoD 0/1' in review - der Lane, aus der nur ein Mensch herauskommt. Berk sieht sie dort als abnahmebereit.
  Der Gate EXISTIERT, er greift nur zu spaet. Nachgemessen auf einem Wegwerf-Board:
  - in-progress -> review mit DoD 0/1: EXIT=0, erlaubt.
  - review -> done mit DoD 0/1: refused, woertlich 'the definition of done is not met: criterion 1 ("d") is still open. Satisfy it, mark it with jaira dod ... --done, then try this move again'.
  Der Gate haengt also an done, nicht am menschlichen Checkpoint davor. Wer vor done abnimmt, nimmt ungeprueft ab.
  Zu entscheiden beim Bauen: verweigern oder warnen? Verweigern ist konsequent, aber es gibt legitime Faelle, in denen ein Mensch genau deshalb draufschauen soll, WEIL der DoD nicht aufgeht. Eine Warnung, die am Ticket sichtbar bleibt, ist vermutlich richtiger als ein Verbot.
definition-of-done: "Ein Move in eine Lane mit requires-human-exit meldet einen offenen DoD; die Meldung ist am Ticket sichtbar, nicht nur im Terminal; der bestehende harte Gate an done bleibt unveraendert; Tests decken beide Lanes ab; go test ./... -race gruen"
tags:
  - gates
blocked-by: []
commits: []
created-at: 2026-09-10T16:50:54Z
updated-at: 2026-12-29T09:40:06Z
updated-by: Sascha
---

# Der DoD-Gate greift schon vor der menschlichen Lane, nicht erst bei done

## Definition of Done

- [ ] Ein Move in eine Lane mit requires-human-exit meldet einen offenen DoD; die Meldung ist am Ticket sichtbar, nicht nur im Terminal; der bestehende harte Gate an done bleibt unveraendert; Tests decken beide Lanes ab; go test ./... -race gruen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 09:40 · Sascha** — jaira update found a ticket file in the checkout jaira-cockpit-worker-icons that says something else, and left this ticket as it is.
  A copy of the file: ~/.jaira/state/jaira-03dffbf9/outbox/refused/01M263NF0BXGQ95YVR1E48QE0E-20261229T094006.152775163.md
  '-' is only here, '+' only in the file; notes like this one that only stand here are left out:
  > @@ -7,7 +7,7 @@ creator: BeMuCa
  >  assignee: BeMuCa
  >  goal: "Ein Ticket mit unabgehakter Definition of Done kommt nicht kommentarlos in eine Lane, aus der nur ein Mensch herausfuehrt"
  >  context: |-
  > -  Auf dem Board eines anderen Projekts liegen NE23SW, 19PN17 und 022SGY mit 'DoD 0/1' in review - der Lane, aus der nur ein Mensch herauskommt. Berk sieht sie dort als abnahmebereit.
  > +  Auf dem requirementsgenie-Board liegen NE23SW, 19PN17 und 022SGY mit 'DoD 0/1' in review - der Lane, aus der nur ein Mensch herauskommt. Berk sieht sie dort als abnahmebereit.
  >    Der Gate EXISTIERT, er greift nur zu spaet. Nachgemessen auf einem Wegwerf-Board:
  >    - in-progress -> review mit DoD 0/1: EXIT=0, erlaubt.
  >    - review -> done mit DoD 0/1: refused, woertlich 'the definition of done is not met: criterion 1 ("d") is still open. Satisfy it, mark it with jaira dod ... --done, then try this move again'.
