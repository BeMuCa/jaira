---
id: 01MAMQKDEG6BDEZHVEKFCHNDPH
title: "jaira web: am Rechner entscheiden, mit Windows Hello oder Touch ID"
status: critique
ready: true
creator: Sascha
assignee: Sascha
goal: "Eine Person registriert im Web jedes Geraet mit Passkey - Windows Hello, Touch ID, Android, einen Sicherheitsschluessel (FIDO2) - und entscheidet damit genauso sicher wie heute mit dem iPhone."
context: |-
  Alex am 2026-12-24: die Seite soll am Rechner und am Handy nutzbar sein. Execute verlangt heute ein registriertes Geraet mit Passkey.
  Der Code in core/web/ui/src/pages/waiting/model/passkey.ts ist nicht an das iPhone gebunden (userVerification required, ES256), am Rechner hat es niemand probiert; Texte und Befehle sagen ueberall 'phone'.
  Sorge: laufen Agenten auf demselben Rechner wie der Browser, duerfen sie die Freigabe nicht ausloesen koennen.
definition-of-done: "Ein Rechner registriert sich mit dem Einmal-Code wie ein Handy, mehrere Geraete nebeneinander; Execute, Antworten und Overview gehen dort; Test mit virtuellem Passkey"
tags:
  - web
  - acceptance
blocked-by: []
related: []
follows: 01MAMQK9WKXADCVJH6KJM95NQG
commits: []
created-at: 2026-12-24T19:14:15Z
updated-at: 2026-12-27T19:53:31Z
updated-by: Sascha
claimed-by: NVV6MG-3847523
claimed-at: 2026-12-27T19:33:28Z
executed-by: opus-5-6 medium
outcome-what: "core/phone checks RS256 (RSA from 2048 bits) beside ES256 and the page offers both; 'jaira web device' (alias 'phone'); page, cockpit, help and docs name every kind of device; a key without a PIN gets its own message; docs/PHONE.md says what an agent beside an open session can do"
outcome-why: "Windows Hello on some TPMs has only RS256, and every text spoke of Face ID on a phone, so no computer could be registered with confidence"
outcome-resolves: "Items 1-4 and 6-8 with the tests named in their proofs, items 1, 2, 7, 8 also tried on the real page in Chromium with a virtual authenticator. Checked: concurrency (registry lock unchanged), error paths (browser errors mapped, others kept), unusual input (foreign, short and mismatched keys, empty signatures), permissions (verified flag on every session). Item 5 is for a person: register on Windows and Execute."
review-summary: "core/mod/builtin/jaira-cockpit/hooks/texts.ts:153 and core/web/ui/src/pages/waiting/model/ask.ts:40 still say 'phone' to a person who may have pressed on a computer (item 4); say 'on the page' and 'a device'"
round: 2
back-from: critique
back-by: lane
back-count: 1
---

# jaira web: am Rechner entscheiden, mit Windows Hello oder Touch ID

## Definition of Done

- [x] Ein Rechner registriert sich mit dem Einmal-Code wie ein Handy, mehrere Geraete nebeneinander; Execute, Antworten und Overview gehen dort; Test mit virtuellem Passkey
  proof: core/phone/passkey_test.go TestDevicesOfEveryKindRegisterAndDecide (three virtual passkeys side by side); internal/cli/web_phone_test.go TestAPhonesDecisionReachesTheCockpitAndItsAnswerThePhone, TestAnAskReachesTheCockpitAndItsAnswerOnlyAnUnlockedPage, TestTheLastOverviewGoesOnlyToAnUnlockedPage; tried on the real page in Chromium with a CDP virtual authenticator: register, unlock, Execute, taken by 'jaira web decisions take'
- [x] Jede Entsperrung verlangt die Person (Gesicht, Finger oder PIN); ein Geraet ohne diese Pruefung wird abgelehnt; Test
  proof: core/phone/verify.go checkAuth (kind notVerified); core/phone/passkey_test.go TestDevicesOfEveryKindRegisterAndDecide refuses register and unlock without the verified flag; passkey.test.ts 'ES256 and RS256 are offered, and always with the person checked'
- [x] Was ein Agent auf demselben Rechner bei offener Sitzung koennte, ist geprueft und in docs/PHONE.md ehrlich beschrieben; eine kuerzere Sitzung am Rechner ist erwogen und die Wahl begruendet
  proof: docs/PHONE.md, section 'What does not': agent at an open session, Lock, why 12 hours stay; measured in Chromium
