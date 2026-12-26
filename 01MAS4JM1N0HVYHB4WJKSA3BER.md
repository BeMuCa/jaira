---
id: 01MAS4JM1N0HVYHB4WJKSA3BER
title: "jaira-Nachrichten sind verschluesselt, unterschrieben und verschwinden nach dem Lesen wieder vom Ref"
status: testing
ready: true
creator: Sascha
goal: "Ueber jaira kann man sich schreiben, ohne dass Fremde mitlesen, ohne dass jemand sich als ein anderer ausgibt und ohne dass die Refs wachsen."
context: |-
  Heute legt 'jaira msg' (Branch feat/WQNRQN-inbox) Nachrichten im Klartext auf refs/jaira/inbox. Auf einem oeffentlichen Repo liest jeder mit, und nichts loescht sie je.
  Ausloeser: Alex am 26.12.2026.
  Loeschen allein reicht nicht: laut GitHub-Doku bleiben ueberschriebene Commits ueber ihre SHA oft erreichbar, dazu kommen Klone und Forks.
  Vorschlag: filippo.io/age zum Verschluesseln, ein Schluessel je Rechner. Die Idee aus ZQS9X7, SSH-Schluessel zu nehmen, hat Huerden (Passphrase, Agent); ein eigener Schluessel hat sie nicht.
  Vor dem Bauen pruefen: ob age den Absender beweist. Vermutlich nicht, dann braucht es eine eigene Unterschrift (ed25519).
  Bekannte Grenzen: Wer wem wann schreibt, bleibt sichtbar. Wer einen geheimen Schluessel stiehlt, kann aufgehobene alte Nachrichten lesen.
  Schwachstelle: Wer pushen darf, kann in der Personenliste einen fremden Schluessel eintragen. Deshalb merkt sich jaira den ersten und warnt bei einem neuen.
  Wichtig: zusammen mit WQNRQN nach master, nie WQNRQN allein; sonst liegt Klartext auf dem oeffentlichen Repo.
definition-of-done: "jaira legt je Rechner einen Schluessel an, der geheime Teil bleibt mit Rechten 0600 unter ~/.jaira; der oeffentliche steht in der Personenliste auf dem Ref; Test"
tags:
  - concurrency
blocked-by:
  - 01M6HZQN4HSDJ55MYC5AWQNRQN
related:
  - 01M8MATD6TCN6MSZ6GS4ZQS9X7
  - 01MAS4E8694595N3DHNJAHVD53
  - 01M5GFB0CEC5NVDXHQWSAMJB8G
commits: []
created-at: 2026-12-26T12:17:58Z
updated-at: 2026-12-26T16:11:35Z
assignee: "Sascha"
updated-by: Sascha
claimed-by: NVV6MG-3947239
claimed-at: 2026-12-26T14:58:55Z
question: ""
outcome-what: "jaira-Nachrichten werden mit age fuer die bestaetigten Rechner beider Seiten verschluesselt und mit ed25519 unterschrieben. Neu: Schluessel je Rechner, 'jaira people trust', 'jaira messages' (lokale Kopie), --kind/--about/--lang, Grenzen und Passwort-Pruefung. Der Inbox-Ref hat keine Historie; Gelesenes geht nach 7, alles nach 28 Tagen."
outcome-why: "Nachrichten lagen im Klartext auf einem Ref, den jeder mit dem Repo liest, und blieben fuer immer. age beweist den Absender nicht, darum die eigene Unterschrift."
outcome-resolves: "DoD 1-11 mit Test belegt; 12 sieht ein Mensch. Geprueft: Nebenlaeufigkeit (Lease, Sperren, verlorenes Rennen), Fehlerwege (offline, kaputte Schluesseldatei, kaputter Ref), Eingaben (leer, zu lang, Klartext, Muell), Rechte (veraenderte Personenliste, fremde Unterschrift, 0600). Ganze Suite: nicht gelaufen."
executed-by: opus-5-6 medium
review-summary: none
round: 3
back-from: testing
back-by: lane
back-count: 1
review-gaps: "Entfernt: keyWords, zweite Aufzaehlung der Arten, ackMatching. Gelassen: Received.settled ist jetzt eine Methode; im Delta seit cd63f8bff nichts Doppeltes oder Ungenutztes gefunden."
test-verdict: "pass: betroffene Tests gruen (inbox 61, refsync 139, cli 31, tui 29, gitref, people, wintrap, role; RC=0), DoD 1-11 am Baum geprueft. Mit echtem Binary auf einem Wegwerf-Board: Senden, Lesen, Suchen; kein Klartext in den Objekten des Remotes; Unbekannter/Passwort/4001 Zeichen/offline werden mit 3/3/2/3 abgelehnt und kein Ref bewegt sich; zwei gleichzeitige Sender kommen beide an; zweiter Rechner erst nach trust; gefaelschte Zeile ohne Text gezeigt. Offen fuer Menschen: DoD 12. Ganze Suite: nicht gelaufen."
hunt-verdict: "fail: bughunt done at cd63f8bff, 7 change (3 blocker: Alias als neue Person, Name laesst sich nicht mehr zusammenfuehren, falsche Uhr loescht Nachrichten), 3 pre-existing"
---

