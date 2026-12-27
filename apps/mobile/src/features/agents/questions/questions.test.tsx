import type { AgentQuestionChoice, StartAgentsInputBody } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { storage, storageKeys } from '@/storage/storage';
import { createGate } from '@/testing/gate';
import { problem } from '@/testing/fake-hub';

import { computer, installFakeAgents } from '../testing/fake-agents';

import { savedAnswerers, useAnswererStore } from './answerer-store';

const agents = installFakeAgents();
const { hub } = agents;

const claude: AgentQuestionChoice = {
  nodeId: 'desk',
  provider: 'claude',
  left: 62,
  effort: 'low',
  reason: 'its account has the most usage left',
};
const codex: AgentQuestionChoice = {
  nodeId: 'attic',
  provider: 'codex',
  left: 40,
  effort: 'minimal',
  reason: 'its account has less usage left',
};

const field = () => screen.getByLabelText('Your question');
const askButton = () => screen.getByLabelText('Ask');
const asked = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path === '/agent-sessions')
    .map(({ body }) => body as StartAgentsInputBody);

function answerWith(...items: readonly AgentQuestionChoice[]) {
  hub.answer('get', '/agent-question-choices', ({ query }) => {
    const isChosen = ({ nodeId, provider }: AgentQuestionChoice) =>
      nodeId === query['nodeId'] && provider === query['provider'];
    return {
      items: [
        ...items
          .filter(isChosen)
          .map((item) => ({ ...item, chosen: true, reason: 'you chose it' })),
        ...items.filter((item) => !isChosen(item)),
      ],
      obstacles: [],
    };
  });
}

function answerQuestions() {
  hub.answer('post', '/agent-sessions', ({ body }) => {
    const { prompt, targets } = body as StartAgentsInputBody;
    return {
      items: (targets ?? []).map(({ nodeId, provider }) =>
        agents.session({ nodeId, provider, prompt, title: prompt, directory: '', question: true }),
      ),
    };
  });
}

async function openBox(question = 'Is the desktop on?') {
  const app = await agents.open('/agents');
  fireEvent.press(await screen.findByRole('button', { name: 'Ask anything' }));
  fireEvent.changeText(field(), question);
  return app;
}

beforeEach(() => {
  agents.known.nodes = [computer('desk'), computer('attic')];
  agents.known.providers = {
    problems: [],
    items: [
      {
        nodeId: 'attic',
        name: 'codex',
        version: '1.0.0',
        directories: ['/code'],
        efforts: ['minimal', 'high'],
        models: [{ id: 'gpt-5.5', name: 'GPT-5.5', efforts: ['low', 'high'] }],
      },
    ],
  };
  agents.known.projects = [];
  hub.answer('get', '/agent-projects', { items: [] });
  answerWith(claude, codex);
});

test('nothing is sent before it is known who answers, and who is shown is who is asked', async () => {
  answerQuestions();
  const slow = createGate();
  hub.answer('get', '/agent-question-choices', async () => {
    await slow.pass();
    return { items: [claude, codex], obstacles: [] };
  });
  const app = await openBox();
  expect(screen.getByText('Looking for who can answer…')).toBeOnTheScreen();
  expect(askButton()).toBeDisabled();
  act(() => slow.open());
  await screen.findByText('Claude Code on desk, 62% left');
  fireEvent.press(askButton());
  await waitFor(() => expect(app.getPathname()).toMatch(/^\/agents\/0197a000/));
  expect(asked()).toEqual([
    {
      prompt: 'Is the desktop on?',
      targets: [{ nodeId: 'desk', provider: 'claude', question: true, effort: 'low' }],
    },
  ]);
});

test('when the computer went away nothing is lost, and the next one is offered', async () => {
  hub.respond('post', '/agent-sessions', () => {
    answerWith(codex);
    return problem(503, { detail: 'this computer is no longer connected, so nobody was asked' });
  });
  await openBox();
  await screen.findByText('Claude Code on desk, 62% left');
  fireEvent.press(askButton());
  expect(await screen.findByText('Nobody was asked')).toBeOnTheScreen();
  expect(await screen.findByText('Codex on attic, 40% left')).toBeOnTheScreen();
  expect(field().props['value']).toBe('Is the desktop on?');
  answerQuestions();
  fireEvent.press(askButton());
  await waitFor(() => expect(asked()).toHaveLength(2));
  expect(asked()[1]?.targets).toEqual([
    { nodeId: 'attic', provider: 'codex', question: true, effort: 'minimal' },
  ]);
});

