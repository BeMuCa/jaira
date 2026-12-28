import { test } from 'node:test';
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { parseMode, readSetting, resolve, THEME_KEY, writeSetting } from './theme.ts';

test('resolve: system follows the OS, an explicit mode wins', () => {
  assert.equal(resolve('system', true), 'dark');
  assert.equal(resolve('system', false), 'light');
  assert.equal(resolve('dark', false), 'dark');
  assert.equal(resolve('light', true), 'light');
});

test('parseMode: anything unknown is system', () => {
  for (const raw of [null, undefined, '', 'Dark', 'blue', 3, {}]) assert.equal(parseMode(raw), 'system');
  assert.equal(parseMode('dark'), 'dark');
  assert.equal(parseMode('light'), 'light');
});

test('storage that throws never crashes and defaults apply', () => {
  const broken = () => {
    throw new Error('SecurityError');
  };
  assert.equal(readSetting('k', broken), null);
  writeSetting(THEME_KEY, 'dark', broken);
  writeSetting('k', 'v', broken);
});

test('round trip through a working store', () => {
  const m = new Map<string, string>();
  const s = { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) };
  writeSetting(THEME_KEY, 'light', () => s);
  assert.equal(parseMode(readSetting(THEME_KEY, () => s)), 'light');
  writeSetting('w', '400', () => s);
  assert.equal(readSetting('w', () => s), '400');
});

// index.html cannot import theme.ts before the first paint, so its script says
// the same rule again: this holds the two together.
test('the first-paint script of index.html picks the theme theme.ts picks', () => {
  const html = readFileSync(new URL('../../../index.html', import.meta.url), 'utf8');
  const script = /<script>([\s\S]*?)<\/script>/.exec(html)![1];
  const paint = (storage: object, prefersDark: boolean) => {
    let theme = '';
    const document = { documentElement: { setAttribute: (name: string, v: string) => void (name === 'data-theme' && (theme = v)) } };
    new Function('localStorage', 'matchMedia', 'document', script)(storage, () => ({ matches: prefersDark }), document);
    return theme;
  };
  const unreadable = new Proxy({}, { get: () => { throw new Error('SecurityError'); } });
  for (const os of [true, false]) {
    for (const saved of ['dark', 'light', 'system', 'blue', undefined])
      assert.equal(paint({ [THEME_KEY]: saved }, os), resolve(parseMode(saved), os), `${saved}, OS dark ${os}`);
    assert.equal(paint(unreadable, os), resolve('system', os));
  }
});
