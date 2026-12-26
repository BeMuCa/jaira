---
id: 01MASKQTK340K2E1SXJ0ZRAAR3
title: "jaira web: ein Ticket vom Handy oder ueber Tailscale anlegen, mit Face ID unterschrieben"
status: signoff
ready: true
creator: Sascha
goal: "Alex legt unterwegs am iPhone ein Ticket an, ohne Terminal und ohne den Teamlead."
context: |-
  Heute zeigt der Tab New ticket nur auf dem Rechner ein Formular, auf dem jaira web laeuft. Ueber --allow-host, also am Handy und am Laptop ueber Tailscale, liest die Seite nur.
  Grund: Ein Schreibzugriff von aussen braucht eine Unterschrift, und die gibt es bisher nur fuer Entscheidungen und Fragen (core/web/phone.go, signedPaths).
  Folge: Laeuft jaira web auf einem Server, ist das Formular fuer die Person kaum zu erreichen.
  Wunsch: Alex am 26.12.2026, Vorschlag des Teamleads zu CW2X0F.
definition-of-done: "Ein angemeldetes Handy legt ein Ticket an, mit Face ID unterschrieben; die Unterschrift deckt den ganzen Inhalt; Test"
tags:
  - web
blocked-by:
  - 01M6H72T3VH4CJ4NJBBACW2X0F
related:
  - 01MAMQKDEG6BDEZHVEKFCHNDPH
commits: []
created-at: 2026-12-26T16:42:58Z
updated-at: 2026-12-26T18:03:08Z
assignee: Sascha
updated-by: Sascha
claimed-by: NVV6MG-1124295
claimed-at: 2026-12-26T17:49:38Z
executed-by: opus-5-6 medium
outcome-what: "Neuer Weg POST /api/changes: ein registriertes Handy legt ein Ticket an oder aendert den Assignee, mit dem Sitzungsschluessel aus Face ID ueber den ganzen Inhalt unterschrieben (core/phone/change.go, core/web/phone.go). Die Formulare unter Board zeigen dort Unlock with Face ID; der Entwurf bleibt je Projekt im Browser, fuer alle Tabs derselbe."
outcome-why: "Ueber --allow-host las die Seite nur; unterwegs konnte Alex kein Ticket schreiben. Jede Aenderung zaehlt einmal: ihre Nummer bleibt einen Tag auf der Platte, so macht ein verlorener oder vom Browser wiederholter Versand kein zweites Ticket."
outcome-resolves: "Alex legt am iPhone unter Board, New ticket ein Ticket an, ohne Terminal, Teamlead oder Cockpit. Beide fix-now der Review behoben: ein gesendetes Formular ist immer leer, ein Lesefehler verschwindet nach dem naechsten guten Lesen."
review-summary: "Delta review from f25a5293e to 4d07cdab4. The whole change: a registered phone can now create a ticket and change the assignee of an open one in jaira web. Its Face ID session signs the kind, the full content, the number and the time of each change (POST /api/changes); jaira web checks that signature, files the number first so the same press is never carried out twice, and writes the ticket itself, with no cockpit. The form is kept in the browser per project, shared by all tabs. New since the last review: the page no longer drops a vanished tag or person from the draft while it is being sent, so a sent form is always emptied; and an error from reading the names disappears with the next good read."
round: 5
back-from: review
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: the number of a sent form is kept for 24 hours; a draft whose answer was lost and which is pressed again later than that makes a second ticket (docs/PHONE.md says "within a day")
  note: limit: two tabs typing in the same second: the last letter typed wins
hunt-verdict: "pass: stop-after-fix, no hunt in round 5"
test-verdict: "pass: core/phone, core/web, wintrap, role und 157 Seitentests gruen (internal/cli Web|Command|Doc in Runde 1, Go-Code seitdem gleich); Browserlauf mit virtuellem Face ID 24/24, darin beide fix-now; ganze Suite: noch nicht gelaufen; DoD 5 (iPhone) fuer die Person"
review-verdict: "accept: both fix-now points are closed in the code, no new defect in the delta; DoD 1-4 and 6 hold, DoD 5 (iPhone) is the person's; the whole test suite has not run yet"
review-round: 5
review-verdict-gaps: |-
  note: limit: the number of a sent form is kept for 24 hours; a draft whose answer was lost and which is pressed again later than that makes a second ticket (docs/PHONE.md says "within a day")
  note: limit: two tabs typing in the same second: the last letter typed wins
