import type { AgentApproval, AgentQuestion } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createGate } from '@/testing/gate';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const decisionPath = '/agent-approvals/{approvalId}/decision';
const doubleTap = 1_000;

const store: AgentQuestion = {
  title: 'Store',
  text: 'Which store should it use?',
  choices: [{ label: 'Postgres', description: 'A server of its own' }, { label: 'SQLite' }],
  multiple: false,
};
const browsers: AgentQuestion = {
  text: 'Which browsers count?',
  choices: [{ label: 'Firefox' }, { label: 'Safari' }, { label: 'Chrome' }],
  multiple: true,
};
const name: AgentQuestion = { text: 'What is it called?', choices: [], multiple: false };

const button = (label: string | RegExp) => screen.getByRole('button', { name: label });
const answers = () =>
  hub.requests.filter(({ path }) => path.endsWith('/decision')).map(({ body }) => body);

function ask(questions: readonly AgentQuestion[], fields: Partial<AgentApproval> = {}) {
  const session = agents.session({ state: 'waiting' });
  return agents.approval(session, {
    kind: 'question',
    tool: 'question',
    summary: questions.map(({ text }) => text).join('\n\n'),
    questions,
    ...fields,
  });
}

async function openQuestion(...questions: readonly AgentQuestion[]) {
  const approval = ask(questions);
  await agents.open(`/agents/approvals/${approval.id}`);
  await screen.findByTestId('approval-request');
  await screen.findByText(/^desk · /);
  await agents.wait(doubleTap);
  return approval;
}

describe('one question with choices', () => {
  test('is answered with one tap, and two taps count as one', async () => {
    const slow = createGate();
    const approval = ask([store]);
    hub.answer('post', decisionPath, async () => {
      await slow.pass();
      const settled = {
        status: 'allowed',
        decidedBy: 'phone',
        answers: [{ choices: [1] }],
      } as const;
      agents.settle(approval, settled);
      return { ...approval, ...settled };
    });
    await agents.open(`/agents/approvals/${approval.id}`);
    await screen.findByText(/^desk · shop · Claude Code/);
    expect(screen.getByText('Which store should it use?')).toBeOnTheScreen();
    fireEvent.press(button('Postgres, A server of its own'));
    await agents.wait(doubleTap);
    expect(answers()).toEqual([]);
    expect(screen.queryByRole('button', { name: 'Send' })).toBeNull();
    fireEvent.press(button('SQLite'));
    fireEvent.press(button('Postgres, A server of its own'));
    await waitFor(() => expect(slow.wasReached()).toBe(true));
    expect(button('Let it decide')).toBeDisabled();
    slow.open();
    expect(await screen.findByText(/^Answered from/)).toBeOnTheScreen();
    expect(screen.getByText('SQLite')).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow', answers: [{ choices: [1] }] }]);
  });

  test('takes a sentence in place of a choice', async () => {
    await openQuestion(store);
    fireEvent.press(button('In your own words'));
    expect(button('Send')).toBeDisabled();
    fireEvent.changeText(screen.getByLabelText(/^Your answer to/), '  whatever is there  ');
    fireEvent.press(button('Send'));
    expect(await screen.findByText(/^Answered from/)).toBeOnTheScreen();
    expect(screen.getByText('whatever is there')).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow', answers: [{ text: 'whatever is there' }] }]);
  });

  test('can be left to the agent', async () => {
    await openQuestion(store);
    fireEvent.press(button('Let it decide'));
    expect(await screen.findByText(/^Left to the agent from/)).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'deny' }]);
  });

  test('its answer waits for a computer that is away, and stays readable', async () => {
    agents.known.nodes = agents.known.nodes.map((node) => ({ ...node, connected: false }));
    await openQuestion(store);
    expect(screen.getByText('desk is not connected')).toBeOnTheScreen();
    fireEvent.press(button('SQLite'));
    expect(await screen.findByText('Your answer goes out when desk is back')).toBeOnTheScreen();
    expect(screen.getByText('SQLite')).toBeOnTheScreen();
    expect(answers()).toEqual([{ decision: 'allow', answers: [{ choices: [1] }], keep: true }]);
    fireEvent.press(button('Take it back'));
    expect(await screen.findByRole('button', { name: 'SQLite' })).toBeOnTheScreen();
  });

  test('says when somebody else was faster', async () => {
    await openQuestion(store);
    hub.fail('post', decisionPath, 409, { detail: 'somebody answered before' });
    fireEvent.press(button('SQLite'));
    expect(await screen.findByText('Your answer did not count')).toBeOnTheScreen();
  });
});

describe('several questions', () => {
  test('are answered together, each in its own way', async () => {
    await openQuestion(store, browsers, name);
    expect(screen.getByText('0 of 3 answered')).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('radio', { name: /^Postgres/ }));
    fireEvent.press(screen.getByRole('radio', { name: 'SQLite' }));
    expect(screen.getByRole('radio', { name: /^Postgres/ })).not.toBeChecked();
    for (const label of ['Chrome', 'Safari', 'Firefox', 'Safari']) {
      fireEvent.press(screen.getByRole('checkbox', { name: label }));
    }
    expect(screen.getByText('2 of 3 answered')).toBeOnTheScreen();
    expect(button('Send')).toBeDisabled();
    fireEvent.changeText(screen.getByLabelText(/^Your answer to: What is it called/), 'shop');
    expect(screen.getByText('3 of 3 answered')).toBeOnTheScreen();
    fireEvent.press(button('Send'));
    expect(await screen.findByText(/^Answered from/)).toBeOnTheScreen();
    expect(screen.getByText('Firefox, Chrome')).toBeOnTheScreen();
    expect(answers()).toEqual([
      { decision: 'allow', answers: [{ choices: [1] }, { choices: [0, 2] }, { text: 'shop' }] },
    ]);
  });

  test('own words replace a single choice, and go along with several', async () => {
    await openQuestion(store, browsers);
    fireEvent.press(screen.getByRole('radio', { name: 'SQLite' }));
    fireEvent.press(screen.getByRole('radio', { name: 'In your own words' }));
    expect(screen.getByRole('radio', { name: 'SQLite' })).not.toBeChecked();
    fireEvent.press(screen.getByRole('checkbox', { name: 'Safari' }));
    fireEvent.press(screen.getByRole('checkbox', { name: 'In your own words' }));
    expect(screen.getByText('0 of 2 answered')).toBeOnTheScreen();
    fireEvent.changeText(screen.getByLabelText(/^Your answer to: Which store/), 'files');
    fireEvent.changeText(screen.getByLabelText(/^Your answer to: Which browsers/), 'and Edge');
    fireEvent.press(button('Send'));
    await waitFor(() =>
      expect(answers()).toEqual([
        { decision: 'allow', answers: [{ text: 'files' }, { choices: [1], text: 'and Edge' }] },
      ]),
    );
  });
});

test('a question that nobody answered says so', async () => {
  const { id } = ask([store], { status: 'expired', reason: 'nobody answered in time' });
  await agents.open(`/agents/approvals/${id}`);
  expect(await screen.findByText('Nobody answered in time')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'SQLite' })).toBeNull();
});
