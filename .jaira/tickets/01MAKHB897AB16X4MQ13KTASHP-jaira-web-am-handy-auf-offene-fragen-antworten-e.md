---
id: 01MAKHB897AB16X4MQ13KTASHP
title: "jaira web: am Handy auf offene Fragen antworten, Explain und Discuss zum Ticket, vom Cockpit ausgefuehrt"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Person beantwortet am Handy alles, was im Cockpit unter 'Waiting for you' steht, und die Antwort kommt dort an, wo sie vom Rechner aus ankaeme."
context: |-
  Offene Fragen aus den Chats ('Waiting for you') sieht und beantwortet man nur im Cockpit am Rechner. Wer unterwegs ist, haelt damit die Agenten auf.
  Entschieden von Alex am 2026-12-24:
  - Die Seite weiss nichts selbst: sie legt eine Bitte ab, ein offenes Cockpit fuehrt sie mit seinem eigenen Code aus und schreibt die Antwort zurueck, die Seite zeigt sie. So wie Execute heute (KZ1CGZ).
  - Bitten und ihre Antworten gibt es nur nach Face ID (Sitzung aus KZ1CGZ, core/phone); ohne laufendes Cockpit sagt die Seite das.
  - Teil von Release 0.7.0. Reihenfolge: erst Uebersetzen/Erklaeren samt Weg, dann Antworten, dann Overview; alle drei aendern register.tsx und core/web.
  Was es gibt: das Fenster ASKS und die Antwort an die fragende Session in core/mod/builtin/jaira-cockpit/hooks/register.tsx und asks.ts; die Fragen liegen als Dateien in ~/.jaira/questions; openChat() startet Explain und Discuss zum ganzen Ticket.
  Abgrenzung: PB664F (Berk) ist fuer PMs ohne Cockpit und schreibt nur eine Notiz. Hier fuehrt das Cockpit aus.
  Eine Antwort startet Arbeit von Agenten, deshalb ein eigenes Ticket nach dem lesenden.
definition-of-done: "Die Seite listet die offenen Fragen des Projekts wie das Cockpit: Frage, Text dazu, Optionen als Knoepfe, die empfohlene erkennbar; Test"
tags:
  - web
  - cockpit
blocked-by: []
related:
  - 01M6H737KDSDZK78K4KRPB664F
follows: 01MAJKK1Q0EMA70YNV2QKZ1CGZ
commits: []
created-at: 2026-12-24T08:05:42Z
updated-at: 2026-12-24T13:06:05Z
updated-by: Sascha
claimed-by: NVV6MG-2365730
claimed-at: 2026-12-24T11:49:58Z
outcome-what: "Die entsperrte Seite /waiting zeigt die offenen Fragen der Chats, schickt eine Option oder eigenen Text unterschrieben ans Cockpit und startet Explain all und Discuss zum Ticket; das Cockpit fuehrt alles mit dem Code seines Fensters aus und sagt der Seite, was daraus wurde."
outcome-why: Fragen aus den Chats liessen sich nur am Rechner beantworten; unterwegs standen die Agenten still.
outcome-resolves: "DoD 1-7 mit Tests und Doku; 7 bughunt-Befunde und die Endlosabfrage behoben. Offen fuer eine Person: DoD 8 am echten Handy."
review-summary: "none"
round: 4
back-from: testing
back-by: lane
back-count: 2
review-gaps: "none: leftOver liest die Frage aus Draft.on, kein zweiter Speicher"
test-verdict: "fail: Tests gruen (core/phone, core/web, core/release, core/mod, Seite 0 fail; Cockpit 186+58, internal/cli Phone|Ask|Web vor dem Merge), aber getippte Worte gehen noch verloren, siehe hunt-verdict"
hunt-verdict: "fail: bughunt done at 4f08211af, 1 change: begonnene Antwort verschwindet wortlos, wenn die Frage die Liste verlaesst oder neu formuliert wird"
---

# jaira web: am Handy auf offene Fragen antworten, Explain und Discuss zum Ticket, vom Cockpit ausgefuehrt

## Definition of Done

