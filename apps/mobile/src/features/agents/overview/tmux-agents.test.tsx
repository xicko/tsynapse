import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { router } from 'expo-router';

import { screenFor } from '@/features/services/opened-message';
import { desk, createTerminal } from '@/features/terminals/testing/open-terminals';
import { tmuxSession, tmuxWindow } from '@/features/terminals/testing/tmux-session';
import { storage, storageKeys } from '@/storage/storage';
import { json, problem } from '@/testing/fake-hub';

import { computer, installFakeAgents } from '../testing/fake-agents';

jest.mock('@/features/terminals/emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>(
    '@/features/terminals/testing/fake-emulator',
  ).FakeEmulatorView,
}));

const agents = installFakeAgents();
const { hub } = agents;

const claude = { name: 'claude', title: '✳ Fix the build', directory: '/work/app' };
const session = tmuxSession({
  windows: [
    tmuxWindow('7', { active: true, running: 'zsh' }),
    tmuxWindow('8', { running: 'claude', agents: [claude] }),
  ],
});
const terminal = createTerminal('attached', {
  tmux: { sessionId: session.id, name: 'work', others: 0, fits: true },
});
const card = /^Open in a terminal, Fix the build, desk · app · Claude Code, tmux work/;

beforeEach(() => {
  hub.answer('get', '/tmux-sessions', { items: [session], complete: true });
  hub.answer('get', '/terminals', { items: [] });
  hub.answer('get', '/devices', { items: [] });
});

const sent = (method: string) =>
  hub.requests.filter((request) => request.method === method).map(({ body }) => body);

test('agents that were started in tmux are folded at the very bottom, and stay as they were left', async () => {
  agents.session({ title: 'title running', state: 'working' });
  agents.session({ title: 'title old', state: 'idle' });
  agents.known.nodes.push(computer(desk.id));
  await agents.open('/agents');
  const head = await screen.findByRole('button', { name: 'In tmux, 1' });
  expect(screen.queryByRole('button', { name: card })).toBeNull();
  fireEvent.press(head);
  expect(await screen.findByRole('button', { name: card })).toBeOnTheScreen();
  expect(storage.getBoolean(storageKeys.agentsInTmuxOpen)).toBe(true);
  const shown = within(screen.getByTestId('agents-list'))
    .getAllByText(/^(Working now|In tmux|Earlier|title .*|Fix the build|tmux work)$/)
    .map(({ props }) => String(props['children']));
  expect(shown).toEqual([
    'Working now',
    'title running',
    'Earlier',
    'title old',
    'In tmux',
    'tmux work',
    'Fix the build',
  ]);
});

test('a press opens a terminal at exactly its window', async () => {
  agents.known.nodes.push(computer(desk.id));
  hub.answer('post', '/terminals', terminal);
  const app = await agents.open('/agents');
  fireEvent.press(await screen.findByRole('button', { name: card }));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=attached'));
  expect(sent('POST')).toMatchObject([
    { nodeId: desk.id, tmux: { sessionId: session.id, windowId: '8' } },
  ]);
});

test('a terminal that already shows the session turns to the window', async () => {
  hub.answer('get', '/tmux-sessions', {
    items: [{ ...session, terminalIds: ['attached'] }],
    complete: true,
  });
  hub.answer('get', '/terminals', { items: [terminal] });
  hub.respond('patch', '/terminals/{terminalId}', () => json(200, terminal));
  agents.known.nodes.push(computer(desk.id));
  const app = await agents.open('/agents');
  fireEvent.press(await screen.findByRole('button', { name: card }));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=attached'));
  expect(sent('PATCH')).toEqual([{ tmux: { windowId: '8' } }]);
  expect(sent('POST')).toEqual([]);
});

test('a terminal that shows the session in another way does not hinder a new one', async () => {
  hub.answer('get', '/tmux-sessions', {
    items: [{ ...session, terminalIds: ['typed'] }],
    complete: true,
  });
  hub.respond('patch', '/terminals/{terminalId}', () => problem(409));
  hub.answer('post', '/terminals', terminal);
  agents.known.nodes.push(computer(desk.id));
  const app = await agents.open('/agents');
  fireEvent.press(await screen.findByRole('button', { name: card }));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=attached'));
});

test('an agent on a computer that does not answer stays and says so', async () => {
  agents.known.nodes.push(computer(desk.id));
  await agents.open('/agents');
  expect(await screen.findByRole('button', { name: card })).toBeOnTheScreen();
  hub.answer('get', '/tmux-sessions', { items: [], complete: false, silentNodeIds: [desk.id] });
  await act(() => jest.advanceTimersByTimeAsync(15_000));
  expect(await screen.findByText('not answering')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: card })).toBeOnTheScreen();
});

