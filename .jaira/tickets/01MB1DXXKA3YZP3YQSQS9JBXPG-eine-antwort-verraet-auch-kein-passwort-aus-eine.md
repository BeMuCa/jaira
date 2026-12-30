---
id: 01MB1DXXKA3YZP3YQSQS9JBXPG
title: Eine Antwort verraet auch kein Passwort aus einer Verbindungsadresse
status: testing
ready: true
creator: Sascha
goal: Eine Antwort des Teamleads enthaelt auch keinen Teil einer geheimen Umgebungsvariable.
context: |-
  Aus dem Review von AHVD53: die Pruefung vor dem Senden findet nur ganze Werte von Umgebungsvariablen.
  Beispiel: DATABASE_URL=postgres://app:<passwort>@db/app ist gesetzt; der Satz 'It is <passwort>' geht durch.
  Stelle: core/inbox/answering.go:414, private() und looksSecret(). Heute verbieten es nur die Regeln der Rolle.
definition-of-done: Passwort und Benutzerteil einer URL aus einer Umgebungsvariable werden einzeln gesucht und die Antwort abgelehnt; Test
tags:
  - cli
blocked-by: []
related: []
commits: []
created-at: 2026-12-29T17:35:21Z
updated-at: 2026-12-29T21:33:08Z
updated-by: Sascha
assignee: Sascha
assigned-by: Sascha
claimed-by: NVV6MG-2009781
claimed-at: 2026-12-29T21:13:41Z
executed-by: sonnet-5-6 medium
outcome-what: "private() sucht auch Benutzer und Passwort jeder URL in Umgebungsvariablen, auch mit Komma, Anfuehrung oder Slash im Passwort"
outcome-why: "Die Pruefung fand nur ganze Werte, ein einzelnes Passwort ging durch"
outcome-resolves: "DoD 1-3: Teile werden einzeln gesucht, gewoehnliche Woerter nicht, Release-Note liegt bei"
review-summary: none
review-gaps: none
test-verdict: "pass: core/inbox reply tests, wintrap, role check green (exit 0), vet clean"
hunt-verdict: "fail: a password that begins with # ? / (or digits before them) is not found (answering.go:414)"
round: 2
back-from: testing
back-by: lane
back-count: 1
---

# Eine Antwort verraet auch kein Passwort aus einer Verbindungsadresse

## Definition of Done

- [x] Passwort und Benutzerteil einer URL aus einer Umgebungsvariable werden einzeln gesucht und die Antwort abgelehnt; Test
  proof: core/inbox/answering.go urlSecrets, private(); TestAReplyCarriesNoPartOfAURLInTheEnvironment
- [x] Kurze, gewoehnliche Woerter wie der Name einer Datenbank fuehren zu keiner Ablehnung; Test
  proof: core/inbox/answering.go isWord; TestAReplyCarriesNoPartOfAURLInTheEnvironment (ordinary words)
- [x] core/release/notes/<ID>.md
  proof: core/release/notes/9JBXPG.md

## Options

- [ ] brainstorm
- [ ] planning

## Plan

<Steps, in order — filled in by the pre-process step, or by you.>

