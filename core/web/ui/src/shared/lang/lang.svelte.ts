// The language the page speaks: what this browser was switched to, else the
// "language" of the computer's settings.json, else the browser's own.
import { pageWords, pickLang, type Lang } from './words';

const KEY = 'jaira-language';
// A browser may refuse its storage; the choice then lasts as long as the page.
const kept = () => { try { return localStorage.getItem(KEY) ?? ''; } catch { return ''; } };

let setting = $state('');
let chosen = $state(kept());

export const lang = (): Lang => pickLang(chosen, setting, navigator.language);
const all = $derived(pageWords(lang()));
export const words = () => all;

export function useSetting(language: string) { setting = language; }

export function choose(language: Lang) {
  chosen = language;
  try { localStorage.setItem(KEY, language); } catch { /* see kept */ }
}
