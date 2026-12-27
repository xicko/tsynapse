import type { Terminal } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub, json, problem } from '@/testing/fake-hub';

import { useTerminalStore } from '../terminal-store';
import {
  answerTerminals,
  createTerminal,
  desk,
  openTerminalTab,
  streamOf,
} from '../testing/open-terminals';
import { tmuxSession, tmuxWindow } from '../testing/tmux-session';
import { usesTouch } from '../uses-touch';

jest.mock('../emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>('../testing/fake-emulator')
    .FakeEmulatorView,
}));
jest.mock('../uses-touch');

const hub = installFakeHub();
const session = tmuxSession();
const wouldResize = 'urn:tsynapse:terminals:would-resize';

type View = NonNullable<Terminal['tmux']>;
const attached = (tmux: Partial<View> = {}, id = 'attached') =>
  createTerminal(id, {
    tmux: { sessionId: session.id, name: 'work', others: 0, fits: true, ...tmux },
  });

const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));
const pressLater = async (name: string | RegExp) =>
  fireEvent.press(await screen.findByRole('button', { name }));
const sent = (method: string) =>
  hub.requests.filter((request) => request.method === method).map(({ body }) => body);
const row = /^Open the tmux session work on desk/;

beforeEach(() => {
  jest.mocked(usesTouch).mockReturnValue(true);
  useTerminalStore.setState(useTerminalStore.getInitialState(), true);
  answerTerminals(hub);
  hub.answer('get', '/tmux-sessions', { items: [session], complete: true });
});

describe('the list', () => {
  test('names a session, what runs in it, its windows and who has it open', async () => {
    const busy = tmuxSession({
      attached: 1,
      activeAt: new Date(Date.now() - 5 * 60_000).toISOString(),
      windows: [
        tmuxWindow('1', { active: true, running: 'vim' }),
        tmuxWindow('2', {
          running: 'claude',
          agents: [{ name: 'claude', title: '✳ Fix the build', directory: '/work/app' }],
        }),
        tmuxWindow('3', { running: 'zsh' }),
      ],
    });
    hub.answer('get', '/tmux-sessions', { items: [busy], complete: true });
    await openTerminalTab(hub);
    expect(await screen.findByText('In tmux on desk')).toBeOnTheScreen();
    expect(
      screen.getByText('vim and Claude Code · 3 windows · 5 min ago · open on another screen'),
    ).toBeOnTheScreen();
    expect(screen.queryByText('In tmux on laptop')).toBeNull();
  });

  test('says nothing without sessions, and nothing when the hub is older', async () => {
    hub.fail('get', '/tmux-sessions', 404);
    await openTerminalTab(hub);
    await screen.findByRole('button', { name: 'Open a terminal on desk' });
    await act(() => jest.advanceTimersByTimeAsync(60_000));
    expect(screen.queryByText(/tmux/)).toBeNull();
    expect(screen.queryByText(/Could not/)).toBeNull();
    expect(hub.countOf('get', '/tmux-sessions')).toBe(1);
  });

  test('keeps the sessions of a computer that does not answer until it answers again', async () => {
    await openTerminalTab(hub);
    expect(await screen.findByText('In tmux on desk')).toBeOnTheScreen();
    hub.answer('get', '/tmux-sessions', { items: [], complete: false, silentNodeIds: [desk.id] });
    await act(() => jest.advanceTimersByTimeAsync(30_000));
    expect(screen.getByText('In tmux on desk · not answering')).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: row })).toBeOnTheScreen();
    hub.answer('get', '/tmux-sessions', { items: [], complete: true });
    await act(() => jest.advanceTimersByTimeAsync(15_000));
    await waitFor(() => expect(screen.queryByRole('button', { name: row })).not.toBeOnTheScreen());
  });

  test('an older hub that does not name the silent computer is believed', async () => {
    await openTerminalTab(hub);
    expect(await screen.findByRole('button', { name: row })).toBeOnTheScreen();
    hub.answer('get', '/tmux-sessions', { items: [], complete: false });
    await act(() => jest.advanceTimersByTimeAsync(15_000));
    await waitFor(() => expect(screen.queryByRole('button', { name: row })).not.toBeOnTheScreen());
  });

  test('a session that a terminal shows is listed once, as that terminal', async () => {
    answerTerminals(hub, [attached()]);
    await openTerminalTab(hub);
    await waitFor(() =>
      expect(screen.getByRole('button', { name: /^desk, tmux work · since/ })).toBeVisible(),
    );
    expect(screen.queryByRole('button', { name: row })).toBeNull();
  });
});