review-check: "1. cd ~/projects/.worktrees/jaira-zraar3 && N=\"$(tailscale status --json | jaira json get Self.DNSName)\" && go run ./cmd/jaira web --no-open --port 7421 --allow-host \"${N%.}\"  2. on the registered iPhone open https://<that name>:8443/ (tailscale serve already passes 8443 on to 7421), then Board, tab New ticket: the form shows, with the button \"Unlock with Face ID to create\"  3. type a title and reload the page: the title is still there  4. unlock with Face ID, fill in the rest and press Create ticket: the page says \"<ID> is created and sent.\" and the form is empty (this is a real ticket on the board; this step is DoD 5)  5. press Open <ID> and choose another assignee: \"Saved.\" appears  6. on the computer run jaira show <ID>: goal, context, definition of done and the new assignee are what you typed"
stop-after-fix: "true"
given-back: 0 before round 5
---

# jaira web: ein Ticket vom Handy oder ueber Tailscale anlegen, mit Face ID unterschrieben

## Definition of Done

- [x] Ein angemeldetes Handy legt ein Ticket an, mit Face ID unterschrieben; die Unterschrift deckt den ganzen Inhalt; Test
  proof: core/web/change_test.go TestAPhoneCreatesATicketAndGivesOneToSomebody, TestAChangeThatDoesNotHoldWritesNothing (every part of the ticket under the signature)
- [x] Ohne gueltige Unterschrift, doppelt oder veraltet geschickt: abgelehnt, nichts geschrieben; Test
  proof: core/phone/change_test.go TestAChangeWithoutAValidSignatureIsNotEvenRead, TestAChangeIsMadeOnce, TestAChangeUnderWayIsNotMadeBesideItself
- [x] Der getippte Text bleibt nach einem Fehler oder Neuladen stehen; Test
  proof: core/web/ui/src/features/write-ticket/model/draft.test.ts 'what was typed comes back after a reload, under the same number'; browser run with a virtual authenticator, see note
- [x] Auch der Assignee eines offenen Tickets laesst sich so aendern; Test
  proof: core/web/change_test.go TestAPhoneCreatesATicketAndGivesOneToSomebody (kind assign)
- [ ] seen by a person: am iPhone ein Ticket angelegt
- [x] docs/PHONE.md und core/release/notes/<ID>.md
  proof: docs/PHONE.md '## Write a ticket', core/release/notes/ZRAAR3.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-26 17:11 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-26 17:13 · Sascha** — Решения (worker 2026-12-26), открытых вопросов к человеку нет: 1) Подпись как у Execute: Face ID открывает сессию на 12 ч, её ключ подписывает каждое нажатие; отдельного Face ID на каждый тикет нет. 2) Пишет сам jaira web, без кокпита: POST /api/writes, префикс jaira-write-v2, payload {id,kind,body,at}; POST/PATCH /api/tickets через прокси остаются закрыты. 3) Номер нажатия живёт вместе с черновиком: потерянный ответ и повторное нажатие не создают второй тикет, сервер называет уже созданный. 4) Черновик лежит в localStorage браузера, по проекту. 5) CLAUDE.md/AGENTS.md переписал установленный jaira 0.7.1 (старее блока в репо) - в коммиты не беру.
