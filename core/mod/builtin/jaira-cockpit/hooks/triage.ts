import { pullRequestsIn } from './board.ts'
import { endsAsking, isFailure, needsYouOf, QUESTION_MARK, statusLineOf } from './digest.ts'

// Which message from another agent is worth a turn of the teamlead's model.
// A turn costs its whole context, so an interim report ("testing done.
// Waiting: bug hunt") is held back and kept; everything a person or the
// teamlead has to act on goes through. Rules only, no model, and one way to be
// wrong on purpose: a message is held only where it is recognised as an
// interim report and carries no sign of anything else. The limit of that: bad
// news in words nobody foresaw can be held; it stays in sight under "Held
// back:", and the minute timer tells of work that stands still and of a
// question on the ticket. More words are not the answer to that. Pure, like
// digest.ts.

// needed: it asks, failed, or ends the work. interim: the worker goes on by
// itself. unclear: neither is certain.
export type Kind = 'needed' | 'interim' | 'unclear'

// Where each kind goes, in this one place. unclear wakes the teamlead unless
// the person has Haiku read it first (haiku.ts) and it says to file it.
export const ROUTE: Record<Kind, 'teamlead' | 'keep'> = { needed: 'teamlead', interim: 'keep', unclear: 'teamlead' }

// What the person did in the cockpit and what came of it. The teamlead is
// needed only where that leaves it something to do: tickets that can start
// now, a step still open, or something that went wrong or could not be read.
export type Outcome = { startable?: readonly string[]; open?: boolean; wrong?: boolean }
export function kindOfPress(o: Outcome): Kind {
  return (o.startable ?? []).length > 0 || o.open === true || o.wrong === true ? 'needed' : 'interim'
}

// Longer than this, a text holds more than where the work stands.
const INTERIM_CHARS = 600

// JavaScript's \b knows no Cyrillic and no umlaut: a word's edges are said
// with lookarounds instead. An entry ending in * matches any ending.
const words = (list: string) =>
  new RegExp(`(?<![\\p{L}\\p{N}])(?:${list.trim().split(/\s*,\s*/).map(w => w.replace(/\*$/, '\\p{L}*').replace(/ /g, '\\s+')).join('|')})(?![\\p{L}\\p{N}])`, 'iu')

// "No questions" is the opposite of one.
const NO_QUESTIONS = /(?:no (?:open )?questions?|keine (?:offenen )?fragen?|вопросов нет|нет вопросов)/giu
// A question, or a choice of numbered options.
const ASKS = words('question*, frage*, вопрос*, decision*, decide*, entscheid*, реши*, решени*')
// An address is quoted, not said, but for the question it stands at the end of
// ("merge https://…/pull/12?").
const withoutAddress = (url: string) => (endsAsking(url) ? ' ? ' : ' ')
// Not said of anything: the ticket a phrase begins with.
const HANDLE = /^\s*[0-9A-Z]{6}(?![\p{L}\p{N}])/u
// Two searches and not one pattern across the text: that one would try every
// "1." against every "2.", and an agent writes the text.
const hasOptions = (text: string) => {
  const first = text.search(/(?:^|\s)1[.)]\s/)
  return first >= 0 && /\s2[.)]\s/.test(text.slice(first))
}
// Said to the reader, or in need of somebody.
const ADDRESSED = words('needs you, needs a, need a, needs human, you, your, please, bitte, dich, dir, dein*, Ihnen, вы, вас, вам, ваш*, прошу, сообщаю, нужн*, approval, approve*, permission*, login, freigabe, genehmigung, одобр*, разрешени*')
// Broken or stopped, beyond the words isFailure reads.
const TROUBLE = words("error*, fail*, lost, lose, loses, verloren, потерян*, crash*, conflict*, hang, hangs, hung, timeout*, timed out, panic*, wrong, schlägt, schlagen, fehl, konflikt*, abstürz*, abgestürzt, hängt, конфликт*, пада*, сломан*, broken, blocked, stuck, cannot, can't, refuse*, denied, red, rot, fehler*, blockiert, verweigert, scheiter*, ошибк*, упал*, красн*, не удал*, не могу, не пускает, заблокирован*, завис*, отказ*")

