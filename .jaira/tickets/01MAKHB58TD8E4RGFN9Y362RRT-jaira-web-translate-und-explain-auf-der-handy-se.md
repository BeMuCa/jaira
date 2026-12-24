---
id: 01MAKHB58TD8E4RGFN9Y362RRT
title: "jaira web: Translate und Explain auf der Handy-Seite, vom Cockpit ausgefuehrt"
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Person liest am Handy die Notizen eines wartenden Tickets in ihrer Sprache und laesst sich jede einzelne erklaeren, wie im Acceptance-Fenster des Cockpits."
context: |-
  Auf /waiting kann man seit KZ1CGZ entscheiden, aber die Notizen stehen nur im Original da: Translate und Explain gibt es nur im Cockpit am Rechner.
  Entschieden von Alex am 2026-12-24:
  - Die Seite weiss nichts selbst: sie legt eine Bitte ab, ein offenes Cockpit fuehrt sie mit seinem eigenen Code aus und schreibt die Antwort zurueck, die Seite zeigt sie. So wie Execute heute (KZ1CGZ).
  - Bitten und ihre Antworten gibt es nur nach Face ID (Sitzung aus KZ1CGZ, core/phone); ohne laufendes Cockpit sagt die Seite das.
  - Teil von Release 0.7.0. Reihenfolge: erst Uebersetzen/Erklaeren samt Weg, dann Antworten, dann Overview; alle drei aendern register.tsx und core/web.
  Was es gibt: translate(), explainNote() und phoneDecisions() in core/mod/builtin/jaira-cockpit/hooks/register.tsx; 'jaira web decisions take|done' in internal/cli/web_phone.go; Ablage in core/phone/store.go. Heute kennt der Weg nur Entscheidungen.
  Zu langsam fuer Lesen: das Cockpit fragt alle 10 Sekunden nach, vor dem ersten Handy jede Minute.
  Falle: translate() und explainNote() lesen Titel, Notizen und Sprache aus den Atomen des offenen Acceptance-Fensters. Vom Handy aus ist es zu, und am Rechner kann gerade ein anderes Ticket darin offen sein.
definition-of-done: "Ein gemeinsamer Weg fuer Bitten der Seite an das Cockpit: Art, Ticket, Antwort; die naechsten Tickets fuegen nur neue Arten hinzu; Entscheidungen laufen weiter wie bisher; Test"
tags:
  - web
  - cockpit
blocked-by: []
related: []
follows: 01MAJKK1Q0EMA70YNV2QKZ1CGZ
commits: []
created-at: 2026-12-24T08:05:39Z
updated-at: 2026-12-24T08:29:55Z
updated-by: Sascha
claimed-by: NVV6MG-2228035
claimed-at: 2026-12-24T08:06:16Z
outcome-what: "Auf /waiting gibt es nach Face ID Translate (Kopf und Notizen, zweiter Druck Original) und Explain an jeder Notiz. Die Seite legt eine signierte Bitte ab (Art, Ticket, Text; core/phone/ask.go), das offene Cockpit holt sie mit 'jaira web asks take', antwortet mit dem Code seines Acceptance-Fensters und schreibt mit 'asks done' zurueck; nur eine entsperrte Seite liest die Antwort. Das Cockpit fragt alle 2 s, solange die Seite offen ist. Neu: POST /api/asks, POST /api/asks/answers."
outcome-why: Auf dem Handy standen die Notizen nur im Original; Uebersetzen und Erklaeren gab es nur am Rechner.
outcome-resolves: "DoD 1-8 mit Proof. Geprueft: Nebenlaeufigkeit (12 Cockpits, eine Abholung; eine langsame Antwort haelt keine andere auf), Fehlerpfade (kein Cockpit, Modell faellt aus, Antwort zu lang), Eingaben (fremde Art, fremde Notiz, id als Pfad), Rechte (keine, fremde, abgelaufene, wiederholte Unterschrift). Offen fuer die Person: Punkt 9, am echten Handy."
review-summary: none
review-gaps: "Zusammengelegt: das Lesen der Ablage (onFile fuer Entscheidungen und Bitten), huntIn, toRead, translated und reasonFor je einmal fuer Fenster und Handy. Stehen gelassen: Take und TakeAsk bleiben zwei, weil eine Entscheidung zwischen Abholen und Pruefen git fragt und eine Bitte nicht; texts.ts hat schon vorher zwei Schluessel 'answer'."
---

# jaira web: Translate und Explain auf der Handy-Seite, vom Cockpit ausgefuehrt

## Definition of Done

- [x] Ein gemeinsamer Weg fuer Bitten der Seite an das Cockpit: Art, Ticket, Antwort; die naechsten Tickets fuegen nur neue Arten hinzu; Entscheidungen laufen weiter wie bisher; Test
  proof: core/phone/ask.go (Ask, SubmitAsk, TakeAsk, FinishAsk, Answers); register.tsx phoneAnswer; TestAnAskGoesToTheCockpitOnceAndItsAnswerBack, TestAnAskReachesTheCockpitAndItsAnswerOnlyAnUnlockedPage
