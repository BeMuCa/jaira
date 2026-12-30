// Every text the cockpit shows a person, in English whatever language the
// person speaks with Claude: one set of words, the same on every machine.
// The ticket's own texts are the one exception: they come from the ticket,
// and Translate in a pane shows them, the open questions and the workers'
// reports in the "language" the person set in their own settings.json
// (register.tsx translate, translateAsks, translateReports).

import { type Execution, type LightReason, oneLine, type Reached, type Waiting } from './board.ts'
import { PRICES } from './prices.ts'
import type { HeadKind } from './phone-words.ts'
import type { Who } from './sessions.ts'

// A write that failed, as register.tsx's Done says it.
export type Lost = { why: string; isUnknown?: boolean }

// A text a person typed, as part of one line: whitespace collapsed (board.ts
// oneLine), cut at max characters with an ellipsis. Counted in code points:
// a cut by UTF-16 index splits an emoji and leaves a lone surrogate in the
// prompt this session is handed.
function inLine(text: string, max: number): string {
  const chars = Array.from(oneLine(text))
  return chars.length <= max ? chars.join('') : `${chars.slice(0, max - 1).join('').trimEnd()}…`
}

// A path in single quotes for a shell line a person or a chat pastes.
function shellQuoted(path: string): string {
  return `'${path.replaceAll("'", `'\\''`)}'`
}

// The last step of a chat the cockpit pulled the ticket for (DF46B9): only the
// chat knows when it wrote its last line, so it removes the copy itself.
function removeCopy(copy: string | undefined): string {
  return copy === undefined ? '' : ` As the very last step, once you write nothing more onto the ticket, decided or not: git clean -fqx -- ${shellQuoted(copy)} - the copy of the ticket the cockpit pulled for this chat; left there, it hides the ticket's ref.`
}

