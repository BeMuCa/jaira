// The words of the cockpit's main buttons and of its Acceptance pane, in the
// language of the "language" in the person's own settings.json: German,
// Russian, English for every other and for none (F99985). Each button says in
// two to four words what its press does. Lane names, the words the cockpit or
// an agent reads (ok, fail, Status:, needs you:) and the ticket's own texts are
// never put into them. Everything else the cockpit says stays in texts.ts, and
// so does the page on a phone.

import { type Execution, type LightReason, type Waiting } from './board.ts'
import { t } from './texts.ts'

export type Lang = 'en' | 'de' | 'ru'

// The same spellings return-words.ts takes: a browser's tag or what a person
// wrote ("de-AT", "Deutsch", "russian", "Русский").
export function langOf(language: string | undefined): Lang {
  const l = (language ?? '').trim().toLowerCase()
  if (/^(?:de(?![a-z])|deu|ger|нем)/.test(l)) return 'de'
  if (/^(?:ru(?![a-z])|rus|рус)/.test(l)) return 'ru'
  return 'en'
}

type Step = Execution['step']

const EN = {
  // The band and the panes' main buttons.
  viewAcceptance: 'View acceptance',
  readExplanation: 'Read the explanation',
  answer: 'Answer question',
  discuss: 'Talk it over',
  readDecision: 'Read the decision',
  more: (n: number) => `+${n} more`,
  fewer: 'show fewer',
  overview: 'Board overview',
  update: 'Update jaira',
  skipRelease: 'Skip this release',
  openQuestions: (q: number, s: number) => `${q} open question${q === 1 ? '' : 's'}, ${s} left`,
  here: "I'm back",
  phone: "I'm on phone",
  away: "I'm away",
  hereAll: "I'm back everywhere",
  phoneAll: 'Phone everywhere',
  awayAll: 'Away everywhere',
  mandateOn: 'Away: accept for me',
  mandateOff: 'Away: accept nothing',
  answerInChat: 'Answer in the chat…',
  dropQuestion: 'Drop this question',
  // The Acceptance pane: its buttons.
  accept: (lane: string) => `Accept → ${lane}`,
  giveBack: (lane: string) => `Give back → ${lane}`,
  sendAnswer: 'Send the answer',
  running: 'running…',
  choiceOk: 'leave it',
  choiceFix: 'fix now',
  choiceTicket: 'new ticket',
  whyNote: 'Why it matters',
  explainAll: 'Explain the notes',
  translate: 'Translate ticket',
  translating: 'translating…',
  original: 'Show original',
  close: 'Close',
  // The Acceptance pane: what it says.
  acceptanceOf: (id: string) => `Acceptance of ${id}`,
  noRoom: 'No room for a pane here: widen the terminal and press View acceptance again.',
  round: (n: number) => `round ${n}`,
  lastBack: 'Last given back:',
  light: { green: 'green', yellow: 'yellow', red: 'red' } as Record<'green' | 'yellow' | 'red', string>,
  lightAccept: 'accept',
  lightMore: (n: number) => ` (+${n} more)`,
  lightReason: (r: LightReason): string => t.lightReason(r),
  notChecked: (path: string, left: readonly string[]) => `${path}: not checked: ${left.length === 0 ? 'nothing left out' : left.join(', ')}`,
  shortPathWhy: 'Why the short path:',
  question: 'Question:',
  goal: 'Goal:',
  done: 'Done:',
  why: 'Why:',
  returnedHeading: 'What you gave back',
  returnedStale: 'No review since you gave it back: the notes below are from before.',
  returnedUnmatched: 'No answers of the review can be matched to this give-back - see for yourself whether it is done:',
  pointFixed: '✓ fixed:',
  pointStays: '✗ stays:',
  pointUnclear: '? unclear:',
  pointWhy: 'why:',
  staysNoWhy: 'the review names no reason',
  unclearNoWhy: 'the review does not say',
  historyHeading: 'History',
  reviewedIn: (round: number) => `review of pass ${round}, changed since`,
  pass: (n: number) => `pass ${n}`,
  backFrom: (count: number, from: string) => `back ${count}x${from ? ` from ${from}` : ''}`,
  age: (ms: number) => t.age(ms),
  dodCount: (done: number, total: number, superseded: number) => `DoD ${done}/${total - superseded}${superseded > 0 ? ` (${superseded} superseded)` : ''}`,
  huntOnHead: (state: string) => t.huntOnHead(state),
  review: (verdict: string) => `review: ${verdict || 'none yet'}`,
  commitsFiles: (commits: number, files: number) => t.commitsFiles(commits, files),
  prOpen: 'pull request exists',
  releaseNote: 'Release note',
  checkYourself: 'Check yourself - tick what you have seen',
  notesChoose: 'Review notes - choose for each',
  newUnknown: 'Your give-back did not list the notes that stood then, so new ones are not marked.',
  notesNotKept: 'The notes of that review were not kept: a later lane rewrote them.',
  isNew: 'new',
  decidedBefore: '(decided before)',
  explaining: 'explaining…',
  seenLimits: (n: number, isOpen: boolean) => `${isOpen ? '▾' : '▸'} ${n} known limit${n === 1 ? '' : 's'} you accepted before - ${isOpen ? 'hide' : 'show'}`,
  // What the press of the button under it will do. ends: whether to is the
  // terminal lane (M5JSE9).
  summary: (step: Step, fix: number, followUps: number, to: string, ends: boolean): string => {
    const tickets = followUps > 0 ? ` + ${followUps} follow-up ticket${followUps === 1 ? '' : 's'}` : ''
    const into = ends ? `Accepts it: ${to}` : `Accepts it on to ${to}`
    switch (step) {
      case 'giveBack': return `Gives it back${fix > 0 ? ` with ${fix} note${fix === 1 ? '' : 's'} to fix` : ' with what you typed'}${tickets}`
      case 'answer': return 'Sends your answer back to the worker'
      case 'accept': return `${into}${tickets}`
      case 'needWhy': return `Type why the blocker is accepted${tickets}`
      case 'noNext': return "Nothing to accept in this lane - mark a note 'fix now', or type what is missing"
      case 'needAnswer': return "Type your answer to the question first - or mark a note 'fix now'"
      case 'needSeen': return `Tick what you checked above first, then accept into ${to}${tickets}`
    }
  },
  // The field to type into.
  answerLabel: 'Your answer',
  answerPlaceholder: 'goes onto the ticket as a note and back to the worker',
  whyLabel: 'Why accept it with the blocker?',
  whyPlaceholder: 'required - goes onto the ticket as a decision',
  moreLabel: 'Anything else?',
  morePlaceholder: 'optional, goes onto the ticket with the notes',
  reasonLabel: 'What is missing?',
  reasonPlaceholder: 'goes onto the ticket as a note',
  // Why a press does nothing.
  stillRunning: (id: string, seconds: number) => `${id}: the press is still at work after ${seconds} s - the button takes a press again; look at the ticket before you press once more`,
  nothingToFix: (id: string) => `${id}: no note is marked 'fix now' and nothing is typed - mark one, type what is missing, or press Accept`,
  noNext: (id: string, lane: string) => `${id} waits in ${lane}, and jaira names no lane after it: nothing to accept there. Mark a note 'fix now', or type what is missing, to give it back.`,
  needAnswer: (id: string, lane: string) => `${id} waits in ${lane} for the answer to its question: type it in the field and send it. Mark a note 'fix now' to give it back without one.`,
  needAnswerUntyped: (id: string, lane: string) => `${id} waits in ${lane} for the answer to its question: there is no field to type it here - answer it with Talk it over, or an option marked [accept] under Explain the notes. Mark a note 'fix now' to give it back without one.`,
  needWhy: (id: string) => `${id}: a blocker is not marked 'fix now' - type why it is accepted anyway, or mark it`,
  needWhyUntyped: (id: string) => `${id}: a blocker is not marked 'fix now' - accepting it needs a reason typed in a terminal or on the desktop; nothing was accepted`,
  seenMissing: (id: string, texts: string[]) => `${id}: not accepted - ${texts.length === 1 ? 'one item is' : `${texts.length} items are`} still to check yourself and tick:\n${texts.map(x => `- ${x}`).join('\n')}`,
}

