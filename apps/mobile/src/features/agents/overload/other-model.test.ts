import type { AgentProvider, AgentSession } from '@tsynapse/api';

import { sessionOf } from '@/testing/every-answer/session-of';

import { otherModel } from './other-model';

const efforts = ['low', 'high'];
const claude = {
  models: [
    { id: 'fable', name: 'Fable', efforts, cost: 4 },
    { id: 'opus', name: 'Opus', efforts, cost: 3 },
    { id: 'sonnet', name: 'Sonnet', efforts, cost: 2 },
    { id: 'haiku', name: 'Haiku', efforts: ['low'], cost: 1 },
    { id: 'claude-opus-4-1', name: 'claude-opus-4-1' },
  ],
} as unknown as AgentProvider;
const codex = {
  models: [
    { id: 'gpt-9', name: 'GPT-9', efforts },
    { id: 'gpt-9-mini', name: 'GPT-9 Mini', efforts },
    { id: 'gpt-8', name: 'gpt-8' },
  ],
} as unknown as AgentProvider;

const over = (model: string | undefined, more: Partial<AgentSession> = {}) =>
  sessionOf('one', 'One', { overload: model === undefined ? {} : { model }, ...more });

test.each([
  ['fable', { id: 'opus', costs: 'less' }],
  ['claude-opus-5-6', { id: 'sonnet', costs: 'less' }],
  ['haiku', { id: 'sonnet', costs: 'more' }],
])('beside %s the next cheaper model is offered, or the next dearer one', (model, other) => {
  expect(otherModel(over(model), claude)).toEqual(other);
});

test('a model that lacks the effort of the session is not offered', () => {
  expect(otherModel(over('sonnet', { effort: 'high' }), claude)).toEqual({
    id: 'opus',
    costs: 'more',
  });
});

test('nobody knows what the models of Codex cost beside each other', () => {
  expect(otherModel(over('gpt-9'), codex)).toEqual({ id: 'gpt-9-mini', costs: 'unknown' });
  expect(otherModel(over('gpt-9-mini'), codex)).toEqual({ id: 'gpt-9', costs: 'unknown' });
});

test('without a known model nothing is offered', () => {
  expect(otherModel(over(undefined), claude)).toBeUndefined();
  expect(otherModel(over('my-own-model'), claude)).toBeUndefined();
  expect(otherModel(over('opus'), undefined)).toBeUndefined();
});
