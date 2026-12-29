---
id: 01MAY9KGR6AYHJGYPK123YBZEQ
title: "Eigene Vollmacht: der Teamlead nimmt ab, fuehrt nach done und merged, wenn die Person weg ist"
status: optimize
ready: true
creator: alex
assignee: alex
goal: "Ist die Person weg, arbeitet das Projekt bis zum Ende weiter: signoff, done, Pull Request und Merge macht der Teamlead; ist sie am Rechner, nimmt sie selbst ab."
context: |-
  Entscheidung von Alex am 2026-12-28: zwei getrennte Einstellungen, die man zusammen einschalten kann: 'weg' (E38458) und diese Vollmacht. Sie gilt nur, solange man nicht am Rechner ist: 'Когда я возле компьютера, я буду сам смотреть.'
  Anlass: in zwei Projekten durfte der Teamlead schon auf Alex' Wort abnehmen, jaira kennt das aber nur fuer Pull Requests (.jaira/pr, .jaira/land). Er umgeht signoff darum bei jedem Ticket mit --force, was die Rolle verbietet, und Worker bauen Abnahmeseiten, die niemand oeffnet.
  Vorsicht: ein Agent darf sich die Vollmacht nicht selbst geben, auch nicht dadurch, dass er 'weg' setzt.
definition-of-done: "Die Vollmacht ist eine eigene Einstellung je Projekt und Person, Vorgabe aus; sie wirkt nur zusammen mit 'weg' und endet, sobald die Person zurueck ist; Test aller vier Kombinationen (decision Alex 2026-12-28)"
tags:
  - gates
  - cockpit
  - roles
blocked-by:
  - 01MAY64PBSS7M7BM6VXAE38458
related:
  - 01MAY8X26VZYCYV52FXF52P4MZ
  - 01M55VN02AXPN8W084A3VW1WB1
commits:
  - d34fa3cb206eea147f0fb251c771ba8da64379b0
created-at: 2026-12-28T12:22:03Z
updated-at: 2026-12-29T05:09:14Z
updated-by: Sascha
claimed-by: NVV6MG-3676957
claimed-at: 2026-12-29T03:26:41Z
outcome-what: "jaira mandate on|off: a setting per project beside away. While the person is away by their own word the gate lets signoff -> done through, and pr-gate opens and merges, without --force; the ticket, board, web, summary and jaira back say so"
outcome-why: "the teamlead passed signoff with --force on the person's word, for jaira knew no such permission"
outcome-resolves: "acts only with an away the person set (terminal, cockpit, signed device); agents are refused; definition of done, fresh review, no blocker, hunt and green CI stay required; others' tickets untouched; checked concurrency (file lock, gate re-asked on a changed ticket), error paths (unreadable state = no mandate, journal failure is said), input, permissions"
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "the mandate keeps no 'since when' any more: nothing read it. Looked for a second implementation: the blocker line of a review was read in core/move already, now both read gate.NamesBlocker; forAgent, atATerminal, the journal and the signed change of the page are the existing ones. Left: Accepts is asked by the gate and by the move, which writes the mark"
---

# Eigene Vollmacht: der Teamlead nimmt ab, fuehrt nach done und merged, wenn die Person weg ist

## Definition of Done

- [x] Die Vollmacht ist eine eigene Einstellung je Projekt und Person, Vorgabe aus; sie wirkt nur zusammen mit 'weg' und endet, sobald die Person zurueck ist; Test aller vier Kombinationen (decision Alex 2026-12-28)
  proof: core/away/away_test.go TestTheMandateActsOnlyWhileThePersonIsAwayByTheirOwnWord (all four combinations), TestTheMandateEndsWithUntil
- [x] Einschalten kann sie nur die Person: im Terminal, im Cockpit oder im Web mit entsperrtem Geraet; Aufrufe eines Agenten werden abgelehnt; Test
  proof: internal/cli/mandate_test.go TestOnlyThePersonTurnsTheMandateOn; web_away_test.go TestThePageShowsAndSetsWhereThePersonIsForAllProjects (unsigned refused), TestThroughTheProxyOnlyAnUnlockedDeviceSeesAndSetsIt (signed); board.test.ts 'the Overview turns the mandate on and off for the person'
- [x] Rechte wirken nur, wenn die Person selbst 'weg' gesetzt oder geschrieben hat; ein vom Agenten allein gesetztes 'weg' macht nur still; Test
  proof: core/away/away_test.go TestAnAgentNeverMakesAnAbsenceThePersons; mandate_test.go TestSignoffOpensToTheMandateAlone 'away set by an agent'; board.test.ts 'only a message of the person that begins by leaving sets away for them'
