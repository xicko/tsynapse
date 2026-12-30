import type { AgentEvent } from '@tsynapse/api';

import { messagesAfterAnswers } from './rewind-points';

type Told = Partial<AgentEvent> & Pick<AgentEvent, 'kind'>;

const eventsOf = (...told: readonly Told[]) =>
  told.map((event, index): AgentEvent => ({
    sequence: index + 1,
    at: '2026-01-02T03:04:05Z',
    ...event,
  }));

const pointsOf = (...told: readonly Told[]) =>
  [...messagesAfterAnswers(eventsOf(...told))].map(([answer, { sequence }]) => [answer, sequence]);

const asked = { kind: 'prompt', text: 'Fix it', rewindable: true } as const;
const answer = { kind: 'message', text: 'It is fixed.' } as const;
const over = { kind: 'state', text: 'idle' } as const;

test('an answer leads back to the message that follows it', () => {
  expect(pointsOf(asked, answer, over, asked, answer, over, asked)).toEqual([
    [2, 4],
    [5, 7],
  ]);
});

test('the newest answer and the first message lead nowhere', () => {
  expect(pointsOf(asked, answer, over)).toEqual([]);
});

test('only the last words before a message are its answer', () => {
  const step = { kind: 'tool', tool: 'Bash', call: 'a' } as const;
  expect(pointsOf(asked, answer, step, answer, over, asked)).toEqual([[4, 6]]);
  expect(pointsOf(asked, answer, step, over, asked)).toEqual([]);
});

test('a message whose place is not known gives no way back', () => {
  expect(pointsOf(asked, answer, over, { ...asked, rewindable: false })).toEqual([]);
});

test('news that stand folded in one line give no way back', () => {
  const news = { ...asked, detail: 'manager', text: `One\n\n${'A long text. '.repeat(80)}` };
  expect(pointsOf(asked, answer, over, news)).toEqual([]);
});