export const t = {
  accept: 'Accept',
  giveBack: 'Give back',
  // The Acceptance pane (2V50Y5): one window for Accept, Give back and the
  // verdict - the ticket, how it got here, and what happens to each note.
  acceptance: 'Acceptance',
  acceptanceOf: (id: string) => `Acceptance of ${id}`,
  done: 'Done:',
  why: 'Why:',
  historyHeading: 'History',
  // How often the ticket lay before a person; pass counts the work's own
  // loops, which are more.
  round: (n: number) => `round ${n}`,
  lastBack: 'Last given back:',
  pass: (n: number) => `pass ${n}`,
  backFrom: (count: number, from: string) => `back ${count}x${from ? ` from ${from}` : ''}`,
  age: (ms: number) => {
    const min = Math.max(0, Math.floor(ms / 60_000))
    return min < 60 ? `${min} min` : min < 48 * 60 ? `${Math.floor(min / 60)} h` : `${Math.floor(min / 1440)} days`
  },
  dodCount: (done: number, total: number, superseded: number) => `DoD ${done}/${total - superseded}${superseded > 0 ? ` (${superseded} superseded)` : ''}`,
  huntOnHead: (state: string) => `bughunt ${state === 'ok' ? '✓ on HEAD' : state === 'fail' ? '✗ not on HEAD' : state === 'skipped' ? '– skipped' : '?'}`,
  review: (verdict: string) => `review: ${verdict || 'none yet'}`,
  commitsFiles: (commits: number, files: number) => `${commits} commit${commits === 1 ? '' : 's'}, ${files} file${files === 1 ? '' : 's'}`,
  prOpen: 'pull request exists',
  releaseNote: 'Release note',
  notesChoose: 'Review notes - choose for each',
  choiceOk: 'ok',
  choiceFix: 'fix',
  choiceTicket: 'ticket',
  explainNote: '?',
  explaining: 'explaining…',
  noReason: 'no explanation came back',
  explainAll: 'Explain all',
  translate: 'Translate',
  translating: 'translating…',
  original: 'Original',
  execute: 'Execute',
  // N5ZZP6: Execute while its row is locked - by its own press or an
  // Explain chat - drawn dim; a press on it does nothing.
  running: 'running…',
  // Execute's lock ran out while its step is still at work: it takes a
  // press again, and a second one may write beside the first.
  stillRunning: (id: string, seconds: number) => `${id}: Execute still at work after ${seconds} s - it takes a press again; look at the ticket before you press once more`,
  // What Execute will do, in the pane's last line before the button.
  // ends: whether to is the terminal lane; elsewhere the line names the lane
  // the ticket goes on to, so nobody reads it as done (M5JSE9).
  summary: (step: 'giveBack' | 'answer' | 'accept' | 'needWhy' | 'noNext' | 'needAnswer' | 'needSeen', fix: number, followUps: number, to: string, ends: boolean) => {
    const into = ends ? to : `accept → ${to}`
    const tickets = followUps > 0 ? ` + ${followUps} follow-up ticket${followUps === 1 ? '' : 's'}` : ''
    switch (step) {
      case 'giveBack': return `Execute: give back${fix > 0 ? ` with ${fix} note${fix === 1 ? '' : 's'} to fix` : ' with what you typed'}${tickets}`
      case 'answer': return 'Execute: send your answer back to the worker'
      case 'accept': return `Execute: ${into}${tickets}`
      case 'needWhy': return `Execute: type why the blocker is accepted${tickets}`
      case 'noNext': return 'Execute: nothing to accept in this lane - mark a note fix, or type what is missing'
      case 'needAnswer': return 'Execute: type your answer to the question first - or mark a note fix'
      case 'needSeen': return `Execute: tick what you checked above first, then ${into}${tickets}`
    }
  },
  // DKMG91: the 'seen by a person' items of the definition of done, which
  // only the person ticks - listed above the review notes, ticked by Accept.
  checkYourself: 'Check yourself - tick what you have seen',
  seenMissing: (id: string, texts: string[]) => `${id}: not accepted - ${texts.length === 1 ? 'one item is' : `${texts.length} items are`} still to check yourself and tick:\n${texts.map(x => `- ${x}`).join('\n')}`,
  noNext: (id: string, lane: string) => `${id} waits in ${lane}, and jaira names no lane after it: nothing to accept there. Mark a note fix, or type what is missing, to give it back.`,
  // PYR4JK: a ticket waiting on its question is answered, never accepted -
  // whether or not jaira names a lane after it.
  needAnswer: (id: string, lane: string) => `${id} waits in ${lane} for the answer to its question: type it in the field, and Execute sends it back to the worker. Mark a note fix to give it back without one.`,
  // Where the surface has no field to type into (mobile).
  needAnswerUntyped: (id: string, lane: string) => `${id} waits in ${lane} for the answer to its question: there is no field to type it here - answer it with Discuss, or an option marked [accept] under Explain. Mark a note fix to give it back without one.`,
  question: 'Question:',
  answerLabel: 'Your answer',
  answerPlaceholder: 'goes onto the ticket as a note and back to the worker',
  answer: 'Answer',
  // isUnknown, here and below: jaira gave no answer, so the write may be on the
  // ticket. The line then says to look, never that it is not there (J5PZMF).
  questionNotCleared: (id: string, { why, isUnknown }: Lost) => `${id}: the answer went back, ${isUnknown ? 'but look on the ticket whether the question is still there; if so,' : 'but the question stays on the ticket -'} clear it with jaira set ${id} question=\n${why}`,
  refused: (id: string) => `${id} was not accepted, nothing was changed:`,
  refusedTicked: (id: string, ns: readonly number[]) => `${id} was not accepted; only definition-of-done item${ns.length === 1 ? '' : 's'} ${ns.join(', ')} ${ns.length === 1 ? 'was' : 'were'} ticked as seen by you:`,
  // jaira gave no answer to ticking item n: it may be ticked (J5PZMF).
  refusedUnsure: (id: string, ns: readonly number[], n: number) => `${id} was not accepted${ns.length === 0 ? '' : `; definition-of-done item${ns.length === 1 ? '' : 's'} ${ns.join(', ')} ${ns.length === 1 ? 'was' : 'were'} ticked as seen by you`}; look on the ticket whether item ${n} is ticked:`,
  seenChanged: (texts: string[]) => `${texts.length === 1 ? 'this item' : 'these items'} changed on the ticket since the pane opened - close it, open it again and look once more:\n${texts.map(x => `- ${x}`).join('\n')}`,
  explain: 'Explain',
  discuss: 'Discuss',
  more: (n: number) => `+${n} more`,
  fewer: 'show fewer',
  theirs: (n: number, names: string[]) => `${n} waiting for ${names.join(', ')}`,
  reasonLabel: 'What is missing?',
  reasonPlaceholder: 'goes onto the ticket as a note',
  decidedBefore: '(decided before)',
  // V7Q8J5: a ticket that comes back after a give-back.
  returnedHeading: 'What you gave back',
  returnedStale: 'No review since you gave it back: the notes below are from before.',
  returnedUnmatched: 'No answers of the review can be matched to this give-back - see for yourself whether it is done:',
  pointFixed: '✓ fixed:',
  pointStays: '✗ stays:',
  pointUnclear: '? unclear:',
  pointWhy: 'why:',
  staysNoWhy: 'the review names no reason',
  unclearNoWhy: 'the review does not say',
  isNew: 'new',
  newUnknown: 'Your give-back did not list the notes that stood then, so new ones are not marked.',
  seenLimits: (n: number, isOpen: boolean) => `${isOpen ? '▾' : '▸'} ${n} known limit${n === 1 ? '' : 's'} you accepted before - ${isOpen ? 'hide' : 'show'}`,
  moreLabel: 'Anything else?',
  morePlaceholder: 'optional, goes onto the ticket with the notes',
  blockerNeedsWhy: (id: string) => `${id}: a blocker is not marked fix - type why it is accepted anyway, or mark it fix`,
  blockerNeedsTyping: (id: string) => `${id}: a blocker is not marked fix - accepting it needs a reason typed in a terminal or on the desktop; nothing was accepted`,
  whyLabel: 'Why accept it with the blocker?',
  whyPlaceholder: 'required - goes onto the ticket as a decision',
  // KZ1CGZ: a decision a phone signed on the page of jaira web, as the page
  // and the band say what became of it.
  phoneGone: (id: string) => `${id} is not on the list of what waits for you in this cockpit; nothing was done`,
  phoneBusy: (id: string) => `${id} is being decided in the cockpit right now; nothing was done, look at the ticket and press Execute again`,
  phoneOther: (id: string) => `${id}: the page and this cockpit read the review's notes differently; nothing was done - decide in the cockpit, or restart jaira web and it`,
  phoneMoved: (id: string, lane: string) => `${id} left ${lane}; the cockpit is finishing the rest`,
  phoneSilent: (id: string) => `${id} did not move, and the cockpit has no reason to give; look at the ticket`,
  phoneBroke: (id: string, why: string) => `${id}: the cockpit stopped halfway (${why}); look at the ticket before you decide again`,
  phoneDecided: (id: string) => `${id}: carrying out what you decided on the page`,
  // 362RRT: why the page on a phone gets no answer to what it asked for.
  phoneAskUnknown: 'the cockpit on the computer does not know this button; restart its Claude Code session, or run jaira update there',
  phoneAskBroke: (why: string) => `the cockpit stopped halfway (${why}); press again`,
  phoneNoBoard: 'the cockpit could not read the board on the computer; press Reload to try again',
  phoneUnread: (id: string) => `${id} could not be read (jaira show or jaira lanes gave no answer); nothing was done, press again`,
  phoneAskGone: (id: string) => `${id} is not on the list of what waits for you in the cockpit`,
  phoneAnswerLost: 'the cockpit had an answer and could not hand it over; read it in the cockpit',
  phoneNoLanguage: (file: string) => `No language is set. Put "language": "Deutsch", or yours, into ${file} on the computer, then press Translate again.`,
  phoneNoTranslation: 'No translation came back; press Translate again.',
  // KTASHP: what became of an answer, an Explain or a Discuss pressed there.
  phoneAskHere: (why?: string) => `${why === undefined ? '' : `The session that asked could not be reached (${oneLine(why).slice(0, 160)}). `}Your answer went into the session of the cockpit open on the computer, which reads it as soon as it is free.`,
  phoneAskNowhere: 'No session took your answer. It is kept in ~/.jaira/questions on the computer; tell the session there yourself.',
  phoneAskNoted: (id: string) => `It is noted on ${id}.`,
  phoneAskChanged: 'That question reads differently now. Nothing was sent; look at it again.',
  phoneAskUnread: 'the answer is empty or cannot be read; nothing was sent',
  phoneNoQuestion: (id: string) => `${id} has no open question any more; nothing was started`,
  phoneChatBusy: (id: string) => `a button on ${id} is still at work in the cockpit; nothing was started, press again in a moment`,
  phoneNoteGone: 'this note is not in the review any more; reload the page',
  acceptedDespite: 'accepted with a blocker not fixed',
  alreadyIn: (id: string, lane: string) => `${id} is already in ${lane}: someone else decided it meanwhile. Nothing was written.`,
  nothingToFix: (id: string) => `${id}: no note is marked fix now and nothing is typed - mark one, type what is missing, or press Execute to accept`,
  followUpsOf: (id: string) => `Follow-up tickets of ${id}`,
  followUpsLost: (id: string, texts: string[]) => `These notes of ${id} were marked follow-up, but jaira named no ticket for them; the note on ${id} says why for each:\n${texts.map(x => `- ${x}`).join('\n')}`,
  movedMeanwhile: (id: string, lane: string, now: string) => `${id} is no longer in ${lane} but in ${now}: someone else decided it meanwhile. Nothing was written.`,
  accepted: (id: string, lane: string) => `${id} accepted: ${lane}`,
  backIn: (id: string, to: string) => `${id} back in ${to}`,
  acceptedBy: (head: string, who: Who) => `${head}; ${t.carrier(who)} goes on`,
  noWorker: (head: string, why: string) => `${head}; no worker started: ${oneLine(why)}`,
  notReached: (head: string, tab: string, what: string) => `${head}; its worker is at work in tab ${tab}, but could not be typed to - type ${what} there. No second worker started.`,
  lookFirst: (head: string, why: string) => `${head}; ${oneLine(why)} - look there before you start a worker`,
  carrier: (who: Who) => (who === 'old' ? 'the worker that carried it' : who === 'there' ? 'its worker on another computer' : 'a new worker'),
  // Offered where the computer that works a ticket does not answer.
  silentHeader: 'No answer',
  goOnHere: 'Go on here',
  leaveThere: 'Leave it there',
  phoneGoesOn: (id: string, who: Who) => `${id} goes on on this computer, with ${t.carrier(who)}`,
  phoneGoesOnThere: (id: string) => `${id}: the other computer answers again, it goes on there`,
  whom: (who: Who) => (who === 'old' ? 'the old worker' : who === 'there' ? t.carrier(who) : who === 'new' ? 'a new worker' : who === 'none' ? 'nobody (no worker started)' : 'nobody for sure'),
  workerIs: (who: Who, worker: string) =>
    `worker ${who === 'old' ? 'that carried it ' : who === 'new' ? 'new ' : ''}${oneLine(worker)}`,
  returnedTo: (id: string, who: Who) => `${id} given back to ${t.carrier(who)}`,
  tabsUnreadable: (head: string) => `${head}; Herdr's tab list could not be read, so it is unknown whether its worker still runs - no worker started. Check its tab, and start one only if none runs.`,
  workerBlocked: (head: string, where: string, what: string) => `${head}; its worker waits at an approval dialog in ${where} - answer it there, then type ${what} into it. No Enter was pressed for you.`,
  dialogBeforeEnter: (handed: string, pane: string, what: string) => `${handed}; an approval dialog opened in pane ${pane} before the Enter - answer it there, then press Enter if ${what} still waits in its input.`,
  // The one line Accept and Give back hand this session, the teamlead's,
  // after a move that went through: what happened, and what already runs.
  // Each says who decided — '(Person, Cockpit)' — and leads with the
  // ticket, so a teamlead stops listing it as open the moment it arrives.
  // worker: who carries it on, where Accept handed it over; never clipped,
  // the teamlead has to read whether to start one.
  toSessionAccepted: (id: string, from: string, to: string, next: string, worker?: string) =>
    `jaira-cockpit: ${id}: accepted, ${from} -> ${to} (Person, Cockpit)${next ? `; ${inLine(next, 400)}` : ''}${worker ? `; ${worker}` : ''}`,
  // What a press that needs nothing of the teamlead says later, in passing.
  briefAccepted: (id: string, from: string, to: string, next: string) => `accepted ${id}, ${from} -> ${to}${next ? ` (${inLine(next, 120)})` : ''}`,
  briefGivenBack: (id: string, to: string, who: Who) => `${id} given back to ${to}, with ${t.carrier(who)}`,
  briefAnswered: (id: string) => `${id}'s question answered, its worker has the answer`,
  briefPr: (n: number, tickets: string[]) => `pull request #${n} for ${tickets.join(', ')} is open ('jaira pr --watch --number ${n}' follows it)`,
  briefPrInSignoff: (id: string, branch: string) => `Accept on ${id}: the pull request for ${branch} is being opened, ${id} stays in signoff`,
  startable: (ids: readonly string[]) => `can start now: ${ids.join(', ')}`,
  nextUnread: 'what can start now could not be read: look with jaira next --all',
  afterDone: (items: readonly string[]) => `still owed after done: ${inLine(items.join('; '), 200)}`,
  noPrSeen: (id: string, branch: string, why: string) => `jaira-cockpit: Accept on ${id} started the pull request for ${branch}, and none was found (${why}) - look at the tab ${id}/pr`,
  // J5PZMF: a jaira still running at its time limit may have done its work.
  noAnswer: 'jaira gave no answer in time, so it is unknown whether it did it',
  gatesUnread: 'jaira gave no answer in time to whether the gates let it through, so it was not moved on',
  moveUnknown: (id: string, to: string) => `${id}: jaira gave no answer in time, so it is unknown whether the move to ${to} went through - reading where the ticket is`,
  moveWent: (id: string, to: string) => `${id} is in ${to}: the move went through`,
  moveNot: (id: string, to: string, now: string) => `jaira gave no answer in time; read again, ${id} is in ${now}: the move to ${to} did not go through`,
  moveUnread: (id: string, to: string) => `jaira gave no answer in time, and ${id} could not be read either: it is unknown whether the move to ${to} went through - look with jaira show ${id} before you press again`,
  acceptedNote: (from: string, to: string) => `accepted by the person, ${from} -> ${to}`,
  stoppedBefore: (to: string) => `stopped before ${to}`,
  // Two named after the ticket, or several holding its newest commit: both
  // are 'could each be its branch', and the line says only that.
  branchAmbiguous: (id: string, branches: string[]) => `${branches.join(' and ')} could each be ${id}'s branch and none is its worktree's: no branch picked for it - start its worker or pull request on the right one by hand`,
  acceptAmbiguous: (id: string, branches: string[], to: string) => `${branches.join(' and ')} could each carry ${id}'s commits and none is its worktree's: nothing moved - check out the right one and run 'jaira move ${id} --to ${to} --force' there`,
  acceptNoteLost: (id: string, { why, isUnknown }: Lost) => `${id} accepted; ${isUnknown ? 'look on the ticket whether the note saying so is there' : 'the note saying so was not written'}: ${oneLine(why).slice(0, 120)}`,
  toSessionGivenBack: (id: string, from: string, to: string, who: Who, reason: string, worker: string) =>
    `jaira-cockpit: ${id} given back: ${inLine(reason, 120)}, ${t.workerIs(who, worker)} (Person, Cockpit; ${from} -> ${to})`,
  afterAcceptFailed: (id: string) => `the next step after ${id} failed, see the cockpit`,
  failed: (what: string) => `${what} failed`,
  afterAccept: (id: string) => `Next step after ${id}`,
  staysDone: (id: string) => `${id} stays in done; start the next step by hand.`,
  // A pull request handed to the teamlead to follow (CRASZS): once each.
  followPr: (n: number, tickets: string[]) =>
    `jaira-cockpit: pull request #${n} for ${tickets.join(', ')} is open - follow it: run 'jaira pr --watch --number ${n}' under a Monitor (one line per change, it ends when the pull request is merged or closed)`,
  // .jaira/pr-when says signoff: Accept opens the pull request first, and
  // done waits for its review round.
  prOpensInSignoff: (id: string, branch: string) => `${id} stays in signoff: opening the pull request for ${branch} in a Herdr tab; press Accept again once its review round is settled`,
  toSessionPrInSignoff: (id: string, branch: string) =>
    `jaira-cockpit: the person pressed Accept on ${id}; this board opens the pull request in signoff, so the pr lane is opening it for ${branch} and ${id} stays in signoff until the review round is settled`,
  prElsewhere: (branch: string) => `the forge lists a pull request for ${branch}, but none is open from this repository's origin - merged, closed, or another fork's branch of the same name; check it and move the ticket by hand`,
  prWaitsSignoff: (branch: string, pending: string[]) => `the pull request for ${branch} waits: ${pending.join(', ')} not in signoff yet`,
  notSettled: (branch: string, unsettled: string[]) => `the review round of ${branch} is not settled:\n${unsettled.map(u => `- ${u}`).join('\n')}`,
  staysInLane: (id: string, lane: string) => `${id} stays in ${lane}; nothing was moved.`,
  prStarted: (id: string, branch: string) => `${id}: opening the pull request for ${branch} in a Herdr tab`,
  acceptedNoPr: (id: string, hint: string) => `${id} accepted; ${hint}`,
  prWaits: (branch: string, pending: string[]) => `no pull request for ${branch} yet: ${pending.join(', ')} not in done`,
  prUnchecked: (why: string) => `pull requests not checked (${why})`,
  // A ticket the branch names that no board lists and that is not filed away.
  mayBePending: (id: string, why: string) => `${id} may still be open: ${why}`,
  isRejected: (id: string) => `${id} is rejected, and the branch still carries its work`,
  onNoList: 'no board lists it',
  noRolesForge: "this jaira does not know 'jaira roles forge'; update it with: jaira self upgrade",
  noForge: (branch: string) => `${branch} has commits to propose, but no pull request can be opened from here: this repository needs an origin on GitHub or GitLab, or git config jaira.forge github (or gitlab).`,
  noRemoteFor: (repo: string) => `Pull requests go to ${repo}, and no remote here points at it: add it with git remote add upstream <its URL>.`,
  landStarted: (id: string, branch: string) => `${id}: landing ${branch} on the default branch in a Herdr tab (no pull requests on this board)`,
  landWaits: (branch: string, pending: string[]) => `${branch} does not land yet: ${pending.join(', ')} not in done`,
  cannotLand: (why: string) => `Nothing lands from here: ${why}`,
  noOrigin: 'this repository has no remote origin to land on.',
  landNeedsHerdr: (branch: string) => `${branch} lands on the default branch from a Herdr tab of its own (HERDR_ENV=1 or Herdr App, and spawn.sh from jaira roles install).`,
  prNeedsHerdr: (branch: string) => `${branch} needs a pull request, which opens in a Herdr tab of its own (HERDR_ENV=1 or Herdr App, and spawn.sh from jaira roles install).`,
  noteOn: (id: string) => `Note on ${id}`,
  copyNotRemoved: (id: string, path: string, { why, isUnknown }: Lost) => `${id}: the copy pulled into the main checkout ${isUnknown ? 'may still be there and hide' : 'is still there and hides'} its ref (${oneLine(why)}); remove it: git clean -fqx -- ${shellQuoted(path)}`,
  noteLost: (id: string, { why, isUnknown }: Lost, note: string, to: string) => `${id} moved to ${to}, but ${isUnknown ? 'look on the ticket whether the note with your reason is there' : 'the note with your reason was not written'}: ${why}\n${isUnknown ? 'Only if it is not, add' : 'Add'} it by hand: jaira note ${id} '${note.replaceAll("'", `'\\''`)}'`,
  tooOld: (installed: string, needed: string) => `jaira ${installed} is too old for this cockpit: it needs ${needed} or later. Some buttons will fail until you update jaira.`,
  released: (latest: string, installed: string) => `jaira ${latest} is released (this is ${installed})`,
  update: 'Update',
  dismiss: 'Dismiss',
  dismissed: (version: string) => `jaira ${version} dismissed: the band offers the next release again`,
  updateJaira: 'Update jaira',
  upToDate: (version: string) => `jaira ${version} is already the latest release`,
  upgradeTitle: (from: string, to: string) => `Update jaira ${from} -> ${to}?`,
  upgradeIntro: (from: string, to: string) =>
    `Nothing has been written yet. Update runs 'jaira self upgrade' (${from} -> ${to}), then 'jaira update --roles --lanes' in this repository. What that would change here, as the jaira installed now sees it (--dry-run):`,
  confirmUpgrade: (to: string) => `Update to ${to}`,
  cancel: 'Cancel',
  upgrading: (to: string) => `updating jaira to ${to}...`,
  upgraded: (to: string) => `jaira updated to ${to}`,
  noRoomUpdate: 'No room for a pane here: widen the terminal and press Update again.',
  dryRunFailed: "Nothing was written and no update is offered: 'jaira update --roles --lanes --dry-run' gave no preview. It said:",
  close: 'Close',
  bandTitle: 'jaira-cockpit',
  noRoom: 'No room for a pane here: widen the terminal and press Acceptance again.',
  readExplanation: 'Read explanation',
  reviewedIn: (round: number) => `review of pass ${round}, changed since`,
  // The band's row: one mark per check, counts for the review's findings.
  markDod: 'DoD',
  markHunt: 'bughunt',
  // A ticket on the short path: what nobody checked, and why that was taken.
  notChecked: (path: string, left: readonly string[]) => `${path}: not checked: ${left.length === 0 ? 'nothing left out' : left.join(', ')}`,
  shortPathWhy: 'Why the short path:',
  markBlockers: (n: number) => `${n} blocker${n === 1 ? '' : 's'}`,
  markNotes: (n: number) => `${n} note${n === 1 ? '' : 's'}`,
  markOldReview: (round: number) => `review of pass ${round}`,
  markBlockersUnknown: '? blockers',
  markNotesUnknown: '? notes',
  // The Acceptance pane: what the ticket is for, then how it got here.
  goal: 'Goal:',
  // The light on top of the Acceptance pane: its colour, the reason it names
  // first, and how many more there are.
  light: { green: 'green', yellow: 'yellow', red: 'red' } as Record<'green' | 'yellow' | 'red', string>,
  lightAccept: 'accept',
  lightMore: (n: number) => ` (+${n} more)`,
  lightReason: (r: LightReason): string => {
    const s = (n: number) => (n === 1 ? '' : 's')
    switch (r.kind) {
      case 'refused': return 'the review gives it back'
      case 'blockers': return `${r.n} blocker${s(r.n)} in the review`
      case 'staleHunt': return 'bughunt not on HEAD'
      case 'noHunt': return 'no bughunt yet'
      case 'dodOpen': return `${r.n} DoD item${s(r.n)} open`
      case 'dodIncomplete': return 'DoD not complete'
      case 'notReviewed': return t.noVerdict
      case 'freeVerdict': return "the verdict uses none of the lane's words"
      case 'reservation': return 'the review has a reservation'
      case 'oldReview': return t.reviewedIn(r.round)
      case 'notesUnknown': return 'review notes not kept'
      case 'notes': return `${r.n} review note${s(r.n)} to weigh`
      case 'byAPerson': return `${r.n} 'seen by a person' item${s(r.n)} open`
      case 'question': return 'an open question'
      case 'huntUnknown': return 'bughunt unknown'
    }
  },
  noVerdict: 'not reviewed yet',
  notesNotKept: 'The notes of that review were not kept: a later lane rewrote them.',
  explanationOf: (id: string) => `Explanation of ${id}`,
  decided: 'decided',
  decidedAs: 'Decided:',
  ownAnswer: 'Own answer…',
  recommended: '(recommended)',
  ownLabel: 'Your answer',
  ownPlaceholder: 'goes onto the ticket as a decision',
  decide: 'Decide',
  decidedOn: (id: string) => `${id}: decision noted on the ticket`,
  answer: 'Answer',
  enterLeft: (where: string) => `${where}, at an approval dialog: answer it, then press Enter there`,
  yes: 'Yes',
  no: 'No',
  answeredTo: (id: string, r: Reached) =>
    'to' in r ? `${id}: answer noted and typed into ${r.to}` : 'held' in r ? `${id}: answer noted on the ticket - its worker was not reached: ${r.held}` : `${id}: answer noted on the ticket - no worker runs`,
  // The line into this session, the teamlead's, once a person answered a
  // ticket's open question: whether its worker already has it, so the
  // teamlead neither forwards it a second time, nor starts a second worker
  // beside one that only could not be typed into, nor leaves it lying.
  answerFor: (id: string, text: string, r: Reached) =>
    'to' in r
      ? `jaira-cockpit: ${id}: ${text} (Person, Cockpit) - answered the ticket's open question, noted on the ticket, question cleared, typed into ${r.to}; forward nothing`
      : 'held' in r
        ? `jaira-cockpit: ${id}: ${text} (Person, Cockpit) - answered the ticket's open question, noted on the ticket, question cleared; its worker still runs but was not reached (${r.held}) - start no second worker, tell it there`
        : `jaira-cockpit: ${id}: ${text} (Person, Cockpit) - answered the ticket's open question, noted on the ticket, question cleared; no worker runs - carry it on`,
  actionGiveBack: '[give back]',
  actionAccept: '[accept]',
  decisionFor: (id: string, text: string) =>
    `jaira-cockpit: ${id}: ${text} (Person, Cockpit) - decided in the explanation pane, noted on the ticket, not acted on`,
  answerOn: (id: string) => `Answer on ${id}`,
  readDecision: 'Read decision',
  decisionOf: (id: string) => `Decision on ${id}`,
  noSpawn: 'A chat of its own opens in a Herdr tab through spawn.sh, and none was found: run jaira roles install.',
  noBoard: 'No jaira board here.',
  explainAsked: (id: string) => `${id}: a subagent of this session explains the finding; read it under Read explanation`,
  discussHere: (id: string) => `${id}: the open question is talked through in this chat`,
  // Without Herdr the session itself is asked: the same requests spawn.sh
  // types into a tab of its own (lane explain and discuss there) — a change to
  // one belongs in the other. jaira runs with -C: a ticket in a worktree is
  // "on its ref and not on your disk" anywhere else.
  explainBySubagent: (id: string, dir: string, copy?: string) =>
    `The cockpit's Explain on ${id}, without Herdr: start one subagent (Agent tool) with exactly the prompt below and do nothing on ${id} yourself. When it is done, tell me in one line that the explanation of ${id} is on the ticket, under Read explanation in the cockpit.\n\n` +
    `Read ticket ${id} with jaira -C '${dir}' show ${id} --brief (title, goal, question, review, the newest bug hunt and the latest notes). Explain the review on ${id} in plain words: where it stands, what each note in review-gaps means in one everyday sentence, which options there are and which you recommend. Where review.verdict_gaps is not empty and differs from review.gaps, the verdict is from an earlier round and a later lane rewrote review-gaps: the review's notes are those in review.verdict_gaps - read them wherever this says review-gaps, and say that the ticket changed since. ` +
    `Then write the same explanation onto the ticket as one note with exactly these lines: jaira -C '${dir}' note ${id} "explain: Status: DoD <done>/<all> ok|fail | tests ok|fail | blockers ok|fail | bughunt on HEAD ok|fail|unknown|skipped\n[<class>] <one note, one everyday sentence>\n1) <option, one line> [accept]\n2) <option, one line> [give back]\nRecommendation: <number> - <why, one sentence, naming the note it is about>" - with real line breaks in the text. ` +
    `The status line: DoD, tests and blockers each end in ok or fail, bughunt on HEAD in one of ok, fail, unknown or skipped; blockers is ok when review-gaps has no blocker: line; bughunt on HEAD ends in the brief's bughunt.state word as it stands - ok, fail, unknown (a hunted file is changed and not committed, so nobody can tell; never write fail for it) or skipped (the ticket runs no hunt after a fix, by choice) - and in fail when bughunt is null (no hunt finished); only a brief without a bughunt key, from an older jaira, falls back to: ok when the newest 'bughunt: done at <commit>' note names the commit git -C '${dir}' rev-parse --short HEAD prints. ` +
    `One [<class>] line per note in review-gaps, the class exactly one of: [blocker] - a wrong result, data loss, a crash, a security hole; [small edge] - formally fine, one round of about ten minutes closes it; [known limit] - cannot be solved here and is documented; [not this ticket] - belongs elsewhere, say where. A note that states its class keeps it - blocker: is [blocker], note: edge: [small edge], note: limit: [known limit], note: elsewhere: [not this ticket]; the cockpit shows that class beside yours. Classify first; nothing else per note, no line on why it matters. ` +
    `Two to four options with 1) 2) 3) 4) at the start of the line - the numbers the person picks by in the cockpit - in the order you recommend them, no fixed order. Each option ends in [give back] when it means giving the work back to change something, [accept] when it means accepting the ticket as it is, and no mark when it is neither. When no note is a blocker, the recommendation says plainly that the ticket can be accepted as it is. ` +
    `Change nothing else, commit nothing, do not move the ticket. Answer in the language the person speaks with this session; keep the words Status:, Recommendation:, ok, fail and the class marks in English, the cockpit reads them.` +
    removeCopy(copy),
  discussInThisChat: (id: string, dir: string, back: string, copy?: string) =>
    `The cockpit's Discuss on ${id}, without Herdr: ticket ${id} waits for a decision of mine. Read it with jaira -C '${dir}' show ${id} --brief (the question field and the latest notes), explain the question and the options to me in plain words and ask me. ` +
    `When I have decided: write the decision in one sentence onto the ticket with jaira -C '${dir}' note ${id} "decision: <decision>" and clear the question with jaira -C '${dir}' set ${id} question=. If the decision means the work goes on, move the ticket back yourself, exactly so: jaira -C '${dir}' move ${id} --to ${back} (without --what/--why/--resolves: the ticket has its outcome already, and the decision is in the note). ` +
    `Accept it into the next lane only when I say yes to that explicitly. Change no code. Answer in the language I speak with you.` +
    removeCopy(copy),
  copyLeft: (id: string, path: string) => `${id}: the copy pulled into the main checkout for a chat is still there and hides its ref; once no chat on ${id} runs any more, remove it: git clean -fqx -- ${shellQuoted(path)}`,
  chatHoldsCopy: (id: string, kind: string) => `The ${kind} chat on ${id} is still open and removes the copy of the ticket pulled for it when it ends. Finish that chat first.`,
  opened: (id: string) => `${id}: opened in a Herdr tab of its own`,
  context: (k: number) => `context ${k}k`,
  cacheLeft: (min: number) => `cache ${min} min left`,
  cacheCold: 'cache cold',
  hintCompact: '/compact advised',
  hintNew: 'start a new session',
  guardQuestion: (k: number, min: number, usd: string, isGuess: boolean) => `The prompt cache went cold ${min} min ago. Sending writes ${k}k tokens to it again (about ${usd}${isGuess ? ` at the standard $${PRICES.unknown.input} per million input tokens, this model's own price is not known` : ''}). What now?`,
  guardSend: 'Send',
  guardCompact: 'Compact first',
  guardClear: 'Start over (/clear)',
  guardCancel: 'Cancel',
  guardHeader: 'Cold cache',
  threadsOpen: (q: number, s: number) => `threads: ${q} open question(s), ${s} left lying`,
  threadsNone: 'No conversation threads yet.',
  asksTitle: 'Waiting for you',
  asksNone: 'No question is waiting for you.',
  asksNoTicket: 'no ticket',
  answerInChat: 'Answer in the chat…',
  asksDone: 'x done',
  asksAnswered: 'Answered',
  asksNoneOpen: 'open questions to the person: none',
  // E38458: where the person is, told with every message while they are not at
  // the computer, and once when they are again.
  isAway: (until: string) => `the person is away${until}: write no reports, go on with all work that needs nothing from them, and collect what does as questions in the list; being away is no consent and gives no new right (jaira-teamlead: When the person is away)`,
  isAwayWithMandate: (until: string) => `the person is away${until} and lets you accept for them: write no reports, go on with all work, and take their own tickets from signoff to done, to the pull request and the merge, without --force; what jaira refuses, and every question only they can answer, waits (jaira-teamlead: When they let you accept)`,
  isOnPhone: (until: string) => `the person is on the phone${until}: answer in one or two lines, no tables, ask only as a choice`,
  isNotHere: (until: string) => `the person is not at the computer${until}: questions to them wait; your report to the teamlead and its status line go on as always; being away is no consent and gives no new right`,
  isAtComputer: 'the person is at the computer again: answer as usual',
  isBack: (what: string) => `the person is back. Begin your answer with a short summary of this, in their language - every ticket accepted for them, done, decided without them, waiting for them -, then answer what they wrote:\n${what}`,
  writesAway: 'the person wrote this themselves and stays away on purpose: answer it in one or two lines, then go on as before',
  until: (clock: string) => ` until ${clock}`,
  whereYouAre: 'Where you are:',
  atComputer: 'at the computer',
  onPhone: 'on the phone',
  away: 'away',
  allProjects: 'all projects',
  setBack: 'Back',
  setPhone: 'Phone',
  setAway: 'Away',
  setBackAll: 'Back everywhere',
  setPhoneAll: 'Phone everywhere',
  setAwayAll: 'Away everywhere',
  acceptsForYou: 'the teamlead accepts for you',
  mandateOn: 'Away: accept for me',
  mandateOff: 'Away: accept nothing',
  mandateSwitch: 'Accepting while you are away',
  mandateCut: "jaira could not write that you are back, so the teamlead accepts nothing for you any more; 'jaira mandate on' turns it on again",
  mandateStuck: "jaira could not write that you are back, and the teamlead may still accept for you: run 'jaira back' at a terminal",
  silentFor: (min: number) => `Nothing written for ${min} min:`,
  awayTitle: 'While you were away',
  awaySwitch: 'Where you are',
  backHeader: 'Away',
  // J5PZMF: an answer goes to the session that asked, wherever it was given.
  askSent: 'Your answer went to the session that asked.',
  askerGone: (why: string) => `The session that asked could not be reached, so your answer stays in this one: ${oneLine(why).slice(0, 160)}`,
  toAsker: (line: string) => `jaira-cockpit: the person answered your question in another session: ${line}`,
  asksNotStored: 'The list of open questions could not be stored: it holds in this session only.',
  askGone: 'That question is no longer open: it was settled or asked anew elsewhere. Your answer was not filed.',
  askAnswered: (said: string) => `That question already has an answer: ${said}. A second one was not filed.`,
  askNotRecorded: 'A question could not be written to ~/.jaira/questions.',
  answerNotNoted: (id: string, { why, isUnknown }: Lost) => `${isUnknown ? `Look on ${id} whether your answer is there` : `Your answer is not on ${id}`}: ${why}`,
  askedAt: (when: string) => `asked ${when}`,
  answeredAt: (when: string) => `answered ${when}`,
  threadsTitle: 'Conversation threads (? open question to you, ~ left lying, -> ticket):',
  workers: (n: number) => `${n} worker`,
  reviews: (n: number) => `${n} review`,
  waitingFor: (n: number) => `${n} waiting for you`,
  usage: 'session',
  workersTitle: 'Agents carrying a ticket of this board:',
  workersNone: 'No agent carries a ticket of this board.',
  workersNoBoard: 'No jaira board here.',
  paneTitle: (id: string) => `Ticket ${id}`,
  // The band's row for messages kept without a turn, and what the chat says
  // where the engine shows a reason.
  heldTitle: 'Held back:',
  heldCount: (id: string, n: number, byModel = 0) => `${id} ${n} (${[...(n > byModel ? [`${n - byModel} by rule`] : []), ...(byModel > 0 ? [`${byModel} by Haiku`] : [])].join(', ')})`,
  heldReason: (id: string) => `interim report on ${id} held back - /cockpit report ${id}`,
  // Leads a message about a ticket that waits for somebody.
  asksFirst: (id: string, asks: { question: string; lane?: string }) =>
    asks.question !== '' ? `question: ${inLine(asks.question, 600)}` : `needs you: ${id} waits in ${asks.lane}`,
  toSessionAsked: (asked: { id: string; question: string }[]) =>
    `jaira-cockpit: ${asked.length === 1 ? 'a question' : `${asked.length} questions`} set on the board and not told here yet - ask the person unless it is yours to decide:\n${asked.map(a => `${a.id}: question: ${inLine(a.question, 600)}`).join('\n')}`,
  // Keeps the teamlead's cache warm: the state is in it, so it needs no call.
  toSessionWarm: (x: { running: { id: string; lane: string }[]; still: { id: string; lane: string }[]; asked: { id: string; question: string }[] }) => {
    const list = (rows: { id: string; lane: string }[]) => rows.map(r => `${r.id} ${r.lane}`).join(', ') || 'none'
    const asked = x.asked.map(a => `${a.id}: ${inLine(a.question, 120)}`).join('; ') || 'none'
    return `jaira-cockpit: a look at the board that keeps your prompt cache warm; nobody wrote.\nIn work: ${list(x.running)}\nStanding still: ${list(x.still)}\nQuestions open, told here before: ${asked}\nDo not put a question to the person a second time. Nothing to do: answer with one short line and call no tool.`
  },
  // The line that wakes the teamlead for a worker nothing moves any more.
  toSessionStalled: (id: string, lane: string, how: string, minutes: number) =>
    `jaira-cockpit: ${id} stands still in ${lane}: its worker's tab is ${how} and nothing new came for ${minutes} min. Read its last note (jaira show ${id} --json), then tell the worker to go on or start a new one.`,
  toSessionDied: (id: string, label: string, lane: string, oom: boolean | undefined) =>
    `jaira-cockpit: ${label} has ended while ${id} is in ${lane}: ${oom ? 'Linux ended processes on this machine for lack of memory (OOM) at that time' : 'its tab is open, but no claude runs in it any more' + (oom === false ? '; there is no sign that the memory ran out' : '')}. ${oom ? "Look at 'jaira queue' first: a new worker needs memory too. " : ''}What it did is on the ticket (jaira show ${id} --json) and in its worktree; start a new one to go on.`,
  stalledHow: (status: string) => (status === 'blocked' ? 'held at an approval dialog' : status === '-' ? 'open but its claude has ended' : 'idle'),
  paneReports: 'Reports',
  // The Reports tab: the tickets that have some, one ticket's, or all.
  allReports: 'All reports',
  backToList: 'Back to list',
  reportCount: (n: number, unread: number, last: string) => `${n} report${n === 1 ? '' : 's'}${unread > 0 ? `, ${unread} new` : ''}, last ${last}`,
  reportNew: 'new',
  newestReports: 'Newest',
  olderReports: (n: number) => `+${n} older`,
  reportsNotTranslated: (failed: number) => `${failed === 1 ? 'One report' : `${failed} reports`} could not be translated and ${failed === 1 ? 'stands' : 'stand'} here as written.`,
  paneUsage: 'Usage per agent',
  paneNothing: 'nothing recorded yet',
  usageText:
    'Usage: /cockpit <subcommand>\n\n  report [id] [all]  a ticket\'s agent reports on the Overview\'s Reports tab, shortened and held back ones too; without an id, the tickets that have some. Where no pane has room, as text: those not read yet, all: the older ones too\n  threads            the conversation threads of this session and where each stands\n  ticket <id>        the same tab: the ticket\'s reports and what its agents used\n  workers            every agent carrying a ticket of this board: lane, context, cache, and whether a new round goes to it\n  away [all]         you are away from this project, or from all of them: no reports, the work goes on\n  phone [all]        you are on the phone: short answers\n  back [all]         you are at the computer again, with what happened meanwhile',
}

