---
id: 01MAEDCP4HME4110PWX62AYQY0
title: Offene Fragen stehen vollstaendig im Cockpit und ueberleben den Wechsel der Teamlead-Session
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Die Person sieht im Cockpit jede offene Frage mit allem, was sie zum Antworten braucht. Der Teamlead vergisst weder Fragen noch Antworten, auch nach einem Neustart, und das Ganze verbraucht weniger Token als heute."
context: |-
  Der Teamlead vergisst offene Fragen, sobald eine neue dazukommt, und der Person fehlt spaeter die Beschreibung dazu.
  Am 22.12.2026 gingen in einer Teamlead-Session drei offene Fragen in einer Stunde unter.
  Heute: das Fenster 'Waiting for you' (Taste q) im jaira-cockpit zeigt pro Frage nur eine Zeile und die Optionen. Haiku zieht sie nach jedem Zug aus der Antwort (core/mod/builtin/jaira-cockpit/hooks/threads.ts, classifyPrompt). Der Zusammenhang geht dabei verloren.
  Gespeichert wird pro Session (threadsKey in register.tsx). Ein neuer Teamlead startet mit leerer Liste, und das Modell selbst sieht die Liste nie.
  Idee von Alex 22.12.2026: der Teamlead schreibt eine Frage in festem Format, und ein Hook legt sie woertlich ab, mit allem, was er dazu zusammengetragen hat.
  Warum das spart: der Teamlead schreibt den Text ohnehin. Kopieren braucht kein Modell, nur die Kennzeichnung kostet ein paar Token.
  Vorschlag fuer das Format: Kopfzeile mit fester Marke, Ticket und Titel, dann Beschreibung, dann nummerierte Optionen. Klein halten.
  Der groesste Gewinn ist der Neustart: ueberlebt die Liste, kann der Teamlead taeglich frisch starten, statt bei jedem Zug rund 200k Token Kontext neu zu lesen.
  Im Plan klaeren: ob ein Hook auch Fragen aus AskUserQuestion mitlesen kann.
  Startet nach W4KK5T: beide aendern register.tsx.
definition-of-done: "Eine Frage im festen Format steht woertlich und vollstaendig im Cockpit: Titel, Ticket, Beschreibung, alle Optionen; ohne Modellaufruf fuer das Kopieren; Test (Entscheidung Alex 22.12.2026)"
tags:
  - cockpit
blocked-by: []
related:
  - 01M86HC8QKQYKNWGHCQ7CSQXKR
  - 01M8537VMKP5N8TJ2YC91M3X77
commits:
  - 4e79a74f277181a0d99e60396ff17760d0cd856d
created-at: 2026-12-22T08:20:22Z
updated-at: 2026-12-22T11:59:02Z
updated-by: Sascha
claimed-by: NX2CFP-650285
claimed-at: 2026-12-22T10:42:08Z
outcome-what: "Fragen im Block 'needs you: <TICKET> | <Frage>' und aus AskUserQuestion kopiert das Cockpit woertlich ohne Modell; Liste gilt pro Projekt mit Vergleich beim Schreiben; eine Antwort trifft genau die gesehene Frage und steht als answer:-Notiz am Ticket; jede Frage als JSON unter ~/.jaira/questions; Erinnerungszeile fuers Modell; Rolle, README, Release-Note, CI-Pin 2.1.355"
outcome-why: Offene Fragen gingen im Teamlead-Chat unter und starben mit der Session
outcome-resolves: "DoD 1-14, 16, 17 mit Tests belegt; alle 9 Funde des Bughunts behoben. Offen: Punkt 15, eine Person sieht das Fenster im Terminal"
review-summary: none
review-gaps: "replaced a private whitespace helper in asks.ts with board.ts oneLine; left the local cut() alone, threads.ts and digest.ts each keep their own unexported clip already"
test-verdict: "pass: mod suite on 2.1.355 870 green at 0742ba4d7; go vet, core/mod, core/release, core/shipped green; core/role green but for reap 'hangs', red under load on the base commit too. DoD 1-14 verified; 15 left for the person. Seen with real claude -p sessions: a block recorded whole, a second session reminded of it, two sessions at once both kept, an unwritable JAIRA_HOME leaves the question on the list"
hunt-verdict: "fail: bughunt at 0742ba4d7, 9 change (6 blocker): answers settle by thread number or text instead of the question seen, options and title misread"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Offene Fragen stehen vollstaendig im Cockpit und ueberleben den Wechsel der Teamlead-Session

## Definition of Done

