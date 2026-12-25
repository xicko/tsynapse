import type { AgentSession } from '@tsynapse/api';

import { inThousands, isNearlyFull, percentOf } from './room';
import { changesTo, goesBeyond, inShort } from './settings';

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

test('the line names the model, the effort and the permission', () => {
  expect(inShort(session, undefined)).toBe('Default model · asks first');
  expect(inShort({ ...session, model: 'opus', effort: 'xhigh' }, provider)).toBe(
    'Opus · Extra high · asks first',
  );
  const running = { runningModel: 'claude-opus-5-6', runningEffort: 'high' };
  expect(inShort({ ...session, model: 'opus', effort: 'xhigh', ...running }, provider)).toBe(
    'Opus 5.6 · High · asks first',
  );
  expect(inShort({ ...session, ...running, runningEffort: 'none' }, provider)).toBe(
    'Opus 5.6 · asks first',
  );
  expect(inShort({ ...session, model: 'a\u202eb' }, provider)).toBe('a\\u{202E}b · asks first');
});

test('the room is a share of what fits', () => {
  expect(percentOf({ used: 81_000, size: 200_000 })).toBe(41);
  expect(percentOf({ used: 5, size: 0 })).toBe(0);
  expect(percentOf({ used: 300, size: 200 })).toBe(100);
  expect([79, 80].map(isNearlyFull)).toEqual([false, true]);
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
