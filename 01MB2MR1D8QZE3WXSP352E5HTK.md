---
id: 01MB2MR1D8QZE3WXSP352E5HTK
title: Auf der Personenliste kann niemand den Schluessel einer anderen Person mitnehmen oder entfernen
status: testing
ready: true
creator: Berk
assignee: Berk
goal: "Nur die Person selbst aendert, welche Schluessel zu ihr gehoeren, damit niemand sonst ihre verschluesselten Nachrichten lesen oder ihren Empfang stoeren kann."
context: |-
  Gefunden am 30.12.2026 in der letzten Fehlersuche zu ZX93X2, mit Probe-Tests nachgestellt; beides gab es schon vor ZX93X2. Betroffen sind nur Leute, die in das Repo pushen duerfen.
  1. Stehen aus 0.8 die Schluessel zweier Personen auf einer Zeile und eine fuehrt 'jaira whoami --join' aus, wandert auch der fremde Schluessel mit (core/people/people.go).
  2. 'jaira people distrust' von jemandem mit demselben Git-Namen entfernt den Schluessel der anderen Person (Disown in core/inbox/trust.go).
  Faellig vor dem naechsten Release und vor EH2M43, weil dort ein Schluessel einen Rechner steuern darf.
definition-of-done: whoami --join nimmt nur den Schluessel des eigenen Rechners mit; ein fremder bleibt zurueck und wird genannt; Test
tags:
  - cli
blocked-by: []
related: []
follows: 01MAVJY9KFK1KY9S9TA3ZX93X2
commits:
  - d51065173449239da99b819256a73793b4fe51c3
  - b886aa676c67a5c50041c541142f3f3cbe92594a
  - 69b894cf97d95eea77ea203f45d9f9bcec5eb2c2
  - 4ee17805ad0790d0885bb2832ce5d999e7318b2b
  - e8aa38e78d8a22309c1d119ec3d2830803171415
created-at: 2026-12-30T04:53:43Z
updated-at: 2026-12-30T06:23:01Z
updated-by: Berk
claimed-by: 2E5HTK-worker
claimed-at: 2026-12-30T05:26:41Z
executed-by: opus-5-6 low
outcome-what: "A computer moves or removes only its own message key on the people list: whoami --join/--set/--here take only that key along and name the others, people alias takes no line of keys, people distrust and trust --own ask on the newest list whether this computer stands on the line."
outcome-why: "Keys of two people can stand on one line since 0.8; join, alias and distrust went by the name alone, so one could take or remove the other's key."
outcome-resolves: "One rule in core/people (Person.Has, List.leave) and Box.holds; tests per item. Checked: a lost race runs the change again on the newer list, offline changes nothing, a computer without a key, damaged key words, two lines of one name."
review-summary: none
review-gaps: "removed people.goesBy, whose last caller went with the joining in 'people alias'; merge and join are one path now (leave). Left: list.join as a function of its own, a test reads the mailbox rule through it."
test-verdict: "fail: stopped for the hunt"
hunt-verdict: "fail: --join guesses the line"
round: 4
back-from: testing
back-by: lane
back-count: 3
---

# Auf der Personenliste kann niemand den Schluessel einer anderen Person mitnehmen oder entfernen

## Definition of Done

- [x] whoami --join nimmt nur den Schluessel des eigenen Rechners mit; ein fremder bleibt zurueck und wird genannt; Test
  proof: core/people/people.go leave; TestAComputerTakesOnlyItsOwnKey, TestTwoPeopleLeaveASharedLineWithTheirOwnKey
- [x] people distrust aendert eine Zeile nur, wenn sie nach derselben Regel wie beim Postfach zum eigenen Rechner gehoert; sonst sagt es, was zu tun ist; Test
  proof: core/inbox/mailbox.go decides, core/inbox/trust.go Disown; TestDistrustLeavesTheLineOfSomebodyElse, TestDistrustNeedsMoreThanAKeyBesideAnID
- [x] Alle Befehle, die Schluessel auf der Liste aendern, sind durchgesehen und stehen mit ihrer Regel als Notiz am Ticket
  proof: note 'Durchsicht aller Befehle' on this ticket
- [x] Zwei Rechner derselben Person behalten beide ihr Postfach; Test
  proof: TestTwoComputersOfAnOlderJairaKeepTheMailbox, TestTwoComputersWithOneChosenNameAreNotSplit, TestAnotherComputerJoinsTheMailbox
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/2E5HTK.md
- [x] jaira people alias nimmt keine Zeile mit dem Schluessel eines anderen Rechners mehr mit: es lehnt ab (Exit 3) und sagt, was auf jenem Rechner zu tun ist; Test
  proof: core/people/people.go Alias (ErrOtherKey); TestALineOfKeysIsTakenByItsComputerOnly, TestUnaliasTakesANameOffAndCountsItsTickets