export type Words = typeof EN

const s = (n: number, one: string, many: string) => (n === 1 ? one : many)

const DE: Words = {
  viewAcceptance: 'Abnahme ansehen',
  readExplanation: 'Erklärung lesen',
  answer: 'Frage beantworten',
  discuss: 'Im Chat besprechen',
  readDecision: 'Entscheidung lesen',
  more: n => `+${n} weitere`,
  fewer: 'weniger zeigen',
  overview: 'Board-Übersicht öffnen',
  update: 'jaira aktualisieren',
  skipRelease: 'Release überspringen',
  openQuestions: (q, l) => `${q} ${s(q, 'offene Frage', 'offene Fragen')}, ${l} liegen`,
  here: 'Ich bin zurück',
  phone: 'Ich bin am Telefon',
  away: 'Ich bin weg',
  hereAll: 'Überall wieder da',
  phoneAll: 'Überall am Telefon',
  awayAll: 'Überall weg',
  mandateOn: 'Weg: für mich abnehmen',
  mandateOff: 'Weg: nichts abnehmen',
  answerInChat: 'Im Chat antworten…',
  dropQuestion: 'Frage verwerfen',
  accept: lane => `Abnehmen → ${lane}`,
  giveBack: lane => `Zurück an ${lane}`,
  sendAnswer: 'Antwort senden',
  running: 'läuft…',
  choiceOk: 'so lassen',
  choiceFix: 'jetzt beheben',
  choiceTicket: 'neues Ticket',
  whyNote: 'Warum wichtig?',
  explainAll: 'Notizen erklären',
  translate: 'Ticket übersetzen',
  translating: 'übersetzt…',
  original: 'Original zeigen',
  close: 'Schließen',
  acceptanceOf: id => `Abnahme von ${id}`,
  noRoom: 'Kein Platz für ein Fenster: Terminal verbreitern und erneut auf Abnahme ansehen drücken.',
  round: n => `Runde ${n}`,
  lastBack: 'Zuletzt zurückgegeben:',
  light: { green: 'grün', yellow: 'gelb', red: 'rot' },
  lightAccept: 'abnehmen',
  lightMore: n => ` (+${n} weitere)`,
  lightReason: r => {
    switch (r.kind) {
      case 'refused': return 'das Review gibt es zurück'
      case 'blockers': return `${r.n} Blocker im Review`
      case 'staleHunt': return 'bughunt nicht auf HEAD'
      case 'noHunt': return 'noch kein bughunt'
      case 'dodOpen': return `${r.n} DoD-${s(r.n, 'Punkt', 'Punkte')} offen`
      case 'dodIncomplete': return 'DoD nicht vollständig'
      case 'notReviewed': return 'noch nicht geprüft'
      case 'freeVerdict': return 'das Urteil nutzt keines der Worte der Lane'
      case 'reservation': return 'das Review hat einen Vorbehalt'
      case 'oldReview': return DE.reviewedIn(r.round)
      case 'notesUnknown': return 'Review-Notizen nicht aufbewahrt'
      case 'notes': return `${r.n} Review-${s(r.n, 'Notiz', 'Notizen')} abzuwägen`
      case 'byAPerson': return `${r.n} 'seen by a person'-${s(r.n, 'Punkt', 'Punkte')} offen`
      case 'question': return 'eine offene Frage'
      case 'huntUnknown': return 'bughunt unbekannt'
    }
  },
  notChecked: (path, left) => `${path}: nicht geprüft: ${left.length === 0 ? 'nichts ausgelassen' : left.join(', ')}`,
  shortPathWhy: 'Warum der kurze Weg:',
  question: 'Frage:',
  goal: 'Ziel:',
  done: 'Gemacht:',
  why: 'Warum:',
  returnedHeading: 'Was du zurückgegeben hast',
  returnedStale: 'Seit du es zurückgegeben hast, gab es kein Review: die Notizen unten sind von vorher.',
  returnedUnmatched: 'Keine Antworten des Reviews passen zu dieser Rückgabe - sieh selbst, ob es erledigt ist:',
  pointFixed: '✓ behoben:',
  pointStays: '✗ bleibt:',
  pointUnclear: '? unklar:',
  pointWhy: 'warum:',
  staysNoWhy: 'das Review nennt keinen Grund',
  unclearNoWhy: 'das Review sagt es nicht',
  historyHeading: 'Verlauf',
  reviewedIn: round => `Review von Durchlauf ${round}, seither geändert`,
  pass: n => `Durchlauf ${n}`,
  backFrom: (count, from) => `${count}x zurück${from ? ` aus ${from}` : ''}`,
  age: ms => {
    const min = Math.max(0, Math.floor(ms / 60_000))
    return min < 60 ? `${min} min` : min < 48 * 60 ? `${Math.floor(min / 60)} h` : `${Math.floor(min / 1440)} Tage`
  },
  dodCount: (done, total, superseded) => `DoD ${done}/${total - superseded}${superseded > 0 ? ` (${superseded} ersetzt)` : ''}`,
  huntOnHead: state => `bughunt ${state === 'ok' ? '✓ auf HEAD' : state === 'fail' ? '✗ nicht auf HEAD' : state === 'skipped' ? '– übersprungen' : '?'}`,
  review: verdict => `Review: ${verdict || 'noch keines'}`,
  commitsFiles: (commits, files) => `${commits} ${s(commits, 'Commit', 'Commits')}, ${files} ${s(files, 'Datei', 'Dateien')}`,
  prOpen: 'Pull Request besteht',
  releaseNote: 'Release-Notiz',
  checkYourself: 'Selbst prüfen - hake ab, was du gesehen hast',
  notesChoose: 'Review-Notizen - wähle für jede',
  newUnknown: 'Deine Rückgabe nannte die damaligen Notizen nicht, darum sind neue nicht markiert.',
  notesNotKept: 'Die Notizen dieses Reviews wurden nicht aufbewahrt: eine spätere Lane hat sie überschrieben.',
  isNew: 'neu',
  decidedBefore: '(früher entschieden)',
  explaining: 'erklärt…',
  seenLimits: (n, isOpen) => `${isOpen ? '▾' : '▸'} ${n} ${s(n, 'bekannte Grenze', 'bekannte Grenzen')}, früher angenommen - ${isOpen ? 'ausblenden' : 'zeigen'}`,
  summary: (step, fix, followUps, to, ends) => {
    const tickets = followUps > 0 ? ` + ${followUps} ${s(followUps, 'Folge-Ticket', 'Folge-Tickets')}` : ''
    const into = ends ? `Nimmt ab: ${to}` : `Nimmt ab, weiter nach ${to}`
    switch (step) {
      case 'giveBack': return `Gibt zurück${fix > 0 ? ` mit ${fix} ${s(fix, 'Notiz', 'Notizen')} zu beheben` : ' mit deinem Text'}${tickets}`
      case 'answer': return 'Schickt deine Antwort an den Worker zurück'
      case 'accept': return `${into}${tickets}`
      case 'needWhy': return `Schreib, warum der Blocker angenommen wird${tickets}`
      case 'noNext': return "In dieser Lane ist nichts abzunehmen - markiere eine Notiz mit 'jetzt beheben' oder schreib, was fehlt"
      case 'needAnswer': return "Beantworte zuerst die Frage - oder markiere eine Notiz mit 'jetzt beheben'"
      case 'needSeen': return `Hake zuerst oben ab, was du geprüft hast, dann Abnahme nach ${to}${tickets}`
    }
  },
  answerLabel: 'Deine Antwort',
  answerPlaceholder: 'kommt als Notiz aufs Ticket und zurück zum Worker',
  whyLabel: 'Warum trotz Blocker abnehmen?',
  whyPlaceholder: 'Pflicht - kommt als Entscheidung aufs Ticket',
  moreLabel: 'Sonst noch etwas?',
  morePlaceholder: 'freiwillig, kommt mit den Notizen aufs Ticket',
  reasonLabel: 'Was fehlt?',
  reasonPlaceholder: 'kommt als Notiz aufs Ticket',
  stillRunning: (id, seconds) => `${id}: der Druck arbeitet nach ${seconds} s noch - der Knopf nimmt wieder einen an; sieh aufs Ticket, bevor du erneut drückst`,
  nothingToFix: id => `${id}: keine Notiz steht auf 'jetzt beheben' und nichts ist geschrieben - markiere eine, schreib was fehlt, oder drück Abnehmen`,
  noNext: (id, lane) => `${id} wartet in ${lane}, und jaira nennt keine Lane danach: dort ist nichts abzunehmen. Markiere eine Notiz mit 'jetzt beheben' oder schreib, was fehlt, um es zurückzugeben.`,
  needAnswer: (id, lane) => `${id} wartet in ${lane} auf die Antwort auf seine Frage: schreib sie ins Feld und sende sie. 'jetzt beheben' an einer Notiz gibt es ohne Antwort zurück.`,
  needAnswerUntyped: (id, lane) => `${id} wartet in ${lane} auf die Antwort auf seine Frage: hier gibt es kein Feld - antworte über Im Chat besprechen oder eine Option mit [accept] unter Notizen erklären. 'jetzt beheben' an einer Notiz gibt es ohne Antwort zurück.`,
  needWhy: id => `${id}: ein Blocker steht nicht auf 'jetzt beheben' - schreib, warum er trotzdem angenommen wird, oder markiere ihn`,
  needWhyUntyped: id => `${id}: ein Blocker steht nicht auf 'jetzt beheben' - ihn anzunehmen braucht eine Begründung aus Terminal oder Desktop; nichts wurde abgenommen`,
  seenMissing: (id, texts) => `${id}: nicht abgenommen - ${texts.length === 1 ? 'ein Punkt ist' : `${texts.length} Punkte sind`} noch selbst zu prüfen und abzuhaken:\n${texts.map(x => `- ${x}`).join('\n')}`,
}