// What the worker waits for, up to the end of that sentence. A dot inside a
// word or a number ends none.
const WAITS = /(?<![\p{L}\p{N}])(?:waiting(?: on| for)?|warte(?: noch)?(?: auf)?|wartet auf|жду|ожидаю)(?![\p{L}\p{N}])\s*:?\s*([^\n]*?)(?=[.!](?:\s|$)|\n|$)/giu
// Broken in so many words has no end to list, and neither has half a success
// ("118 of 120 pass"). So it is the good news that is listed: a phrase that
// names a test, a build or a check, beyond waiting for it, may hold nothing but
// the words of a clean run. One word more, and the teamlead reads it.
const CHECKED = words('test, tests, suite, suites, build*, compil*, kompil*, lint*, gate, gates, vet, check*, CI, pipeline, pass, passes, passing, green, grün*, rc, exit, regress*, тест, тесты, тестов, зелен*, зелён*, сборк*, проверк*')
const CLEAN_RUN = new RegExp(`^(?:${[
  'go|claude|plugin|cockpit|npm|full|whole|local|race|all|alle|the|and|und|on|merged|tip|testing|bughunt|все|всё|полный|локально|и',
  'tests?|suites?|builds?|lint|gates?|vet|checks?|CI|pipeline|shipped-history|гейт(?:ы|ов)?|тест(?:ы|ов)?|сборк[аи]|проверк[аи]',
  'pass(?:ed|es|ing)?|green|clean|ok|grün|sauber|bestanden|зел[её]н(?:ый|ая|ые|о)|пройден[аоы]?|чист[аоы]?',
  '-race|\\./\\.{0,3}|(\\d+)/\\1',
].join('|')})$`, 'iu')
const isClean = (phrase: string) => phrase.split(/[\s:+=&]+/).every(w => w === '' || CLEAN_RUN.test(w))
const EXIT_0 = /(?<![\p{L}\p{N}])(?:exit(?: code)?|rc)[ =:]+0(?![\p{L}\p{N}])/giu
// A number beside a word of a test - next to it or one word off, whatever
// comma or bracket stands between - is a count: only "480/480" says that none
// is left out.
const NEAR = 2
const COUNT = /^\d+(?:\/\d+)?$/
const isFull = (count: string) => /^([1-9]\d*)\/\1$/.test(count)
const isCounted = (text: string) => {
  const tokens = text.match(/\d+\/\d+|[\p{L}\p{N}-]+/gu) ?? []
  return tokens.some((n, i) => COUNT.test(n) && !isFull(n) && tokens.slice(Math.max(0, i - NEAR), i + NEAR + 1).some(w => CHECKED.test(w)))
}
const DENIED = words("not, never, \\p{L}*n't, \\p{L}*n’t, except, nicht, kein*, nie, ausser, außer, bis auf, не, нет, нельзя, кроме")
// An agent or a machine ends that wait by itself …
const BY_ITSELF = words('agent*, subagent*, агент*, субагент*, fresh review, frische* review, свеж* review, hunt, hunter, bughunt, багхант, critique, optimize, go test, test run, test suite, testlauf, тест*, CI')
// … a person does not, whatever else the sentence names.
const BY_A_PERSON = words('person, human, maintainer*, teamlead, parent, answer*, reply, merge*, push, restart, mensch*, antwort*, neustart, человек*, ответ*, тимлид*, слияни*, перезапуск*')
// "Now in critique", "Дальше critique": on to the next step, nobody asked.
const GOES_ON = /(?<![\p{L}\p{N}])(?:now(?: in)?|moving on to|next:?|сейчас|дальше|ид[её]т|перехожу к|jetzt(?: in)?|weiter mit)\s+(?:the\s+)?(?:pre-process|in-progress|critique|optimize|testing|bug ?hunt|review)(?![\p{L}\p{N}])/iu

