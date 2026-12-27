import type { AgentEvent } from '@tsynapse/api';

import { finishedAnswers } from './fork-points';

type Written = Partial<AgentEvent> & Pick<AgentEvent, 'kind'>;

const prompt: Written = { kind: 'prompt', text: 'Continue' };
const message: Written = { kind: 'message', text: 'Done' };
const tool: Written = { kind: 'tool', tool: 'Bash' };
const result: Written = { kind: 'result', tool: 'Bash' };
const state = (text: string, more: Partial<AgentEvent> = {}): Written => ({
  kind: 'state',
  text,
  ...more,
});
const idle = state('idle');
const placedIdle = state('idle', { forkable: true });

function found(...events: readonly Written[]) {
  return finishedAnswers(
    events.map((event, index) => ({
      sequence: index + 1,
      at: '2026-01-02T03:04:05Z',
      ...event,
    })),
  );
}

test.each<[string, readonly Written[], number | undefined, readonly number[]]>([
  ['nothing', [], undefined, []],
  ['an answer that is still written', [prompt, message], undefined, []],
  ['a finished answer', [prompt, message, idle], 2, []],
  ['only the last message of a turn', [prompt, message, tool, result, message, idle], 5, []],
  ['a turn that ends with a step', [prompt, message, tool, result, idle], undefined, []],
  ['a stopped turn', [prompt, message, state('idle', { detail: 'stopped' })], undefined, []],
  ['a turn at a limit', [prompt, message, state('idle', { tool: 'limit' })], undefined, []],
  ['a failed turn', [prompt, message, state('failed')], undefined, []],
  ['a program that ended later', [prompt, message, idle, state('stopped')], 2, []],
  ['an error beside the answer', [prompt, message, { kind: 'error' }, idle], 2, []],
  ['a prompt after it', [prompt, message, idle, prompt], undefined, []],
  [
    'every answer with a known place',
    [prompt, message, placedIdle, prompt, message, idle, prompt, message, placedIdle, prompt],
    undefined,
    [2, 8],
  ],
])('%s', (_, events, newest, placed) => {
  expect(found(...events)).toEqual({ newest, placed });
});
