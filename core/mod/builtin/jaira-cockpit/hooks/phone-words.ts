// What the page on a phone says became of a press, short enough to read at a
// glance (RQ4TKC): a head of at most three words and, only where the person
// has something to know or do, one line of at most eight. Whoever knows the
// outcome - the cockpit, jaira web, the page itself - names its kind; the
// words are here alone. The long text goes along as the details.

export type Look = 'way' | 'good' | 'back' | 'look' | 'bad' | 'unsure'
// The sign beside the colour: nobody has to tell the colours apart.
export const SIGNS: Record<Look, string> = { way: '…', good: '✓', back: '↩', look: '!', bad: '✕', unsure: '?' }

const MAX_WORDS = 8
// The first words of a longer text, the list marks before it taken off. Cut at
// a colon where one comes soon, never ending on a mark: the rest is a tap away.
export function inWords(text: string, max = MAX_WORDS): string {
  const words = text.replace(/^[\s\-–•*]+/, '').split(/\s+/).filter(x => x !== '')
  const colon = words.length <= max ? -1 : words.findIndex((x, i) => i >= 2 && x.endsWith(':'))
  return words.slice(0, colon < 0 ? max : Math.min(max, colon + 1)).join(' ').replace(/[\s.,:;…–—(-]+$/, '')
}
// Why jaira refused, without the heading it opens with: 'cannot move X to Y:'
// or any first line that only announces the reasons under it.
const reasonIn = (why: string) => why.trim().replace(/^cannot move \S+ to [^\s:]+:\s*(?=\S)/, '').replace(/^[^\n]*:[ \t]*\n\s*(?=\S)/, '').split('\n')[0]!
// A list of tickets in few words.
const some = (ids: string) => {
  const all = ids.split(/,\s*/).filter(x => x !== '')
  return all.length <= 3 ? all.join(', ') : `${all.slice(0, 3).join(', ')} +${all.length - 3}`
}

type Head = { look: Look; head: string; line?: (what: string) => string }
const again = 'Press again'
export const HEADS = {
  // On its way.
  sent: { look: 'way', head: 'Sent' },
  sentNoCockpit: { look: 'way', head: 'Sent', line: p => `Open a cockpit in ${p}` },
  working: { look: 'way', head: 'Working on it' },
  // Done.
  accepted: { look: 'good', head: 'Accepted' },
  givenBack: { look: 'back', head: 'Given back' },
  answerSent: { look: 'good', head: 'Answer sent' },
  chatOpened: { look: 'good', head: 'Chat opened' },
  goesOnHere: { look: 'good', head: 'Goes on here' },
  goesOnThere: { look: 'good', head: 'Goes on there' },
  // Moved, by a cockpit that does not say more.
  moved: { look: 'good', head: 'Ticket moved' },
  // Nothing was done: press again.
  busy: { look: 'look', head: 'Busy', line: () => 'Press again in a moment' },
  again: { look: 'look', head: 'Not done', line: () => again },
  locked: { look: 'look', head: 'Locked', line: () => 'Unlock the page first' },
  notVerified: { look: 'look', head: 'Not confirmed', line: () => 'Press again; a security key needs a PIN' },
  noLanguage: { look: 'look', head: 'No language set', line: () => 'Set your language on the computer' },
  cockpitOld: { look: 'look', head: 'Cockpit too old', line: () => 'Restart its session on the computer' },
  noBoard: { look: 'look', head: 'Board not read', line: () => again },
  notRead: { look: 'look', head: 'Not read', line: () => 'Press Reload to try again' },
  // Changed meanwhile.
  decided: { look: 'look', head: 'Already decided', line: lane => (lane === '' ? '' : `Now in ${lane}`) },
  textChanged: { look: 'look', head: 'Text has changed', line: () => 'Reload and look again' },
  lookAgain: { look: 'look', head: 'Text has changed', line: () => 'Look again, your input is kept' },
  answerLeft: { look: 'look', head: 'Question has changed', line: () => 'Your answer may not have arrived' },
  // Refused.
  refused: { look: 'bad', head: 'Not accepted', line: why => inWords(reasonIn(why)) },
  needWhy: { look: 'bad', head: 'Not accepted', line: () => 'A blocker needs a reason' },
  nothingToFix: { look: 'bad', head: 'Not accepted', line: () => 'Nothing marked to fix' },
  needAnswer: { look: 'bad', head: 'Not sent', line: () => 'Type your answer first' },
  notYet: { look: 'bad', head: 'Not yet', line: () => 'Pull request review still open' },
  phoneUnknown: { look: 'bad', head: 'Device unknown', line: () => 'Register it again' },
  wrongCode: { look: 'bad', head: 'Code not taken', line: () => 'Check the code on the computer' },
  keyKept: { look: 'bad', head: 'Maybe still open', line: () => 'Press Lock again' },
  // Nobody knows. Never said as done or not done.
  unclear: { look: 'unsure', head: 'Unclear', line: () => 'Look at the ticket first' },
  // About the page itself.
  offline: { look: 'bad', head: 'No connection', line: () => 'This page may be out of date' },
  remoteGone: { look: 'look', head: 'Remote not reached', line: () => 'News from others may be missing' },
  incomplete: { look: 'look', head: 'List incomplete', line: () => 'A ticket may be missing here' },
  cannotDecide: { look: 'look', head: 'Only reading works', line: () => 'Deciding here fails right now' },
  questionsUnread: { look: 'look', head: 'Questions not read', line: () => 'They may be missing or old' },
  noCockpit: { look: 'look', head: 'No cockpit running', line: p => `Open a cockpit in ${p}` },
  notRegistered: { look: 'look', head: 'Only reading here', line: () => 'Register this device to decide' },
} satisfies Record<string, Head>
export type HeadKind = keyof typeof HEADS

// What the person still has to know once the ticket moved, or why it stays;
// what matters most first. isWarning: there is something to look at.
type Line = { line: (what: string) => string; isWarning: boolean }
const warns = (line: string | ((what: string) => string)): Line => ({ line: typeof line === 'string' ? () => line : line, isWarning: true })
const tells = (line: string): Line => ({ line: () => line, isWarning: false })
export const NOTES = {
  workerAtDialog: warns('Worker waits for your approval'),
  tellWorker: warns('Tell its worker yourself'),
  computerSilent: warns(name => `${inWords(name, 3)} does not answer`),
  noWorker: warns('No worker started'),
  noteLost: warns('Note not saved'),
  questionStays: warns('Question still on the ticket'),
  failed: warns('Something failed, see the details'),
  branchUnclear: warns('No branch picked for it'),
  copyStays: warns('A leftover copy hides the ticket'),
  prUnchecked: warns('Pull request not checked'),
  prFailed: warns('Pull request not opened'),
  noPr: warns('No pull request possible here'),
  waitsFor: warns(ids => `Waits for ${some(ids)}`),
  afterDone: warns(n => `Still to do: ${n}`),
  atCockpit: warns('Went to the open cockpit instead'),
  prStarted: tells('Pull request is being opened'),
  landStarted: tells('Its branch is being landed'),
  newWorker: tells('New worker started'),
  sameWorker: tells('Same worker goes on'),
  onItsComputer: tells('Goes on on its own computer'),
  finishing: tells('Finishing the rest'),
  leftShip: tells('Taken out of its shipment'),
} satisfies Record<string, Line>
export type NoteKind = keyof typeof NOTES

// what: the one word or text the line names - a lane, a project, tickets.
export type Note = { kind: NoteKind; what?: string }
// An outcome as it travels: from the cockpit through jaira web to the page.
export type Outcome = { kind: HeadKind; what?: string; from?: string; to?: string; round?: number; notes?: readonly Note[] }

export type Said = { look: Look; sign: string; head: string; line: string; isWarning: boolean }

const NOTE_ORDER = Object.keys(NOTES)
// The outcome in words. A kind that is not in the tables, from a newer or a
// broken cockpit, is unclear: that costs a look at the ticket, while a wrong
// 'done' would cost the ticket.
export function saidOf(o: { kind: string; what?: string; notes?: readonly { kind: string; what?: string }[] | null }): Said {
  const { look, head, line }: Head = Object.hasOwn(HEADS, o.kind) ? HEADS[o.kind as HeadKind] : HEADS.unclear
  const notes = [...(o.notes ?? [])].map(n => (Object.hasOwn(NOTES, n.kind) ? n : { kind: 'failed' }) as Note).sort((a, b) => NOTE_ORDER.indexOf(a.kind) - NOTE_ORDER.indexOf(b.kind))
  const first = notes[0]
  const base = { look, sign: SIGNS[look], head }
  if (first === undefined) return { ...base, line: line?.(o.what ?? '') ?? '', isWarning: look === 'look' || look === 'bad' || look === 'unsure' }
  const more = new Set(notes.filter(n => NOTES[n.kind].isWarning).map(n => n.kind)).size - 1
  return { ...base, line: `${NOTES[first.kind].line(first.what ?? '')}${more > 0 ? ` (+${more} more)` : ''}`, isWarning: NOTES[first.kind].isWarning }
}