- [x] Eine Frage im festen Format steht woertlich und vollstaendig im Cockpit: Titel, Ticket, Beschreibung, alle Optionen; ohne Modellaufruf fuer das Kopieren; Test (Entscheidung Alex 22.12.2026)
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'questions the teamlead writes, kept for the board (2AYQY0)' > 'stands whole in the pane after an agent's turn too, without a model call'; asks.ts questionsIn
- [x] Mehrere Fragen in einer Antwort werden einzeln abgelegt; Test
  proof: core/mod/builtin/jaira-cockpit/tests/asks.test.ts > 'several in one answer are taken one by one'; core/mod/builtin/jaira-cockpit/tests/board.test.ts 'questions the teamlead writes, kept for the board (2AYQY0)' > same test as item 1
- [x] Eine Frage ohne das Format geht nicht verloren: sie wird wie heute ueber Haiku erkannt; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'questions the teamlead writes, kept for the board (2AYQY0)' > 'the cheap model reads only the rest of the answer, and still finds a question in another form'
- [x] Fragen aus AskUserQuestion erscheinen ebenso, oder eine Notiz belegt, warum der Hook sie nicht sehen kann
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'questions the teamlead writes, kept for the board (2AYQY0)' > three AskUserQuestion / own tab tests; register.tsx dialog()
- [x] Offene Fragen und die letzten Antworten gelten fuer das Board, nicht fuer die Session: eine neue Teamlead-Session zeigt sie sofort; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'questions the teamlead writes, kept for the board (2AYQY0)' > 'a new session of the project shows them at once, with the last answers, and tells the model in one line'
- [x] Das Modell bekommt die offenen Fragen als eine kurze Zeile (Ticket und Titel), nur beim Start und wenn sich die Liste geaendert hat; Test
  proof: same test as item 5 (told once, then only on a change); 'a prompt that never entered did not tell the model'; 'no question: nothing is added to a prompt'
- [x] Eine Antwort zu einem Ticket steht danach als Notiz auf dem Ticket, auch wenn sie im Chat gegeben wurde; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'questions the teamlead writes, kept for the board (2AYQY0)' > 'an answer in the chat goes onto the ticket and into the record' (3 cases); 'a pick in the pane is noted'
- [x] Die Teamlead-Rolle beschreibt das Format in wenigen Zeilen
  proof: core/role/builtin/jaira-teamlead/SKILL.md 'A question in the chat has one form'
- [x] Token vorher und nachher gemessen und notiert: das Ablegen und Erinnern kostet im Alltag weniger, als es spart; sonst faellt die Erinnerungszeile weg
  proof: note 'Token gemessen'
- [x] Release-Note in core/release/notes/<ID>.md
  proof: core/release/notes/2AYQY0.md
- [x] Jede Frage an die Person und ihre Entscheidung wird dauerhaft unter ~/.jaira abgelegt, ohne Modellaufruf: Zeit, Board, Ticket, volle Frage, Optionen, Empfehlung, Antwort, Wartezeit; Test (Entscheidung Alex 22.12.2026)
  proof: core/mod/builtin/jaira-cockpit/tests/asks.test.ts > 'the record holds the question whole, the choice against the recommendation, and the wait'; core/mod/builtin/jaira-cockpit/tests/board.test.ts 'questions the teamlead writes, kept for the board (2AYQY0)' > records() in the answer, dialog and own-question tests
- [x] Der Teamlead kann diese Ablage auf Wunsch auswerten: was oft gefragt wird, wo die Empfehlung nicht gewaehlt wurde, was lange offen blieb; er schlaegt daraus Verbesserungen vor und aendert nichts von selbst (Entscheidung Alex 22.12.2026)
  proof: core/role/builtin/jaira-teamlead/SKILL.md 'What the questions so far say'
- [x] Akzeptanzregel fuer das Format: eine Zeile zu viel in der Frage ist besser als eine verlorene; Test mit CRLF, Codeblock, fehlenden Optionen, Liste in der Beschreibung
  proof: core/mod/builtin/jaira-cockpit/tests/asks.test.ts > 'a question written in the fixed form (2AYQY0)': CRLF, code block, no options, list in the description, 'no line is lost'
