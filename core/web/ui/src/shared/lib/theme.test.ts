import { test } from 'node:test';
import assert from 'node:assert/strict';
import { parseMode, readMode, readSetting, resolve, writeMode, writeSetting } from './theme.ts';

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
  assert.equal(readMode(broken), 'system');
  assert.equal(readSetting('k', broken), null);
  writeMode('dark', broken);
  writeSetting('k', 'v', broken);
});

test('round trip through a working store', () => {
  const m = new Map<string, string>();
  const s = { getItem: (k: string) => m.get(k) ?? null, setItem: (k: string, v: string) => void m.set(k, v) };
  writeMode('light', () => s);
  assert.equal(readMode(() => s), 'light');
  writeSetting('w', '400', () => s);
  assert.equal(readSetting('w', () => s), '400');
});
