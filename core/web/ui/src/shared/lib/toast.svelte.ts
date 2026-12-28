import { added } from './toast';

// The short messages of the page, newest last. A new one replaces the one that
// runs out by itself; those that report a failure stay until closed.
export interface ToastAction {
  label: string;
  run: () => void;
}

export interface Toast {
  text: string;
  actions: ToastAction[];
  left: number;
  pointed?: boolean; // the pointer came onto it and has not left
}

// newest: what the live region reads out.
export const toasts = $state<{ list: Toast[]; newest: Toast | null }>({ list: [], newest: null });

// stay: it reports that something did not work, and stays until closed.
export function say(text: string, actions: ToastAction[] = [], stay = false) {
  const all = stay ? [...actions, { label: 'Close', run: () => {} }] : actions;
  toasts.list = added(toasts.list, { text, actions: all, left: stay ? Infinity : all.length ? 8000 : 5000 });
  toasts.newest = toasts.list[toasts.list.length - 1];
}

export function drop(t: Toast) {
  toasts.list = toasts.list.filter((x) => x !== t);
  if (toasts.newest === t) toasts.newest = null;
}