- [x] Die Seite listet die offenen Fragen des Projekts wie das Cockpit: Frage, Text dazu, Optionen als Knoepfe, die empfohlene erkennbar; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': 'the open questions, as the pane lists them'; core/web/ui/src/pages/waiting/model/question.test.ts; ui/QuestionCard.svelte
- [x] Eine Option oder ein eigener Text geht den Weg des Cockpits: Antwort an die fragende Session, 'answer:' am Ticket, Frage erledigt; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': 'goes to the session that asked, onto the ticket, and off the list'
- [x] Jede Antwort ist unterschrieben, gilt einmal und nur fuer die Frage, wie sie angezeigt wurde; am Rechner schon beantwortet: nichts geschieht und die Seite sagt es; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': 'nothing is done, and the phone hears why'; question.test.ts 'what is signed is the question as shown'; core/phone/ask_test.go (Unterschrift, einmal)
- [x] Explain und Discuss zum ganzen Ticket starten vom Handy denselben Chat wie der Knopf im Cockpit, und die Seite sagt, was daraus wurde; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': 'opens the chat the button in the cockpit opens', 'without Herdr', 'a chat that does not open'
- [x] Ist die fragende Session zu, sagt die Seite, wohin die Antwort ging; keine Antwort geht still verloren; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': 'that session closed', 'no session takes it'
- [x] docs/PHONE.md und core/release/notes/<ID>.md beschreiben das Antworten
  proof: docs/PHONE.md 'The questions of your chats'; core/release/notes/KTASHP.md
- [x] Eingaben: leere Antwort, sehr langer Text, Sonderzeichen und Zeilenumbrueche, Frage ohne Ticket und ohne Optionen, zwei gleichzeitige Antworten auf dieselbe Frage: genau eine zaehlt, die andere sagt warum nicht; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'answering and chats from a phone': vier Antwortarten (Option, Zahl, eigene Worte, 20000 Zeichen), 'a question on no ticket and without options', 'two answers at once', 'two questions on one ticket', 'a list longer than any command line', 'an empty answer'
- [ ] seen by a person: am echten Handy eine offene Frage beantworten und Discuss oder Explain druecken; die Seite sagt, was daraus wurde

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] Cockpit: die Frage, wie sie das Handy zeigt und unterschreibt (asks.ts), und reach() sagt, wohin eine Antwort ging
- [x] Cockpit: neue Bitten questions, answer, explain-ticket, discuss in phoneAnswer; Tests in board.test.ts
- [x] Seite: Liste der Fragen mit Optionen, eigenem Text und Ausgang; Explain und Discuss auf der Karte; Wartezeiten fuer Bitten, die etwas ausloesen; Tests, Build
- [x] docs/PHONE.md, README falls betroffen, Release-Note

