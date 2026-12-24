import type { AgentSession } from '@tsynapse/api';

import { effortOf, modelName, modelOf, namedModels } from './running-model';

test.each([
  ['claude-opus-5-6', 'Opus 5.6'],
  ['claude-opus-5-6[1m]', 'Opus 5.6 (1M)'],
  ['claude-fable-5-2', 'Fable 5.2'],
  ['claude-haiku-4-5-20251001', 'Haiku 4.5'],
  ['claude-sonnet-4-20250514', 'Sonnet 4'],
  ['claude-3-5-sonnet-20241022', 'Sonnet 3.5'],
  ['claude-3-5-sonnet-latest', 'Sonnet 3.5'],
  ['claude-3-opus-20240229', 'Opus 3'],
  ['us.anthropic.claude-opus-4-1-20250805-v1:0', 'Opus 4.1'],
  ['claude-opus-4-1@20250805', 'Opus 4.1'],
  ['anthropic/claude-sonnet-5-6', 'Sonnet 5.6'],
  ['gpt-5.5', 'GPT-5.5'],
  ['gpt-5.5-codex', 'GPT-5.5 Codex'],
  ['gpt-5.1-codex-max', 'GPT-5.1 Codex Max'],
  ['gpt-5-2025-08-07', 'GPT-5'],
  ['gpt-4o-mini', 'GPT-4o Mini'],
])('%s is called %s', (id, name) => {
  expect(modelName(id)).toBe(name);
});

test.each(['opus', 'claude-next', 'claude-opus-5-6-fast', 'gpt-oss:20b', 'o3', 'qwen3-coder', ''])(
  'what is not known stays as it is: %s',
  (id) => expect(modelName(id)).toBe(id),
);

test('the name that the program offers wins, and nothing hidden stays hidden', () => {
  const provider = { models: [{ id: 'gpt-5.5-codex', name: 'GPT-5.5-Codex' }] };
  expect(modelName('gpt-5.5-codex', provider)).toBe('GPT-5.5-Codex');
  expect(modelName('gpt-5.5', provider)).toBe('GPT-5.5');
  expect(modelName('a\u202eb')).toBe('a\\u{202E}b');
});

test('a model that was only typed before is offered by its name, unless two share it', () => {
  const typed = (id: string) => ({ id, name: id });
  const offered = [
    { id: 'opus', name: 'Opus' },
    typed('claude-opus-5-6'),
    typed('claude-haiku-4-5'),
    typed('claude-haiku-4-5-20251001'),
    typed('my-model'),
  ];
  expect(modelName('claude-opus-5-6', { models: offered })).toBe('Opus 5.6');
  expect(namedModels(offered).map(({ name }) => name)).toEqual([
    'Opus',
    'Opus 5.6',
    'claude-haiku-4-5',
    'claude-haiku-4-5-20251001',
    'my-model',
  ]);
});

describe('a session', () => {
  const session = { model: 'opus', effort: 'max' } as AgentSession;

  test('shows what really runs before what was chosen', () => {
    expect(modelOf(session, { models: [{ id: 'opus', name: 'Opus' }] })).toBe('Opus');
    expect(modelOf({ ...session, runningModel: 'claude-opus-5-6' })).toBe('Opus 5.6');
    expect(effortOf(session)).toBe('Max effort');
    expect(effortOf({ ...session, runningEffort: 'xhigh' })).toBe('Extra high effort');
  });

  test('says nothing about an effort that is not known or that the model does not have', () => {
    expect(effortOf({ ...session, runningEffort: 'none' })).toBe('');
    expect(effortOf({} as AgentSession)).toBe('');
    expect(modelOf({} as AgentSession)).toBe('');
  });
});
