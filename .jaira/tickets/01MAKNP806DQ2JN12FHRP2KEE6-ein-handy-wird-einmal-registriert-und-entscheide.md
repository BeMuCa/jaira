---
id: 01MAKNP806DQ2JN12FHRP2KEE6
title: Ein Handy wird einmal registriert und entscheidet in allen Projekten von jaira web
status: testing
ready: true
creator: Sascha
assignee: Sascha
goal: Eine Person registriert ihr Handy einmal und entsperrt mit einem Face ID alle Projekte desselben Rechners.
context: |-
  Heute gehoert ein registriertes Handy zu einem Repo: die Ablage liegt unter dem Zustand des Repos (phonesOf in internal/cli/web_phone.go). Zeigt jaira web mehrere Projekte (Ticket davor), muesste man sich je Projekt neu registrieren und entsperren.
  Entschieden von Alex am 2026-12-24: ein Face ID fuer alle Projekte; eigenes Ticket, weil es die Sicherheit betrifft.
  Regeln aus KZ1CGZ bleiben: Einmalcode nur am Terminal, Sitzung 12 Stunden, jede Entscheidung unterschrieben, gilt einmal und nur fuer das Ticket wie angezeigt, das Cockpit prueft noch einmal. Siehe core/phone und docs/PHONE.md.
  Falle: gilt eine Unterschrift in allen Projekten, muss das Projekt mit unterschrieben sein, sonst liesse sich eine Entscheidung in ein anderes Projekt tragen.
  Auf dem Server ist schon ein iPhone fuer ein Projekt registriert: es soll ohne neue Registrierung weiter gehen.
definition-of-done: "Ein Code, eine Registrierung, eine Entsperrung: danach lassen sich Entscheidungen und Bitten in jedem Projekt desselben jaira web unterschreiben; Test mit zwei Projekten"
tags:
  - web
blocked-by: []
related: []
follows: 01MAKNP3FGBRC45JF4BTP0HR0G
commits: []
created-at: 2026-12-24T09:21:36Z
updated-at: 2026-12-24T11:16:42Z
updated-by: Sascha
claimed-by: NVV6MG-868569
claimed-at: 2026-12-24T10:41:01Z
outcome-what: "Handys und Einmalcode liegen einmal je Rechner (~/.jaira/phone), die Schlange je Projekt unter dessen key; jede Unterschrift nennt das Projekt; alte Registrierungen je Projekt werden uebernommen; die Seite haelt eine Sitzung fuer alle Projekte"
outcome-why: "Ein Handy war nur in dem Projekt bekannt, in dem es registriert wurde; mit mehreren Projekten auf einer Seite haette man sich je Projekt neu registriert und entsperrt"
outcome-resolves: "Ein Code, eine Registrierung, ein Face ID fuer alle Projekte; eine Entscheidung gilt nur im unterschriebenen Projekt; rm, Sperren und Ablauf gelten ueberall. Geprueft: gleichzeitige Uebernahme, Abbruch mittendrin (erst schreiben, dann loeschen), unlesbare alte Datei, doppelte Namen und Schluessel"
review-summary: none
review-gaps: "zwei Kommentare angepasst, die noch je Projekt registrierte Handys beschrieben (hub.go, passkey.ts); sonst nichts: die Sonderablage fuer Boards in Unterordnern und storeOf/clear je Projekt fielen schon mit der Aenderung weg"
---

# Ein Handy wird einmal registriert und entscheidet in allen Projekten von jaira web

## Definition of Done

- [x] Ein Code, eine Registrierung, eine Entsperrung: danach lassen sich Entscheidungen und Bitten in jedem Projekt desselben jaira web unterschreiben; Test mit zwei Projekten
  proof: internal/cli/web_hub_test.go TestOnePhoneDecidesInEveryProjectAndEachTimeInOne; core/phone/registry_test.go TestOneSessionOpensEveryProjectAndEachSignatureOne
- [x] Die Unterschrift nennt das Projekt; eine Entscheidung oder Bitte aus Projekt A wird in Projekt B abgelehnt, auch bei gleicher Ticket-Id; Test
  proof: core/phone/verify.go open (Projekt im unterschriebenen Text); TestOnePhoneDecidesInEveryProjectAndEachTimeInOne (gleiche Ticket-Id in zwei Projekten, 409), TestOneSessionOpensEveryProjectAndEachSignatureOne (auch an der Seite vorbei in die Schlange gelegt)