- [x] Translate zeigt Kopf und Notizen des Tickets in der Sprache aus settings.json des Cockpits, ein zweiter Druck das Original; ohne eingestellte Sprache sagt die Seite, wo man sie setzt; Test
  proof: register.tsx translateForPhone; board.test.ts 'Translate gives every text of head and notes ...', 'said on the phone: no language set'; ask.test.ts readerOf; im Browser: zweiter Druck zeigt das Original
- [x] Explain an jeder Notiz zeigt den Satz, den das Cockpit am Rechner zeigen wuerde, mit demselben Prompt und demselben Speicher; Test
  proof: register.tsx reasonFor (eine Funktion fuer Fenster und Handy); board.test.ts 'Explain gives the sentence the pane shows: same prompt, same store'
- [x] Eine Bitte vom Handy aendert nichts am offenen Acceptance-Fenster am Rechner, und Execute schreibt weiter den Originaltext aufs Ticket; Test
  proof: board.test.ts 'the pane open on MG677R/K7P2QX stays as it is, marks and all', 'Execute from the phone after Translate writes the original onto the ticket'
- [x] Solange eine Seite entsperrt offen ist, holt das Cockpit eine Bitte in etwa 2 Sekunden ab; ohne offene Seite fragt es nicht oefter als heute; gemessen und Test
  proof: register.tsx phoneAsks/isPageOpen; board.test.ts 'asked for every two seconds while a page is open, and never without one'; gemessen im Browser gegen jaira web: 1,1 bis 1,7 s vom Druck bis zur Abholung
- [x] Ohne Sitzung, abgelaufen, falsch unterschrieben oder wiederholt: keine Bitte wird angenommen und kein Modell gefragt; Test
  proof: core/phone/ask_test.go: TestAnAskNobodyMaySignIsRefusedTwice, TestAnAskCountsOnceAndShortly, TestWhatIsSignedAsOneThingIsNoOther, TestARemovedPhoneAsksNothing; web_test.go TestThePhonesPathsAnswerToAProofOnly
- [x] Laeuft kein Cockpit, scheitert das Modell oder kommt keine Antwort, sagt die Seite es und der Knopf geht wieder; Test
  proof: ask.ts settled, ask.test.ts 'a press: ...'; board.test.ts 'said on the phone: ...'; im Browser: ohne Cockpit nach 20 s Meldung, Knopf wieder an
- [x] docs/PHONE.md und core/release/notes/<ID>.md nennen Translate und Explain
  proof: docs/PHONE.md 'Use it', core/release/notes/362RRT.md
- [ ] seen by a person: auf dem Handy nach Face ID Translate und Explain an einem wartenden Ticket druecken; Text in der eigenen Sprache, zweiter Druck zeigt das Original

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-24 08:06 · Sascha** — teamlead 2026-12-24, rules on this server: push the branch to origin (the fork) after every commit, never to upstream. Affected tests run directly (go test -p 2, nice); a full suite only as 'flock -o ~/.cache/heavy-tests.lock nice go test -p 2 ./...', other workers share the machine. /tmp is a RAM disk: use TMPDIR=$HOME/.cache/go-tmp for Go. Follow-ups KTASHP (answers) and WKMZ1K (overview) build on the request path made here, so keep it general but do not build their kinds.
- **2026-12-24 08:06 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 08:11 · Sascha** — Entscheidungen des Workers (offen fuer Widerspruch): 1) Eigene Schlange 'jaira web asks take|done' neben 'decisions': so bleiben Entscheidungen unberuehrt, ein aelteres Cockpit verschluckt keine Bitte, und eine langsame Entscheidung haelt keine Bitte auf. Go kennt keine Arten; eine neue Art ist ein Eintrag im Cockpit (PHONE_ASKS) und ein Knopf auf der Seite. 2) Antworten liest die Seite mit einem signierten Blick (POST /api/asks/answers), nie ueber GET /api/phone, das jeder am Proxy lesen kann. Derselbe Blick ist das Lebenszeichen der entsperrten Seite. 3) Das Cockpit liest alle 2 s nur die Datei mit diesem Lebenszeichen (kein Prozess); jaira startet es alle 2 s nur, solange es frisch ist. 4) Eine Bitte gilt 1 Minute: danach wartet niemand mehr, und kein Modell wird gefragt. 5) 'settings.json des Cockpits' = ~/.jaira/settings.json, Schluessel language (languageOf).
- **2026-12-24 08:25 · Sascha** — teamlead 2026-12-24: port 443 of tailscale serve, port 7420 and the user service jaira-web belong to the person's live phone page for another board: leave them running, use another port for tests, and never install a built jaira into ~/.local/bin (other workers run that binary). Clean up large scratch folders in /tmp.
- **2026-12-24 08:25 · Sascha** — Herausgefunden: Die Engine des Cockpits laesst $ nur in direkt benannte Funktionen: eine Tabelle Art -> Funktion laedt nicht ('$ itself is passed as an argument'), darum ein switch in phoneAnswer (die fruehere Notiz nennt noch PHONE_ASKS). Im echten Browser geprueft (Headless-Chromium, virtueller Authenticator, HTTPS-Proxy, Wegwerf-Board, Cockpit durch ein Skript mit denselben jaira-Aufrufen nachgestellt): registrieren, entsperren, Translate, Explain, Original, Execute signiert den Originaltext, Lock nimmt die Uebersetzung weg.