- **2026-12-26 17:28 · Sascha** — Живой прогон: jaira web за HTTPS-прокси, headless Chrome с виртуальным Face ID, 17 проверок зелёные (регистрация, форма, перезагрузка, потерянный ответ, повтор запроса, assignee, Lock/Unlock на Waiting). Находка: Chrome сам повторяет POST, когда рвётся соединение; поэтому сервер на повтор того же текста отдаёт итог первого нажатия, и страница показывает его как успех. Адрес и префикс в итоге: POST /api/changes, jaira-change-v2 (не writes, как в первой заметке).
- **2026-12-26 17:29 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 17:29 · Sascha** — critique: core/web/ui/src/features/write-ticket/model/writer.svelte.ts: isAsked sagt nichts, was isSigned nicht schon sagt (beide werden im selben Aufruf gesetzt) - weg damit, undefined heisst: noch nicht gefragt
core/web/phone.go:18 errPhoneOnly sagt 'decides about tickets', der Pfad schreibt jetzt auch Tickets - Text anpassen
- **2026-12-26 17:29 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 17:32 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 17:32 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 17:32 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 17:32 · Sascha** — waiting: bug hunt (subagent) and internal/cli tests in the heavy queue since 17:32
- **2026-12-26 17:35 · Sascha** — bughunt: change: blocker: core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte:46 (the $effect that keeps the draft), triggered from :61 - class: two tabs of one project share one localStorage key and the last one to touch its own copy wins, without looking at what is stored, so typed text is lost; example: tab B has an empty New ticket open, tab A types a ticket, B is looked at again: load() assigns draft.ticket anew, the effect runs, keptAs is undefined and removeItem deletes A's draft; A is reloaded or dropped by the phone: the form is empty. By reading only, same cause: a tab still holding a draft another tab already sent stores it again under the used number; ran: jaira web on loopback, headless Chromium, two tabs, visibilitychange dispatched in B: kept 'typed in A' before, nothing after, A's title '' after reload
- **2026-12-26 17:35 · Sascha** — hunt report: 1 finding, 1 change (blocker), as a note on ZRAAR3 | read whole: core/phone, core/web/{phone,write,web,log}.go, internal/cli/{web,web_write}.go, ui entities/phone, features/write-ticket, shared/api/http.ts; read as a diff or in part: pages/waiting, pages/review, internal/cli/web_phone.go, docs; not read: the built ui/dist bundle, the other core/web files | not checked: a real iPhone/Safari, Windows file locking; no test suite run; the hunter had seen the whole ticket (jaira show) before the skill said not to, so its eyes were not fully fresh
- **2026-12-26 17:35 · Sascha** — bughunt: done at 7a20222b0 - 1 finding (1 change, 0 pre-existing) in 6 modules, first hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md README.md core/phone/change.go core/phone/change_test.go core/phone/phonetest/phonetest.go core/phone/verify.go core/release/notes/ZRAAR3.md core/web/change_test.go core/web/phone.go core/web/ui/dist/assets/index-BDU8-Ihz.js core/web/ui/dist/assets/index-DiyujzHh.js core/web/ui/dist/assets/index-i-SIY02l.js core/web/ui/dist/index.html core/web/ui/src/entities/phone/api/phone.ts core/web/ui/src/entities/phone/index.ts core/web/ui/src/entities/phone/model/passkey.test.ts core/web/ui/src/entities/phone/model/passkey.ts core/web/ui/src/entities/phone/model/phone.svelte.ts core/web/ui/src/entities/phone/model/types.ts core/web/ui/src/features/write-ticket/api/write.ts core/web/ui/src/features/write-ticket/model/draft.test.ts core/web/ui/src/features/write-ticket/model/draft.ts core/web/ui/src/features/write-ticket/model/types.ts core/web/ui/src/features/write-ticket/model/writer.svelte.ts core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte core/web/ui/src/features/write-ticket/ui/UnlockButton.svelte core/web/ui/src/pages/waiting/api/phone.ts core/web/ui/src/pages/waiting/model/ask.test.ts core/web/ui/src/pages/waiting/model/decide.test.ts core/web/ui/src/pages/waiting/model/decide.ts core/web/ui/src/pages/waiting/model/message.test.ts core/web/ui/src/pages/waiting/ui/DecideForm.svelte core/web/ui/src/pages/waiting/ui/PhoneBar.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/ui/src/shared/api/http.ts core/web/ui/src/shared/api/index.ts core/web/web.go core/web/web_test.go core/web/write.go docs/COMMANDS.md docs/PHONE.md internal/cli/web.go
- **2026-12-26 17:36 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 17:37 · Sascha** — Behoben an der Ursache: keeper in features/write-ticket/model/draft.ts. Ein Tab schreibt nur, was sich in ihm geaendert hat, und uebernimmt, was ein anderer schrieb (storage-Ereignis, Zurueckkehren, Neuladen). Rand, der bleibt: tippt jemand in zwei Tabs in derselben Sekunde, gilt das letzte.
- **2026-12-26 17:37 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 17:37 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 17:37 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 17:37 · Sascha** — waiting: bug hunt round 2 (subagent) since 17:37
- **2026-12-26 17:42 · Sascha** — bughunt: change: blocker: core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte:80 (catch/finally of submit; the skipped news is takeOver, :47) - class: what another tab writes while this one sends (busy, up to 60 s) is skipped and, when the send fails, never read again: load() on coming back is skipped too while busy; the next change of this tab's older draft then goes over it and the text typed elsewhere is lost, in the store and in the other tab; example: tab B took over A's draft, A sends, B types a goal, A's send fails: with kind 'unclear' draft.id = newId() (:94) overwrites it at once, without a key pressed; with a lost connection the next letter in A does. After a success takeOver does run (:78), only the failure path lacks it; ran: jaira web built from 001bf765f, headless Chromium, two tabs, A's POST held and then failed (409 unclear / connection reset, both injected): the goal typed in B is stored before, empty in the store and in B's form after, both cases
- **2026-12-26 17:42 · Sascha** — hunt report: 1 finding, 1 change (blocker), as a note on ZRAAR3 | read as a diff since 7a20222b0: write-ticket model/draft.ts, draft.test.ts, ui/NewTicketForm.svelte (with writer, write.ts, http.ts around them); no module read whole, the only new file is the built bundle | not checked: the built ui/dist bundle was run, not read; a real iPhone/Safari; the signed path itself (the failures were injected on loopback); no test suite run; the hunter saw the whole ticket (jaira show) before the skill said not to
- **2026-12-26 17:42 · Sascha** — bughunt: done at 001bf765f - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md README.md core/phone/change.go core/phone/change_test.go core/phone/phonetest/phonetest.go core/phone/verify.go core/release/notes/ZRAAR3.md core/web/change_test.go core/web/phone.go core/web/ui/dist/assets/index-BDU8-Ihz.js core/web/ui/dist/assets/index-DiyujzHh.js core/web/ui/dist/assets/index-DvSyXdQL.js core/web/ui/dist/assets/index-i-SIY02l.js core/web/ui/dist/index.html core/web/ui/src/entities/phone/api/phone.ts core/web/ui/src/entities/phone/index.ts core/web/ui/src/entities/phone/model/passkey.test.ts core/web/ui/src/entities/phone/model/passkey.ts core/web/ui/src/entities/phone/model/phone.svelte.ts core/web/ui/src/entities/phone/model/types.ts core/web/ui/src/features/write-ticket/api/write.ts core/web/ui/src/features/write-ticket/model/draft.test.ts core/web/ui/src/features/write-ticket/model/draft.ts core/web/ui/src/features/write-ticket/model/types.ts core/web/ui/src/features/write-ticket/model/writer.svelte.ts core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte core/web/ui/src/features/write-ticket/ui/UnlockButton.svelte core/web/ui/src/pages/waiting/api/phone.ts core/web/ui/src/pages/waiting/model/ask.test.ts core/web/ui/src/pages/waiting/model/decide.test.ts core/web/ui/src/pages/waiting/model/decide.ts core/web/ui/src/pages/waiting/model/message.test.ts core/web/ui/src/pages/waiting/ui/DecideForm.svelte core/web/ui/src/pages/waiting/ui/PhoneBar.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/ui/src/shared/api/http.ts core/web/ui/src/shared/api/index.ts core/web/web.go core/web/web_test.go core/web/write.go docs/COMMANDS.md docs/PHONE.md internal/cli/web.go
- **2026-12-26 17:42 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 17:43 · Sascha** — Behoben: ein Tab hoert dem anderen jetzt auch waehrend des Sendens zu; gesendet wird eine Kopie, geleert wird nur, was noch so dasteht wie gesendet. Browserlauf 21/21, darin beide Faelle: Senden scheitert und gelingt, waehrend der andere Tab tippt.
- **2026-12-26 17:43 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 17:44 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 17:44 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 17:44 · Sascha** — waiting: bug hunt round 3 (subagent) since 17:44
- **2026-12-26 17:48 · Sascha** — bughunt: change: core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte:79 (with load(), :59) - edge, not a blocker - class: the form is emptied after a success only while the draft still reads as sent, and the page itself changes the draft during a send, too: load() on coming back drops a tag or an assignee that is offered no more; example: a ticket with the tag foo is being sent, the page is looked at again and foo is gone from /api/form by then: 'ABC123 is created', but the title still stands in the form and in localStorage. Pressed again on the computer itself that is a second ticket; from a phone the used number should refuse it (by reading). Needs the option to vanish within the up to 60 s of one send, so rare; ran: jaira web built from HEAD on loopback, headless Chromium, POST held, visibilitychange dispatched, /api/form answered without the tag (injected): title 'typed in A' kept; same run with the tag still offered: form empty
- **2026-12-26 17:48 · Sascha** — hunt report: 1 finding, 1 change (edge, no blocker), as a note on ZRAAR3 | read as a diff since 001bf765f: write-ticket/ui/NewTicketForm.svelte, with draft.ts, writer, write.ts, http.ts, core/phone/change.go and core/web/write.go around it; no module read whole; the new built bundle not read, but a rebuild of the source gives it byte for byte. The fault of round 2 is gone: another tab typing while this one sends keeps its text on unclear, lost connection and success, and an idle second tab is emptied (4 of 4 in the browser) | not checked: a real iPhone/Safari; the signed path in the browser (answers were injected on loopback); no test suite run; the hunter saw the whole ticket (jaira show) before the skill said not to
- **2026-12-26 17:48 · Sascha** — bughunt: done at f25a5293e - 1 finding (1 change, 0 pre-existing) in 1 module, follow-up hunt; concurrency, error paths, input, permissions checked; files: AGENTS.md CLAUDE.md README.md core/phone/change.go core/phone/change_test.go core/phone/phonetest/phonetest.go core/phone/verify.go core/release/notes/ZRAAR3.md core/web/change_test.go core/web/phone.go core/web/ui/dist/assets/index-BDU8-Ihz.js core/web/ui/dist/assets/index-DiyujzHh.js core/web/ui/dist/assets/index-DrqXsMgk.js core/web/ui/dist/assets/index-DvSyXdQL.js core/web/ui/dist/assets/index-i-SIY02l.js core/web/ui/dist/index.html core/web/ui/src/entities/phone/api/phone.ts core/web/ui/src/entities/phone/index.ts core/web/ui/src/entities/phone/model/passkey.test.ts core/web/ui/src/entities/phone/model/passkey.ts core/web/ui/src/entities/phone/model/phone.svelte.ts core/web/ui/src/entities/phone/model/types.ts core/web/ui/src/features/write-ticket/api/write.ts core/web/ui/src/features/write-ticket/model/draft.test.ts core/web/ui/src/features/write-ticket/model/draft.ts core/web/ui/src/features/write-ticket/model/types.ts core/web/ui/src/features/write-ticket/model/writer.svelte.ts core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte core/web/ui/src/features/write-ticket/ui/UnlockButton.svelte core/web/ui/src/pages/waiting/api/phone.ts core/web/ui/src/pages/waiting/model/ask.test.ts core/web/ui/src/pages/waiting/model/decide.test.ts core/web/ui/src/pages/waiting/model/decide.ts core/web/ui/src/pages/waiting/model/message.test.ts core/web/ui/src/pages/waiting/ui/DecideForm.svelte core/web/ui/src/pages/waiting/ui/PhoneBar.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/ui/src/shared/api/http.ts core/web/ui/src/shared/api/index.ts core/web/web.go core/web/web_test.go core/web/write.go docs/COMMANDS.md docs/PHONE.md internal/cli/web.go
- **2026-12-26 17:48 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 17:49 · Sascha** — waiting: fresh review (run-lane.sh) since 17:49
- **2026-12-26 17:54 · Sascha** — review: done at f25a5293e
- **2026-12-26 17:54 · Sascha** — review: fix-now: 1) NewTicketForm.svelte:62 - offeredOnly only while not busy, and once more after a failed send, so a form that was sent is always emptied. 2) AssigneeSelect.svelte:33 - keep the load error in its own variable and empty it after a good load. Then rebuild core/web/ui/dist. No blocker; core/phone, core/web, core/release, internal/cli (Web|Phone), wintrap, role and 157 UI tests green, dist matches the sources.
- **2026-12-26 17:54 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-26 17:55 · Sascha** — stop-after-fix gesetzt: zwei fix-now-Punkte der Review, wenige Zeilen, kein Lock, kein Parser
- **2026-12-26 17:57 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 17:57 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 17:57 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 17:57 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 17:57 · Sascha** — waiting: fresh review of the fix (run-lane.sh) since 17:57
- **2026-12-26 18:00 · Sascha** — review: delta f25a5293e..4d07cdab4, both fix-now points fixed: 1) NewTicketForm.svelte fit() runs only while not busy and again after the send; 2) AssigneeSelect.svelte keeps the load error in unread and empties it after a good load. Green: core/phone, core/web, core/release, wintrap, role test, 157 UI tests; a rebuild gives core/web/ui/dist byte for byte. AGENTS.md and CLAUDE.md in the worktree are the older installed jaira's rewrite: do not commit them.
- **2026-12-26 18:00 · Sascha** — review: done at 4d07cdab4
- **2026-12-26 18:00 · Sascha** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-26 18:01 · Sascha** — report: registriertes Handy legt Tickets an und aendert den Assignee, unterschrieben, ohne Cockpit (POST /api/changes); Entwurf bleibt im Browser | signoff, context 315k of 1000k, cache warm 60 min | offen: DoD 5 am iPhone (https://claude.ai/artifact/F6aKs8bHgJeeNAJtsSMTcS); whole suite: not run yet; master ist weiter, Merge ohne Konflikt; Branch auf origin gepusht; AGENTS.md/CLAUDE.md im Worktree hat jaira 0.7.1 umgeschrieben, nicht committet
- **2026-12-26 18:03 · Sascha** — bughunt: change: core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte:58 (fit) with :84 (the emptying after a success) - edge, not a blocker - class: the busy guard only holds in the tab that sends; anything another tab of the project does to the shared draft by itself during the send still makes the sent form read as not sent; example: tab A sends a ticket with the tag foo, tab B holds the same draft and is looked at when /api/form no longer offers foo: B is not busy, its fit() drops the tag and stores the draft, A takes that over, and after 'is created' the title still stands in both tabs. Pressed again on the computer itself that is a second ticket; from a phone the used number should refuse it (by reading). Needs two tabs and a tag or person vanishing within one send (up to 60 s), so very rare; ran: node on the real draft.ts with two keepers on one store (tag offered: emptied; tag gone: not emptied); the Svelte wiring by reading only
- **2026-12-26 18:03 · Sascha** — hunt report: 1 finding, 1 change (edge, no blocker), as a note on ZRAAR3 | read as a diff since f25a5293e: write-ticket/ui/NewTicketForm.svelte and AssigneeSelect.svelte, with draft.ts, writer.svelte.ts, write.ts, http.ts around them; no module read whole; the new built bundle neither read nor rebuilt | not checked: a real iPhone/Safari; the finding in a browser; no test suite run; AGENTS.md and CLAUDE.md are changed but uncommitted in the worktree and drop newer lines of the jaira block; the hunter saw the whole ticket (jaira show) before the skill said not to