test('a search finds an agent in tmux by its names, next to the sessions', async () => {
  const found = agents.session({ title: 'title found' });
  hub.answer('get', '/agent-search', { items: [{ session: found }] });
  agents.known.nodes.push(computer(desk.id));
  await agents.open('/agents?q=WORK%20build');
  expect(await screen.findByText('title found')).toBeOnTheScreen();
  expect(await screen.findByRole('button', { name: card })).toBeOnTheScreen();
  fireEvent.changeText(screen.getByRole('searchbox', { name: 'Search agents' }), 'build cart');
  await waitFor(() => expect(screen.queryByRole('button', { name: card })).not.toBeOnTheScreen());
  expect(await screen.findByText('title found')).toBeOnTheScreen();
});

test('a search with only an agent in tmux is not without a result', async () => {
  hub.answer('get', '/agent-search', { items: [] });
  agents.known.nodes.push(computer(desk.id));
  await agents.open('/agents?q=desk');
  expect(await screen.findByRole('button', { name: card })).toBeOnTheScreen();
  expect(screen.queryByText('No agent found')).toBeNull();
});

test('a found agent of a computer that does not answer says so', async () => {
  hub.answer('get', '/agent-search', { items: [] });
  agents.known.nodes.push(computer(desk.id));
  await agents.open('/agents?q=build');
  expect(await screen.findByRole('button', { name: card })).toBeOnTheScreen();
  hub.answer('get', '/tmux-sessions', { items: [], complete: false, silentNodeIds: [desk.id] });
  await act(() => jest.advanceTimersByTimeAsync(15_000));
  expect(await screen.findByText('not answering')).toBeOnTheScreen();
});

test('an agent in tmux cannot be pinned or archived', async () => {
  agents.session({ title: 'title old', state: 'idle', kept: false });
  agents.known.nodes.push(computer(desk.id));
  await agents.open('/agents');
  fireEvent.press(await screen.findByRole('button', { name: 'In tmux, 1' }));
  const inTmux = await screen.findByRole('button', { name: card });
  const session = screen.getByRole('button', { name: /^title old/ });
  const pin: unknown = expect.objectContaining({ label: 'Pin' });
  expect(session.props['accessibilityActions']).toContainEqual(pin);
  expect(inTmux.props['accessibilityActions']).toBeUndefined();
});

test('without tmux the page is as it was', async () => {
  hub.fail('get', '/tmux-sessions', 404);
  await agents.open('/agents');
  expect(await screen.findByText('No agents yet')).toBeOnTheScreen();
  expect(screen.queryByText('In tmux')).toBeNull();
});

test('a message leads into the window of its agent', async () => {
  agents.known.nodes.push(computer(desk.id));
  hub.answer('post', '/terminals', terminal);
  const place = { deviceId: desk.id, tmux: `${session.id}/8` };
  const app = await agents.open('/agents');
  act(() => router.push(screenFor({ category: 'agents', ...place }) ?? '/'));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=attached'));
  expect(sent('POST')).toMatchObject([
    { nodeId: desk.id, tmux: { sessionId: session.id, windowId: '8' } },
  ]);
  expect(screenFor({ category: 'agents', deviceId: desk.id, tmux: '../../etc' })).toBe('/agents');
});

test('a window that is gone opens nothing', async () => {
  hub.answer('get', '/tmux-sessions', { items: [], complete: true });
  await agents.open(`/agents/in-tmux?nodeId=${desk.id}&sessionId=${session.id}&windowId=8`);
  expect(await screen.findByText('This tmux session no longer exists')).toBeOnTheScreen();
  expect(sent('POST')).toEqual([]);
});

describe('agents in tmux that say nothing yet', () => {
  let on = false;
  const offer = () => screen.queryByRole('button', { name: 'Tell me when they wait' });

  beforeEach(() => {
    on = false;
    agents.known.nodes.push(computer(desk.id));
    hub.respond('get', '/agent-watches/{nodeId}', () => json(200, { available: true, on }));
    hub.respond('put', '/agent-watches/{nodeId}', () => {
      on = true;
      return json(200, { available: true, on });
    });
  });

  test('tell after one yes', async () => {
    await agents.open('/agents');
    fireEvent.press(await screen.findByRole('button', { name: 'Tell me when they wait' }));
    expect(await screen.findByText(/adds hooks to their settings on desk/)).toBeOnTheScreen();
    expect(sent('PUT')).toEqual([]);
    fireEvent.press(screen.getByRole('button', { name: 'Tell me' }));
    await waitFor(() => expect(offer()).not.toBeOnTheScreen());
    expect(sent('PUT')).toEqual([{ on: true }]);
  });

  test('are not offered where they tell already, or cannot', async () => {
    on = true;
    await agents.open('/agents');
    expect(await screen.findByRole('button', { name: card })).toBeOnTheScreen();
    await waitFor(() =>
      expect(hub.requests.some(({ path }) => path.startsWith('/agent-watches/'))).toBe(true),
    );
    expect(offer()).not.toBeOnTheScreen();
  });
});
