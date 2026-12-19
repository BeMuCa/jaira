import { test } from 'node:test';
import assert from 'node:assert/strict';
import { closesPanel } from './keys.ts';

const inside = (sel: string) => ({ closest: (s: string) => (s.includes(sel) ? {} : null) });
const key = (over: object = {}) => ({ key: 'Escape', defaultPrevented: false, target: inside('none'), ...over });

test('plain Escape closes', () => assert.equal(closesPanel(key()), true));
test('other keys do not', () => assert.equal(closesPanel(key({ key: 'Enter' })), false));
test('an already handled Escape does not', () => assert.equal(closesPanel(key({ defaultPrevented: true })), false));
for (const where of ['input', 'textarea', 'select', 'dialog', '[role="dialog"]', '[contenteditable]'])
  test(`Escape inside ${where} does not`, () => assert.equal(closesPanel(key({ target: inside(where) })), false));