// The noise filter's own words: the digest line and /cockpit report.
export const filterWords = {
  // Leads every digest, so the model never takes the line for the agent's
  // own words.
  marker: '[shortened by jaira-cockpit]',
  needsYou: 'needs you',
  held: 'held back',
  heldBy: (model?: string) => `held back by ${model ?? 'rule'}`,
  aside: (items: string[]) => `[jaira-cockpit] Meanwhile, nothing for you to do: ${items.join('; ')}`,
  heldReports: (counts: string[]) => `interim reports held back (/cockpit report <id>): ${counts.join(', ')}`,
  fullReport: 'full report',
  // The fields of a worker's status line, as the digest names them.
  commits: 'commits',
  gates: 'gates',
  notes: 'notes',
  none: 'No agent reports kept for this project yet.',
  noneFor: (id: string) => `No reports kept for ${id} in this project.`,
  nothingNew: (id: string, older: number) =>
    `Nothing new for ${id} since it was last read; ${older} older report(s) kept: /cockpit report ${id} all`,
  list: 'Tickets with kept reports in this project, most recent first:',
  hint: '/cockpit report <id> shows one.',
  count: (n: number) => `${n} report(s)`,
  unread: (n: number) => `${n} new`,
  last: 'last',
  of: 'of',
}

// The Overview pane's words: the board at a glance and its last days.
export const overviewWords = {
  button: 'Overview',
  title: 'Board overview',
  // The open pull requests, by whose turn it is.
  prs: 'Pull requests',
  prGroups: { person: 'Waiting for a person', running: 'CI running', broken: 'CI red or open threads' },
  prDraft: 'draft',
  prNoTicket: 'no ticket',
  prsReading: 'Pull requests: reading …',
  prsFailed: (why: string) => `Pull requests could not be read${why === '' ? '.' : `: ${why}`}`,
  // Steps still open on a ticket's after-done checklist; logbook waits for them.
  owed: 'Owed after done',
  working: 'In work',
  queue: 'Queue',
  parked: 'Put back',
  tabQueue: 'Queue',
  tabLog: 'Log',
  tabWorkers: 'Workers',
  // With how many nobody has read yet.
  tabReports: (unread: number) => `Reports${unread > 0 ? ` (${unread})` : ''}`,
  // What an agent on the Workers tab is doing, on its line in so many words.
  states: { working: 'working', idle: 'resting', question: 'waits for an answer', blocked: 'waits for approval' },
  noWorkers: 'No agent on the board right now.',
  // Above the stone: the definition-of-done items still open on the tickets
  // with an agent at them.
  stoneOpen: (n: number) => `${n} open`,
  // Agents the picture has no room for; their lines are beneath it all the same.
  moreWorkers: (n: number) => `+${n} more`,
  everybody: 'All',
  none: 'none',
  history: (days: number) => `Created and put back, last ${days} days`,
  created: 'created',
  putBack: 'put back',
  by: ' by ',
  reading: 'The board is being read …',
  unread: 'The board could not be read (jaira lanes, list or next failed).',
  // A board whose tickets are missing from the pane; '' : jaira could not say
  // which boards there are besides the default one.
  boardUnread: (name: string, why: string) => `${name === '' ? 'Other boards' : `Board ${name}`} could not be read: ${why}`,
  // Herdr is there and did not list its tabs: the agents in them are unknown.
  tabsUnread: (why: string) => `Herdr's tab list could not be read, so the agents in its tabs are missing: ${why}`,
  noRoom: 'No room for a pane here: widen the terminal and press again.',
  close: 'Close',
}