- [x] Zwei Sessions, die gleichzeitig Fragen ablegen oder beantworten, ueberschreiben sich nicht; Test
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts 'questions the teamlead writes, kept for the board (2AYQY0)' > 'two sessions writing at once: neither question is lost'; 'what another session answered leaves this one's pane within the minute'
- [ ] seen by a person: das Fenster 'Waiting for you' (Taste q) zeigt im Terminal eine Frage mit Beschreibung und Optionen lesbar, auch nach einem Neustart der Session
- [x] Eine Antwort trifft genau die Frage, die die Person sah (Thread, Text und Zeitpunkt); ist sie inzwischen weg oder ersetzt, geht nichts in die Session und die Person erfaehrt es; Test fuer Klick, Chat und Dialog
  proof: core/mod/builtin/jaira-cockpit/tests/board.test.ts > 'a pick on a question gone/replaced by now answers nothing and says so', 'the chat's answer to a question gone/replaced while the model was asked is no other question's', 'AskUserQuestion answers its own question, not another ticket's in the same words'
- [x] Akzeptanzregel Optionen: nur die nummerierte Liste mit '(Recommended)' wird zu Knoepfen; ohne diese Marke bleibt die Liste woertlich im Text. Ein fehlender Knopf ist besser als ein falscher; Test
  proof: core/mod/builtin/jaira-cockpit/tests/asks.test.ts > 'a list after the options is description', 'a list that recommends nothing is description', 'a list before the options is description'

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] read the parser, the pane and threads store (threads.ts, register.tsx change/keepThreads/enter)
- [x] asks.ts: parse the 'needs you:' block (ticket, title, description, options), reminder line, archive record; unit tests
- [x] threads.ts: written questions as threads, session tag, answer kept on settling; Haiku answers carry the person's words
- [x] register.tsx: one list per project in the store, compare-and-set; old per-session list imported
- [x] register.tsx: file blocks of every answer, AskUserQuestion via tool.call, answer noted on the ticket
- [x] register.tsx: ~/.jaira/questions archive; reminder line on the next prompt; pane shows description and answer
- [x] teamlead role: the format and reading the archive; release note
- [x] measure tokens before/after, note them; run the suite on 2.1.329 and the installed version

