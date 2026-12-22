import { pullRequestsIn } from './board.ts'
import { isFailure, needsYouOf, statusLineOf } from './digest.ts'

// Which message from another agent is worth a turn of the teamlead's model.
// A turn costs its whole context, so an interim report ("testing done.
// Waiting: bug hunt") is held back and kept; everything a person or the
// teamlead has to act on goes through. Rules only, no model, and one way to be
// wrong on purpose: a message is held only where it is recognised as an
// interim report and carries no sign of anything else. Pure, like digest.ts.

// needed: it asks, failed, or ends the work. interim: the worker goes on by
// itself. unclear: neither is certain.
export type Kind = 'needed' | 'interim' | 'unclear'

// Where each kind goes, in this one place. unclear wakes the teamlead as
// long as nobody cheaper reads it first.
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
const QUESTION_MARK = /\?(?=[\s"'»“”)\]*]|$)/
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
// Broken in so many words has no end to list. So what is said about tests, a
// build or a check has to say that it went well, and nothing anywhere may be
// denied: "not green yet" is no news of a success.
const CHECKED = words('test*, suite, build*, compil*, kompil*, lint*, gate*, vet, check*, CI, pipeline, тест*, сборк*, проверк*')
const WENT_WELL = words('done, finished, complete*, pass, passed, passes, passing, green, clean, ok, fixed, added, updated, exit 0, exit code 0, rc=0, rc 0, without, fertig, durch, erledigt, bestanden, grün*, sauber*, behoben, gefixt, ergänzt, ohne, готов*, пройден*, прош*, зелён*, зелен*, чист*, исправлен*, добавлен*, без')
const DENIED = words("not, never, \\p{L}*n't, \\p{L}*n’t, nicht, kein*, nie, не, нет, нельзя")
// An agent or a machine ends that wait by itself …
const BY_ITSELF = words('agent*, subagent*, агент*, субагент*, fresh review, frische* review, свеж* review, hunt, hunter, bughunt, багхант, critique, optimize, go test, test run, test suite, testlauf, тест*, CI')
// … a person does not, whatever else the sentence names.
const BY_A_PERSON = words('person, human, maintainer*, teamlead, parent, answer*, reply, merge*, push, restart, mensch*, antwort*, neustart, человек*, ответ*, тимлид*, слияни*, перезапуск*')
// "Now in critique", "Дальше critique": on to the next step, nobody asked.
const GOES_ON = /(?<![\p{L}\p{N}])(?:now(?: in)?|moving on to|next:?|сейчас|дальше|ид[её]т|перехожу к|jetzt(?: in)?|weiter mit)\s+(?:the\s+)?(?:pre-process|in-progress|critique|optimize|testing|bug ?hunt|review)(?![\p{L}\p{N}])/iu
// A pull request that is open and waits for its checks and its review: the
// cockpit shows both.
const PR_WAIT = words('CI, checks, review, merge')

// asks: the ticket itself waits for somebody (board.ts asksOfTicket). That goes
// before any wording: a worker that set a question may still write like one
// that goes on.
export function kindOf(text: string, asks = false): Kind {
  if (asks) return 'needed'
  if (needsYouOf(text) !== undefined || statusLineOf(text) !== undefined || isFailure(text)) return 'needed'
  const pr = pullRequestsIn(text).length > 0
  // Code and addresses are quoted, not said.
  const said = text.replace(/`[^`\n]*`/g, ' ').replace(/https?:\/\/\S+/g, ' ').replace(NO_QUESTIONS, ' ')
  if (hasOptions(said) || [ASKS, QUESTION_MARK, ADDRESSED, TROUBLE].some(sign => sign.test(said))) return 'needed'
  if (said.length > INTERIM_CHARS) return 'unclear'
  const sentences = said.replace(WAITS, ' ').replace(GOES_ON, ' ').split(/\n|(?<=[^.\s][.!;])\s/)
  if (sentences.some(l => DENIED.test(l) || (CHECKED.test(l) && !WENT_WELL.test(l)))) return 'unclear'
  const waits = [...said.matchAll(WAITS)].map(m => m[1]!)
  if (waits.length === 0) return GOES_ON.test(said) ? 'interim' : 'unclear'
  const isOwn = (wait: string) => (pr && PR_WAIT.test(wait)) || (BY_ITSELF.test(wait) && !BY_A_PERSON.test(wait))
  return waits.every(isOwn) ? 'interim' : 'unclear'
}