// ── the report of a pull request just opened ─────────────────────────────
// Its form is jaira-role-pr's: the link, what is in it, what it waits on. The
// cockpit shows open pull requests and their checks in the Overview, so such a
// report wakes nobody - where every sentence is recognised as part of that
// form. One more, and it is judged like any other message.

const PR_NAME = '(?:the\\s+)?(?:PR|MR|pull request|merge request)'
const PR_OPENED = new RegExp(`^${PR_NAME}(?:\\s+#\\d+)?\\s+(?:(?:is |ist )?(?:now )?open(?:ed)?|(?:ist )?offen|geöffnet|открыт)(?![\\p{L}\\p{N}])[\\s:—–-]*(?:#\\d+)?$`, 'iu')
const PR_NUMBER = /#\d+/
const PR_WAITS = /^(?:(?:and|und|и)\s+)?(?:waiting(?: on| for)?|waits (?:on|for)|warte[t]?(?: noch)?(?: auf)?|жд[её]т|ожидает)(?![\p{L}\p{N}])\s*:?\s*(.+)$/iu
// What a pull request waits for by itself; any other word may be an ask.
const PR_NEEDS = new RegExp(`^(?:${[
  'CI|checks?|reviews?|merg(?:e|ed|ing)|the|a|an|and|or|on|from|by|its|maintainers?(?:[\'’]s)?|reviewers?|green',
  'und|oder|auf|vom|von|den|die|das|des|dem|der',
  'и|или|от|на|ревью|м[её]рж(?:а|ем)?|merge|слияни[ея]|проверк[аиу]|мейнтейнер(?:а|ом)?|ревьюер(?:а|ом)?',
].join('|')})$`, 'iu')
const isPrWait = (wait: string) => /[\p{L}]/u.test(wait) && wait.split(/[\s/+&]+/).every(w => w === '' || PR_NEEDS.test(w))
// What the role adds about the board and about its scan for private words.
const NO_REVIEWER = /^(?:no (?:pr_)?reviewer|(?:the )?reviewer|pr_reviewer|kein (?:pr_)?reviewer|ревьюер)(?:\s+(?:is|on|in|the|this|board|not|set|configured|auf|dem|ist|nicht|gesetzt|eingetragen|на|в|доске|борде|доски|настройках|не|задан|указан|\.jaira\/pr-reviewer))*$/iu
const SCANNED = /^(?:(?:the )?(?:scan|скан)(?![\p{L}]):?\s*)?(?:(?:no|kein|keine|\d+)\s+)?(?:(?:the )?(?:denylist|денилист|warnings?|warnung\p{L}*|предупреждени\p{L}*|спис(?:ок|ка)(?: запретов)?|push allowed))(?![\p{L}\p{N}])/iu
const SCAN_HIT = /(?<!\p{L})(?:hit|hits|match\p{L}*|treffer|совпад\p{L}*|found|stop\p{L}*|gestoppt|останов\p{L}*)(?!\p{L})/iu
const CHECKS_LINE = /^(?:tests?|gates?|checks?|тесты|гейты|проверки|local\p{L}*|lokal\p{L}*|локально)(?![\p{L}\p{N}])/iu
// What is in the pull request, in words of its own: that a fix is about
// something that failed says nothing of today, so there only what is red now
// or has to happen counts. That is its first sentence; one after it is known,
// or says that the checks went well.
const PR_HOLDS = /^(?:contains|contents|enthält|inhalt|darin|содержит|внутри)(?![\p{L}\p{N}])/iu
const PR_RED = words('except, skipped, ausser, außer, кроме, red, rot, красн*, failing, fails, still, noch immer, всё ещё, все еще, не проход*, schlägt, schlagen, must, should, needs, has to, muss, müssen, soll*, braucht, должен, должн*, надо, before merging, before the merge, after the merge, only after, vor dem merge, nach dem merge, erst nach, erst wenn, перед мерж*, до мержа, только после, manually, by hand, von Hand, вручную')
const WENT_WELL = words('ok, green, pass, passes, passed, grün*, sauber, зел[её]н*, чист*')
const PR_CHARS = 1500
// "118 of 120", "479/480": a count that says some are missing.
const isShort = (text: string) => [...text.matchAll(/(\d+)\s*(?:\/|of|von|из)\s*(\d+)/g)].some(m => m[1] !== m[2])