## Progress
- **2026-12-22 08:38 · Sascha** — Entscheidung Alex 22.12.2026: Fragen und Entscheidungen bleiben in ~/.jaira erhalten, damit der Teamlead spaeter sieht, was man an Regeln und Rollen verbessern kann. Nicht ins Repo und nicht committen: darin kann Privates stehen. Auswerten nur auf Wunsch, nicht bei jedem Zug, damit es keine Token kostet.
- **2026-12-22 10:41 · Sascha** — Teamlead 22.12.2026: gestartet, waehrend W4KK5T noch in signoff steht (Entscheidung Alex: Abnahme nicht abwarten). feat/2ayqy0 setzt auf feat/w4kk5t (914cdc29e) auf; dessen Commits gehoeren nicht zu diesem Ticket. Kommt W4KK5T zurueck, den Parent-Branch hineinmergen. Aus MB7WNH: die Pflichtzeile 'needs you:' haette 5 von 6 uebersehenen Fragen gefangen, der Ticketstand keine, weil Worker das Feld question oft nicht setzten. Das Format der Fragen soll deshalb auf dieser Zeile aufbauen und keine zweite Regel daneben stellen. Einen Vorarbeiter (XT42NY) nicht voraussetzen, sein Bau ist offen.
- **2026-12-22 10:42 · Sascha** — parent session: uds:/run/user/1000/cc-socks/1003991.sock
- **2026-12-22 10:51 · Sascha** — Plan-Entscheidungen: Format = die vorhandene Zeile 'needs you: <TICKET> | <Titel>', darunter Beschreibung, dann nummerierte Optionen; kein zweites Format. Eine Liste pro Projekt im Store, geschrieben mit ifVersion. Archiv: eine JSON-Datei pro Frage unter ~/.jaira/questions/<Monat>/, damit zwei Sessions sich nie in die Quere kommen. Antworten als 'answer:'-Notiz, nicht 'decision:' - die liest das Cockpit als Entscheidung zu einer Erklaerung. AskUserQuestion ist als tool.call lesbar, Antwort steht im Ergebnis. Der Hook sieht nur den letzten Text eines Zuges (turn.complete answer).
- **2026-12-22 11:10 · Sascha** — Token gemessen (Zeichen/4, Antwort mit drei Fragen, 1987 Zeichen; Schaetzung, keine echte Abrechnung). Haiku-Prompt des Zuges: vorher ~784, nachher ~294 Token, weil der Fragenblock nicht mehr hineingeht. Drei offene Fragen kosten Haiku in jedem weiteren Zug ~61 Token, wie bisher. Neu im Hauptmodell: Erinnerungszeile ~26 Token bei einer, ~44 bei drei Fragen, nur bei geaenderter Liste; Rolle ~340 Token einmal pro Session. Bei 20 Aenderungen am Tag also unter 1500 Token gegen rund 200k Kontext, den ein frischer Start nicht mehr mitschleppt. Die Zeile bleibt.
- **2026-12-22 11:11 · Sascha** — Grenzen: turn.complete gibt nur den letzten Text eines Zuges; ein Block vor einem Tool-Aufruf wird nicht gesehen, darum sagt die Rolle 'am Ende der Antwort'. Wartezeit bei der Frage eines Tickets (Feld question) rechnet ab updated_at, einen eigenen Zeitpunkt hat das Feld nicht. Antworten stehen als Notiz auf dem Ticket und damit im Ref: Worte der Person bis 500 Zeichen.
- **2026-12-22 11:36 · Sascha** — CI-Pin auf 2.1.355 angehoben: 2.1.329 kennt keine Versionen im Store; dort schreibt das Cockpit ohne Vergleich (alle neuen Tests gruen bis auf 'two sessions writing at once'). Ganze Suite auf 2.1.355 gruen, ausser Timeouts (5 s) bei Last ueber 30; 'a worker that stands still' braucht dann auf altem und neuem Stand gleich lang (3,2-5,0 s).
- **2026-12-22 11:49 · Sascha** — testing: note: elsewhere: core/role TestReapTearsDownWhatTheSetupBuilt/hangs ist bei hoher Last rot (Grenze 20 s, gemessen 22-45 s); auf 914cdc29e ohne diese Aenderung genauso rot. Nicht von diesem Ticket.
- **2026-12-22 11:49 · Sascha** — waiting: bug hunt (subagent) since 12:49
- **2026-12-22 11:51 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/asks.ts:129 - class: eine Option, deren Text selbst eine Zahl ist, wird als Nummer der Option gelesen (chosen() prueft die Nummer vor dem gleichen Text; gilt fuer Klick im Fenster, AskUserQuestion und Chat); example: Optionen 2 / 3 / 5, die Person waehlt '3': die Session bekommt 3, Ticket-Notiz und Archiv sagen 5; ran: Scratch-Test in Kopie des Plugins, claude plugin test . -> 'answer: How many rounds? -> 5', im Dialog '-> 5 - c' statt '3 - b'
- **2026-12-22 11:52 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2548 - class: die Antwort eines AskUserQuestion-Dialogs wird nur ueber den Fragetext zugeordnet, nicht ueber Ticket oder Thread; jede offene written-Frage des Projekts mit gleichem Text gilt als beantwortet, auch die einer anderen Session; example: offen 'K7P2QX | Merge now?', der Dialog fragt 'Merge now?' zu MG677R, Antwort Yes: auch K7P2QX bekommt 'answer: Merge now? -> Yes' und verschwindet aus der Liste; ran: Scratch-Test, claude plugin test . -> Notiz auf beiden Tickets
- **2026-12-22 11:52 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:2770 - class: eine Antwort trifft die Thread-Nummer, nicht die Frage, die die Person sah; die Liste ist jetzt pro Projekt und bis zu 60 s alt (auch dismissAsk 2776, fileTurn 2474, classify 2504 nach dem Haiku-Aufruf). answerAsk schickt ausserdem immer in die Session (2769), auch wenn die Frage schon weg ist; example 1: Session B stellt auf Thread 1 eine neue Frage zu K7P2QX, A zeigt noch die alte zu MG677R; Klick auf Yes in A schreibt 'answer: Drop the table? -> Yes (Recommended)' auf K7P2QX; example 2: B hat schon beantwortet, A klickt 'Tomorrow': A's Modell bekommt die Antwort, Ticket und Archiv nicht, kein Hinweis; ran: zwei Scratch-Tests (Liste im Store geaendert, dann Klick), claude plugin test . -> beide so
- **2026-12-22 11:52 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/asks.ts:49 - class: optionsOf nimmt immer die letzte nummerierte Liste im Block als Optionen; example 1: '1. Yes 2. No', danach 'After that: 1. tag 2. announce': angeboten werden tag/announce, Yes/No stehen nur im Text; example 2: Frage ohne Optionen mit Aufzaehlung 'It does: 1. build 2. push': build/push werden Antwort-Knoepfe; ein Klick schreibt das als Antwort aufs Ticket; ran: questionsIn() im Scratch-Test
- **2026-12-22 11:52 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/asks.ts:81 - class: der Titel ist nicht woertlich, **, __ und Backticks werden ueberall entfernt, auch in Namen (DoD 1 verlangt woertlich); example: 'Rename __init__.py to `a__b`?' steht als 'Rename init.py to ab?' in Fenster, Notiz und Archiv; ran: questionsIn() im Scratch-Test
- **2026-12-22 11:52 · Sascha** — bughunt: change: blocker: core/mod/builtin/jaira-cockpit/hooks/register.tsx:1695 - class: Archiv der Ticket-Frage ohne Text vor '1)': questionChoices liefert dann keine Fragezeile, die erste Option wird als Frage gespeichert und fehlt in options (DoD 11: volle Frage, Optionen), followed/recommended damit falsch; example: question '1) red 2) blue' -> question '1) red', options ['blue']; ran: questionChoices() im Scratch-Test, Zuordnung in 1695-1699 gelesen
- **2026-12-22 11:52 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/asks.ts:28 - class: 'nichts offen' wird nur als einzelnes Wort ohne Ticket erkannt, sonst entsteht eine Scheinfrage in Liste, Archiv und Erinnerungszeile; example: 'needs you: none (all merged)' -> Frage 'none (all merged)'; 'needs you: 2AYQY0 | none' -> Frage '2AYQY0'; 'needs you: 2AYQY0 | -' mit Absatz darunter -> der Absatz wird die Frage; ran: questionsIn() im Scratch-Test
- **2026-12-22 11:52 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/threads.ts:214 - class: dieselbe Frage neu gestellt ohne Beschreibung behaelt die alte Beschreibung, die Optionen werden aber ersetzt; example: erst 'q?' mit 'CI is red', dann 'q?' ohne Text: das Fenster zeigt weiter 'CI is red'; ran: filed() im Scratch-Test
- **2026-12-22 11:52 · Sascha** — bughunt: change: core/mod/builtin/jaira-cockpit/hooks/asks.ts:24 - class: Codeblock mit mehr als drei Zeichen: FENCE liest nur die ersten drei, ein innerer Dreier-Zaun schliesst den aeusseren Vierer; example: vier Backticks um einen Dreier-Block mit 'needs you: X | quoted': das Beispiel wird als echte Frage abgelegt; ran: questionsIn() im Scratch-Test
- **2026-12-22 11:52 · Sascha** — hunt report: 9 Funde, alle change (6 blocker, 3 Kanten), alle als Notiz hier | ganz gelesen: asks.ts, threads.ts, register.tsx, texts.ts, types/index.d.ts, ci.yaml, jaira-teamlead/SKILL.md, Release-Note; nur als Diff oder in Teilen: README.md, board.test.ts, asks.test.ts, shipped.sha256, .jaira/lanes/in-progress.md | nicht geprueft: echter Store von Claude Code (Version bei fehlendem Schluessel, zwei echte Prozesse) und ob nach /clear oder /compact die Erinnerungszeile wiederkommt, nur der Test-Store lief; Einschraenkung: der Hunter hat das Ticket versehentlich ganz gelesen, bevor er die Regel dagegen kannte, der Blick war also nicht ganz frei
- **2026-12-22 11:52 · Sascha** — bughunt: done at 0742ba4d7 - 9 findings (9 change, 0 pre-existing) in 13 files, first hunt; concurrency, error paths, input, permissions checked; README, tests, shipped.sha256 and in-progress.md read only in part; files: .github/workflows/ci.yaml .jaira/lanes/in-progress.md README.md core/mod/builtin/jaira-cockpit/hooks/asks.ts core/mod/builtin/jaira-cockpit/hooks/register.tsx core/mod/builtin/jaira-cockpit/hooks/texts.ts core/mod/builtin/jaira-cockpit/hooks/threads.ts core/mod/builtin/jaira-cockpit/tests/asks.test.ts core/mod/builtin/jaira-cockpit/tests/board.test.ts core/mod/builtin/jaira-cockpit/types/index.d.ts core/release/notes/2AYQY0.md core/role/builtin/jaira-teamlead/SKILL.md core/shipped/shipped.sha256
- **2026-12-22 11:58 · Sascha** — Runde 2: Antworten werden ueber askKey (Thread, Text, askedAt) zugeordnet, nicht ueber die Nummer; der Klick geht erst in die Session, wenn die Liste ihn angenommen hat. Optionen haengen an '(Recommended)' statt an der Lage der Liste - jede Regel nach Lage hatte ein Gegenbeispiel. Eine Antwort-Notiz laeuft nacheinander im Hintergrund, weil sie das Ticket erst ziehen kann.