// Why Execute does nothing with what the person chose, undefined where it does
// something: the Acceptance pane and the phone page (jaira web) say the same.
// unticked: the 'seen by a person' items not ticked yet. canType: whether the
// surface has a field to type into.
// reason: the same for the phone's few words (phone-words.ts).
export type Refusal = { text: string; reason: { kind: HeadKind; what?: string } }
export function executeRefusal(w: Pick<Waiting, 'id' | 'lane'>, e: Execution, unticked: readonly string[], canType = true): Refusal | undefined {
  switch (e.step) {
    case 'noNext': return { text: t.noNext(w.id, w.lane), reason: { kind: 'nothingToFix' } }
    case 'needAnswer': return { text: canType ? t.needAnswer(w.id, w.lane) : t.needAnswerUntyped(w.id, w.lane), reason: { kind: 'needAnswer' } }
    case 'needWhy': return { text: canType ? t.blockerNeedsWhy(w.id) : t.blockerNeedsTyping(w.id), reason: { kind: 'needWhy' } }
    case 'needSeen': return { text: t.seenMissing(w.id, [...unticked]), reason: { kind: 'refused', what: (unticked[0] ?? '').replace(/^seen by a person:\s*/i, '') } }
  }
  return undefined
}

// The label and the placeholder of the field to type into, by what its words
// would be: the answer, the reason a blocker is accepted, or what is missing.
export function fieldTexts(isAsking: boolean, asksWhy: boolean, hasNotes: boolean): { label: string; placeholder: string } {
  if (isAsking) return { label: t.answerLabel, placeholder: t.answerPlaceholder }
  if (asksWhy) return { label: t.whyLabel, placeholder: t.whyPlaceholder }
  return hasNotes ? { label: t.moreLabel, placeholder: t.morePlaceholder } : { label: t.reasonLabel, placeholder: t.reasonPlaceholder }
}