- [x] Mit Vollmacht: signoff -> done, Pull Request oeffnen und mergen ohne --force; ohne sie bleibt alles wie heute; Test
  proof: internal/cli/mandate_test.go TestSignoffOpensToTheMandateAlone, TestPRGateOpensAndMergesUnderTheMandate
- [x] Pflicht bleiben: Definition of Done, Review im frischen Agenten, kein Blocker, gruene CI auf dem letzten Commit; Push am Pull Request vorbei, Loeschen von Fremdem und neue Rechte sind nicht enthalten
  proof: core/gate/gate.go mandateOwes with TestTheMandateLetsNothingUnfinishedThrough; internal/cli/roles_tests.go ciHoldsMerge (isDue) with TestPRGateOpensAndMergesUnderTheMandate; the limits: jaira-teamlead SKILL.md 'When they let you accept'
- [x] Am Ticket steht 'vom Teamlead abgenommen, Person war weg'; Board, Web und Zusammenfassung zeigen es, und die Rueckkehr nennt alle so abgenommenen Tickets
  proof: core/move/move.go recordForPerson; shown by internal/tui/view.go, BoardCard.svelte, TicketDetails.svelte, summary.ts; mandate_test.go TestTheReturnNamesAllThatWereAccepted, TestSignoffOpensToTheMandateAlone
- [x] Eine Abnahmeseite entsteht dann nur auf Wunsch
  proof: jaira-worker and jaira-dispatcher SKILL.md 'Handing it on for acceptance', jaira-teamlead SKILL.md 'Acceptance' and 'When they let you accept'
- [x] Tickets, die einer anderen Person gehoeren, bleiben unberuehrt; Test
  proof: internal/cli/mandate_test.go TestTheMandateLetsNothingUnfinishedThrough 'somebody else's', TestPRGateOpensAndMergesUnderTheMandate 'a ticket of somebody else'
- [x] core/shipped/shipped.sha256 stimmt; docs/COMMANDS.md und core/release/notes/<ID>.md
  proof: scripts/shipped-history.sh --check passes; TestEveryCommandIsDocumented passes; core/release/notes/3YBZEQ.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 03:26 · Sascha** — Teamlead 2026-12-29: branch starts from feat/esgk5h (PR 406, green except macOS still running), so CFN1YW and the new hunt rules are in it. XX4FK3 changes the teamlead role and the cockpit at the same time: keep changes there small, conflicts are resolved at the merge. Wide suites run in CI only.
- **2026-12-29 03:26 · Sascha** — parent session: uds:/run/user/1001/cc-socks/2189739.sock
- **2026-12-29 03:28 · Sascha** — design, no open decision left for the person: (1) the mandate is a standing setting per project beside 'away' (core/away); it stays on across absences and only ACTS while an absence set by the person runs - otherwise 'ich bin weg' in the chat could never start it. (2) an absence remembers whether a person or an agent set it; an agent's 'jaira away' only silences, and may shorten but not lengthen one of the person's. (3) no new flag on 'jaira move': the gate lets signoff -> done through when the mandate acts, with DoD, fresh review, no blocker and a hunt over HEAD; CI is due at the merge (pr-gate --merge), as the pull request opens after done. (4) limit: agent and person are one account, so a forged environment or a hand-edited away.json is a breach jaira cannot prevent, as with --force.
- **2026-12-29 03:45 · Sascha** — waiting: Go tests of core/away, gate, move, journal and the touched internal/cli tests (heavy queue) since 03:50
- **2026-12-29 05:07 · Sascha** — in-progress: a ticket the teamlead accepted this way needs a green CI at the merge whoever merges it later, and on a board without pull requests (.jaira/pr none) it waits for the person: nothing would check it there. Known limit: a board that runs no bug hunts does not notice a code commit made after the review. CLAUDE.md and AGENTS.md were regenerated in this worktree by a jaira update that is not mine (block 0.8.7); left uncommitted. Not run: whole suites, the cockpit's other test blocks - left to the CI.
- **2026-12-29 05:08 · Sascha** — critique: read whole. Let stand: the mandate in away.json and not in a file of its own (both change under one lock and mean nothing apart); a journal kind 'accepted' beside the ticket field, for the return must name tickets already filed away on another branch; the German and Russian openings in presence.ts, for only the person's own words may count.
- **2026-12-29 05:08 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-29 05:09 · Sascha** — waiting: tests of core/away and internal/cli after optimize (heavy queue) since 05:09
