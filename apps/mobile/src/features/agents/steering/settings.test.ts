import type { AgentSession } from '@tsynapse/api';

import { inThousands, isNearlyFull, percentOf } from './room';
import { changesTo, effortsFor, fittingEffort, goesBeyond, inShort } from './settings';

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

test('a model brings its own efforts, and an effort it does not know becomes its highest', () => {
  expect(effortsFor(provider, 'opus')).toEqual(['low', 'high', 'max']);
  expect(effortsFor(provider, 'haiku')).toEqual(['low', 'high']);
  expect(effortsFor(provider, '')).toEqual(['low', 'high']);
  expect(fittingEffort('max', ['low', 'high'])).toBe('high');
  expect(fittingEffort('low', ['low', 'high'])).toBe('low');
  expect(fittingEffort('', ['low', 'high'])).toBe('');
  expect(fittingEffort('max', [])).toBe('max');
});

test('the line names the model, the effort and the permission', () => {
  expect(inShort(session, undefined)).toBe('Default model · asks first');
  expect(inShort({ ...session, model: 'opus', effort: 'xhigh' }, provider)).toBe(
    'Opus · Extra high effort · asks first',
  );
  expect(inShort({ ...session, model: 'a\u202eb' }, provider)).toBe('a\\u{202E}b · asks first');
});

test('the room is a share of what fits', () => {
  expect(percentOf({ used: 81_000, size: 200_000 })).toBe(41);
  expect(percentOf({ used: 5, size: 0 })).toBe(0);
  expect(percentOf({ used: 300, size: 200 })).toBe(100);
  expect([79, 80].map(isNearlyFull)).toEqual([false, true]);
  expect([950, 81_400, 1_000_000, 1_250_000].map(inThousands)).toEqual([
    '950',
    '81k',
    '1M',
    '1.3M',
  ]);
});
