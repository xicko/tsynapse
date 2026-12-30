import type { AgentSession, Terminal } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { answerTerminals, createTerminal, desk } from '@/features/terminals/testing/open-terminals';
import { useLayoutStore } from '@/navigation/layout-store';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { installFakeAgents, noChanges } from '../testing/fake-agents';

import { terminalIn } from './use-session-terminal';

jest.mock('@/features/terminals/emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>(
    '@/features/terminals/testing/fake-emulator',
  ).FakeEmulatorView,
}));

const agents = installFakeAgents();
const { hub } = agents;
const folder = '/work/shop';
const button = (name: string | RegExp) => ({ name });
const press = async (name: string | RegExp) =>
  fireEvent.press(await screen.findByRole('button', button(name)));
const field = () => screen.queryAllByLabelText('Message to the agent');
const changesHead = () => screen.queryByRole('heading', button('Changes'));

let session: AgentSession;

async function openAt(width: number, address: (sessionId: string) => string) {
  resizeWindow(width);
  const app = await agents.open(address(session.id));
  await waitFor(() => expect(field().length).toBeGreaterThan(0));
  return app;
}

const chat = (sessionId: string) => `/agents?show=${sessionId}`;
const inFolder = (id: string, fields: Partial<Terminal> = {}) =>
  createTerminal(id, { directory: folder, ...fields });

beforeEach(() => {
  session = agents.session({ state: 'idle', nodeId: desk.id, directory: folder });
  hub.answer('get', '/agent-sessions/{sessionId}/changes', {
    ...noChanges,
    files: [{ path: 'src/cart.ts', kind: 'change', added: 2, removed: 1, version: 'a' }],
  });
  hub.answer('get', '/agent-sessions/{sessionId}/changes/file', {
    path: 'src/cart.ts',
    kind: 'change',
    added: 2,
    removed: 1,
    diff: '@@ -4,2 +4,3 @@\n const a = 1;\n-old();\n+fresh();\n+more();',
  });
  answerTerminals(hub, []);
});

afterEach(restoreWindow);

describe('the changes beside the chat', () => {
  test('stand there with the chat, whose message takes the comments', async () => {
    const app = await openAt(1440, chat);
    await press('Show what changed');
    await press(/^src\/cart\.ts/);
    expect(app.getPathnameWithParams()).toContain(`changes=${session.id}`);
    expect(field()).toHaveLength(1);
    expect(screen.queryByRole('button', button('Open the session'))).toBeNull();
    await press(/^Comment on line 5: \+ fresh/);
    fireEvent.changeText(await screen.findByLabelText('Comment on this line'), 'Use the other.');
    await press('Add the comment');
    expect(await screen.findByText('1 comment is sent with this message')).toBeOnTheScreen();
    expect(field()).toHaveLength(1);
    await press('Close the changes');
    await waitFor(() => expect(app.getPathnameWithParams()).toBe(chat(session.id)));
    await waitFor(() => expect(changesHead()).not.toBeOnTheScreen());
  });

  test('open from an older address, and the same button closes them', async () => {
    const app = await openAt(1440, (sessionId) => `/agents?changes=${sessionId}`);
    await waitFor(() => expect(changesHead()).toBeOnTheScreen());
    await press('Show what changed');
    await waitFor(() => expect(app.getPathnameWithParams()).toBe(chat(session.id)));
  });

  test('cover the chat without room for both, and have a message field then', async () => {
    act(() => useLayoutStore.setState({ collapsed: false }));
    await openAt(1100, (sessionId) => `/agents?changes=${sessionId}`);
    expect(await screen.findByRole('button', button('Back to the agent'))).toBeOnTheScreen();
    expect(screen.queryByRole('button', button('Close the changes'))).toBeNull();
    expect(field().length).toBeGreaterThan(0);
  });
});

describe('a terminal beside the chat', () => {
  test('is the one that runs in the folder already', async () => {
    answerTerminals(hub, [inFolder('old'), inFolder('mine'), inFolder('over', { ended: true })]);
    const app = await openAt(1440, chat);
    await press('Terminal in this folder');
    await waitFor(() => expect(app.getPathnameWithParams()).toContain('terminal=mine'));
    expect(hub.countOf('post', '/terminals')).toBe(0);
    await press('Show what changed');
    await waitFor(() => expect(app.getPathnameWithParams()).not.toContain('terminal='));
    expect(app.getPathnameWithParams()).toContain('changes=');
  });

  test('opens anew in the folder when there is none, and can go to its own page', async () => {
    hub.answer('post', '/terminals', inFolder('new'));
    const app = await openAt(1440, chat);
    await press('Terminal in this folder');
    await waitFor(() => expect(app.getPathnameWithParams()).toContain('terminal=new'));
    const asked = hub.requests.find(
      ({ method, path }) => method === 'POST' && path === '/terminals',
    );
    expect(asked?.body).toMatchObject({ nodeId: desk.id, directory: folder });
    await press('Open the terminal on its own page');
    await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=new'));
  });

  test('that is gone offers a new one', async () => {
    await openAt(1440, (sessionId) => `${chat(sessionId)}&terminal=lost`);
    expect(await screen.findByText('This terminal no longer exists')).toBeOnTheScreen();
    expect(screen.getByRole('button', button('Open a new one'))).toBeOnTheScreen();
  });
});

test('only a plain shell in the same folder of the same computer belongs to a session', () => {
  const others = [
    inFolder('phone', { deviceId: 'phone' }),
    inFolder('tmux', { tmux: { sessionId: '$1', name: 'work', others: 0, fits: true } }),
    inFolder('elsewhere', { nodeId: 'laptop' }),
    createTerminal('home'),
    inFolder('over', { ended: true }),
  ];
  expect(terminalIn(session, others)).toBeUndefined();
  expect(terminalIn(session, [inFolder('one'), ...others])?.id).toBe('one');
});