test('the one that the owner chose is asked, with its model, until that is taken back', async () => {
  answerQuestions();
  await openBox();
  fireEvent.press(await screen.findByRole('button', { name: /^Change who answers/ }));
  fireEvent.press(await screen.findByRole('radio', { name: /^Codex on attic/ }));
  fireEvent.press(await screen.findByRole('radio', { name: 'GPT-5.5' }));
  expect(screen.getByRole('radio', { name: 'Low' })).toBeChecked();
  await screen.findByText('Codex on attic, 40% left');
  expect(savedAnswerers()).toEqual({
    [hub.url]: { nodeId: 'attic', provider: 'codex', model: 'gpt-5.5', effort: '' },
  });
  fireEvent.press(askButton());
  await waitFor(() => expect(asked()).toHaveLength(1));
  expect(asked()[0]?.targets).toEqual([
    { nodeId: 'attic', provider: 'codex', question: true, model: 'gpt-5.5', effort: 'low' },
  ]);
  act(() => useAnswererStore.getState().choose(hub.url, undefined));
  expect(storage.getString(storageKeys.agentsAnswerer)).toBe('{}');
});

test('a chosen one that cannot answer is named, and what was set for it goes to nobody else', async () => {
  useAnswererStore.getState().choose(hub.url, {
    nodeId: 'barn',
    provider: 'codex',
    model: 'gpt-5.5',
    effort: 'high',
  });
  agents.known.nodes = [computer('desk'), computer('barn', { connected: false })];
  answerQuestions();
  await openBox();
  expect(await screen.findByText('Codex on barn cannot answer now.')).toBeOnTheScreen();
  fireEvent.press(askButton());
  await waitFor(() => expect(asked()).toHaveLength(1));
  expect(asked()[0]?.targets).toEqual([
    { nodeId: 'desk', provider: 'claude', question: true, effort: 'low' },
  ]);
});

test('nobody is said to be unable to answer while the hub gave no answer', async () => {
  await openBox();
  fireEvent.press(await screen.findByRole('button', { name: /^Change who answers/ }));
  const place = await screen.findByRole('radio', { name: /^Codex on attic/ });
  hub.fail('get', '/agent-question-choices', 500);
  fireEvent.press(place);
  const sheet = within(screen.getByTestId('who-answers-sheet'));
  expect(await sheet.findByText('Could not find out who can answer')).toBeOnTheScreen();
  expect(screen.queryByText(/Cannot answer now/)).toBeNull();
  answerWith(claude, codex);
  fireEvent.press(sheet.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByRole('radio', { name: /^Codex on attic/ })).toBeChecked();
});

test('when nobody can answer it says why', async () => {
  hub.answer('get', '/agent-question-choices', {
    items: [],
    obstacles: [
      { nodeId: 'desk', provider: 'claude', message: 'nobody is logged in' },
      { nodeId: 'attic', message: 'its agents are paused' },
    ],
  });
  await openBox();
  expect(
    await screen.findByText(
      'Claude Code on desk: Nobody is logged in.\nattic: Its agents are paused.',
    ),
  ).toBeOnTheScreen();
  expect(askButton()).toBeDisabled();
});

test('a hub without questions says that it needs an update', async () => {
  hub.fail('get', '/agent-question-choices', 404);
  await openBox();
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
  expect(askButton()).toBeDisabled();
});

test('questions are one folded card, and only they are in it', async () => {
  agents.session({ title: 'an agent of an older hub' });
  agents.session({ title: 'Which disk is full?', directory: '', question: true, state: 'idle' });
  agents.session({ title: 'Is the desktop on?', directory: '', question: true, state: 'waiting' });
  await agents.open('/agents');
  const card = await screen.findByRole('button', { name: /^Questions, 2, 1 waits/ });
  expect(screen.queryByText('Is the desktop on?')).toBeNull();
  fireEvent.press(card);
  const list = within(screen.getByTestId('agents-list'));
  expect(list.getByText('Is the desktop on?')).toBeOnTheScreen();
  expect(list.getByText('Which disk is full?')).toBeOnTheScreen();
  expect(screen.queryByText('an agent of an older hub')).toBeNull();
});

test('a hub that does not know questions shows no card', async () => {
  hub.answer('get', '/agent-sessions', { items: [agents.session({ title: 'an agent' })] });
  await agents.open('/agents');
  expect(await screen.findByText('No agents yet')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Questions/ })).toBeNull();
});

test('a question shows no folder and no list of changes', async () => {
  const session = agents.session({ directory: '', question: true, state: 'idle' });
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(
    await screen.findByRole('button', { name: /^Show the details.*desk · Question$/ }),
  );
  expect(await screen.findByText('An empty one, made for this question')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Show what changed' })).toBeNull();
  expect(hub.countOf('get', '/agent-sessions/{sessionId}/changes')).toBe(0);
});