- [x] Wer sich von einer geteilten Zeile aus 0.8 unter eigenem Namen anmeldet, nimmt seinen Schluessel mit: er steht danach auf keiner fremden Zeile mehr, und beide behalten ihr Postfach; Test
  proof: core/people/people.go Claim, leave, Unsaid; TestTwoPeopleLeaveASharedLineWithTheirOwnKey, TestAKeyMovesOnlyWhenThePersonSaysWhoTheyAre, TestJoinNeverTakesTheLineOneStandsOn

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] people: eine Regel an einer Stelle (Person.Has, List.leave): ein Rechner nimmt nur den eigenen Schluessel mit
- [x] failing tests: Join, Alias, neuer Name von einer geteilten Zeile
- [x] Claim und Alias auf die Regel stellen
- [x] Box.holds: Mailbox und distrust fragen dieselbe Regel, auf der neuesten Liste
- [x] trust --own unterschreibt nur auf einer Zeile mit dem eigenen Schluessel
- [x] CLI nennt, was zurueckbleibt; Hilfe, COMMANDS.md, ADR 0080, Release-Notiz
- [x] Demo

## Progress
- **2026-12-30 05:30 · Berk** — Klasse: ein Schluessel wechselt die Zeile der Personenliste oder verschwindet von ihr, ohne dass der Rechner, dem er gehoert, es sagt. Regel, in core/people: ein Befehl bewegt nur den Schluessel des Rechners, auf dem er laeuft. Entfernen darf ihn ausserdem, wer nach der Postfach-Regel auf der Zeile steht (id oder eigener Schluessel).
- **2026-12-30 05:30 · Berk** — Durchsicht aller Befehle, die Schluessel auf der Liste aendern: 1. mailbox on / das Nachtragen beim Holen (Box.publishKey): nur der eigene Schluessel, nur auf eine Zeile nach Box.line; bleibt. 2. mailbox off: aendert keinen Schluessel, nur das Zeichen, Regel Box.line; bleibt. 3. whoami --join (auch Frage am Terminal und jaira web): nahm die ganze Zeile mit; jetzt nur den eigenen Schluessel, fremde bleiben und werden genannt. 4. whoami --set/--here und das Verknuepfen beim Holen: gaben dem Rechner eine neue Zeile und liessen seinen Schluessel auf der fremden; jetzt geht er mit. Benennt --set die eigene Zeile um, bleiben alle Schluessel darauf (es ist dieselbe Zeile) und fremde werden genannt. 5. people alias: nahm eine Zeile mit fremden Schluesseln mit; jetzt nur, wenn alle Schluessel darauf die des eigenen Rechners sind, sonst Exit 3. 6. people trust --own: setzt nur eine Unterschrift; auf der neuesten Liste nur noch dort, wo der eigene Schluessel steht. 7. people distrust: fragte nur den Namen; jetzt Box.holds, dieselbe Regel wie das Postfach. Die eigene Unterschrift nimmt es ueberall weg. 8. people rename, unalias: aendern Namen, keine Schluessel; bleiben.
- **2026-12-30 05:30 · Berk** — Entscheidung (Worker, vom Betreuer zu bestaetigen): 'people alias' uebernimmt die Zeile eines anderen Rechners nicht mehr, auch wenn es derselbe Mensch ist. Die Liste kann beides nicht unterscheiden, und ein neuer Klon verschluesselt sofort an jeden Schluessel, der auf der Zeile steht. Preis: der andere Rechner fuehrt einmal 'jaira whoami --set <Name>' und '--join' aus. Verworfen: --set auf einer geteilten Zeile aufzuteilen statt umzubenennen; das haette zwei Rechner eines Menschen still getrennt.
- **2026-12-30 05:30 · Berk** — worked: pre-process on opus-5-6 medium (by jaira move)
- **2026-12-30 05:49 · Berk** — Vor dem Wechsel liest writeName noch die Nachrichten der geteilten Zeile (takeSharedMail): danach holt dieser Rechner den Posteingang jener Zeile nicht mehr. Was man selbst von der geteilten Zeile verschickt hat und noch niemand geholt hat, gilt danach als nicht bewiesen; der Schluessel muesste dafuer auf der fremden Zeile bleiben, und genau das soll er nicht. whoami sagt es.
- **2026-12-30 05:49 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 05:50 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 05:50 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 05:52 · Berk** — waiting: bug hunt (agent of this worker) and the six test parts of internal/cli since 06:52
- **2026-12-30 05:55 · Berk** — bughunt: change: blocker: core/identity/name.go:124, internal/cli/fetch.go:208, internal/cli/name.go:558,564-569 - class: Claim now takes this computer's key off a shared line on every path, but only the terminal commands say so; the other paths move it silently, and what the person sent from that line and nobody fetched yet then reaches the recipient as 'forged or changed'. Paths: (a) 'jaira fetch', also the background one, drops the answer of linkName; (b) 'jaira mailbox on', and by reading a waiting mailbox in PublishKey/msg and the Chat tab, go through Box.Link -> LinkEntry -> Claim, which has neither the notice nor takeSharedMail, so messages waiting for the shared line are not fetched first either; (c) answerFromPage drops it for set, join, here and rename; (d) name.go:171 'len(keys) > 0' says nothing where the line left has another id but no other key (read). Example: line 'Ada L: dev, id=ada, keyBob, keyAda' (from 0.8), Bob sent grace a message, his computer gets the name Bob on another board (~/.jaira/name), then 'jaira fetch' or 'jaira mailbox on' here: the key moves to a new line Bob, stdout and stderr say nothing about it, grace sees 'forged or changed message' instead of the text. With 'mailbox on' a message waiting for dev never reaches Bob; with 'fetch' it does. ran: scratch test on oldSharedLine, same test on d51065173^: there grace reads Bob's message as genuine (the waiting message was missed there too)
- **2026-12-30 05:55 · Berk** — bughunt: change: internal/cli/name.go:180 - class: other_keys.beside is empty whenever this computer has no key on the line yet, though other keys stand there and read what is written to the person; example: Anna's line 'dev: keyAnna', Bob has the same git name and no mailbox, 'jaira whoami --join --json' answers beside: [], the next 'jaira inbox' puts his key beside hers without naming hers, and only a later 'whoami --set dev' lists it. Help, COMMANDS.md and the release note say the answer names keys of other computers on your line. Not a blocker: nothing is written wrongly. ran: scratch test (join: beside [], set afterwards: beside [6375-...])
- **2026-12-30 05:55 · Berk** — bughunt: pre-existing: core/people/people.go:418 with internal/cli/name.go:241-247 - class: two computers of one person with the same chosen name and a line without an id are split into two people, unasked and for good; example: line 'dev: keyA, keyB' (from 0.8), both computers have the name Ada: the fetch of the first puts its id on dev, the fetch of the second finds an id there, takes dev for somebody else and makes a new line Ada; openQuestion then asks neither, because each has an entry by id. blame: f55b1accae, 435a2356ae (before the ticket); the split is the same on d51065173^, there the second computer ends with mailbox none, now with a mailbox of its own as its key moves too. ran: scratch test, two fetches
- **2026-12-30 05:55 · Berk** — hunt report: 3 findings, 2 of them change (1 blocker), all as notes on 2E5HTK | read whole: core/people, core/identity (without tests), core/inbox trust.go mailbox.go box.go keys.go, internal/cli name.go people.go fetch.go whoami.go, notes and ADR 0080; COMMANDS.md and the tests of the change mostly as a diff; rest of core/inbox not read | not checked: the paths by the Chat tab, the web page and msg with a waiting mailbox only by reading; no internal/cli suite was run, only single scratch tests, as another run was going on; the small window between takeSharedMail and the write of the list was not made to happen
- **2026-12-30 05:55 · Berk** — bughunt: done at b886aa676 - first hunt, 3 findings (2 change, 1 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/inbox/mailbox.go core/inbox/trust.go core/people/keys_test.go core/people/people.go core/people/people_test.go core/release/notes/2E5HTK.md docs/COMMANDS.md docs/adr/0080-sync-messages-are-encrypted-and-signed.md internal/cli/fetch.go internal/cli/mailbox_test.go internal/cli/name.go internal/cli/people.go internal/cli/people_test.go internal/cli/whoami.go
- **2026-12-30 05:57 · Berk** — decision (worker 2026-12-30): root fix for the hunt's blocker: only a person's word (whoami --set, --join, --here, or the answer at the board or the page) moves a key. Linking by itself (fetch, mailbox on) changes nothing on a line that has this computer's key and somebody else's id; the person goes on under that line, as they do under git's name today, and is asked whether it is them. This also ends the split of two computers of one person.
- **2026-12-30 06:00 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 06:00 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 06:00 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 06:03 · Berk** — bughunt: change: blocker: internal/cli/name.go:230 - class: "jaira whoami --join" no longer joins the name set on this computer when its key stands on a line with somebody else's id (Unsaid); it joins that other line, while --set (name.go:512) has just said that --join means the set name. The same advice stands in otherKeys.lines (name.go:140), core/identity/name.go:126 and core/release/notes/2E5HTK.md line 2. Example: Ada and Bob share git name dev and one line; Ada runs --set "Ada L"; Bob already has a line Bob (his other computer, or an alias somebody gave him); he runs --set Bob -> "somebody has it: if that is you, run jaira whoami --join"; he runs --join -> "On this board you are Ada L", his id and key are on her line, Bob has neither. Afterwards ByID finds him there, so nothing asks again and his next --set Bob is refused. The new tests join with the shared name only, and TestTwoPeopleLeaveASharedLineWithTheirOwnKey joins before Ada has an id, so neither sees it. ran: scratch test with these steps in internal/cli through go test -overlay: wrong line at HEAD; at b886aa676 the same steps end on the line Bob with his key alone
- **2026-12-30 06:03 · Berk** — bughunt: change: blocker: core/identity/identity.go:65 with core/inbox/mailbox.go:198 and :247 - class: what a person not yet asked does to "their" mailbox now hits the line of the other person: they act under the Unsaid line, Box.holds lets them because their key is on it, and SetMailbox changes the whole line, against "nothing on it changes" at Unsaid (core/people/people.go:425). Example: Ada L has her id and both keys, Bob has the chosen name Bob and has not answered; after a fetch he runs "jaira mailbox off" -> exit 0, "Your mailbox on this board is off", but mailbox=off is on the line Ada L, and grace writing to Ada L gets "has switched their mailbox off, so nothing was sent". "mailbox on" takes the same path (publishKey, SetMailbox(me, true)) and would switch on one she had switched off (read, not run). ran: scratch test in internal/cli through go test -overlay; at b886aa676 the same steps put mailbox=off on the line Bob and grace reaches Ada. Without a chosen name b886aa676 already did the same, so a fix should cover both
- **2026-12-30 06:03 · Berk** — hunt report: 2 findings, both change and both blockers, as notes on 2E5HTK | read whole: core/identity (identity.go; name.go in part), core/people/people.go, internal/cli/name.go, core/inbox/mailbox.go; read as a diff with callers: fetch.go, whoami.go, the tests, release note, ADR 0080 | not checked: the full internal/cli suite (another run was going on), only single scratch tests; mailbox on over a line switched off was read, not run; the web page was read, not opened in a browser
- **2026-12-30 06:03 · Berk** — bughunt: done at 9e66033a3 - fix check, 2 findings (2 change, 2 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/identity/identity.go core/inbox/mailbox.go core/inbox/trust.go core/people/keys_test.go core/people/people.go core/people/people_test.go core/release/notes/2E5HTK.md docs/COMMANDS.md docs/adr/0080-sync-messages-are-encrypted-and-signed.md internal/cli/fetch.go internal/cli/mailbox_test.go internal/cli/name.go internal/cli/people.go internal/cli/people_test.go internal/cli/whoami.go
- **2026-12-30 06:05 · Berk** — Root of both: somebody whose key is on a line with another person's id, and who has not answered yet, was treated as deciding for that line. Rule now, Box.decides: switching the mailbox and taking keys off needs this computer's id on the line, or a line without any id; the own key alone only reads and sends. --join and the question mean the chosen name first where the list has it.
- **2026-12-30 06:08 · Berk** — Durchsicht, neuester Stand: mailbox on/off und people distrust fragen Box.decides (eigene id auf der Zeile, oder eigener Schluessel auf einer Zeile ganz ohne id). Lesen, senden und das Nachtragen des eigenen Schluessels fragen Box.holds. Holen und Verknuepfen bewegen keinen Schluessel. Der Rest der ersten Durchsicht gilt.
- **2026-12-30 06:08 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 06:08 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 06:08 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 06:14 · Berk** — bughunt: change: blocker: internal/cli/name.go:230 (joinName, with openQuestion :74-82) - class: which line a yes joins is worked out again from the local people list at the moment of joining, not from what the person said, so where it differs they are put on another human's line without a word. Three examples, all starting with this computer's key on 'Ada L', which has another computer's id (Unsaid). (1) stale list: 'Bob' was added on the remote and is not fetched here; 'jaira whoami --set Bob --join' puts his id on 'Ada L', exit 0, 'On this board you are Ada L', though the list has Bob. (2) nobody is called Bob: the same command also joins 'Ada L', the line he just said is not his name. (3) page: it asks about 'Ada L' (chosen name 'Ada'), a fetch brings a line 'Ada' of somebody else, then the yes (web.NameAnswer{Do: join} carries no line) puts his id and key on 'Ada'; the line printed by nudgeForName for an agent (yes = 'whoami --join') has the same gap, read only. Effect: wrong identity on the shared list, and the key can then read that line's messages. Before the ticket joinName always took the chosen name. A fix has to carry the line that was meant (the --set name, or the one the question showed) into joinName and refuse when it is not that one any more. blame: 69b894cf9, 4ee17805a; ran: scratch tests by overlay in internal/cli (whoami --set Bob --join with and without a Bob line; answerFromPage join after a fetch), list printed after each
- **2026-12-30 06:14 · Berk** — bughunt: change: internal/cli/name.go:76-82 - class: with the key on somebody's id line (Unsaid) AND the chosen name on another line, only the chosen name is asked about, so the question can never be answered with the line they really stand on; example: chosen name 'Bob' is taken, the person is 'Ada L': at 'jaira init' n, then 'Ada L' says 'name belongs to another person' and asks about Bob again, and 'whoami --here "Ada L"' exits 3 without naming a way. Way out exists: 'whoami --set "Ada L"' then '--join', which changes the name on every board. Edge, nothing wrong is written. blame: 4ee17805a (order of the two cases); ran: scratch test by overlay, typed n / Ada L at init
- **2026-12-30 06:14 · Berk** — hunt report: 2 findings, both change, 1 of them a blocker, as notes here | read as a diff since 9e66033a3 with its surroundings: core/inbox/mailbox.go, core/people/people.go and internal/cli/whoami.go whole or nearly, Confirm and Disown in core/inbox/trust.go, the name question in internal/cli/name.go, 'people distrust', core/identity; Box.decides holds in CloseMailbox, publishKey and Disown | not checked: the page in a real browser (its answer was called in Go), the TUI mailbox key (read only), no full suite run; the agent line of the first finding is read, not run
- **2026-12-30 06:14 · Berk** — bughunt: done at 4ee17805a - fix check, 2 findings (2 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/identity/identity.go core/inbox/mailbox.go core/inbox/trust.go core/people/keys_test.go core/people/people.go core/people/people_test.go core/release/notes/2E5HTK.md docs/COMMANDS.md docs/adr/0080-sync-messages-are-encrypted-and-signed.md internal/cli/fetch.go internal/cli/mailbox_test.go internal/cli/name.go internal/cli/people.go internal/cli/people_test.go internal/cli/whoami.go
- **2026-12-30 06:15 · Berk** — decision (worker 2026-12-30): class: a yes joins a line that was worked out again instead of the one the person named; found twice, so the cause goes: --join and the page's yes mean the chosen name and nothing else, as before this ticket. The question about a line that has this computer's key and somebody else's id is one of its own (askIfLine): only the keyboard, which shows the line and carries it into the answer, joins it; an agent is told --set <that name> and --join, or --here <name>; the page does not ask it (note for the person).
- **2026-12-30 06:17 · Berk** — worked: in-progress on opus-5-6 low (by jaira move)
- **2026-12-30 06:18 · Berk** — worked: critique on opus-5-6 low (by jaira move)
- **2026-12-30 06:18 · Berk** — worked: optimize on opus-5-6 low (by jaira move)
- **2026-12-30 06:23 · Berk** — bughunt: change: blocker: internal/cli/name.go:89 (askedHere) with internal/cli/web_messages.go:96 (unnamed) and name.go:581 (answerFromPage set) - class: openQuestion no longer reports a computer whose key is on a line with only somebody else's id (people.Unsaid), and everything that still reads openQuestion takes that state for settled: GET /api/name (web.go:375), and unnamed(), which holds back SendMessage and publishKey in jaira web. Example: old shared line, the other person said 'whoami --set "Ada L"', Bob has no name set and types Bob on the page: linkName does nothing, the page asks nothing more, he goes on as "Ada L". A ticket created then has creator "Ada L", and a message he sends from the page reaches grace as "Ada L -> grace". With name.go and whoami.go of 4ee17805a the same steps answer ask=taken, here=Ada L, and SendMessage refuses with "Not sent: jaira does not know yet what to call you"; "Somebody else" there (do=here, name=Bob) worked. The page can ask this one: only its yes (do=join, no name) was wrong, the no is right. The terminal, whoami and the nudge for agents still ask. TestAKeyMovesOnlyWhenThePersonSaysWhoTheyAre now asserts the silence of the page. ran: scratch tests through -overlay, answerFromPage/POST /api/name set Bob, then SendMessage, against both versions
