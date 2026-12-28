import type { AgentEvent } from '@tsynapse/api';

import { currentTurn, lastTurnTook } from './turn-time';

const start = Date.parse('2026-01-02T03:04:05Z');

function events(first: number, ...kinds: readonly (readonly [seconds: number, what: string])[]) {
  return kinds.map(([seconds, what], index): AgentEvent => ({
    sequence: first + index,
    at: new Date(start + seconds * 1_000).toISOString(),
    ...(what === 'prompt' || what === 'message' ? { kind: what } : { kind: 'state', text: what }),
  }));
}

test('a turn lasts from its first message to its end', () => {
  const turn = events(1, [0, 'prompt'], [5, 'message'], [20, 'prompt'], [42, 'idle']);
  expect(lastTurnTook(turn, undefined)).toBe('0:42');
});

test('only the last turn counts', () => {
  const turns = events(
    9,
    [0, 'prompt'],
    [10, 'idle'],
    [100, 'prompt'],
    [105, 'waiting'],
    [190, 'failed'],
  );
  expect(lastTurnTook(turns, undefined)).toBe('1:30');
});

test('a beginning that is not loaded is not guessed', () => {
  const rest = events(300, [0, 'message'], [5, 'prompt'], [42, 'idle']);
  expect(currentTurn(rest.slice(0, -1)).isWhole).toBe(false);
  expect(lastTurnTook(rest, undefined)).toBeUndefined();
  expect(lastTurnTook(rest, new Date(start - 18_000).toISOString())).toBe('1:00');
});

test('a turn that begins by itself lasts from the moment that the agent works', () => {
  const turns = events(
    1,
    [0, 'prompt'],
    [1, 'working'],
    [10, 'idle'],
    [50, 'working'],
    [55, 'message'],
    [80, 'idle'],
  );
  expect(currentTurn(turns.slice(0, -1)).beganAt).toBe(turns[3]?.at);
  expect(lastTurnTook(turns, undefined)).toBe('0:30');
});

test('a turn whose beginning was not told has no time', () => {
  const turns = events(1, [0, 'prompt'], [10, 'idle'], [50, 'message'], [60, 'idle']);
  expect(lastTurnTook(turns, new Date(start).toISOString())).toBeUndefined();
});

test('a request of a helper at rest is not the end of a turn', () => {
  const [prompt, ended, waiting, allowed, changed] = events(
    1,
    [0, 'prompt'],
    [42, 'idle'],
    [50, 'waiting'],
    [60, 'idle'],
    [70, 'idle'],
  );
  const asked = [waiting, allowed].map((event) => ({ ...event, tool: 'Bash' }) as AgentEvent);
  const turn = [prompt, ended, ...asked, changed].filter((event) => event !== undefined);
  expect(lastTurnTook(turn, undefined)).toBe('0:42');
});

test('what the owner changes at rest leaves the time of the last turn alone', () => {
  const turn = events(1, [0, 'prompt'], [42, 'idle'], [100, 'idle'], [160, 'idle']);
  expect(lastTurnTook(turn, undefined)).toBe('0:42');
  const ended = events(1, [0, 'prompt'], [42, 'idle'], [100, 'stopped']);
  expect(lastTurnTook(ended, undefined)).toBeUndefined();
});