describe('opening', () => {
  test('a press attaches a terminal to it', async () => {
    useTerminalStore.setState({ lastSize: { columns: 47, rows: 30 } });
    hub.answer('post', '/terminals', attached());
    const app = await openTerminalTab(hub);
    await pressLater(row);
    await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=attached'));
    expect(sent('POST')).toEqual([
      { nodeId: 'desk', tmux: { sessionId: session.id }, columns: 47, rows: 30 },
    ]);
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Terminal: desk · work' })).toBeVisible(),
    );
  });

  test('a terminal in which it was opened by hand is shown again', async () => {
    const typed = createTerminal('typed', { running: 'tmux' });
    answerTerminals(hub, [typed]);
    hub.answer('get', '/tmux-sessions', {
      items: [tmuxSession({ terminalIds: ['typed'] })],
      complete: true,
    });
    const app = await openTerminalTab(hub);
    await pressLater(row);
    await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=typed'));
    expect(sent('POST')).toEqual([]);
  });

  test('an old tmux asks before the window of another screen shrinks', async () => {
    hub.respond('post', '/terminals', ({ body }) =>
      (body as { tmux: { fits?: boolean } }).tmux.fits
        ? json(200, attached({ others: 1 }))
        : problem(409, { type: wouldResize, detail: 'it would shrink' }),
    );
    const app = await openTerminalTab(hub);
    await pressLater(row);
    expect(await screen.findByText('Open it at the size of this screen?')).toBeOnTheScreen();
    press('Open it');
    await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=attached'));
    expect(sent('POST').map((body) => (body as { tmux: unknown }).tmux)).toEqual([
      { sessionId: session.id },
      { sessionId: session.id, fits: true },
    ]);
  });

  test('a session that is gone by now is explained', async () => {
    hub.fail('post', '/terminals', 404, { detail: 'the tmux session is gone' });
    await openTerminalTab(hub);
    await pressLater(row);
    expect(await screen.findByText('Could not open “work” on desk')).toBeOnTheScreen();
    expect(screen.getByText('the tmux session is gone')).toBeOnTheScreen();
  });
});

describe('ending', () => {
  test('asks first and names what runs in it', async () => {
    hub.answer('get', '/tmux-sessions', {
      items: [tmuxSession({ windows: [tmuxWindow('7', { active: true, running: 'vim' })] })],
      complete: true,
    });
    hub.answer('delete', '/tmux-sessions/{nodeId}/{sessionId}', undefined);
    await openTerminalTab(hub);
    await pressLater('End the tmux session work on desk');
    expect(await screen.findByText('End the tmux session “work”?')).toBeOnTheScreen();
    expect(screen.getByText('vim runs in it on desk and is ended.')).toBeOnTheScreen();
    expect(hub.countOf('delete', '/tmux-sessions/{nodeId}/{sessionId}')).toBe(0);
    hub.answer('get', '/tmux-sessions', { items: [], complete: true });
    press('End the session');
    await waitFor(() =>
      expect(hub.requests.some(({ path }) => path === `/tmux-sessions/desk/${session.id}`)).toBe(
        true,
      ),
    );
    await waitFor(() => expect(screen.queryByRole('button', { name: row })).not.toBeOnTheScreen());
  });

  test('leaving a terminal only detaches, and asks nothing', async () => {
    answerTerminals(hub, [attached()]);
    hub.answer('delete', '/terminals/{terminalId}', undefined);
    await openTerminalTab(hub);
    await pressLater('Leave the tmux session work on desk');
    await waitFor(() => expect(hub.countOf('delete', '/terminals/{terminalId}')).toBe(1));
    expect(hub.countOf('delete', '/tmux-sessions/{nodeId}/{sessionId}')).toBe(0);
    expect(hub.guards.take()).toEqual([
      'DELETE /terminals/{terminalId} was sent without its question',
    ]);
  });

  test('the options of its terminal leave it or end it', async () => {
    answerTerminals(hub, [attached()]);
    hub.answer('delete', '/tmux-sessions/{nodeId}/{sessionId}', undefined);
    await openTerminalTab(hub, 'attached');
    press('Terminal options');
    expect(
      await screen.findByRole('button', { name: 'Leave, the session continues' }),
    ).toBeOnTheScreen();
    press('End the session');
    expect(
      await screen.findByText('Everything that still runs in it on desk is ended.'),
    ).toBeOnTheScreen();
  });
});

describe('the size', () => {
  test('is not mentioned while nobody else has it open', async () => {
    answerTerminals(hub, [attached()]);
    await openTerminalTab(hub, 'attached');
    expect(screen.queryByRole('button', { name: 'Fit to this screen' })).toBeNull();
  });

  test('of another screen is kept until this one asks for its own, and is given back', async () => {
    answerTerminals(hub, [attached({ others: 1, fits: false })]);
    hub.respond('patch', '/terminals/{terminalId}', ({ body }) => {
      const { fits } = (body as { tmux: { fits: boolean } }).tmux;
      return json(200, attached({ others: 1, fits }));
    });
    await openTerminalTab(hub, 'attached');
    expect(await screen.findByText('It keeps the size of another screen.')).toBeOnTheScreen();
    press('Fit to this screen');
    await pressLater('Use the size from before');
    expect(await screen.findByRole('button', { name: 'Fit to this screen' })).toBeOnTheScreen();
    expect(sent('PATCH')).toEqual([{ tmux: { fits: true } }, { tmux: { fits: false } }]);
  });
});

test('a terminal that left tmux says that the session goes on and opens it again', async () => {
  answerTerminals(hub, [attached()]);
  hub.answer('post', '/terminals', attached({}, 'next'));
  const app = await openTerminalTab(hub, 'attached');
  act(() => streamOf('attached').receive('{"exitCode":0}'));
  expect(await screen.findByText('Left tmux')).toBeOnTheScreen();
  press('Open it again');
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/terminal?id=next'));
  expect(sent('POST')).toMatchObject([{ nodeId: desk.id, tmux: { sessionId: session.id } }]);
});
