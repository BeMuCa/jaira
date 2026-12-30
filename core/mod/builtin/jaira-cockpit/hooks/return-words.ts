// The question whether the person is back (1CKBK7), for the cockpit and the web page
// alike. In the language the person reads, unlike the other words: they answer it at a
// glance, often on a phone. Russian asks without a form that says man or woman.

type Words = {
  ask: string
  // Once they said No: the way back.
  askAgain: string
  yes: string
  no: string
  // Beside No on the page of a device that is locked.
  locked: string
  // Where they are away: the names, or every project.
  where: (names: string) => string
  everywhere: string
}

const EN: Words = {
  ask: 'Are you back?',
  askAgain: 'The teamlead stays in charge. Are you back?',
  yes: "Yes, I'm here",
  no: 'No, the teamlead stays in charge',
  locked: 'Unlock this device to say No.',
  where: names => `Away in: ${names}`,
  everywhere: 'Away in: all projects',
}
const DE: Words = {
  ask: 'Bist du zurück?',
  askAgain: 'Der Teamlead bleibt am Steuer. Bist du zurück?',
  yes: 'Ja, ich bin da',
  no: 'Nein, der Teamlead bleibt am Steuer',
  locked: 'Für Nein dieses Gerät entsperren.',
  where: names => `Weg in: ${names}`,
  everywhere: 'Weg in: allen Projekten',
}
const RU: Words = {
  ask: 'Ты снова здесь?',
  askAgain: 'Тимлид остаётся за главного. Ты снова здесь?',
  yes: 'Да, я здесь',
  no: 'Нет, тимлид остаётся за главного',
  locked: 'Чтобы ответить «Нет», разблокируй это устройство.',
  where: names => `Тебя нет в: ${names}`,
  everywhere: 'Тебя нет во всех проектах',
}

export type Lang = 'en' | 'de' | 'ru'

// language: a browser's tag ("de-AT") or what a person wrote into settings.json
// ("Deutsch", "russian"). English for every other and for none.
export function langOf(language: string | undefined): Lang {
  const l = (language ?? '').trim().toLowerCase()
  if (/^(?:de(?![a-z])|deu|ger|нем)/.test(l)) return 'de'
  if (/^(?:ru(?![a-z])|rus|рус)/.test(l)) return 'ru'
  return 'en'
}

export function returnWords(language: string | undefined): Words {
  return { en: EN, de: DE, ru: RU }[langOf(language)]
}

export const awayWhere = (w: Words, names: readonly string[], isEverywhere: boolean) => (isEverywhere ? w.everywhere : w.where(names.join(', ')))
