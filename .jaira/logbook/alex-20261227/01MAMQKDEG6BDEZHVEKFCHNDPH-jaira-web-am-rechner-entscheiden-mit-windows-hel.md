---
id: 01MAMQKDEG6BDEZHVEKFCHNDPH
title: "jaira web: am Rechner entscheiden, mit Windows Hello oder Touch ID"
status: done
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
commits:
  - acdf88ba77222abcfa27a6af5210dae037d5ae85
  - 1268b8a1c36e96f0ae4ffcb688cdb2ef1ca87d72
  - 70c45c5a75bfc79cfcd5611637bcba6589d0fff1
created-at: 2026-12-24T19:14:15Z
updated-at: 2026-12-27T21:03:01Z
updated-by: alex
claimed-by: NVV6MG-204341
claimed-at: 2026-12-27T20:08:50Z
executed-by: opus-5-6 medium
outcome-what: "core/phone checks RS256 (RSA from 2048 bits) beside ES256 and the page offers both; 'jaira web device' (alias 'phone'); page, cockpit, help and docs name every kind of device; a key without a PIN gets its own message; docs/PHONE.md says what an agent beside an open session can do"
outcome-why: "Windows Hello on some TPMs has only RS256, and every text spoke of Face ID on a phone, so no computer could be registered with confidence"
outcome-resolves: "Items 1-4 and 6-8 with the tests named in their proofs, items 1, 2, 7, 8 also tried on the real page in Chromium with a virtual authenticator. Checked: concurrency (registry lock unchanged), error paths (browser errors mapped, others kept), unusual input (foreign, short and mismatched keys, empty signatures), permissions (verified flag on every session). Item 5 is for a person: register on Windows and Execute."
review-summary: "Until now jaira web took only ES256 passkeys and every text spoke of Face ID on a phone. Now the page offers ES256 and RS256, and core/phone checks both by the kind of the registered key (RSA from 2048 bits, anything else refused), so a Windows Hello whose TPM has only RS256 can register too. The session key in the browser stays ES256, and old registrations are read unchanged. A device that did not check the person is refused when it registers and at every press, by the page and by the server, with its own message that names the missing PIN of a security key. 'jaira web device' is the new name of 'jaira web phone', which stays as an alias; 'add' without a name now calls the device 'device'. Page, cockpit, help and docs speak of devices, and docs/PHONE.md says what a program of the same user can do with an unlocked page, also after Lock, and why the session stays 12 hours."
round: 2
back-from: critique
back-by: lane
back-count: 1
review-gaps: |-
  note: limit: no real Windows Hello, Touch ID, Android or FIDO2 key was tried, only software passkeys and a virtual authenticator; DoD 5 is the person's check of the real thing
  note: limit: a program running as the user of the unlocked browser can decide as that person for up to 12 hours, also after Lock; docs/PHONE.md says so and names 'jaira web device rm' as what ends it
  note: elsewhere: core/web/ui/src/entities/phone/model/passkey.ts store.drop - Lock ends a session only in the browser, the server never hears of it; there before this change, a server-side end would be a new ticket
test-verdict: "pass: core/phone and core/web with -race, internal/cli phone/hub/ask tests, wintrap, shipped manifest and 172 page tests green (RC=0), committed dist is what the sources build. DoD 1-4, 6-8 verified in the tree. Real page in Chromium with a virtual authenticator: ES256 and RS256 each register, unlock, Execute, and 'jaira web decisions take' hands the decision out; a key without a PIN gets 'a security key needs a PIN'. Without a terminal 'web device add' exits 3, 'rm' of an unknown name exits 3; two 'add' at once leave one whole code. Left for the person: item 5 (Windows). whole suite: not run yet"
hunt-verdict: "pass: bughunt done at 1268b8a1c, 0 change, 0 pre-existing"
review-verdict: "accept: the diff meets DoD 1-4 and 6-8, no defects found; DoD 5 (a real Windows computer) is open for the person, and the whole suite still has to run once before acceptance"
review-round: 2
review-verdict-gaps: |-
  note: limit: no real Windows Hello, Touch ID, Android or FIDO2 key was tried, only software passkeys and a virtual authenticator; DoD 5 is the person's check of the real thing
  note: limit: a program running as the user of the unlocked browser can decide as that person for up to 12 hours, also after Lock; docs/PHONE.md says so and names 'jaira web device rm' as what ends it
  note: elsewhere: core/web/ui/src/entities/phone/model/passkey.ts store.drop - Lock ends a session only in the browser, the server never hears of it; there before this change, a server-side end would be a new ticket
