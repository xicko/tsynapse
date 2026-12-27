import type { AgentTodo, AnswerTodoInputBody, ChangeTodoInputBody } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { showToast } from '@tsynapse/ui';

import { idOf, installFakeAgents } from '../testing/fake-agents';

import { doubleTap } from './just-moved';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  showToast: jest.fn(),
}));

const toast = jest.mocked(showToast);
const agents = installFakeAgents();
const { hub } = agents;
const known: { todos: readonly AgentTodo[] } = { todos: [] };
let longAfter = 0;

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await button(name));

function shop() {
  const manager = agents.session({ title: 'Release 4', state: 'idle' });
  const worker = agents.session({ title: 'Login page', state: 'idle', role: 'worker' });
  return { manager, worker, project: agents.project(manager, [worker], { todos: 2 }) };
}

function left({ project, worker }: ReturnType<typeof shop>, fields: Partial<AgentTodo>): AgentTodo {
  const todo: AgentTodo = {
    id: idOf(900 + known.todos.length),
    sessionId: worker.id,
    sessionTitle: worker.title,
    role: 'worker',
    projectId: project.id,
    projectName: project.name,
    sequence: 7,
    kind: 'try',
    text: 'Open the login page on the phone.',
    choices: [],
    revision: 3,
    status: 'open',
    createdAt: new Date().toISOString(),
    ...fields,
  };
  known.todos = [...known.todos, todo];
  return todo;
}

const sent = () =>
  hub.requests
    .filter(({ method, path }) => method !== 'GET' && path.startsWith('/agent-todos'))
    .map(({ method, path, body }) => [method, path.split('/')[3], body]);

function settle(path: string, fields: Partial<AgentTodo>): AgentTodo {
  const id = path.split('/')[2];
  const { laterUntil: _, ...before } = known.todos.find((todo) => todo.id === id) as AgentTodo;
  const settled = { ...before, ...fields };
  known.todos = known.todos.map((todo) => (todo.id === id ? settled : todo));
  return settled;
}

const undo = async () => {
  const { action } = toast.mock.lastCall?.[0] ?? {};
  await act(() => Promise.resolve(action?.onPress()));
};

beforeEach(() => {
  known.todos = [];
  hub.answer('get', '/agent-todos', ({ query }) => ({
    items: known.todos.filter(
      ({ status, laterUntil }) =>
        status === 'open' && (query.state === 'later') === (laterUntil !== undefined),
    ),
  }));
  hub.answer('post', '/agent-todos/{todoId}/answer', ({ path, body }) => {
    const { text = '' } = body as AnswerTodoInputBody;
    return settle(path, { status: 'answered', answer: text, told: true });
  });
  hub.answer('patch', '/agent-todos/{todoId}', ({ path, body }) => {
    const { done, laterUntil } = body as ChangeTodoInputBody;
    return settle(path, {
      status: done ? 'done' : 'open',
      ...(laterUntil ? { laterUntil } : {}),
    });
  });
  longAfter += 3_600_000;
  jest.setSystemTime(Date.now() + longAfter);
});

test('a question is answered in the list with one press', async () => {
  const known = shop();
  left(known, { kind: 'question', text: 'Which colour?', choices: ['Red', 'Blue'] });
  left(known, {});
  await agents.open('/agents');
  fireEvent.press(await screen.findByRole('tab', { name: 'Left for you, 2' }));
  expect(await button(/^Which colour\? Question · Login page · /)).toBeOnTheScreen();
  await press('Answer: Blue');
  await waitFor(() => expect(sent()).toEqual([['POST', 'answer', { choice: 1, revision: 3 }]]));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: /^Which colour/ })).not.toBeOnTheScreen(),
  );
  expect(toast).toHaveBeenCalledWith({ title: 'Sent', message: 'It goes to Login page.' });
  await press(/^Done: /);
  expect(sent()).toHaveLength(1);
  await agents.wait(doubleTap);
  await press(/^Done: /);
  await waitFor(() => expect(sent()[1]).toEqual(['PATCH', undefined, { done: true, revision: 3 }]));
  expect(await screen.findByText('Nothing is left for you')).toBeOnTheScreen();
  await undo();
  expect(await button(/^Open the login page/)).toBeOnTheScreen();
});