// The Russian plural: 1 заметка, 2 заметки, 5 заметок.
const r = (n: number, one: string, few: string, many: string) =>
  n % 10 === 1 && n % 100 !== 11 ? one : n % 10 >= 2 && n % 10 <= 4 && (n % 100 < 10 || n % 100 >= 20) ? few : many

// Without a form that says man or woman (return-words.ts).
const RU: Words = {
  viewAcceptance: 'Посмотреть приёмку',
  readExplanation: 'Читать объяснение',
  answer: 'Ответить на вопрос',
  discuss: 'Обсудить в чате',
  readDecision: 'Читать решение',
  more: n => `ещё ${n}`,
  fewer: 'свернуть',
  overview: 'Обзор доски',
  update: 'Обновить jaira',
  skipRelease: 'Пропустить этот релиз',
  openQuestions: (q, l) => `вопросов: ${q}, отложено: ${l}`,
  here: 'Я здесь',
  phone: 'Я на телефоне',
  away: 'Меня нет',
  hereAll: 'Я здесь везде',
  phoneAll: 'Везде на телефоне',
  awayAll: 'Меня нет везде',
  mandateOn: 'Без меня: принимать',
  mandateOff: 'Без меня: не принимать',
  answerInChat: 'Ответить в чате…',
  dropQuestion: 'Убрать вопрос',
  accept: lane => `Принять → ${lane}`,
  giveBack: lane => `Вернуть в ${lane}`,
  sendAnswer: 'Отправить ответ',
  running: 'выполняется…',
  choiceOk: 'оставить так',
  choiceFix: 'исправить сейчас',
  choiceTicket: 'новый тикет',
  whyNote: 'Почему это важно',
  explainAll: 'Объяснить замечания',
  translate: 'Перевести тикет',
  translating: 'перевожу…',
  original: 'Показать оригинал',
  close: 'Закрыть',
  acceptanceOf: id => `Приёмка ${id}`,
  noRoom: 'Для окна нет места: сделай терминал шире и снова нажми Посмотреть приёмку.',
  round: n => `круг ${n}`,
  lastBack: 'В прошлый раз возвращено:',
  light: { green: 'зелёный', yellow: 'жёлтый', red: 'красный' },
  lightAccept: 'можно принимать',
  lightMore: n => ` (ещё ${n})`,
  lightReason: x => {
    switch (x.kind) {
      case 'refused': return 'ревью возвращает тикет'
      case 'blockers': return `блокеров в ревью: ${x.n}`
      case 'staleHunt': return 'bughunt не на HEAD'
      case 'noHunt': return 'bughunt ещё не было'
      case 'dodOpen': return `открытых пунктов DoD: ${x.n}`
      case 'dodIncomplete': return 'DoD выполнен не полностью'
      case 'notReviewed': return 'ещё не проверено'
      case 'freeVerdict': return 'в вердикте нет ни одного из слов этой lane'
      case 'reservation': return 'у ревью есть оговорка'
      case 'oldReview': return RU.reviewedIn(x.round)
      case 'notesUnknown': return 'замечания ревью не сохранены'
      case 'notes': return `${x.n} ${r(x.n, 'замечание', 'замечания', 'замечаний')} ревью на оценку`
      case 'byAPerson': return `открытых пунктов 'seen by a person': ${x.n}`
      case 'question': return 'открытый вопрос'
      case 'huntUnknown': return 'bughunt неизвестен'
    }
  },
  notChecked: (path, left) => `${path}: не проверено: ${left.length === 0 ? 'ничего не пропущено' : left.join(', ')}`,
  shortPathWhy: 'Почему короткий путь:',
  question: 'Вопрос:',
  goal: 'Цель:',
  done: 'Сделано:',
  why: 'Зачем:',
  returnedHeading: 'Что было возвращено',
  returnedStale: 'После возврата ревью не было: замечания ниже — старые.',
  returnedUnmatched: 'Ответы ревью не сопоставить с этим возвратом — проверь сам, сделано ли:',
  pointFixed: '✓ исправлено:',
  pointStays: '✗ остаётся:',
  pointUnclear: '? неясно:',
  pointWhy: 'почему:',
  staysNoWhy: 'ревью не называет причину',
  unclearNoWhy: 'ревью об этом не говорит',
  historyHeading: 'История',
  reviewedIn: round => `ревью прохода ${round}, с тех пор изменено`,
  pass: n => `проход ${n}`,
  backFrom: (count, from) => `возвратов: ${count}${from ? ` из ${from}` : ''}`,
  age: ms => {
    const min = Math.max(0, Math.floor(ms / 60_000))
    return min < 60 ? `${min} мин` : min < 48 * 60 ? `${Math.floor(min / 60)} ч` : `${Math.floor(min / 1440)} дн.`
  },
  dodCount: (done, total, superseded) => `DoD ${done}/${total - superseded}${superseded > 0 ? ` (заменено: ${superseded})` : ''}`,
  huntOnHead: state => `bughunt ${state === 'ok' ? '✓ на HEAD' : state === 'fail' ? '✗ не на HEAD' : state === 'skipped' ? '– пропущен' : '?'}`,
  review: verdict => `ревью: ${verdict || 'ещё нет'}`,
  commitsFiles: (commits, files) => `${commits} ${r(commits, 'коммит', 'коммита', 'коммитов')}, ${files} ${r(files, 'файл', 'файла', 'файлов')}`,
  prOpen: 'pull request уже есть',
  releaseNote: 'Заметка к релизу',
  checkYourself: 'Проверь сам — отметь увиденное',
  notesChoose: 'Замечания ревью — выбери для каждого',
  newUnknown: 'В возврате не были перечислены тогдашние замечания, поэтому новые не отмечены.',
  notesNotKept: 'Замечания того ревью не сохранены: более поздняя lane переписала их.',
  isNew: 'новое',
  decidedBefore: '(решено раньше)',
  explaining: 'объясняю…',
  seenLimits: (n, isOpen) => `${isOpen ? '▾' : '▸'} известных ограничений, принятых раньше: ${n} — ${isOpen ? 'скрыть' : 'показать'}`,
  summary: (step, fix, followUps, to, ends) => {
    const tickets = followUps > 0 ? ` + новых тикетов: ${followUps}` : ''
    const into = ends ? `Принимает: ${to}` : `Принимает, дальше в ${to}`
    switch (step) {
      case 'giveBack': return `Возвращает${fix > 0 ? `, замечаний на исправление: ${fix}` : ' с твоим текстом'}${tickets}`
      case 'answer': return 'Отправляет твой ответ воркеру'
      case 'accept': return `${into}${tickets}`
      case 'needWhy': return `Напиши, почему блокер принимается${tickets}`
      case 'noNext': return "В этой lane принимать нечего — отметь замечание «исправить сейчас» или напиши, чего не хватает"
      case 'needAnswer': return 'Сначала ответь на вопрос — или отметь замечание «исправить сейчас»'
      case 'needSeen': return `Сначала отметь выше проверенное, потом приёмка в ${to}${tickets}`
    }
  },
  answerLabel: 'Твой ответ',
  answerPlaceholder: 'попадёт в тикет заметкой и вернётся воркеру',
  whyLabel: 'Почему принять несмотря на блокер?',
  whyPlaceholder: 'обязательно — попадёт в тикет как решение',
  moreLabel: 'Что-нибудь ещё?',
  morePlaceholder: 'по желанию, попадёт в тикет вместе с замечаниями',
  reasonLabel: 'Чего не хватает?',
  reasonPlaceholder: 'попадёт в тикет заметкой',
  stillRunning: (id, seconds) => `${id}: нажатие всё ещё выполняется через ${seconds} с — кнопка снова нажимается; сначала посмотри тикет`,
  nothingToFix: id => `${id}: ни одно замечание не отмечено «исправить сейчас» и ничего не написано — отметь, напиши, чего не хватает, или нажми Принять`,
  noNext: (id, lane) => `${id} ждёт в ${lane}, а следующей lane jaira не называет: принимать нечего. Отметь замечание «исправить сейчас» или напиши, чего не хватает, чтобы вернуть.`,
  needAnswer: (id, lane) => `${id} ждёт в ${lane} ответа на вопрос: напиши его в поле и отправь. «исправить сейчас» у замечания вернёт тикет без ответа.`,
  needAnswerUntyped: (id, lane) => `${id} ждёт в ${lane} ответа на вопрос: здесь нет поля для ввода — ответь через «Обсудить в чате» или вариантом с [accept] в «Объяснить замечания». «исправить сейчас» у замечания вернёт тикет без ответа.`,
  needWhy: id => `${id}: блокер не отмечен «исправить сейчас» — напиши, почему он всё же принимается, или отметь его`,
  needWhyUntyped: id => `${id}: блокер не отмечен «исправить сейчас» — чтобы принять, нужна причина из терминала или с компьютера; ничего не принято`,
  seenMissing: (id, texts) => `${id}: не принято — ещё не проверено и не отмечено пунктов: ${texts.length}\n${texts.map(x => `- ${x}`).join('\n')}`,
}

