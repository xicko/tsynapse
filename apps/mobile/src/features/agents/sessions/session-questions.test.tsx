import type { AgentEvent, AgentQuestion } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';
import { attachmentOf } from '../testing/fake-attachments';

const agents = installFakeAgents();

const questions: readonly AgentQuestion[] = [
  { text: 'Which store?', choices: [{ label: 'Postgres' }, { label: 'SQLite' }], multiple: false },
  { text: 'Which browsers?', choices: [{ label: 'Firefox' }, { label: 'Safari' }], multiple: true },
];

const waiting: Partial<AgentEvent> = {
  kind: 'state',
  text: 'waiting',
  tool: 'question',
  detail: 'waiting for an answer',
};

function settled(asked: AgentEvent['asked']): Partial<AgentEvent> {
  return {
    kind: 'state',
    text: 'working',
    tool: asked?.kind ?? '',
    detail: 'answered from phone',
    ...(asked ? { asked } : {}),
  };
}

async function show(...events: readonly Partial<AgentEvent>[]) {
  const session = agents.session();
  agents.write(session, ...events, { text: 'the end' });
  await agents.open(`/agents/${session.id}`);
  await screen.findByText('the end');
}

test('an answered question stays as one quiet row with its answers', async () => {
  const answers = [{ choices: [1] }, { choices: [0], text: 'and Edge' }];
  await show(waiting, settled({ kind: 'question', outcome: 'allowed', questions, answers }));
  for (const text of ['Which store?', 'SQLite', 'Which browsers?', 'Firefox, and Edge']) {
    expect(screen.getByText(text)).toBeOnTheScreen();
  }
  expect(screen.getByText(/^You answered · /)).toBeOnTheScreen();
  expect(screen.queryByText(/waiting for an answer/)).toBeNull();
  expect(screen.queryByText(/answered from phone/)).toBeNull();
});

test('the pictures of an answer stay with the question they belong to', async () => {
  const attachments = [attachmentOf(1), attachmentOf(2)];
  const answers = [{ choices: [1] }, { attachments: [attachmentOf(2).id] }];
  const asked = { kind: 'question', outcome: 'allowed', questions, answers } as const;
  await show({ ...settled(asked), attachments });
  expect(screen.getByRole('button', { name: 'Look at photo-2.jpg' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Look at photo-1.jpg' })).toBeNull();
});

test.each([
  ['question', 'denied', /^Left to the agent · /],
  ['question', 'expired', /^Nobody answered in time · /],
  ['question', 'withdrawn', /^Closed without an answer · /],
  ['plan', 'allowed', /^Plan approved · /],
  ['plan', 'denied', /^Plan rejected · /],
  ['plan', 'expired', /^Nobody answered the plan in time · /],
  ['plan', 'withdrawn', /^Plan closed without an answer · /],
] as const)('a %s that was %s says so', async (kind, outcome, text) => {
  await show(settled({ kind, outcome, ...(kind === 'question' ? { questions } : {}) }));
  expect(screen.getByText(text)).toBeOnTheScreen();
});

test('a change of the plan is kept with what was asked for', async () => {
  await show(settled({ kind: 'plan', outcome: 'denied', reason: 'smaller steps' }));
  expect(screen.getByText('smaller steps')).toBeOnTheScreen();
  expect(screen.getByText(/^You asked for a change of the plan · /)).toBeOnTheScreen();
});

test('the card of a plan shows its first words without the marks', async () => {
  const session = agents.session({ state: 'waiting', planning: true });
  const summary = '# Move the shop\n\nTo **Postgres**';
  agents.approval(session, { kind: 'plan', tool: 'plan', summary });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByRole('button', { name: /^Read a plan, desk/ })).toBeOnTheScreen();
  expect(screen.getByText('Move the shop\nTo **Postgres**')).toBeOnTheScreen();
});

test('the session leads to the question that waits, and says that it plans', async () => {
  const session = agents.session({ state: 'waiting', planning: true });
  const approval = agents.approval(session, {
    kind: 'question',
    tool: 'question',
    summary: 'Which store?\n- Postgres',
    questions,
  });
  const app = await agents.open(`/agents/${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
  expect(screen.getByText('Changes nothing before you approve its plan')).toBeOnTheScreen();
  fireEvent.press(await screen.findByRole('button', { name: /^Answer 2 questions, desk/ }));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/approvals/${approval.id}`));
});