- [x] Ein vorher je Projekt registriertes Handy geht nach dem Update weiter, ohne neue Registrierung; Test
  proof: core/phone/registry.go adopt; internal/cli/web_hub_test.go TestAPhoneRegisteredForOneProjectGoesOn; core/phone/registry_test.go TestPhonesOfEachProjectAreTakenOver
- [x] 'jaira web phone ls|rm' gelten fuer alle Projekte; ein entferntes Handy entscheidet nirgends mehr, offene Entscheidungen in jedem Projekt werden abgelehnt; Test
  proof: core/phone/registry.go Remove; core/phone/registry_test.go TestAPhoneAndItsSessionEndInEveryProject; TestOnePhoneDecidesInEveryProjectAndEachTimeInOne (rm und ls aus einem Ordner ohne Board)
- [x] 'Sperren' und Ablauf nach 12 Stunden gelten fuer alle Projekte zugleich; Test
  proof: core/web/ui/src/pages/waiting/model/passkey.ts store/lock, passkey.test.ts 'Lock ends the session another tab stored'; Ablauf: core/phone/registry_test.go TestAPhoneAndItsSessionEndInEveryProject '12 hours'
- [x] docs/PHONE.md und core/release/notes/<ID>.md sagen, dass ein Handy jetzt alle Projekte dieses Rechners entscheidet
  proof: docs/PHONE.md 'That is once for this computer', core/release/notes/P2KEE6.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

- [x] core/phone: Registry (Handys, Code) je Rechner, Store (Schlange) je Projekt, Projekt mit unterschrieben, Uebernahme alter Ablagen; Tests
- [x] internal/cli: phonesOf auf Rechner und Projekt, phone add|ls|rm ohne Board; Tests mit zwei Projekten
- [x] Seite: eine Sitzung fuer alle Projekte, Projekt in der Unterschrift, Texte; Tests und Build
- [x] docs, Hilfe, Release-Notes

## Progress
- **2026-12-24 10:40 · Sascha** — teamlead 2026-12-24, rules on this server: this branch is stacked on feat/p0hr0g, which is in its second round (four hunt findings, among them Lock and the place of the phones): read P0HR0G's notes first and merge feat/p0hr0g in again when it gets commits. Push to origin (the fork) after every commit, never to upstream; no pull request. Only tests of what the change touches (nice -n 10 go test -p 2, TMPDIR=$HOME/.cache/go-tmp); heavy runs only through 'heavy <command>', no full suite: it runs once for the whole stack. The live page is the user service jaira-web on port 7420 behind tailscale 443 with a registered iPhone in ~/.jaira/repo/competence-leader-*/phone: never write there, test the move of old registrations on a copy with a JAIRA_HOME of your own. Never install into ~/.local/bin.
- **2026-12-24 10:41 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-24 10:43 · Sascha** — Entscheidungen des Workers (offen fuer Widerspruch), nichts davon braucht eine Person: 1) Handys und Einmalcode liegen einmal je Rechner in ~/.jaira/phone; die Schlange (Entscheidungen, Bitten) bleibt je Projekt, neu unter ~/.jaira/phone/projects/<key>, derselbe key wie in der Adresse. So sind Ablage und unterschriebenes Projekt immer dasselbe. 2) Das Projekt steht im unterschriebenen Text vor dem Inhalt (jaira-decision-v2, ask, look), nicht als Feld je Art: eine Pruefstelle fuer alle drei. 3) Alte phones.json aller Projekte werden beim ersten Zugriff zusammengelegt und danach geloescht; eine unlesbare haelt das Entscheiden mit ihrem Pfad an, statt uebersprungen zu werden: sonst koennte ein entferntes Handy spaeter wiederkommen. 4) Derselbe Name aus zwei Projekten bleibt zweimal stehen, 'phone rm <name>' entfernt alle dieses Namens: ein verlorenes Handy darf nicht mit dem zweiten Schluessel weiter entscheiden. 5) Vor dem Update gesendete, noch nicht abgeholte Entscheidungen nennen kein Projekt und gelten nicht mehr; einmal neu druecken. 6) 'phone add|ls|rm' brauchen kein Board mehr als Startordner.