export const WORDS: Record<Lang, Words> = { en: EN, de: DE, ru: RU }

export const wordsFor = (language: string | undefined): Words => WORDS[langOf(language)]

// The label of the pane's one button, by what its press does: only a press
// that accepts says so, and it names the lane the ticket goes to.
export function executeLabelOf(w: Words, step: Step, to: string, backTo: string): string {
  switch (step) {
    case 'accept': case 'needWhy': case 'needSeen': return w.accept(to)
    case 'giveBack': case 'noNext': return w.giveBack(backTo)
    case 'answer': case 'needAnswer': return w.sendAnswer
  }
}

// executeRefusal's text (texts.ts) in the pane's language; its reason for the
// phone stays the one of texts.ts.
export function refusalText(words: Words, w: Pick<Waiting, 'id' | 'lane'>, e: Execution, unticked: readonly string[], canType: boolean): string | undefined {
  switch (e.step) {
    case 'noNext': return words.noNext(w.id, w.lane)
    case 'needAnswer': return canType ? words.needAnswer(w.id, w.lane) : words.needAnswerUntyped(w.id, w.lane)
    case 'needWhy': return canType ? words.needWhy(w.id) : words.needWhyUntyped(w.id)
    case 'needSeen': return words.seenMissing(w.id, [...unticked])
  }
  return undefined
}

export function fieldWords(w: Words, isAsking: boolean, asksWhy: boolean, hasNotes: boolean): { label: string; placeholder: string } {
  if (isAsking) return { label: w.answerLabel, placeholder: w.answerPlaceholder }
  if (asksWhy) return { label: w.whyLabel, placeholder: w.whyPlaceholder }
  return hasNotes ? { label: w.moreLabel, placeholder: w.morePlaceholder } : { label: w.reasonLabel, placeholder: w.reasonPlaceholder }
}
