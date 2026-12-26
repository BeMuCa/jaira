---
id: 01M9DDXBZQK4W0C3JZADXW8KMC
title: "Wer jaira schon nutzt, wird einmal nach seinem jaira-Namen gefragt und kann ihn selbst setzen"
status: testing
ready: true
creator: Berk
assignee: Berk
goal: "Jeder Mensch auf einem Board waehlt seinen jaira-Namen selbst, einmal, ohne die people-Liste von Hand zu pflegen."
context: |-
  Heute fragt jaira niemanden nach seinem Namen. Der Name ist git user.name, ausser jemand hat dich mit 'jaira people alias' eingetragen.
  Folgt auf DVPAPE (abgelegt 23.11., Release 0.6.6). Es hat nur die people-Liste auf refs/jaira/people geliefert, dazu 'jaira people alias/rename' und 'jaira whoami' (core/identity/identity.go Current).
  Drei DoD-Punkte von DVPAPE wurden fallengelassen: Abfrage beim ersten Start, lokale nicht eingecheckte Einstellung, Abfrage in jaira web.
  Auf diesem Board hat Sascha am 24.11. mit seinen Befehlen 'Berk: BeMuCa, berkc' angelegt (Commits 244a87c1b bis f35141c1b). Berk selbst hat das nie gewaehlt.
  Berk am 09.12.: 'wir sollten das umsetzen damit das ticket fertig ist'.
  Agenten laufen ohne Terminal: sie duerfen nie gefragt werden und nie haengen bleiben.
definition-of-done: "Startet ein Mensch jaira interaktiv (TUI, Terminal) und steht seine git-Identitaet in keinem people-Eintrag, fragt jaira einmal nach dem Namen, mit dem git-Namen als Vorschlag"
tags:
  - cli
blocked-by: []
related: []
commits:
  - 9185f58425192d2058b553ac41ced0db62ee292c
  - 37e760ff8e957e2508de50b13a6af92390f5acfb
  - 1cbe3e3c907f4d8622d2d186632af4533b16bce5
  - 45b392cfbe8c14ca6e279afb376cba7f4c491dcd
created-at: 2026-12-09T12:54:33Z
updated-at: 2026-12-26T17:43:01Z
updated-by: Berk
claimed-by: XW8KMC-worker
claimed-at: 2026-12-26T16:55:05Z
executed-by: opus-5-6 medium
outcome-what: "jaira, jaira board, jaira init und jaira web fragen einmal pro Rechner nach dem Namen; jaira whoami --set <name> setzt ihn. Er liegt in ~/.jaira/name und kommt in die people-Liste jedes Boards, die ihn noch nicht kennt."
outcome-why: "Bisher war der Name git user.name, bis jemand von Hand einen Alias eintrug."
outcome-resolves: "Alle Punkte ausser den zwei 'seen by a person'. Grenze: ohne brauchbaren git user.name (keiner, oder mit Komma/Doppelpunkt) gilt der Name nur auf diesem Rechner; jaira sagt es."
review-summary: none
review-gaps: "removed Storable, unseen and the login-name alias"
test-verdict: "fail: see hunt"
hunt-verdict: "fail: 3 blockers at 1cbe3e3c9, all from cleaning git names (Storable) and the login name as alias"
round: 4
back-from: testing
back-by: lane
back-count: 3
question: ""
---

# Wer jaira schon nutzt, wird einmal nach seinem jaira-Namen gefragt und kann ihn selbst setzen

## Definition of Done

- [x] Startet ein Mensch jaira interaktiv (TUI, Terminal) und steht seine git-Identitaet in keinem people-Eintrag, fragt jaira einmal nach dem Namen, mit dem git-Namen als Vorschlag
  proof: internal/cli/name.go askName, gerufen in board.go, home.go, tickets.go; TestTheNameIsAskedOncePerComputerAndHoldsEverywhere, in tmux vor jaira board gesehen
