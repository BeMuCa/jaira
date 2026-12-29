---
id: 01MAY9KGR6AYHJGYPK123YBZEQ
title: "Eigene Vollmacht: der Teamlead nimmt ab, fuehrt nach done und merged, wenn die Person weg ist"
status: critique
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
  - 276ef9126dff020e4ca2ffdac10fb77806affd38
created-at: 2026-12-28T12:22:03Z
updated-at: 2026-12-29T10:37:22Z
updated-by: Sascha
claimed-by: NVV6MG-3548354
claimed-at: 2026-12-29T10:35:03Z
outcome-what: "jaira mandate on|off: a setting per project beside away. While the person is away by their own word the gate lets signoff -> done through, and pr-gate opens and merges, without --force; the ticket, board, web, summary and jaira back say so"
outcome-why: "the teamlead passed signoff with --force on the person's word, for jaira knew no such permission"
outcome-resolves: "acts only with an away the person set (terminal, cockpit, signed device); agents are refused; definition of done, fresh review, no blocker, hunt and green CI stay required; others' tickets untouched; checked concurrency (file lock, gate re-asked on a changed ticket), error paths (unreadable state = no mandate, journal failure is said), input, permissions"
executed-by: opus-5-6 medium
review-summary: none
review-gaps: "the mandate keeps no 'since when' any more: nothing read it. Looked for a second implementation: the blocker line of a review was read in core/move already, now both read gate.NamesBlocker; forAgent, atATerminal, the journal and the signed change of the page are the existing ones. Left: Accepts is asked by the gate and by the move, which writes the mark"
test-verdict: "pass so far: scratch board shows the acceptance, the refusals, two parallel moves with one mark, no mandate on an unreadable state; covering suites still queued"
hunt-verdict: "fail: first hunt at ed840089a, 4 change, 2 blockers (a --force that carries the person's own decision is marked as the teamlead's; an unassigned ticket is claimed before the owner check)"
round: 2
back-from: testing
back-by: lane
back-count: 1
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
- **2026-12-29 06:14 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-29 06:14 · Sascha** — waiting: bug hunt (subagent) and the covering tests (heavy queue) since 06:14
- **2026-12-29 06:28 · Sascha** — bughunt: change: blocker: internal/cli/mandate.go:97 (actsForPerson, read by flow.go:259 and core/move/move.go:194) - class: a move that carries out the person's own decision but reaches jaira without a terminal is taken for the teamlead's, because --force on a whole ticket has nothing to override and the mandate then claims it; example: mandate on and away by their own word, the person presses Accept in the cockpit or accepts from the phone while away: register.tsx:1230 moveTo runs jaira move <id> --to done --force without BY_PERSON, so the ticket, its note, the journal and jaira back all say "accepted by the teamlead, the person was away", and pr-gate then holds it to the rule for unattended tickets (CI on every board, --land refused as accepted_away). Same pattern: register.tsx:1413 and 1423 (accept chain; an approval would read "the teamlead for X"), and jaira-role-acceptance SKILL.md:227, where an agent runs --force for what the person marked. ran: scratch board, mandate on + away with JAIRA_PRESSED_BY_PERSON=1, then jaira move <id> --to done --force with stdin and stdout no terminal and no agent env (exit 0, accepted_while_away set); the cockpit call itself: read
- **2026-12-29 06:28 · Sascha** — bughunt: change: blocker: core/gate/gate.go:666 - class: a check of the mandate that reads a field the same move has already staged; example: a ticket assigned to nobody. mandateOwes means to refuse it ("belongs to nobody"), but internal/cli/flow.go:187 writes assignee=<whoever runs the move> to the ticket before the gate is asked, so the refusal can never fire from the CLI: the teamlead accepts a ticket nobody owns, it is put under the person's name, and pr-gate namedAreTheirs then passes it to the merge too. ran: ticket in signoff, jaira set <id> assignee= , then as an agent (CLAUDECODE=1) under the mandate jaira move <id> --to done (exit 0, status done, assignee = the person). The existing test covers only another name (berk), not the empty one
- **2026-12-29 06:28 · Sascha** — bughunt: change: internal/cli/flow.go:283 with mandate.go:111 and away.go read() - class: an acceptance whose journal line is written after the absence is over is never named to the person; the mandate is read when the move starts, the line is written with time.Now() after the write, the plugins and the user hook (up to 5 s), and jaira back keeps only lines inside the absence; example: the person comes back, or --until passes, while the move runs. The return then lists the ticket as plain "Done", and no later return names it, although the help says jaira back names them all. ran: hook that sleeps 4 s, jaira move as an agent in the background, jaira back after 2 s: "Done: signoff -> done", no "Accepted for you"; a second jaira back: "Nothing to tell". Edge: the window is seconds, the ticket itself carries the mark
- **2026-12-29 06:28 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/presence.ts:41 (LEAVES, used at register.tsx:4433) - class: a message that begins like a leave-taking but is about something else or a later time sets away as the person's own word, and with the mandate on the teamlead may accept and merge at once while they sit there; examples that match: "ушла на ревью задача K3", "Ушёл на прод старый конфиг, верни", "I'm leaving for you the choice of the name", "I'm away for a week from Monday, plan for it". The tail after for/bis/до/на is not looked at. ran: the regex copied into node, all four true. Edge: needs the mandate on, and the next message ends it
- **2026-12-29 06:28 · Sascha** — hunt report: 4 findings, all change, 2 of them blockers, as notes on 3YBZEQ | read whole: core/away, internal/cli/mandate.go, away.go, web_away.go, web_summary.go, core/journal/journal.go and summary.go, core/web/away.go, AwayPanel.svelte, away.ts, land.sh, mandate_test.go, web_away_test.go; only the change and the code around it: core/gate, core/move, flow.go, roles.go, roles_tests.go, web.go, web_source.go, tickets.go, setfields.go, root.go, phone.go, register.tsx, texts.ts, the TUI, the skills, the other Svelte files; not read: core/web/ui/dist, shipped.sha256, README.md, docs/*.md, core/away/away_test.go | not checked: that the cockpit host merges the env it is given instead of replacing it (no type for it in the repository); that dist was built from this source; the test suite was not run; the start context showed me the two commit subjects and a line of the worker command, so I knew roughly what the change is for
- **2026-12-29 06:29 · Sascha** — hunt report, addition: since then also read: core/away/away_test.go whole, the change in README.md, docs/ and shipped.sha256 (the hashes of all SKILL.md and of presence.ts are listed); dist holds the new texts of the page, its code was not read. No further finding. The large files (register.tsx, tickets.go, roles.go, web.go, tui/view.go, texts.ts) were read around the change, not whole
- **2026-12-29 06:29 · Sascha** — bughunt: done at ed840089a - first hunt, 4 findings (4 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: README.md core/away/away.go core/away/away_test.go core/gate/gate.go core/journal/journal.go core/mod/builtin/jaira-cockpit/hooks/presence.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/move/move.go core/release/notes/3YBZEQ.md core/role/builtin/jaira-dispatcher/SKILL.md core/role/builtin/jaira-role-pr/SKILL.md core/role/builtin/jaira-teamlead/SKILL.md core/role/builtin/jaira-worker/SKILL.md core/shipped/shipped.sha256 core/ticket/schema.go core/web/away.go core/web/phone.go core/web/ui/dist/assets/index-CSIcC3UF.css core/web/ui/dist/assets/index-nRGnvrKj.js core/web/ui/dist/index.html core/web/ui/src/entities/ticket/model/types.ts core/web/ui/src/entities/ticket/ui/BoardCard.svelte core/web/ui/src/entities/ticket/ui/TicketCard.svelte core/web/ui/src/features/set-away/model/away.test.ts core/web/ui/src/features/set-away/model/away.ts core/web/ui/src/features/set-away/model/types.ts core/web/ui/src/features/set-away/ui/AwayPanel.svelte core/web/ui/src/pages/waiting/model/summary.ts core/web/ui/src/widgets/ticket-details/ui/TicketDetails.svelte core/web/web.go docs/COMMANDS.md docs/PHONE.md internal/cli/away.go internal/cli/flow.go internal/cli/mandate.go internal/cli/mandate_test.go internal/cli/roles.go internal/cli/roles_tests.go internal/cli/root.go internal/cli/setfields.go internal/cli/tickets.go internal/cli/web.go internal/cli/web_away.go internal/cli/web_away_test.go internal/cli/web_source.go internal/cli/web_summary.go internal/tui/lanefocus.go internal/tui/view.go
- **2026-12-29 06:30 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-29 06:41 · Sascha** — waiting: page build and tests of the fix (heavy queue) since 06:41; fixed at the cause: a --force move is never the mandate's, an unassigned ticket is not claimed under it, the mandate is asked again as the move is written and the journal line follows at once, an away sentence may only end in a time of day
- **2026-12-29 10:35 · Sascha** — in-progress: the four bughunt findings are fixed at their cause. Tests: TestOnlyTheMandateMarksATicket runs every caller with --force; TestTheMandateLetsNothingUnfinishedThrough has nobody's ticket; board.test.ts 'only a message of the person that begins by leaving' has the hunter's sentences. The return race has no test of its own: the mandate is asked again inside the write (core/move/move.go) and the journal line follows before the hooks. Cockpit suite: 1369 pass, 5 fail; two were button lists that lacked the new button (fixed, blocks rerun green), three were 5 s time limits under load, which the version before this ticket hits as well (block 'waiting for you' afterwards 89 of 89).
- **2026-12-29 10:35 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-29 10:37 · Sascha** — waiting: page build and tests after merging master with v0.8.8 (heavy queue) since 10:37
