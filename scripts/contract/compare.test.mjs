import assert from 'node:assert/strict';
import { spawnSync } from 'node:child_process';
import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { test } from 'node:test';

import { withoutRepository } from '../verify/tools.mjs';
import { compare, contracts } from './compare.mjs';

const [api, link] = contracts;
const inDays = (days) => new Date(Date.now() + days * 86_400_000).toISOString().slice(0, 10);

function contract({ asks = {}, answers = {}, isStrict = false, operation = {}, more = {} } = {}) {
  const schema = (properties) => ({
    type: 'object',
    additionalProperties: !isStrict,
    properties: Object.fromEntries(
      Object.entries(properties).map(([name, { required, ...property }]) => [name, property]),
    ),
    required: Object.keys(properties).filter((name) => properties[name].required),
  });
  const content = (properties) => ({ 'application/json': { schema: schema(properties) } });
  return {
    openapi: '3.1.0',
    info: { title: 'A contract', version: '1' },
    paths: {
      '/notes': {
        post: {
          ...operation,
          requestBody: {
            required: true,
            content: content({ text: { type: 'string', required: true }, ...asks }),
          },
          responses: {
            200: {
              description: 'The answer',
              content: content({
                id: { type: 'string', required: true },
                state: { type: 'string', enum: ['open', 'done'] },
                ...answers,
              }),
            },
          },
        },
      },
      ...more,
    },
  };
}

function judge(t, kind, before, after) {
  const folder = mkdtempSync(join(tmpdir(), 'tsynapse-contract-'));
  t.after(() => rmSync(folder, { recursive: true, force: true }));
  const git = (...options) => {
    const { status, stderr } = spawnSync('git', options, {
      cwd: folder,
      encoding: 'utf8',
      env: withoutRepository(process.env),
    });
    assert.equal(status, 0, stderr);
  };
  const path = join(folder, kind.path);
  mkdirSync(dirname(path), { recursive: true });
  writeFileSync(path, JSON.stringify(before));
  git('init', '--quiet');
  git('add', '.');
  git(...['-c', 'user.name=me', '-c', 'user.email=me@example.com'], 'commit', '-qm', 'before');
  git('tag', 'v1');
  writeFileSync(path, JSON.stringify(after));
  return compare({ folder, reference: 'v1', path: kind.path, levels: kind.levels }).breaks;
}

const text = { type: 'string' };
const needed = { ...text, required: true };
const strict = { isStrict: true };
const old = { '/old': contract().paths['/notes'] };
const ending = (day) => ({
  '/old': contract({ operation: { deprecated: true, 'x-sunset': day } }).paths['/notes'],
});

test('the API may grow, and old apps go on', async (t) => {
  const grown = contract({
    ...strict,
    asks: { color: text },
    answers: { color: needed, state: { type: 'string', enum: ['open', 'done', 'late'] } },
    more: old,
  });
  assert.equal(judge(t, api, contract(strict), grown), undefined);
});

test('what stops an old app or an old node is found', async (t) => {
  for (const [kind, before, after, expected] of [
    [api, contract(strict), contract({ ...strict, asks: { color: needed } }), /color/],
    [api, contract({ ...strict, asks: { color: text } }), contract(strict), /color/],
    [api, contract({ ...strict, answers: { color: text } }), contract(strict), /color/],
    [api, contract({ more: old }), contract(), /\/old/],
    [link, contract(), contract({ answers: { color: needed } }), /color/],
    [link, contract({ asks: { color: text } }), contract(), /color/],
    [link, contract({ answers: { color: text } }), contract(), /color/],
    [link, contract(), contract({ answers: { id: { type: 'integer', required: true } } }), /id/],
  ])
    assert.match(judge(t, kind, before, after) ?? 'nothing', expected);
});

test('something goes 90 days after it said so', async (t) => {
  const isFine = (before, after) => judge(t, api, before, after) === undefined;
  const plain = contract({ more: old });
  assert.ok(isFine(plain, contract({ more: ending(inDays(91)) })));
  assert.ok(!isFine(plain, contract({ more: ending(inDays(30)) })));
  assert.ok(!isFine(contract({ more: ending(inDays(30)) }), contract()));
  assert.ok(isFine(contract({ more: ending(inDays(-1)) }), contract()));
});