# jaira-Nachrichten sind verschluesselt, unterschrieben und verschwinden nach dem Lesen wieder vom Ref

## Definition of Done

- [x] jaira legt je Rechner einen Schluessel an, der geheime Teil bleibt mit Rechten 0600 unter ~/.jaira; der oeffentliche steht in der Personenliste auf dem Ref; Test
  proof: core/inbox/keys.go ensureMachine, core/inbox/trust.go publishKey; TestTheCopyIsPrivateSearchableAndDeletedOnlyByHand (0600), TestTheKeyIsPublishedOnceWhereRefsAreShared
- [x] Nur die Rechner des Empfaengers und des Absenders koennen den Text lesen; Test liest den Ref mit einem fremden Schluessel
  proof: core/inbox/envelope.go seal/open; TestOnlyTheTwoSidesCanReadTheText (fremder Schluessel, und alle Git-Objekte des Remotes ohne Klartext)
- [x] Ohne Schluessel des Empfaengers wird nicht gesendet, mit klarer Meldung; Klartext gelangt nie auf einen Ref; Test
  proof: core/inbox/box.go Send; TestARefusedMessageReachesNoRef, TestMsgToAPersonWithoutAKeyIsRefused, TestASendTakesPlainTextOffTheRef
- [x] Eine gefaelschte oder veraenderte Nachricht wird als solche gezeigt und nie beantwortet; ein neuer Schluessel einer bekannten Person gibt eine Warnung; Test
  proof: core/inbox/box.go Receive; TestAForgedOrChangedMessageIsShownAsSuch, TestAMessageCannotBeTakenOverOrMoved, TestEnterOnAForgedMessageOpensNoChat, TestANewKeyOfAKnownPersonWaitsForConfirmation
- [x] Gelesenes verschwindet 7 Tage nach dem Lesen vom Ref, Ungelesenes nach 28 Tagen; der Ref behaelt keine alte Historie; Test (decision Alex 2026-12-26)
  proof: core/inbox/box.go staying/Sweep, core/inbox/ages.go, core/gitref WriteInbox; TestMessagesLeaveTheRef, TestAWrongClockDeletesNoMessage, TestAnInboxRefKeepsNoHistory
- [x] Laenge und Zahl der Nachrichten sind begrenzt; Texte, die wie Passwort oder Token aussehen, werden abgelehnt; Test
  proof: core/inbox/limits.go; TestARefusedMessageReachesNoRef, TestAFullInboxRefusesMore, TestTextsThatLookLikeCredentials
- [x] Jede Nachricht traegt eine Art (Frage, Antwort, Info, Bitte), worum es geht (Ticket oder Branch) und die Sprache des Textes; Test
  proof: core/inbox/limits.go check; TestMsgSaysWhatItWantsAndIsAbout, TestAMessageArrivesWithEverythingItCarries
- [x] docs und core/release/notes/<ID>.md
  proof: docs/COMMANDS.md, README.md, docs/adr/0080-sync-messages-are-encrypted-and-signed.md, core/release/notes/SA3BER.md
- [x] Jede gesendete und empfangene Nachricht liegt als Kopie unter ~/.jaira, mit Rechten 0600, und bleibt dort unbegrenzt: jaira loescht sie nie von selbst, auch nicht, wenn sie vom Ref verschwindet; sie laesst sich durchsuchen und von Hand loeschen; Test (decision Alex 2026-12-26)
  proof: core/inbox/archive.go, internal/cli/messages.go; TestTheCopyIsPrivateSearchableAndDeletedOnlyByHand, TestMessagesLeaveTheRef, TestMessagesListsSearchesAndDeletes