review-check: "1. cd ~/projects/.worktrees/jaira-chndph && mkdir -p ~/.cache/chndph && go build -o ~/.cache/chndph/jaira ./cmd/jaira && tailscale serve --bg --https=8447 7431 && ~/.cache/chndph/jaira web --no-open --port 7431 --allow-host \"$(tailscale status --json | jaira json get Self.DNSName | sed \"s/\\.$//\")\" - it prints the address name and keeps running  2. In a second terminal run PATH=\"$HOME/.cache/chndph:$PATH\" claude in a project with a ticket waiting for you, and close other Claude sessions of that project: the cockpit opens, now with this build (jaira 0.8.0 refuses an RS256 key)  3. In a third terminal run ~/.cache/chndph/jaira web device add windows - it prints a code like ABCD-EFGH  4. On the Windows computer open https://<that name>:8447/waiting, type the code, press Check code, then Register this device - Windows Hello asks for face, finger or PIN, and the button Unlock to decide appears  5. Press Unlock to decide and confirm - the page says \"Open until\" with a time 12 hours ahead  6. seen by a person: choose the project, press Execute on a ticket you really want to decide - the page says Sent, then Accepted or Given back, and the ticket has left its lane; afterwards run tailscale serve --https=8447 off"
given-back: 0 before round 2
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
- [x] seen by a person: am Windows-Rechner registriert und ein Ticket mit Execute entschieden
  proof: seen by Sascha in the cockpit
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
- **2026-12-27 19:53 · Sascha** — worked: critique on opus-5-6 medium (by jaira move)
- **2026-12-27 19:53 · Sascha** — worked: optimize on opus-5-6 medium (by jaira move)
- **2026-12-27 19:57 · Sascha** — waiting: bug hunt (subagent) and the cockpit's plugin tests since 19:57
- **2026-12-27 20:01 · Sascha** — testing: cockpit plugin tests by file, 1334 pass; two in board.test.ts ('a worker that stands still ...', 'a standstill is left ...') hit the 5 s test limit at load 20 and pass twice in a row alone (1.5-3.5 s) on HEAD and on the base alike: not this change. That run read texts.ts before 1268b8a1c; the two alone ran on HEAD. waiting: bug hunt (subagent) since 19:54
- **2026-12-27 20:07 · alex** — hunt report: 0 findings | read whole: core/phone with phonetest and passkey_test.go, internal/cli/web.go and web_phone.go, entities/phone passkey.ts and phone.svelte.ts, write-ticket writer, AssigneeSelect, NewTicketForm, UnlockButton, waiting ask.ts, PhoneBar, WaitingPage, phone-words.ts, docs/PHONE.md; read only as a diff: README.md, docs/COMMANDS.md, texts.ts, shipped.sha256, the other tests (they ran); dist equals a fresh vite build; ran green: go test core/web core/shipped, go test -race -count=3 core/phone, internal/cli tests matching Phone|Web|Ask|Decision|Overview|Doc|Help|Command, 172 page tests | not checked: real Windows Hello, Touch ID, Android or FIDO2 hardware, and no browser was run in this hunt; the cockpit's own tests did not run; the hunter saw the ticket's story (goal, outcome, notes) before reading the code, so the eyes were not fully fresh
- **2026-12-27 20:08 · alex** — bughunt: done at 1268b8a1c - 0 findings (0 change, 0 pre-existing) in 5 modules, first hunt; concurrency, error paths, input, permissions checked; files: README.md core/mod/builtin/jaira-cockpit/hooks/phone-words.ts core/mod/builtin/jaira-cockpit/hooks/texts.ts core/phone/ask_test.go core/phone/passkey_test.go core/phone/phone_test.go core/phone/phonetest/phonetest.go core/phone/registry.go core/phone/registry_test.go core/phone/verify.go core/release/notes/CHNDPH.md core/shipped/shipped.sha256 core/web/change_test.go core/web/ui/dist/assets/index-Br1eOI_o.js core/web/ui/dist/assets/index-CS8l9oD0.js core/web/ui/dist/index.html core/web/ui/src/entities/phone/model/passkey.test.ts core/web/ui/src/entities/phone/model/passkey.ts core/web/ui/src/entities/phone/model/phone.svelte.ts core/web/ui/src/features/write-ticket/model/writer.svelte.ts core/web/ui/src/features/write-ticket/ui/AssigneeSelect.svelte core/web/ui/src/features/write-ticket/ui/NewTicketForm.svelte core/web/ui/src/features/write-ticket/ui/UnlockButton.svelte core/web/ui/src/pages/waiting/model/ask.ts core/web/ui/src/pages/waiting/model/message.test.ts core/web/ui/src/pages/waiting/ui/PhoneBar.svelte core/web/ui/src/pages/waiting/ui/WaitingPage.svelte docs/COMMANDS.md docs/PHONE.md internal/cli/web.go internal/cli/web_phone.go internal/cli/web_phone_test.go
- **2026-12-27 20:08 · alex** — worked: testing on opus-5-6 medium (by jaira move)
- **2026-12-27 20:08 · alex** — waiting: review (fresh agent) since 20:08
- **2026-12-27 20:14 · alex** — review: done at 1268b8a1c
- **2026-12-27 20:14 · alex** — worked: review on opus-5-6 medium (by jaira move)
- **2026-12-27 20:15 · alex** — report: any device with a passkey decides on the page (ES256 and RS256), 'jaira web device' with 'phone' as alias, texts and docs say device | signoff, context 263k of 1000k, cache warm 60 min after the last answer | open: item 5, a person registers on Windows and presses Execute (https://claude.ai/artifact/WCjsGAf1ksmb59ZjedABbi, private to its owner); whole suite: not run yet; branch not pushed; Lock ends a session only in the browser (older than this ticket, no ticket filed)
- **2026-12-27 20:20 · alex** — Accepted from signoff: angenommen:
- note: limit: no real Windows Hello, Touch ID, Android or FIDO2 key was tried, only software passkeys and a virtual authenticator; DoD 5 is the person's check of the real thing
- note: limit: a program running as the user of the unlocked browser can decide as that person for up to 12 hours, also after Lock; docs/PHONE.md says so and names 'jaira web device rm' as what ends it
- note: elsewhere: core/web/ui/src/entities/phone/model/passkey.ts store.drop - Lock ends a session only in the browser, the server never hears of it; there before this change, a server-side end would be a new ticket
- **2026-12-27 20:20 · alex** — cockpit: accepted by the person, signoff -> done