- [x] Texte sagen 'device' statt 'phone', wo beides gemeint ist; 'jaira web phone' geht weiter; bestehende Registrierungen bleiben gueltig, Test
  proof: internal/cli/web_phone.go newWebPhoneCmd (device, alias phone); internal/cli/web_phone_test.go TestPhonesAreListedAndRemoved; core/phone/passkey_test.go TestARegistrationOfAnOlderJairaStaysValid
- [ ] seen by a person: am Windows-Rechner registriert und ein Ticket mit Execute entschieden
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/CHNDPH.md
- [x] Registrieren und Entsperren gehen mit Windows Hello, Touch ID, Android und einem FIDO2-Schluessel mit PIN: ES256 und RS256 (RSA ab 2048 Bit) werden angeboten und in core/phone geprueft, jeder andere Schluessel und eine zum Schluessel nicht passende Signatur abgelehnt; Go-Tests je Verfahren (decision Alex 2026-12-27)
  proof: core/phone/verify.go passkey; passkey.ts pubKeyCredParams; core/phone/passkey_test.go TestDevicesOfEveryKindRegisterAndDecide, TestAnyOtherKeyIsNotRegistered, TestASignatureThatDoesNotFitTheKeyIsRefused
- [x] Seite und Hilfe nennen nicht mehr nur Face ID, sondern passen zu jedem Geraet; ein Schluessel ohne PIN bekommt eine Meldung, die sagt, was zu tun ist (decision Alex 2026-12-27)
  proof: PhoneBar.svelte, phone-words.ts notVerified; passkey.test.ts 'a key without a PIN is told what to do, whoever notices it'; seen in Chromium with a key without a PIN

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-27 19:32 · Sascha** — Alex 2026-12-27: Registrierung im Web nicht nur vom iPhone, auch Windows-Schluessel und andere. Teamlead, im Code gelesen: core/web/ui/src/entities/phone/model/passkey.ts bietet nur alg -7 (ES256) an, core/phone/verify.go parseKey nimmt nur ECDSA P-256; Windows Hello kann je nach TPM nur RS256 (-257). Die Texte 'Face ID' stehen in PhoneBar, WaitingPage, NewTicketForm, AssigneeSelect, UnlockButton, message.ts und im Cockpit (phone-words.ts). Der Sitzungsschluessel im Browser bleibt ES256. blocked-by M95NQG entfernt: die Seite fuer Rechner und Handy steht laengst auf master. Den Versuch am echten Windows-Rechner macht Alex; ohne ihn bis signoff arbeiten.
- **2026-12-27 19:33 · Sascha** — parent session: uds:/run/user/1001/cc-socks/1916361.sock
- **2026-12-27 19:46 · Sascha** — decision (worker 2026-12-27): the session stays 12 hours on a computer too. Measured in Chromium: the session's private key lies readable in the browser profile (IndexedDB log), also after Lock and after closing the browser. A program of the same user takes it in minute 1 as well as in hour 12, so a shorter session stops nobody; docs/PHONE.md says so.
- **2026-12-27 19:46 · Sascha** — decision (worker 2026-12-27): 'jaira web device' is the new name, 'phone' its alias; Go types, JSON keys, ~/.jaira/phone and the API paths keep 'phone' so that old registrations and cockpits stay valid. A browser reports cancel, no PIN and an unknown key all as NotAllowedError, so one message names all three. Not fixed, older than this ticket: Lock ends a session only in the browser, the server does not know of it; a server-side end of a session would close that. Browser test setup: chromium_headless_shell needs unpacked debs (LD_LIBRARY_PATH) and a font (FONTCONFIG_FILE), --ignore-certificate-errors-spki-list for the TLS proxy.
- **2026-12-27 19:51 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
- **2026-12-27 19:52 · Sascha** — critique: core/mod/builtin/jaira-cockpit/hooks/texts.ts:153 and core/web/ui/src/pages/waiting/model/ask.ts:40 still say 'phone' to a person who may have pressed on a computer (item 4); say 'on the page' and 'a device'
- **2026-12-27 19:52 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 19:53 · Sascha** — worked: in-progress on opus-5-6 medium (by jaira move)