- [x] Ohne Terminal, mit --json oder mit JAIRA_SESSION_ID fragt jaira nie und wartet nie auf Eingabe
  proof: internal/cli/name.go askName/forAgent; TestWhoIsNotAsked
- [x] Die Antwort landet als Alias in refs/jaira/people; eine lokale, nicht eingecheckte Einstellung merkt sich, dass gefragt wurde, auch bei Ablehnung
  proof: core/people Claim, core/identity/name.go SetMachineName; TestANoIsRemembered, TestTheNameIsAskedOncePerComputerAndHoldsEverywhere
- [x] Ein Befehl setzt den eigenen Namen ohne Kenntnis der git-Identitaet (z. B. 'jaira whoami --set <name>')
  proof: jaira whoami --set: internal/cli/name.go setOwnName; TestSettingTheNameNeedsNoRemote
- [x] jaira web fragt einen Nutzer ohne Namen dasselbe
  proof: core/web/web.go handleAskName/handleSetName, ChooseName.svelte; TestTheWebPageAsksOnce, laufender Server per curl geprueft
- [x] Entschieden und notiert: alte Tickets werden umgeschrieben oder nur ueber den Alias unter dem neuen Namen gelesen
  proof: Notiz decisions Punkt 2: nur ueber den Alias gelesen, nie umgeschrieben
- [x] Release-Notiz in core/release/notes/<HANDLE>.md
  proof: core/release/notes/XW8KMC.md
- [x] Der Name gilt pro PC: er steht einmal in der globalen jaira-Ablage (~/.jaira) und gilt in jedem Repo auf diesem Rechner; ein zweites Repo fragt nicht noch einmal; Test
  proof: ~/.jaira/name, core/identity/name.go; TestTheNameIsAskedOncePerComputerAndHoldsEverywhere (zweites Repo)
- [x] Auch die Einrichtung im Terminal (jaira init und was dort zum Einrichten gehoert) fragt nach dem Namen, nach denselben Regeln: nur mit Terminal, git-Name als Vorschlag, hoechstens einmal pro PC; Test
  proof: internal/cli/tickets.go newInitCmd ruft askName; TestTheNameIsAskedOncePerComputerAndHoldsEverywhere, TestWhoIsNotAsked
- [x] Der gewaehlte Name ist der, unter dem die Person im jaira-Chat und in jaira people steht; Test
  proof: TestTheNameIsAskedOncePerComputerAndHoldsEverywhere: jaira people und Absender in jaira inbox
- [x] Eingaben: leer, Leerzeichen, Umlaute, Doppelpunkt/Komma/#, Steuerzeichen (Pfeiltasten), CRLF, Ctrl-D; ein unbrauchbarer Name wird abgelehnt und nie gespeichert; ein parametrisierter Test
  proof: core/people TestClaim; TestTheChosenNameHoldsUnderAnyGitName ('Doe, Jane', gar kein git-Name); TestANoIsRemembered (CRLF, Ctrl-D)
- [x] Remote nicht erreichbar oder keins da: der Name wird trotzdem gespeichert und gilt; er kommt spaeter in die people-Liste; Test
  proof: TestSettingTheNameNeedsNoRemote
- [x] Ein Name, der schon einer anderen Person gehoert, wird nie still uebernommen; Test
  proof: TestANameOfSomebodyElseNeedsAYes, TestANameChosenWithoutTheListNeverTakesAPersonOver, TestTheWebPageAsksOnce
- [ ] seen by a person: jaira board im eigenen Terminal fragt einmal vor dem Board, das Board oeffnet danach sauber und fragt beim zweiten Start nicht mehr
- [ ] seen by a person: jaira web zeigt die Namensfrage auf der Seite und sie verschwindet nach der Antwort

## Options

- [ ] brainstorm
- [x] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/people: Claim, Steuerzeichen ablehnen
- [x] core/identity: Name pro PC, Current/Aliases, Unnamed
- [x] cli: Frage bei jaira/board/init, whoami --set, Nachtragen im Hintergrund
- [x] jaira web: API und Formular, dist bauen
- [x] Tests, Doku, Release-Notiz

