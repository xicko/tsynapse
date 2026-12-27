import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { test } from 'node:test';

import { listsWithoutPages } from './pages.mjs';

const read = (path) => readFileSync(new URL(path, import.meta.url), 'utf8');

const listAt = (path, { asks = [], says = {} }) => ({
  paths: {
    [path]: {
      get: {
        parameters: asks.map((name) => ({ name, in: 'query' })),
        responses: {
          200: {
            content: { 'application/json': { schema: { $ref: '#/components/schemas/List' } } },
          },
        },
      },
    },
  },
  components: { schemas: { List: { type: 'object', properties: says } } },
});

const items = { type: 'array' };
const nextCursor = { type: 'string' };

test('a list with pages takes limit and cursor and names the next one', () => {
  const asks = ['limit', 'cursor'];
  const missing = (list) => listsWithoutPages(listAt('/notes', list));
  assert.deepEqual(missing({ asks, says: { items, nextCursor } }), []);
  assert.deepEqual(missing({ asks, says: { items } }), ['/notes']);
  assert.deepEqual(missing({ asks: ['limit'], says: { items, nextCursor } }), ['/notes']);
  assert.deepEqual(missing({ says: { title: nextCursor } }), []);
});

test('only a list that cannot grow without an end comes whole', () => {
  const found = listsWithoutPages(JSON.parse(read('../../packages/api/openapi.json')));
  const known = read('whole-lists.txt').trim().split('\n');
  assert.deepEqual(
    found.filter((path) => !known.includes(path)),
    [],
    'Version 1 only grows, so pages cannot come later. Give the list `limit`, `cursor` and `nextCursor`. Does it end by itself, because there is one for each device or never more than a fixed number? Then add its path to scripts/contract/whole-lists.txt.',
  );
  assert.deepEqual(
    known.filter((path) => !found.includes(path)),
    [],
    'These have pages now or are gone. Take them out of scripts/contract/whole-lists.txt.',
  );
});
