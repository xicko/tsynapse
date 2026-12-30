import type { AgentEvent } from '@tsynapse/api';

import { answersIn, type Step } from './step';

const note = (sequence: number, text: string, detail: string, tool = 'Bash'): AgentEvent => ({
  sequence,
  kind: 'state',
  text,
  tool,
  detail,
  at: '2026-01-02T03:04:05Z',
});
const stepWith = (...notes: AgentEvent[]): Step => ({
  started: undefined,
  ended: undefined,
  isOver: false,
  notes,
});
const sequences = (events: readonly AgentEvent[]) => events.map(({ sequence }) => sequence);

const asks = 'waiting for an answer';

test('an answer is what follows the request of the same step, in any language', () => {
  expect(sequences(answersIn([stepWith(note(1, 'waiting', asks))]))).toEqual([]);
  const answered = stepWith(note(1, 'waiting', asks), note(2, 'working', 'phone зөвшөөрсөн'));
  expect(sequences(answersIn([answered]))).toEqual([2]);
});

test('an answer counts also while another request of the session still waits', () => {
  const answered = stepWith(note(1, 'waiting', asks), note(3, 'waiting', 'allowed from phone'));
  expect(sequences(answersIn([answered]))).toEqual([3]);
});

test('what a rule allowed is no answer', () => {
  expect(answersIn([stepWith(note(1, 'working', 'always allowed from phone'))])).toEqual([]);
});

test('answers that belong to no known step stand in their order, without the requests', () => {
  const entries = [
    { note: note(1, 'waiting', asks) },
    { note: note(2, 'waiting', asks) },
    { note: note(5, 'working', 'allowed from phone') },
    { note: note(6, 'working', 'allowed from phone', 'Other') },
    stepWith(note(3, 'waiting', asks), note(4, 'working', 'denied from phone')),
  ];
  expect(sequences(answersIn(entries))).toEqual([4, 5]);
});
