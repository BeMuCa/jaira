import assert from 'node:assert/strict';
import { test } from 'node:test';
import { projectHref, projectIn, withProject } from './address.ts';

test('the project in the address', () => {
  assert.equal(projectIn('?q=x&project=app-1a2b3c'), 'app-1a2b3c');
  assert.equal(projectIn('?q=x'), '');
  assert.equal(projectHref('/waiting', 'app-1a2b3c'), '/waiting?project=app-1a2b3c');
});

test('a filter keeps the project, and the project the filter', () => {
  for (const [search, want] of [
    ['', '?project=b'],
    ['?q=a+b&lane=x&lane=y', '?project=b&q=a+b&lane=x&lane=y'],
    ['?project=a&q=%26', '?project=b&q=%26'],
  ] as const) assert.equal(withProject(search, 'b'), want);
});