## Progress
- **2026-12-24 11:49 · Sascha** — teamlead 2026-12-24, rules on this server: stacked on feat/p2kee6 (projects, one phone for all), which is still in its loop: read the notes of 362RRT, P0HR0G and P2KEE6 first and merge feat/p2kee6 in again when it gets commits. The blocker 362RRT was taken off on purpose: its code is reviewed and in this branch, only the person's try is open. Push to origin (the fork) after every commit, never to upstream; no pull request. Only tests of what the change touches (nice -n 10 go test -p 2, TMPDIR=$HOME/.cache/go-tmp); ./internal/cli, -race and anything whole only through 'heavy go test ...', never as a test binary built under another name (XP80GG: it restarts itself without end); after a run look with pgrep for leftovers of your own. The live page is the user service jaira-web on port 7420 behind tailscale 443, the preview is jaira-web-preview on 7421: leave both alone, own port and own JAIRA_HOME for tests. The real files in ~/.jaira/questions are the person's: test on copies. Never install into ~/.local/bin.
- **2026-12-24 11:50 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 11:54 · Sascha** — Entscheidungen des Workers (offen fuer Widerspruch): 1) Fragenliste, Antwort, Explain und Discuss sind neue Arten der Bitte aus 362RRT, keine neue Schlange: Unterschrift, einmal und Projekt pruefen core/phone schon. 2) Unterschrieben wird die Frage selbst, wie angezeigt (Text, Optionen, Ticket, Zeit), nicht nur ihre Nummer; das Cockpit vergleicht sie mit der offenen. 3) Am Handy waehlt ein Tippen auf eine Option sie nur aus, 'Send answer' schickt sie: ein Fingertipp beim Scrollen soll keine Agenten starten, und zuruecknehmen geht nicht. 4) Discuss gibt es am Handy nur, wo das Cockpit es zeigt: am Ticket mit offener Frage; Explain an jedem. Das Gespraech selbst laeuft im Tab am Rechner. 5) Eine Bitte, die etwas ausloest, meldet erst nach 75 s 'kein Cockpit': jaira gibt sie bis 60 s noch aus, vorher waere die Meldung falsch. 6) $.prompt.submit kehrt erst zurueck, wenn die Sitzung frei ist: das Handy wartet darauf hoechstens 5 s.
- **2026-12-24 12:09 · Sascha** — Tests des Cockpits laufen hier unter Last in die 5-s-Grenze je Test; in einer Kopie mit test(name, { timeoutMs: 60_000 }, body) und nur den betroffenen describe-Bloecken sind sie gruen (166).
- **2026-12-24 12:09 · Sascha** — critique: core/mod/builtin/jaira-cockpit/hooks/texts.ts: phoneAskSent sagt wortgleich, was askSent schon sagt - askSent nehmen; hooks/asks.ts: shownAsk braucht ausserhalb der Datei niemand - nicht exportieren
- **2026-12-24 12:12 · Sascha** — waiting: bug hunt (subagent) since 12:12, daneben Tests und ein Browser-Lauf
- **2026-12-24 12:21 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2568 (answerFromPhone -> settled -> asks.ts chosen()) and core/web/ui/src/pages/waiting/ui/QuestionCard.svelte - class: own words that are only a number are replaced by the option at that position, although the phone shows no option numbers and says "Sends: 2"; example: "How many workers?", options "1 worker (Recommended)" / "3 workers", typed "2" -> the asking session gets "3 workers", and ticket and record say so too; the page only says "Your answer went to the session that asked". chosen() is older, but the phone reaches it with typed text it promises to send as shown, so change; the test "its number" pins this mapping; ran: scratch test in a copy of the mod (claude plugin test), w.sent = "MG677R Merge today?: 3 workers"
- **2026-12-24 12:21 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2600 (overheard) - class: it collects every message that names the ticket, not those of its own press, so concurrent presses on one ticket hear each other; also in chatFromPhone, which listens up to two minutes and turns any foreign fail() on that ticket into "failed"; example: two questions on MG677R answered together, only the note of the first hangs -> both answers tell the phone "Look on MG677R whether your answer is there", though the second was noted; ran: scratch test in a copy of the mod (claude plugin test); the chat case: read
- **2026-12-24 12:21 · Sascha** — bughunt: change: core/web/ui/src/pages/waiting/ui/WaitingPage.svelte:67 (load -> askQuestions) with model/ask.ts settled() - class: the minute timer files an ask while the page is hidden, but look() does not run then, so no cockpit takes it and its age counts on; example: desktop tab hidden for some minutes, or a phone locked with the ask on its way; back after more than 20 s -> red "No cockpit took it. Open a Claude Code session..." although a cockpit is open, until the next minute; ran: node, settled(inReach(questions ask of age 50 s), waiting) = failed; the timer path: read
- **2026-12-24 12:21 · Sascha** — bughunt: change: core/web/ui/src/pages/waiting/ui/WaitingPage.svelte:181 (ask, catch) - class: a send that failed on the way is shown as plainly failed also for the kinds that start something (answer, explain-ticket, discuss); settled() warns "it may have been done all the same", this path does not; example: the POST is stored but its reply is lost or takes over 10 s (AbortSignal.timeout in api/phone.ts) -> only the browser error text, the button works again, a second Explain all opens a second chat; a second answer is refused by the cockpit; read
- **2026-12-24 12:21 · Sascha** — bughunt: change: core/web/ui/src/pages/waiting/ui/QuestionCard.svelte:11 (picked, typed) - class: a question that is asked again with another body or other options keeps its key (askKey: thread, question, askedAt; filed() keeps askedAt), so the minute refresh swaps the text under a pick already made, without a word; Send then signs the new text, so the cockpit check isAsShown passes; the decision form stops exactly this with isChanged (model/decide.ts carried); example: "Yes" picked under body "CI is green", refresh brings "CI is red", "Yes" stays pressed and is sent; read
- **2026-12-24 12:21 · Sascha** — bughunt: change: core/web/ui/src/pages/waiting/ui/WaitingPage.svelte:177 (ask) and :125 (readSession) - class: Send on a session that has just ended drops the answer without a word: readSession empties asks, questions and sentAnswers, the cards go and the typed text with them; Execute says "The page is locked; unlock it" in the same case and keeps the words; example: a long answer typed as the 12 hours end, Send pressed -> cards gone, nothing sent, nothing said; read
- **2026-12-24 12:21 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2558 (questionsForPhone, handed over by answerPhone) - class: the whole question list is one --answer= argument, bodies unlimited; past the limit for one argument (128 KiB on Linux, about 32k characters for the command line on Windows) no question reaches the phone at all, only "the cockpit had an answer and could not hand it over"; example: on Windows some fifteen questions with 2 KB of text each; ran: /bin/true "--answer=<131100 x>" (exit 126, Argument list too long); Windows: read
- **2026-12-24 12:21 · Sascha** — hunt report: 7 findings, all change, 1 blocker, as notes on KTASHP | read whole: asks.ts, threads.ts, the page (WaitingPage, WaitingCard, QuestionCard, ask.ts, question.ts), core/phone ask/store/verify, core/web/phone.go, docs/PHONE.md diff; register.tsx only the phone, question, chat and note parts with what they call, not all 4590 lines; texts.ts, README and board.test.ts as a diff; dist only as build output, not read | not frame-free: I had opened the whole ticket (goal, notes) before I read the role; not confirmed: a prompt the engine refuses later than WOKEN_MS (5 s) after an answer went into this session - the phone was told it is read there and nothing corrects it (reachOne), but I could not make the engine do that; not tried in a real browser or on a phone
- **2026-12-24 12:21 · Sascha** — bughunt: done at 68e0dadf0 - 7 findings (7 change, 1 of them a blocker, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/asks.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/threads.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/KTASHP.md core/web/ui/dist/assets/index-BRjhH0Ki.js core/web/ui/dist/assets/index-DMGNj4lm.css core/web/ui/dist/assets/index-DNoXBmYd.js core/web/ui/dist/assets/index-DeXi5waq.js core/web/ui/dist/index.html core/web/ui/src/pages/waiting/model/ask.test.ts core/web/ui/src/pages/waiting/model/ask.ts core/web/ui/src/pages/waiting/model/question.test.ts core/web/ui/src/pages/waiting/model/question.ts core/web/ui/src/pages/waiting/ui/QuestionCard.svelte core/web/ui/src/pages/waiting/ui/WaitingCard.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte docs/PHONE.md
- **2026-12-24 12:22 · Sascha** — testing: zurueck: 7 bughunt-Befunde, dazu selbst gefunden: Endlosabfrage der Fragenliste (WaitingPage.svelte, setInterval-Effekt); die Ausgaben von Explain und Discuss auf der Karte sind nicht unterscheidbar
- **2026-12-24 12:23 · Sascha** — teamlead 2026-12-24, new rule for the queue: 'heavy' only for whole suites, landings and -race runs of whole packages. A run with at most 2 processes (go test -p 2 with -run, core/web, core/phone, page tests) goes directly with 'nice -n 10' while the load is below 10 (uptime); above that wait or use heavy. Take small runs that wait in heavy now out and start them directly.
- **2026-12-24 12:30 · Sascha** — waiting: Cockpit-Tests und heavy go test ./internal/cli (Phone|Ask|Web) im Hintergrund since 12:30; alle 7 bughunt-Befunde und die Endlosabfrage sind im Arbeitsbaum behoben, noch nicht committet
- **2026-12-24 12:57 · Sascha** — Runde 2: alle 7 bughunt-Befunde behoben. 1) Vom Handy zaehlt jede Antwort wortwoertlich, eine Zahl wird nicht zur Option. 2) Kein Mithoeren mehr: openChat und die Notiz melden ihrem eigenen Druck. 3) Fragenliste nur bei sichtbarer Seite, nach der Rueckkehr neu. 4) http.ts trennt Refused von 'nicht erreicht'. 5) Entwurf merkt sich die Frage, wie sie stand. 6) Entwurf ueberlebt Lock, die Seite sagt, dass nichts ging. 7) Antworten des Cockpits gehen per stdin (--answer=-). Dazu die Endlosabfrage. Bekannte Grenze: verweigert die Sitzung den Text spaeter als 5 s, weiss das Handy nichts davon.
- **2026-12-24 12:58 · Sascha** — waiting: bug hunt Runde 2 (subagent) since 12:58
- **2026-12-24 13:02 · Sascha** — bughunt: change: core/web/ui/src/pages/waiting/ui/WaitingPage.svelte:199 (put, delete drafts[key]) - class: an answer begun is deleted without a word when its question leaves the list or comes back under another key while the person types; isChanged only covers a new body or options, not a new question text, since askKey holds the text (threads.ts file() rewords an unwritten question on its thread); examples: "Merge now?" becomes "Merge now, CI is red?" at the minute refresh -> the typed text is gone and an empty card stands there; the question is answered at the computer meanwhile -> card and words go and the page does not say why (the list "gone" holds only what was sent); ran: node script with file(), listedAsks(), draftOf/drafted and the pruning of put() copied from line 198-199: draft typed "a long answer" -> typed ""; the case answered at the computer: read
- **2026-12-24 13:02 · Sascha** — hunt report: 1 finding, change, no blocker, as a note on KTASHP | follow-up hunt: read as a diff since 68e0dadf0 with the functions around it: register.tsx, texts.ts, threads.ts, board.test.ts, the page (WaitingPage, WaitingCard, QuestionCard, ask.ts, question.ts), docs/PHONE.md; new to the change, read whole: http.ts, internal/cli/web_phone.go; api/index.ts and web_phone_test.go only as a diff, internal/cli not as a whole package, dist only checked to hold the new text | not frame-free: the whole ticket (goal, notes) was opened before the role was read; no test suites run (load 32) and nothing tried in a browser or on a phone; that process.run takes stdin: read in the engine types, not run
- **2026-12-24 13:02 · Sascha** — bughunt: done at 4f08211af - 1 finding (1 change, 0 of them a blocker, 0 pre-existing) in 5 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/asks.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/threads.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/release/notes/KTASHP.md core/web/ui/dist/assets/index-BJVAnHkg.js core/web/ui/dist/assets/index-BRjhH0Ki.js core/web/ui/dist/assets/index-BmQZFp3C.css core/web/ui/dist/assets/index-DMGNj4lm.css core/web/ui/dist/assets/index-DNoXBmYd.js core/web/ui/dist/assets/index-DeXi5waq.js core/web/ui/dist/index.html core/web/ui/src/pages/waiting/model/ask.test.ts core/web/ui/src/pages/waiting/model/ask.ts core/web/ui/src/pages/waiting/model/question.test.ts core/web/ui/src/pages/waiting/model/question.ts core/web/ui/src/pages/waiting/ui/QuestionCard.svelte core/web/ui/src/pages/waiting/ui/WaitingCard.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte core/web/ui/src/shared/api/http.ts core/web/ui/src/shared/api/index.ts docs/PHONE.md internal/cli/web_phone.go internal/cli/web_phone_test.go
- **2026-12-24 13:03 · Sascha** — testing: class: getippte Worte verschwinden ohne ein Wort (Nachbar von Befund 6 der ersten Runde, darum zurueck); example: 'Merge now?' wird 'Merge now, CI is red?', Entwurf weg; fix: Entwuerfe verschwundener Fragen behalten und zeigen, Test ueber beide Faelle
- **2026-12-24 13:05 · Sascha** — Runde 3: Entwuerfe verschwundener oder umformulierter Fragen bleiben mit ihrer Frage auf der Seite stehen, bis 'Discard it' (leftOver in model/question.ts); ein angekommener Entwurf wird geleert. Gesehen im Headless-Chromium.