- [x] Ein Rechner traegt seinen Schluessel einmal je Rechner und Board selbst ein (Start des Boards, jaira inbox, jaira msg), nur wo die Refs schon geteilt sind, mit einer Zeile dazu; offline versucht er es spaeter ohne Fehler; Test (decision Teamlead 2026-12-26)
  proof: core/refsync/refsync.go PublishKey, internal/tui/refs.go fetchRefs, internal/cli/inbox.go; TestTheKeyIsPublishedOnceWhereRefsAreShared, TestAKeyThatCouldNotBePublishedOfflineIsTriedAgain
- [x] An einen neuen, unbestaetigten Schluessel einer bekannten Person wird nicht verschluesselt, bis 'jaira people trust' ihn bestaetigt; ein neuer Schluessel, den ein schon bestaetigter Schluessel derselben Person unterschrieben hat, braucht keine Bestaetigung; Test (decision Teamlead 2026-12-26)
  proof: core/inbox/trust.go keysOf/confirm; TestANewKeyOfAKnownPersonWaitsForConfirmation, TestAKeySignedByAKnownKeyNeedsNoConfirmation, TestALineUnderAnotherNameOfAKnownPersonIsNotTrusted
- [ ] seen by a person: in Comms (Taste i) eine Nachricht an einen Kollegen schicken und empfangen; Meldung ueber einen neuen Schluessel und die Zeile beim ersten Start ansehen

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-26 14:58 · Sascha** — Teamlead 2026-12-26: WQNRQN ist mit PR #345 in master (c6255d812), also ohne dieses Ticket. Noch ist kein Release damit draussen und kein refs/jaira/inbox auf dem Remote. Bis dieses Ticket in master ist, gibt es kein Release. Alex hat das Vorgehen am 26.12.2026 bestaetigt, auch die Fristen 7 und 28 Tage und die unbegrenzte lokale Kopie.
Reihenfolge: zuerst kurz ein ADR-Entwurf mit Schluesseln, Unterschrift, Format und Aufraeumen; pruefen, ob age den Absender beweist. Fertige Kryptobibliotheken nehmen, nichts selbst erfinden. Offene Entscheidungen, die das Verhalten fuer Menschen aendern, als Frage an den Teamlead.
Das TUI (Comms-Block, VX6N7V) und jaira msg/inbox lesen und schreiben dieselben Refs: beide muessen danach verschluesselt arbeiten.
Last: der Server hat 4 Kerne und ist voll; schwere Laeufe nur ueber heavy, nur die betroffenen Tests.
- **2026-12-26 14:59 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-26 15:02 · Sascha** — ADR-Entwurf: docs/adr/0080-sync-messages-are-encrypted-and-signed.md. Geprueft: age beweist den Absender nicht (sagt der Autor selbst), darum eigene ed25519-Unterschrift aus der Go-Standardbibliothek. age v1.4.0 zieht nur hpke und x/crypto nach. Auf upstream gibt es noch keinen refs/jaira/inbox.
- **2026-12-26 15:02 · Sascha** — Selbst entschieden (bitte widersprechen, wenn falsch): 'gelesen' heisst abgehakt (x in Comms oder jaira inbox --ack), weil Oeffnen laut VX6N7V nichts abhakt; danach 7 Tage. Schluessel stehen als ein Wort in der Zeile der Person, damit ein aelteres jaira sie beim Neuschreiben der Liste behaelt. Grenzen: 4000 Zeichen, 100 Nachrichten je Ref. Der Chat liest die lokale Kopie, nicht den Ref.
- **2026-12-26 15:02 · Sascha** — FRAGE 1 - Wann traegt ein Rechner seinen oeffentlichen Schluessel in die Personenliste ein? Ohne ihn kann man der Person nicht schreiben. 1) (Recommended) Von selbst beim Start des Boards und bei jaira inbox/msg: jeder ist nach dem Update sofort erreichbar; dafuer pusht jaira einmal je Rechner ungefragt. 2) Von selbst, aber erst bei jaira inbox/msg oder beim Oeffnen von Comms: kein Push nur durch Zuschauen; wer Comms nie oeffnet, ist nicht erreichbar. 3) Nur mit eigenem Befehl: volle Kontrolle; viele vergessen es. || FRAGE 2 - Eine bekannte Person hat ploetzlich einen neuen Schluessel (neuer Rechner oder Angreifer). Was passiert bis zur Bestaetigung? 1) (Recommended) Warnung, und an den neuen Schluessel wird erst nach 'jaira people trust <person> <fingerprint>' verschluesselt: ein Angreifer liest nie mit; der neue Rechner liest erst nach der Bestaetigung. 2) Nur Warnung, es wird sofort auch an ihn verschluesselt: bequemer; ein Angreifer kann mitlesen, bis jemand die Warnung beachtet.
- **2026-12-26 15:03 · Sascha** — decision (teamlead 2026-12-26): 1: 1, 2: 1. Zu 1: folgt aus dem, was Alex bestaetigt hat: jaira legt den Schluessel selbst an und der oeffentliche Teil steht in der Personenliste. Nur einmal je Rechner und Board, nur wo die Refs schon geteilt werden, mit einer Zeile, die es sagt; ohne Netz spaeter noch einmal, nie als Fehler. Zu 2: ein untergeschobener Schluessel darf nie mitlesen. Ist der neue Schluessel von einem schon vertrauten Schluessel derselben Person unterschrieben (zweiter eigener Rechner), braucht es keine Bestaetigung; sonst nur mit jaira people trust. Alex sieht beides bei der Abnahme und kann es aendern.
- **2026-12-26 15:06 · Sascha** — Plan: 1) gitref: Inbox-Ref ohne Eltern-Commit, leer = Ref weg. 2) people: Schluesselwoerter in der Zeile. 3) core/inbox: keys, trust, envelope, limits, archive, box (senden, empfangen, aufraeumen). 4) refsync.Incoming ueber die Box. 5) CLI msg/inbox/messages/people trust. 6) TUI Comms. 7) Tests, docs, notes. Merker je Klon in RepoStateDir/known-keys.json: Schluessel -> Name, unter dem er zuerst gesehen wurde; Zeilen, die Schluessel aus zwei Namen mischen, gelten ganz als unbestaetigt.
- **2026-12-26 15:21 · Sascha** — waiting: betroffene Tests (core, cli, tui) ueber heavy, seit 15:21. Code, Tests, docs und notes stehen im Arbeitsbaum, noch nicht committet. core/inbox lief einmal ganz gruen. Alter Test TestAnAckedMessageDoesNotComeBackAfterPrune ist weg: der Fall (Haken nach 30 Tagen vergessen) steckt jetzt in TestAReplayedMessageIsNoNews.
- **2026-12-26 15:31 · Sascha** — waiting: zweiter Testlauf (refsync ganz, cli und tui nur Nachrichten) seit 15:31. Der erste brach nach 10 Minuten ab, weil der Server voll war, nicht wegen eines Haengers; seitdem in Teilen und mit laengerer Frist.
- **2026-12-26 15:37 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 15:38 · Sascha** — critique: core/inbox/box.go newKeyText, Receive und internal/cli/msg.go drucken 'jaira people trust %q': ein Name aus der Personenliste mit $() laeuft beim Einfuegen in die Shell; einfach quoten, an einer Stelle (inbox.TrustCommand)
internal/tui/inbox.go mailbox baut die Box ein zweites Mal; refsync.Syncer.Mail gibt es dafuer schon
core/inbox/box.go tip fragt per Typzusicherung nach Rev; Rev gehoert in das Interface Repo
internal/tui/model.go wiederholt den Satz aus internal/cli/msg.go keyPublished; eine Konstante in core/inbox
- **2026-12-26 15:38 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 15:42 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 15:42 · Sascha** — critique: zweiter Durchgang: alle vier Befunde sind behoben (TrustCommand quotet und hat einen Test ueber boese Namen; Syncer.Mail ist die einzige Stelle; Rev steht im Interface; KeyPublished ist eine Konstante).
- **2026-12-26 15:42 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 15:43 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 15:45 · Sascha** — testing: note: edge: Sammelzeile (unopened/forged) bleibt stehen, wenn eine neuere dieselbe Reihe zaehlt; gesehen: '6 messages cannot be opened' neben '5 messages cannot be opened' vom selben Absender; fix: in Received.settled auch alte Sammelzeilen desselben Paars abhaken, die diesmal nicht mehr entstanden sind.
- **2026-12-26 15:45 · Sascha** — waiting: Bughunter (Agent im Hintergrund) seit 15:45; test-verdict steht.
- **2026-12-26 15:54 · Sascha** — bughunt: change: blocker: core/inbox/trust.go:77 - class: a known person is remembered only under the main name of their line, so a new line named after one of their aliases counts as a person never seen and its key is trusted at once; example: line 'grace: gracie, <key>', somebody who may push adds 'gracie: <own key>'; Find prefers the main name, so a send to gracie (an old ticket's assignee, for one) is encrypted to the stranger, no warning, no unconfirmed key; a message signed by that key also counts as proven from gracie. ran: scratch test in core/inbox (Receive: 0 entries, Send: no error, the stranger's machine.open returns the text)
- **2026-12-26 15:54 · Sascha** — bughunt: change: blocker: core/inbox/trust.go:260 (AddKey(me, word), called unasked from the board, jaira inbox and jaira msg) - class: publishing a key creates a people line for every git name not listed yet, and two listed people cannot be joined by any command; example: laptop 'Sascha' and desktop 'alex' both open the board, then 'jaira people alias Sascha alex' and 'jaira people rename alex Sascha' are both refused with ErrTaken; before this change the unlisted name could be aliased. One person stays two until somebody edits the ref by hand. ran: scratch test (PublishKey for both names, then List.Alias and List.Rename)
- **2026-12-26 15:54 · Sascha** — bughunt: change: blocker: core/inbox/box.go:217 staying, used by Send (box.go:158) and Sweep (box.go:457) - class: one computer's local clock decides what is deleted from the shared ref, and nothing checks that clock; example: a computer whose clock is 2 days slow or 29 days fast fetches once: an unread message sent just now is taken off the ref and the recipient gets nothing. Same class: a sender whose clock is 2 days fast gets 'sent', and the next fetch by a computer with a right clock deletes the message, unread and with no word to either side. ran: scratch test with Box.Now shifted by -48h, +29 days and +48h
- **2026-12-26 15:54 · Sascha** — bughunt: change: core/inbox/box.go:388 badEntry and core/refsync/refsync.go:1626 (mail: entry) - class: entries that describe a state are recorded like events and never settled; Settle knows only new_key; example: two fetches bring one message each from an unconfirmed key, giving two rows ('1 message...', '2 messages...'); after 'people trust' both messages open, but both rows still say the key is not confirmed. By the same path every further forged message adds a row, and 'messages cannot be read here' stays after the repair. ran: scratch test for the unconfirmed key; read: the forged and mail: rows
- **2026-12-26 15:54 · Sascha** — bughunt: change: core/inbox/box.go:423 Settle - class: a warning settled because its cause went away is stored as acked, so the same cause coming back is silent for 30 days; example: a stranger's key on grace's line warns, is taken off, a fetch settles it, the key is put back: no new_key entry. Nothing is encrypted to it and a send still names it, only the inbox warning is missing. ran: scratch test (1 warning, 0, then 0 after the second add)
- **2026-12-26 15:54 · Sascha** — bughunt: change: internal/tui/inbox.go:234 chatSent - class: a result of Send that the caller drops; example: a send from Comms that puts this computer's key on the people list (Sent.Published) says nothing, while jaira msg prints the line for it. read: no use of sent.Published in internal/tui
- **2026-12-26 15:54 · Sascha** — bughunt: change: core/inbox/box.go:176 and :312 - class: sender and recipient are the same person; Send keeps the copy with out=true and the fetch keeps it again with out=false; example: a message to yourself stands twice in the chat, and by the same path in jaira messages. ran: scratch test (2 chat lines for 1 message)
- **2026-12-26 15:54 · Sascha** — bughunt: pre-existing: internal/tui/inbox.go:404 loadChat, called by chatSent (:244) - class: the chat partner is held as an index into a list that is rebuilt, and the send reads it again; example: while a reply to grace is on its way a fetch brings a first message from bob; bob sorts before grace, so after 'sent' the cursor is on bob, still in typing mode, and the next line meant for grace goes to bob. Same function, :240: text typed while a send is on its way is thrown away when it succeeds. blame: eb0febd3b, 8b2702f2f (VX6N7V, before the ticket). ran: scratch test in internal/tui (bob receives 'second for grace')
- **2026-12-26 15:54 · Sascha** — bughunt: pre-existing: internal/tui/inbox.go:525 commsRowText - class: an entry with a ticket id is shown by its title, and a message has none; example: a message about a ticket is the row 'SA3BER' with neither sender nor text. blame: 436aca68d (before the ticket); 'jaira msg <id>' reached it before, but now every message sent from a ticket's branch does. ran: scratch test (row is 'SA3BER  ')
- **2026-12-26 15:54 · Sascha** — bughunt: pre-existing: internal/tui/refs.go:57 (y.Me), read by core/refsync/refsync.go:1468 - class: who I am is read once when the board starts, although the people list changes while it runs; example: grace is renamed 'Grace Hopper' while her board is open: messages go to the new name's inbox ref, and her board does not list them until it is restarted. blame: y.Me and its use for messages are older than the ticket. read
- **2026-12-26 15:54 · Sascha** — hunt report: 10 findings, 7 of them change (3 blockers), all as notes on SA3BER | read whole: core/inbox (derive.go not), core/people, internal/cli inbox/msg/messages and most of people.go, internal/tui/inbox.go and refs.go; only the changed parts and their call paths: core/refsync/refsync.go, core/gitref/gitref.go, core/ticket/store.go, core/identity/identity.go, internal/cli/queue.go, tickets.go and root.go, internal/tui/model.go; not read: README.md, docs/COMMANDS.md, AGENTS.md, CLAUDE.md, go.sum, most of the existing tests | not checked: Windows file rights, a real forge (rights to push, hidden refs), age and x/crypto themselves, the whole test suite; the hunter saw the ticket's story by mistake before reading the code
- **2026-12-26 15:54 · Sascha** — bughunt: done at cd63f8bff - 10 findings (7 change, 3 of them blockers, 3 pre-existing) in 8 modules, first hunt; concurrency, error paths, input, permissions checked; left out of the list because read only in part or not at all: refsync.go, gitref.go, store.go, identity.go, people.go of the cli, queue.go, root.go, tickets.go, model.go, docs, tests; files: core/gitrepo/branchticket.go core/inbox/archive.go core/inbox/box.go core/inbox/chat.go core/inbox/envelope.go core/inbox/inbox.go core/inbox/keys.go core/inbox/limits.go core/inbox/rows.go core/inbox/trust.go core/people/people.go core/release/notes/SA3BER.md core/release/notes/WQNRQN.md docs/adr/0080-sync-messages-are-encrypted-and-signed.md internal/cli/inbox.go internal/cli/messages.go internal/cli/msg.go internal/tui/inbox.go internal/tui/refs.go
- **2026-12-26 15:56 · Sascha** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-26 15:58 · Sascha** — waiting: Tests nach den Hunt-Korrekturen seit 15:58. Entscheidung: die 28 Tage zaehlt jeder Klon aus seinen eigenen Fetches (hoechstens 7 Tage je Fetch), weil jede fremde Uhr falsch sein kann. Chat-Partner und Comms-Zeile (pre-existing) mitgemacht: eine Antwort konnte an die falsche Person gehen. Offen bleibt y.Me (Umbenennung bei laufendem Board).
- **2026-12-26 16:07 · Sascha** — in-progress: alle 7 change-Befunde behoben, dazu Chat-Partner und Comms-Zeile. known-keys.json merkt sich jetzt auch jeden Namen einer Person; people alias/rename nimmt eine Zeile auf, die nur Schluessel traegt; Zeilen ueber Nachrichten verschwinden mit ihrer Ursache, ohne als gelesen zu gelten.
- **2026-12-26 16:07 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-26 16:07 · Sascha** — critique: dritter Durchgang ueber cd63f8bff..HEAD: jeder Befund ist an der Ursache behoben, kein neuer Mechanismus ohne Anlass; ages.go ist noetig, weil keiner Uhr zu trauen ist.
- **2026-12-26 16:07 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-26 16:08 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-26 16:08 · Sascha** — testing: class: zwei gleichzeitige Fetches in einem Klon, einer bricht mit gits 'cannot lock ref' ab; example: 'jaira msg' zweimal zugleich, einer endet mit 'gitref: error: cannot lock ref refs/jaira/people: is at ... but expected ...' (nicht gesendet, Exit ungleich 0); fix: Repo.Fetch versucht es bei diesem Fehler ein paar Mal neu, Test mit parallelen Fetches.
- **2026-12-26 16:08 · Sascha** — waiting: zweiter Bughunt (Agent im Hintergrund) seit 16:08; danach kommt der Fetch-Fix.
- **2026-12-26 16:11 · Sascha** — bughunt: change: blocker: core/inbox/trust.go:146 (confirm), same in :122 (signed keys) - class: a name once seen on a person's line stands for that person for good, so a key confirmed for somebody else who has that name is stored as a key of the first person; example: mallory is an alias on grace's line for one fetch, then gets a line of her own; 'people trust mallory <fp>', which is right, stores her key as grace's; when she then puts that key on grace's line it counts at once: no new-key warning, Sent.Unconfirmed empty, and she reads what is sent to grace (and can sign as grace). ran: scratch test in core/inbox (Confirm mallory, AddKey on grace, Send to grace; mallory's machine.open returns the text)
- **2026-12-26 16:11 · Sascha** — bughunt: change: blocker: core/inbox/trust.go:95 (w != k.own) with the case below it - class: this computer's own key is let through on any line and is then stored as that line's person; the user, whose only key it was, counts as never seen, and every key on their own line is trusted at once; example: somebody who may push writes 'aaa: <ada's key>' and adds their own key to ada's line; ada's next fetch warns of nothing, and every message ada sends to anybody is encrypted to the stranger too. Seen with a user who has one computer. ran: scratch test in core/inbox (0 warnings, the stranger's machine.open returns a message from ada to grace)
- **2026-12-26 16:11 · Sascha** — bughunt: change: blocker: core/inbox/trust.go:34 (lower) against core/people/people.go same - class: two different rules for 'the same name': the people list compares with EqualFold, the record of known keys and Slug with ToLower; names with s have a second spelling with U+017F (long s), which is equal for the first and new for the second; example: a hand-written line '<U+017F>ascha: <own key>' above sascha's line: Find(sascha) returns it, its key counts as the first one seen, and roster.keys(sascha), which Send encrypts to, gives only the stranger's key, with nothing unconfirmed. It lasts until a jaira write sorts the list again (then Find is right). ran: scratch test in core/inbox (Parse, roster, keys: 1 good key, the stranger's, 0 fresh)
- **2026-12-26 16:11 · Sascha** — bughunt: change: internal/tui/inbox.go:241 chatSent - class: the sent text is taken out of the line only when nothing was typed after it; example: 'first' is on its way and the person types on, the line is 'first and more'; after 'sent' all of it stays, and the next enter sends 'first' a second time. Taking the sent text off the front would keep only what is new. read: TestTheChatKeepsItsPersonWhileTheListChanges expects exactly this line
- **2026-12-26 16:11 · Sascha** — bughunt: change: internal/tui/inbox.go:236-250 chatSent - class: one status line, and the later case overwrites the earlier; example: this computer's key was published and the send then failed (error branch returns first), or the recipient has an unconfirmed key: the person is not told that their key went onto the people list; jaira msg prints it in both cases. read
- **2026-12-26 16:11 · Sascha** — bughunt: change: core/inbox/box.go:397 badEntry - class: a row for many messages is named after the newest one, so it gets a new key when that one leaves the ref; example: 'one' and 'two' cannot be opened on a second computer and the row is acknowledged; 'two' is taken off the ref first: '1 message cannot be opened' comes back as news. The comment above it promises the opposite. ran: scratch test in core/inbox (0 entries after the ack, 1 after the last line was removed)
- **2026-12-26 16:11 · Sascha** — bughunt: change: core/people/people.go:331 onlyKeys, used by Alias (:226) and Rename (:278) - class: a line with only keys is taken for a leftover, but it is also the line of every colleague who only opened the board; example: 'people rename alex bob' with bob a real colleague joins the two without a word, where the help of both commands (internal/cli/people.go, 'refused with exit 3') promises a refusal, and no command takes them apart again. Safe for the text: bob's key is unconfirmed afterwards. read
