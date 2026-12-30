import type { AgentSession } from '@tsynapse/api';

import { inThousands, percentOf } from './room';
import { changesTo, goesBeyond, modelInShort, permissionOf } from './settings';

const session: AgentSession = {
  id: '1',
  nodeId: 'desk',
  provider: 'claude',
  directory: '/work',
  title: 'claude in work',
  prompt: 'Go',
  approvalPolicy: 'ask',
  begunPolicy: 'ask',
  state: 'idle',
  lastSequence: 1,
  createdBy: 'phone',
  createdAt: '2026-01-02T03:04:05Z',
  updatedAt: '2026-01-02T03:04:05Z',
};

const provider = {
  nodeId: 'desk',
  name: 'claude',
  version: '2',
  directories: [],
  efforts: ['low', 'high'],
  models: [
    { id: 'opus', name: 'Opus', efforts: ['low', 'high', 'max'] },
    { id: 'haiku', name: 'Haiku' },
  ],
};

test('only what differs is sent', () => {
  const same = { model: '', effort: '', policy: 'ask' } as const;
  expect(changesTo(session, same)).toEqual({});
  expect(changesTo(session, { model: ' opus ', effort: 'max', policy: 'edit' })).toEqual({
    model: 'opus',
    effort: 'max',
    approvalPolicy: 'edit',
  });
  expect(changesTo({ ...session, model: 'opus' }, { ...same, model: '  ' })).toEqual({});
});

test('only more than at the start goes beyond it', () => {
  expect(goesBeyond('edit', 'ask')).toBe(true);
  expect(goesBeyond('ask', 'read_only')).toBe(true);
  expect(goesBeyond('ask', 'edit')).toBe(false);
  expect(goesBeyond('edit', 'edit')).toBe(false);
});

test('the model is named with its effort', () => {
  const wordsOf = (fields: Partial<AgentSession>, known?: typeof provider) =>
    modelInShort({ ...session, ...fields }, known).words;
  expect(wordsOf({})).toBe('Default model');
  expect(wordsOf({ model: 'opus', effort: 'xhigh' }, provider)).toBe('Opus · Extra high');
  const running = { runningModel: 'claude-opus-5-6', runningEffort: 'high' };
  expect(wordsOf({ model: 'opus', effort: 'xhigh', ...running }, provider)).toBe('Opus 5.6 · High');
  expect(wordsOf({ ...running, runningEffort: 'none' }, provider)).toBe('Opus 5.6');
  expect(wordsOf({ model: 'a\u202eb' }, provider)).toBe('a\\u{202E}b');
  expect(modelInShort({ ...session, ...running }, provider).model).toBe('Opus 5.6');
});

test('the permission says what the agent really does', () => {
  expect(permissionOf(session)).toEqual({
    kind: 'ask',
    word: 'Ask',
    words: 'Ask first',
    isUnusual: false,
  });
  const auto = { ...session, approvalPolicy: 'auto' } as const;
  expect(permissionOf(auto)).toMatchObject({ kind: 'auto', words: 'Auto', isUnusual: false });
  expect(permissionOf({ ...auto, runningPolicy: 'ask', withoutAuto: 'model' })).toEqual({
    kind: 'ask',
    word: 'Ask',
    words: 'Asks: this model has no Auto',
    isUnusual: true,
  });
});

test('the room is a share of what fits', () => {
  expect(percentOf({ used: 81_000, size: 200_000 })).toBe(41);
  expect(percentOf({ used: 5, size: 0 })).toBe(0);
  expect(percentOf({ used: 300, size: 200 })).toBe(100);
  const counts = [950, 81_400, 999_499, 999_500, 1_250_000, 9_960_000, 14_200_000, 2_100_000_000];
  expect(counts.map(inThousands)).toEqual([
    '950',
    '81k',
    '999k',
    '1M',
    '1.3M',
    '10M',
    '14M',
    '2.1B',
  ]);
});