// text: with code and addresses taken out, a question at their end left in.
function isOpenedPr(text: string, hasAddress: boolean): boolean {
  if (text.length > PR_CHARS || hasOptions(text) || [ASKS, QUESTION_MARK, ADDRESSED].some(sign => sign.test(text))) return false
  const seen = { opened: false, waits: false }
  const isKnown = (part: string) => {
    const said = part.replace(HANDLE, '').replace(/^[\s:—–-]+|[\s:.—–-]+$/g, '')
    if (said === '') return true
    if (PR_OPENED.test(said)) return (seen.opened ||= hasAddress || PR_NUMBER.test(said))
    const wait = PR_WAITS.exec(said)?.[1]
    if (wait !== undefined) return isPrWait(wait) && (seen.waits = true)
    // "Waiting on: CI, review" goes on past its comma.
    return (seen.waits && isPrWait(said)) || NO_REVIEWER.test(said) || (SCANNED.test(said) && !SCAN_HIT.test(said) && !TROUBLE.test(said))
  }
  const isPart = (line: string) => {
    if (line.trim() === '') return true
    const holds = PR_HOLDS.test(line.trim())
    return line.trim().split(/(?<=[.!])\s+/).every((sentence, i) => {
      if (sentence.split(/[,;()]/).every(isKnown)) return true
      if (holds) return !PR_RED.test(sentence) && !isShort(sentence) && !PR_WAITS.test(sentence) && (i === 0 || (CHECKED.test(sentence) && WENT_WELL.test(sentence)))
      return CHECKS_LINE.test(sentence) && sentence.split(/[,;()]/).every(p => isClean(p.replace(/[\s.]+$/, '')))
    })
  }
  return text.replace(EXIT_0, 'ok').split(/\r?\n/).every(isPart) && seen.opened && seen.waits
}

// asks: the ticket itself waits for somebody (board.ts asksOfTicket). That goes
// before any wording: a worker that set a question may still write like one
// that goes on.
export function kindOf(text: string, asks = false): Kind {
  if (asks) return 'needed'
  if (needsYouOf(text) !== undefined || statusLineOf(text) !== undefined || isFailure(text)) return 'needed'
  // Code is quoted, not said, and so is an address.
  const said = text.replace(/`[^`\n]*`/g, ' ').replace(/https?:\/\/\S+/g, withoutAddress).replace(NO_QUESTIONS, ' ')
  if (isOpenedPr(said, pullRequestsIn(text).length > 0)) return 'interim'
  if (hasOptions(said) || [ASKS, QUESTION_MARK, ADDRESSED, TROUBLE].some(sign => sign.test(said))) return 'needed'
  if (said.length > INTERIM_CHARS) return 'unclear'
  // What is waited for may be a test; what stands after it in the same
  // sentence is said like anything else.
  const told = said.replace(EXIT_0, 'ok')
  const phrases = told.replace(WAITS, (_, wait: string) => ` ,${wait.split(/[,;(]/).slice(1).join(',')}`).replace(GOES_ON, ' ').split(/[,;()\n]|\.(?=\s|$)|\s[-—–]\s/)
  if (DENIED.test(said) || phrases.some(p => CHECKED.test(p) && !isClean(p.replace(HANDLE, '')))) return 'unclear'
  if (told.split(/\n|[.!](?=\s|$)/).some(isCounted)) return 'unclear'
  const waits = [...said.matchAll(WAITS)].map(m => m[1]!)
  if (waits.length === 0) return GOES_ON.test(said) ? 'interim' : 'unclear'
  const isOwn = (wait: string) => BY_ITSELF.test(wait) && !BY_A_PERSON.test(wait)
  return waits.every(isOwn) ? 'interim' : 'unclear'
}
