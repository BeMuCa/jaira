import { test } from 'node:test';
import assert from 'node:assert/strict';
import { carried, wrote } from './seen.ts';

test("own writes carry a version along, another writer's in between stops it", () => {
  wrote('r', 'T', 'v1', 'v2');
  wrote('r', 'T', 'v2', 'v3');
  assert.equal(carried('r', 'T', 'v1'), 'v3');
  // v4 is somebody else's: the own write after it starts there.
  wrote('r', 'T', 'v4', 'v5');
  assert.equal(carried('r', 'T', 'v1'), 'v3');
  assert.equal(carried('r', 'T', 'v4'), 'v5');
  assert.equal(carried('r', 'other', 'v1'), 'v1');
});