test('the place in the conversation is one press away, and own words go to the agent', async () => {
  const known = shop();
  left(known, { goesOn: true });
  const app = await agents.open('/agents?tab=left');
  await press(/^Write in your own words: /);
  const field = await screen.findByLabelText('Your answer to: Open the login page on the phone.');
  fireEvent.changeText(field, ' It stays empty ');
  await press('Send');
  await waitFor(() =>
    expect(sent()).toEqual([['POST', 'answer', { text: 'It stays empty', revision: 3 }]]),
  );
  left(known, { kind: 'do', text: 'Put the key into the settings.', goesOn: true });
  hub.publish({ type: 'agent.todos.updated', data: { sessionId: known.worker.id } });
  await button(/^Put the key/);
  await agents.wait(doubleTap);
  await press(/^Done: /);
  await waitFor(() => expect(sent()[1]).toEqual(['POST', 'answer', { revision: 3 }]));
  left(known, {});
  hub.publish({ type: 'agent.todos.updated', data: { sessionId: known.worker.id } });
  await press(/^Open the login page/);
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${known.worker.id}`));
  expect(app.getSearchParams()).toMatchObject({ at: '7' });
});

test('an entry that is put away can be brought back', async () => {
  left(shop(), {});
  await agents.open('/agents?tab=left');
  await press(/^Ask me later: /);
  await press('In a week');
  await waitFor(() => expect(sent()[0]?.[2]).toMatchObject({ revision: 3 }));
  expect(await screen.findByText('Nothing is left for you')).toBeOnTheScreen();
  await press(/^Bring back now: Open the login page/);
  expect(await button(/^Done: /)).toBeOnTheScreen();
});

test('an entry is put away until a day and a time of ones own', async () => {
  left(shop(), {});
  await agents.open('/agents?tab=left');
  await press(/^Ask me later: /);
  await press('Another day and time…');
  const field = await screen.findByLabelText('Write put away until');
  fireEvent.changeText(field, '5 Jan 2044, 7:45');
  fireEvent(field, 'submitEditing');
  const laterUntil = new Date(2044, 0, 5, 7, 45).toISOString();
  await waitFor(() => expect(sent()[0]?.[2]).toEqual({ laterUntil, revision: 3 }));
});

test('a refused answer stays in the list and says why', async () => {
  left(shop(), { kind: 'question', text: 'Which colour?', choices: ['Red', 'Blue'] });
  hub.fail('post', '/agent-todos/{todoId}/answer', 409, {
    detail: 'the agent changed the words of this in the meantime, read it again',
  });
  await agents.open('/agents?tab=left');
  await press('Answer: Red');
  await waitFor(() =>
    expect(toast).toHaveBeenCalledWith(
      expect.objectContaining({ title: 'Not sent', tone: 'error' }),
    ),
  );
  expect(await button(/^Which colour/)).toBeOnTheScreen();
});

test('a project shows its own entries and a quiet number', async () => {
  const known = shop();
  left(known, {});
  left(known, { projectId: idOf(700), projectName: 'garden', text: 'Water the beds.' });
  await agents.open('/agents');
  const about = await button(/^About the project, .*, 2 things left for you$/);
  expect(within(about).getByText('2')).toBeOnTheScreen();
  fireEvent.press(about);
  expect(await button(/^Open the login page/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Water the beds/ })).toBeNull();
});

test('a long list is drawn in parts', async () => {
  const known = shop();
  for (let count = 0; count < 45; count += 1) left(known, { text: `Look at page ${count}.` });
  await agents.open('/agents?tab=left');
  const more = await screen.findByText('Show 6 more');
  expect(screen.getAllByText(/^Look at page/)).toHaveLength(39);
  fireEvent.press(more);
  expect(screen.getAllByText(/^Look at page/)).toHaveLength(45);
});

test('an older hub has no list, and the app shows no line', async () => {
  shop();
  hub.fail('get', '/agent-todos', 404);
  await agents.open('/agents');
  await button(/^About the project/);
  expect(screen.queryByRole('button', { name: /^\d+ things? left for you$/ })).toBeNull();
  await agents.open('/agents?tab=left');
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
});