## Progress
- **2026-12-29 21:13 · Sascha** — Teamlead 2026-12-29: branched from master. Small: parts of a URL value in core/inbox/answering.go, nothing more. Subagents (hunter, reviewer) on sonnet, mechanical ones on haiku. Correct blockers only, edges become notes without another round. While building only the touched tests, through 'heavy'; CI runs the whole suite.
- **2026-12-29 21:21 · Sascha** — decision (worker 2026-12-29): a URL part is not searched when shorter than 6 bytes, or only letters and -_. and shorter than 12 (ordinary words: app, postgres, db_user). Such a password goes through; the role's rules still forbid it. Host, database name and query parameters are not searched. 'oauth2' as URL user would be refused.
- **2026-12-29 21:21 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-29 21:21 · Sascha** — critique: kein Befund; core/pr/remote.go und limits.go:95 haben nichts Wiederverwendbares (limits.go erkennt nur, zerlegt nicht)
- **2026-12-29 21:21 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-29 21:21 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-29 21:22 · Sascha** — waiting: bug hunt (subagent, sonnet) since 21:22
- **2026-12-29 21:23 · Sascha** — bughunt: change: blocker: core/inbox/answering.go:402 - class: the userinfo pattern excludes characters a password may hold, so the whole URL is not recognised and neither password nor user name is refused. Comma and apostrophe are valid unencoded in URL userinfo (Go url.Parse accepts them); slash, ?, # and space are not valid but are found unencoded in real env values. Examples: JT_P=postgres://app:abcd,EF12gh@db/app (also abcd'EF12gh, ab/cdEF12gh, abcd#EF12gh, abcd?EF12gh, 'abcd EF12gh') then a reply 'It is abcd,EF12gh' passes private() and looksSecret(). The comma exclusion keeps lists like amqp://a@h1,amqp://u:p@h2 apart, so a fix has to hold both. ran: scratch go test calling a.private with each value (private="" for all six)
- **2026-12-29 21:23 · Sascha** — bughunt: change: core/inbox/answering.go:429 - class: the plain-word filter also drops real passwords, while the release note core/release/notes/9JBXPG.md promises any user name or password of a URL is refused. Examples: under 6 characters (redis://:Xy7!q@h) and letters-only under 12 (postgres://app:hunterqwe@h) both pass. Related: a proxy value without scheme (HTTP_PROXY=user:s3cr3t-pw@proxy:8080, accepted by curl) has no '://' so its parts are not looked at. Fix is wording of the note or a tighter filter. ran: same scratch test for the first two; the scheme-less form by reading line 402
- **2026-12-29 21:23 · Sascha** — bughunt: change: core/inbox/answering.go:429 - class: conventional token user names are not seen as ordinary words, so any reply naming them is refused. Examples: env https://oauth2:TOKEN@gitlab/x refuses every reply holding 'oauth2' (e.g. 'the oauth2 login is done'); same for x-access-token and x-token-auth, which are letters and hyphens but 12 or more characters. ran: same scratch test
- **2026-12-29 21:23 · Sascha** — bughunt: pre-existing: core/inbox/answering.go:371 (also :255) - class: the one-reply-per-question check reads Re from the message copy, and Forget (core/inbox/archive.go:462) drops the whole Mail including Re; example: the user deletes the agent's reply from jaira messages, then 'jaira answering reply <same key>' sends a second reply to the colleague. blame: lines older than a5511f04f. read, not run
- **2026-12-29 21:23 · Sascha** — hunt report: 3 change findings (1 blocker) and 1 pre-existing, as notes on 9JBXPG | read: core/inbox/answering.go and the release note whole, answering_test.go whole; package core/inbox: box.go, envelope.go, private.go, archive.go, trust.go, keys.go, limits.go, part of inbox.go, plus internal/cli/answering.go | not read: ages, chat, chatquestion, control, derive, look, mention, rows, slug (not on the reply path); package tests not run, only the scratch probe
- **2026-12-29 21:23 · Sascha** — bughunt: done at a5511f04f - first hunt, 4 findings (3 change, 1 of them blockers, 1 pre-existing); concurrency, error paths, input, permissions checked; files: core/inbox/answering.go core/inbox/answering_test.go core/release/notes/9JBXPG.md
- **2026-12-29 21:24 · Sascha** — testing: class: userinfo holds characters the pattern excluded; example: postgres://app:abcd,EF12gh@db -> reply passes; fix: cut the value at every :// and take everything up to an @, unless the authority is a plain host:port; test over the characters. Hunter's other two change notes (short/plain passwords, scheme-less proxy, oauth2) are edges, left for the person; only the release-note wording is corrected along
- **2026-12-29 21:24 · Sascha** — worked: testing on sonnet-5-6 medium (by jaira move)
- **2026-12-29 21:30 · Sascha** — worked: in-progress on sonnet-5-6 medium (by jaira move)
- **2026-12-29 21:31 · Sascha** — critique round 2: kein Befund. testing: note: edge: class: URL, deren Passwort '/', '?' oder '#' enthaelt und deren Kopf wie host:port aussieht (app:12/34@db, Token ab/cd@host) wird uebersprungen; fix: hostPort-Ausnahme enger
- **2026-12-29 21:31 · Sascha** — worked: critique on sonnet-5-6 medium (by jaira move)
- **2026-12-29 21:31 · Sascha** — worked: optimize on sonnet-5-6 medium (by jaira move)
- **2026-12-29 21:31 · Sascha** — waiting: bug hunt, fix check (subagent, sonnet) since 21:31
- **2026-12-29 21:32 · Sascha** — bughunt: change: blocker: core/inbox/answering.go:414 (with hostPort :402) - class: the "URL plainly begins with its host" shortcut fires whenever the text before the first / ? # looks like host or host:digits, although that / ? # may stand inside the password, so no userinfo is taken and the password goes out in the reply; example: JT_Z=postgres://app:#Secr3tPassw0rd@db/app and a reply "It is #Secr3tPassw0rd" is accepted; same for a password starting with ? or / , for digits before them (2024#Secr3tPassw0rd, 1/Secr3tPassw0rd), and by the same pattern for a user-only token with a slash (https://abc/def123456@host, read); the doc comment at :404 promises any character; the test at answering_test.go:370 only has these characters after letters, which is the one case that works; ran: go test -overlay <scratch test> -run TestZHunt ./core/inbox/ (a.private returned "" for all five passwords)
- **2026-12-29 21:32 · Sascha** — hunt report: 1 finding (1 change, 1 blocker), a note on 9JBXPG | read as a diff since a5511f04f: core/inbox/answering.go (file printed whole), answering_test.go, release note | nothing left unchecked; the spawn context showed me the two commit subjects of the ticket before the hunt
- **2026-12-29 21:32 · Sascha** — bughunt: done at 89c6b2fd1 - fix check, 1 findings (1 change, 1 of them blockers, 0 pre-existing); concurrency, error paths, input, permissions checked; files: core/inbox/answering.go core/inbox/answering_test.go core/release/notes/9JBXPG.md
- **2026-12-29 21:33 · Sascha** — testing: class: die Ausnahme 'URL beginnt mit Host' raet falsch, wenn /?# im Passwort steht; example: postgres://app:#Secr3t@db; fix: Ausnahme ganz weg, jedes @ zaehlt; nur ein Name mit Punkt vor einem pfadartigen Rest wird nicht als Benutzer gesucht