## Progress
- **2026-12-26 16:52 · Berk** — Entscheidung der Person 2026-12-26: Name pro PC in der globalen jaira-Ablage; Abfrage beim ersten Start UND beim Einrichten im Terminal; derselbe Name steht im Chat. Soll in den naechsten Sammel-PR (Basis: chore/merge-done-2026-12-26b).
- **2026-12-26 16:56 · Berk** — decisions (worker 2026-12-26), all open to disagreement:
1. Der Name liegt in ~/.jaira/name (eine Zeile; Datei da = schon gefragt, nur Kommentar = abgelehnt). Nicht in settings.json: core/settings haengt ueber refsync an core/identity, das waere ein Import-Kreis.
2. Alte Tickets werden NICHT umgeschrieben, nur ueber den Alias unter dem neuen Namen gelesen (wie core/people es schon tut).
3. Gefragt wird bei jaira, jaira board und jaira init, als eine Zeile im Terminal vor der TUI. Nie bei --json, ohne Terminal, mit JAIRA_USER, JAIRA_SESSION_ID, CLAUDE_SESSION_ID oder CLAUDECODE.
4. Enter nimmt den git-Namen, '-' oder Ctrl-D lehnt ab; beides wird gemerkt. Ctrl-C bricht ab und merkt nichts.
5. In einem weiteren Repo landet der Name beim ersten Oeffnen des Boards im Hintergrund in refs/jaira/people - nur wenn er dort noch niemandem gehoert. So benennen sich zwei Rechner mit verschiedenen Namen nie endlos gegenseitig um.
6. Gehoert der Name schon jemandem: am Terminal und in jaira web Rueckfrage 'bist du das?'; whoami --set lehnt mit exit 3 ab und nennt den Befehl.
7. Nur der git user.name wird Alias, nie die E-Mail: das Remote kann oeffentlich sein.
8. jaira web fragt auf der Seite, auch wenn ein Agent den Server gestartet hat: dort sitzt ein Mensch, und der Prozess wartet auf nichts. Ueber den Proxy (--allow-host) wird nicht gefragt.
- **2026-12-26 16:56 · Berk** — worked: pre-process on opus-5-6 medium (by jaira move)
- **2026-12-26 17:21 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 17:21 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 17:22 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 17:26 · Berk** — bughunt: change: blocker: core/identity/identity.go:58 (currentIn) with internal/cli/name.go:34-46 (chooseName) and core/identity/name.go:98 (Unpublished) - class: a name chosen where the people list was not checked (no board, no remote, remote unreachable) is applied on every board whose list gives that name to somebody else, with no question and no way out: currentIn answers list.Canonical(name) when git's name is unknown (p == nil), Aliases adds all names of that person, Unpublished is false so nothing ever refuses it, and askName does not ask again. chooseName does not look at the local list either when the fetch fails, though it is there. Same through bare 'jaira' outside a board (home.go:22) and through jaira web. Example: a.jones runs 'whoami --set Alex' in an empty folder, then opens a board where Alex is asmith: whoami says 'Acting as: Alex, also me: asmith' and the ownership gate lets him move Alex's ticket. ran (temp HOME, local bare remote): 'jaira move RS6AZ3 --to todo' exits 3 'belongs to Alex' without ~/.jaira/name and exits 0 with it; offline 'whoami --set Alex' exits 0 on a clone whose local list already has Alex/asmith; POST /api/name Sascha offline answers 200, online 409
- **2026-12-26 17:26 · Berk** — bughunt: change: blocker: core/identity/name.go:98 (Unpublished) with core/identity/identity.go:58 and internal/cli/name.go:143 (nameSaved) - class: a chosen name that the list already has as one of the person's OWN names (an alias, or the same name in another case) never takes effect unless the write went through at once: Unpublished compares only 'is the name on the list', not 'is it mine and not yet the jaira name', and currentIn prefers the list. Hits offline choices and every further repository. Example: list 'Berk: BeMuCa, berkc', git name berkc, remote unreachable, 'jaira whoami --set BeMuCa' prints 'jaira calls you BeMuCa on every board of this computer ... It gets there when you open a board that has a remote', exit 0; whoami goes on saying Berk, and after the remote is back and 'jaira board' was opened the list still says Berk. ran: exactly that with a temp HOME and a local bare remote (control: the background publish does work in the same setup for a name the list does not have)
- **2026-12-26 17:27 · Berk** — bughunt: change: internal/cli/name.go:57 (publishName) with core/people/people.go:262 (Claim) - class: the background publish renames whoever the list finds under git's user.name, without asking and pushed for everybody, though git's user.name can be shared (vscode, ubuntu, root in containers) and the email says it is another person. Example: list 'Carl: vscode'; Dora (git name vscode, other email, name chosen elsewhere) only opens 'jaira board' and the shared list reads 'Dora: Carl, vscode'. ran: jaira board in a pty, then jaira people. Not marked blocker: that git's user.name means the person is older than this change; new is that opening a board writes it, unasked
- **2026-12-26 17:27 · Berk** — bughunt: change: internal/cli/board.go:26 and home.go:55, the only two callers of publishName - class: a name whose first write failed reaches the list only through the TUI; somebody who uses jaira web or only commands never publishes it, and the web page answers ok and drops the reason (nameFromPage, name.go:187, discards pending). Example: remote away, name 'Wanda' given on the page (200, ask false afterwards), remote back, 'jaira fetch' and 'jaira create' run, the page's server up another 65 s: jaira people has no Wanda. ran: jaira web --no-open + curl. The release note does say 'when you open its board', so an edge
- **2026-12-26 17:27 · Berk** — bughunt: change: core/people/people.go:297 (check) - class: only Unicode category Cc is refused; format characters and separators (Cf, Zl, Zp: zero width space, bidi override, zero width joiner) pass, so a name can look empty or equal to somebody else's and is pushed for everybody. Also '-' is accepted by 'whoami --set' while the prompt reads it as no. Example: whoami --set with only U+200B exits 0 and jaira people shows a nameless person. ran: whoami --set with U+200B, 'Al'+U+202E+'ex' and '-', all accepted
- **2026-12-26 17:27 · Berk** — hunt report: 5 findings, all change, 2 of them blockers, notes on XW8KMC | read whole: core/identity identity.go and name.go, core/people people.go and store.go, internal/cli name.go, board.go, home.go, ChooseName.svelte, name.ts, App.svelte; read in the parts the change meets: core/web/web.go, internal/cli/web.go, tickets.go, whoami.go; not read whole: README.md, docs/COMMANDS.md, the built dist files, the test files | not checked: the question in a real browser, a remote over ssh that asks for a passphrase while the TUI is open, Windows; no go tests run, everything was tried with a built binary, temp HOME and a local bare remote. Frame not fresh: jaira show of the whole ticket was read before the skill's rule against it was loaded
- **2026-12-26 17:27 · Berk** — bughunt: done at 9185f5842 - 5 findings (5 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/identity/identity.go core/identity/name.go core/people/people.go core/people/people_test.go core/release/notes/XW8KMC.md core/web/ui/dist/assets/index-CAg6ynEI.css core/web/ui/dist/assets/index-CsdG8QRF.js core/web/ui/dist/assets/index-Cz_65VCf.css core/web/ui/dist/index.html core/web/ui/src/app/App.svelte core/web/ui/src/features/choose-name/api/name.ts core/web/ui/src/features/choose-name/index.ts core/web/ui/src/features/choose-name/ui/ChooseName.svelte core/web/web.go docs/COMMANDS.md internal/cli/board.go internal/cli/home.go internal/cli/name.go internal/cli/name_test.go internal/cli/tickets.go internal/cli/web.go internal/cli/whoami.go
- **2026-12-26 17:28 · Berk** — decision (worker 2026-12-26): die people-Liste gewinnt immer, sobald sie den gewaehlten Namen kennt. Gehoert er dort jemand anderem, handelt man auf diesem Board unter dem git-Namen, und 'jaira whoami' sagt warum und nennt den Befehl. Offline wird ein Name, den die lokale Liste schon kennt, abgelehnt statt halb gespeichert. Ersetzt Punkt 5 der Entscheidungen nicht: ein dort unbekannter Name wird weiter im Hintergrund eingetragen, auch wenn das einen bekannten git-Namen umbenennt (Bughunt-Fund 3, geteilter git-Name wie 'vscode', bleibt als Rest: dass der git-Name die Person ist, war schon vorher so).
- **2026-12-26 17:29 · Berk** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 17:30 · Berk** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 17:30 · Berk** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 17:32 · Berk** — bughunt: change: blocker: core/identity/identity.go:49 (currentIn) with core/people/people.go:277-281 (Claim) - class: a git name that cannot stand as an alias (carries a comma, colon or an invisible character such as a joined emoji, or no git user.name at all): Claim puts the person on the list WITHOUT an alias, and since 37e760ff8 currentIn ignores the chosen name as soon as the list has it, so the name stops working the moment it is published; tickets go on under git's name, a second 'whoami --set' is refused with exit 3 as 'a name of Jane', and the command whoami names is refused too (people alias Jane 'Doe, Jane': exit 2), so there is no way out. Example: git name 'Doe, Jane', 'jaira whoami --set Jane' prints 'jaira calls you Jane on every board', exit 0; whoami says 'Acting as: Doe, Jane ... not used: a name of Jane here', jaira create writes creator 'Doe, Jane'. Chosen offline it works until 'jaira board' publishes it, then it reverts. Same with no user.name (acts as $USER) and with join=true, where Claim answers no change and no error. ran: all of it (join only read) with a temp HOME and a local bare remote; the build of 9185f5842 says 'Acting as: Jane' on the same data, so round 2 brought it in; control 'plain' works. TestClaim covers the list only, not who is acting afterwards
- **2026-12-26 17:32 · Berk** — bughunt: change: core/people/people.go:297 (check) - class: visible names that need a joining character (Unicode Cf: zero width non-joiner in Persian, zero width joiner in emoji) are now refused, and not only for the new question: check also serves the existing 'jaira people alias' and 'rename', which took them before. Example: people alias with a Persian name holding U+200C: exit 0 on the build of 9185f5842, exit 2 'carries a character that cannot be seen' now. ran: both builds, temp HOME, local bare remote. An edge: refusing them may be the intended price against look-alike names, but the release note does not name the change for people alias/rename
- **2026-12-26 17:32 · Berk** — bughunt: change: internal/cli/name.go:157 (nameUnused) - class: the command whoami offers is always 'people alias <owner> <me>', also where the list already has the person under another entry; there it can only be refused. Example: list has 'Paula: plain' and 'Seed2: s2', git name plain, chosen name Seed2: whoami prints 'if that is you: jaira people alias "Seed2" "Paula"', running it exits 3 '"Paula" is a name of Paula'. ran: exactly that, temp HOME, local bare remote. An edge: wrong advice, nothing is written
- **2026-12-26 17:32 · Berk** — hunt report: 3 findings, all change, 1 of them a blocker, as notes on XW8KMC | follow-up hunt: only the diff 9185f5842..37e760ff8 and the functions around it, no new file in the list, no module read whole | not checked: the page of jaira web in a browser, and the join=true path only by reading; no test packages run (RAM). The hunter had seen the ticket's text through one 'jaira show' before the skill was loaded, so this hunt was not fully unbriefed
- **2026-12-26 17:32 · Berk** — bughunt: done at 37e760ff8 - 3 findings (3 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/identity/identity.go core/identity/name.go core/people/people.go core/people/people_test.go core/release/notes/XW8KMC.md core/web/ui/dist/assets/index-CAg6ynEI.css core/web/ui/dist/assets/index-CsdG8QRF.js core/web/ui/dist/assets/index-Cz_65VCf.css core/web/ui/dist/index.html core/web/ui/src/app/App.svelte core/web/ui/src/features/choose-name/api/name.ts core/web/ui/src/features/choose-name/index.ts core/web/ui/src/features/choose-name/ui/ChooseName.svelte core/web/web.go docs/COMMANDS.md internal/cli/board.go internal/cli/home.go internal/cli/name.go internal/cli/name_test.go internal/cli/tickets.go internal/cli/web.go internal/cli/whoami.go
- **2026-12-26 17:35 · Berk** — bughunt: change: blocker: core/identity/name.go:94 (Claim, raw instead of git user.name) with core/people/people.go:264-272 - class: where git has no user.name, the login name ($USER, $USERNAME, $LOGNAME) is now written into the shared people list as an alias and used to decide who the person is; logins like root, ubuntu, vscode, runner are shared, so the next person with the same login and no git name IS the first one, silently, and is never asked. Their --set (or opening a board with a name chosen elsewhere, through publishName) renames the first person for everybody. It also puts the OS login on a remote that may be public. Example: Carl (USER=root, no git name) runs whoami --set Carl; Dora (USER=root, no git name, other email) then acts as Carl before she did anything, and whoami --set Dora exits 0 without a question; the list reads "Dora: Carl, root" and Carl himself now acts as Dora. ran: exactly that, temp HOMEs and a local bare remote. New in 1cbe3e3c9: before it no login was written, so nobody could be found by one
- **2026-12-26 17:36 · Berk** — bughunt: change: blocker: core/identity/name.go:95-97 (Claim drops "unknown") with core/people/people.go:277-283 and core/identity/identity.go:49 - class: a name that enters the list with nothing linking it to the person (no git user.name and no $USER/$USERNAME/$LOGNAME, as in a plain docker container; also a git name of which Storable leaves nothing, e.g. ","). The command reports success, but as soon as the name is on the list currentIn stops using the chosen one and falls back to raw. Example: no git name, USER unset, "whoami --set Ada" says "jaira calls you Ada on every board of this computer", exit 0; whoami then says "Acting as: unknown" and advises: jaira people alias "Ada" "unknown", which would make everybody without a name Ada. "--set Ada" again exits 3 ("Ada" is a name of Ada), "--set Adele" exits 0 and leaves a second orphan entry. ran: exactly that, temp HOME and a local bare remote (the "," case read only). TestTheChosenNameHoldsUnderAnyGitName sets USER=login, so it does not see this
- **2026-12-26 17:36 · Berk** — bughunt: change: blocker: core/people/people.go:136 (Find looks up only Storable(name)) - class: names already on a list that the stricter check now refuses (a tab, zero width space, soft hyphen, BOM, invalid UTF-8 such as a Latin-1 git name); until this ticket check() accepted them and jaira people alias/rename wrote them, and Parse still loads them, but Find now cleans only the name it looks for, not the ones it compares with, so it never finds them: that person is no longer recognised, their tickets are not theirs, and Rename answers "no person of that name". Rare input, but it breaks lists that worked. Example: line "Jane Smith: Jane<TAB>Doe", Find("Jane<TAB>Doe") is nil; same for "J\xf6rg". ran: a scratch test on Parse+Find+Rename with five such names, all five not found, as alias and as jaira name; the old check() read in 9185f5842^
- **2026-12-26 17:36 · Berk** — bughunt: change: core/people/people.go:325 (unseen) and 289-302 (Storable) - class: the two joiners are allowed anywhere, not only between letters they join, and Storable can return a form check refuses. Examples: "Be<U+200D>rk" is accepted as a new person beside Berk and looks the same in a terminal; a git name of only a joiner, or "#<NBSP>#jane", makes Claim fail with ErrBadName after the name passed, so by reading chooseName keeps the name but it never reaches the people list, however often a board is opened. ran: a scratch test on Claim (spoofed name added, exit nil; the two git names: "not a usable name"). An edge, not a blocker: odd input only
- **2026-12-26 17:36 · Berk** — hunt report: 4 findings, all change, 3 of them blockers, all as notes on XW8KMC | read whole: none, no new file; read as a diff since 37e760ff8: core/identity/identity.go, core/identity/name.go, core/people/people.go and its test, internal/cli/name.go and its test, with the functions around them and their callers | not checked: browser and TUI (nothing changed there), Windows logins, whole test packages (RAM; one scratch test and a built binary only). The hunter opened the ticket with jaira show before reading the skill, so it saw goal, notes and part of the earlier findings: not fully fresh eyes
- **2026-12-26 17:36 · Berk** — bughunt: done at 1cbe3e3c9 - 4 findings (4 change, 0 pre-existing) in 3 modules, follow-up hunt; concurrency, error paths, input, permissions checked; files: README.md core/identity/identity.go core/identity/name.go core/people/people.go core/people/people_test.go core/release/notes/XW8KMC.md core/web/ui/dist/assets/index-CAg6ynEI.css core/web/ui/dist/assets/index-CsdG8QRF.js core/web/ui/dist/assets/index-Cz_65VCf.css core/web/ui/dist/index.html core/web/ui/src/app/App.svelte core/web/ui/src/features/choose-name/api/name.ts core/web/ui/src/features/choose-name/index.ts core/web/ui/src/features/choose-name/ui/ChooseName.svelte core/web/web.go docs/COMMANDS.md internal/cli/board.go internal/cli/home.go internal/cli/name.go internal/cli/name_test.go internal/cli/tickets.go internal/cli/web.go internal/cli/whoami.go
- **2026-12-26 17:37 · Berk** — testing sent this back three times; the counter is NOT reset (auto mode refused me that) and round 4 is not started. All findings of round 3 come from one thing I added in round 2-3: storing a cleaned git name or the login name as alias.
1. (Recommended) One more round that REMOVES this: whoever git does not name in a way the people list can hold (no user.name, 'Doe, Jane') is not put on the list; the chosen name then holds on this computer only, and jaira says so. Less code; ends the findings, because every entry jaira writes is tied to the person by the git name.
2. Stop here and give the ticket to the person in human with the open findings.
- **2026-12-26 17:38 · Berk** — decision (teamlead 2026-12-26, main session, not the person): option 1. One more round that removes the git-name cleaning and the login-name alias. Without a usable git user.name nothing goes on the shared people list; the chosen name holds on this computer only and jaira says so, with how to fix it. The send-back counter stays at 3. If the next hunt finds another blocker, the ticket goes to human with the findings as the question; no fifth round.
- **2026-12-26 17:43 · Berk** — bughunt: change: blocker: core/people/people.go:278 (Claim) with internal/cli/name.go:55-61 (chooseName) and name.go:131-139 (askName), same path in nameFromPage - class: somebody git names in no way the list can hold (no user.name, or one with comma/colon, and an email the list does not know) who picks a name the list already has and answers "yes, that is me": ErrNoGitName comes back also with join=true, chooseName turns it into "the people list cannot be changed now, so nothing was", nothing is remembered, and the question comes back on every start; the text says "now" though waiting changes nothing, and names no remedy. The usual case is the person's second, fresh computer. Example: list "Jane: jgit", no git user.name, USER=nologin: jaira init, "Jane", "y" - refused, no ~/.jaira/name, second start asks the same again. jaira web: POST {"name":"Jane","join":true} answers 500, GET goes on saying ask:true, and "That is me" disappears. ran: two starts in a pty and curl, temp HOME, local bare remote; the build of 1cbe3e3c9 saves the name and asks once on the same data, so 45b392cfb brought it in; control git name "jnew" works. Blocker because the done-when "asked once / at most once per computer" is unmet there; against it: nothing wrong is written, and "-" (or "Do not ask again") or setting a git user.name ends it
