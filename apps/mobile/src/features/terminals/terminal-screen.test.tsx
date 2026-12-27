import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';
import { Dimensions } from 'react-native';

import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub, json, problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { openTab } from '@/testing/open-tab';

import { savedFolders, useFolderStore } from './folder-store';
import { useTerminalStore } from './terminal-store';
import { emulate, emulators, lastEmulator } from './testing/fake-emulator';
import {
  answerTerminals,
  connectTo,
  createTerminal,
  desk,
  laptop,
  openTerminalTab,
  streamOf,
  streamsOf,
} from './testing/open-terminals';
import { usesTouch } from './uses-touch';

jest.mock('./emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>('./testing/fake-emulator')
    .FakeEmulatorView,
}));
jest.mock('./uses-touch');

const hub = installFakeHub();
const one = createTerminal('one');
const two = createTerminal('two', { nodeId: laptop.id, directory: '/srv/site' });

const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));
const pressLater = async (name: string | RegExp) =>
  fireEvent.press(await screen.findByRole('button', { name }));
const pressTab = (name: string) => fireEvent.press(screen.getByRole('tab', { name }));
const header = (name: string) => screen.findByRole('button', { name: `Terminal: ${name}` });

beforeEach(() => {
  jest.mocked(usesTouch).mockReturnValue(true);
  useTerminalStore.setState(useTerminalStore.getInitialState(), true);
  useFolderStore.setState({ byPlace: {} });
  answerTerminals(hub);
});

describe('without a terminal', () => {
  test('the computers are listed, and the ones that cannot say why', async () => {
    hub.answer('get', '/nodes', {
      items: [
        { ...desk, id: 'off', displayName: 'off', connected: false },
        { ...desk, id: 'plain', displayName: 'plain', capabilities: [] },
        { ...desk, id: 'bare', displayName: 'bare', capabilities: [] },
        {
          ...desk,
          id: 'lacks',
          displayName: 'lacks',
          capabilities: [],
          unavailableCapabilities: [{ capability: 'terminal', reason: 'no shell was found' }],
        },
        {
          ...desk,
          id: 'n-strange',
          displayName: 'strange',
          capabilities: [],
          withheldCapabilities: [{ capability: 'terminal', reason: 'not trusted' }],
        },
        desk,
      ],
    });
    await openTerminalTab(hub);
    await waitFor(() =>
      expect(screen.getByRole('button', { name: 'Open a terminal on desk' })).toBeVisible(),
    );
    expect(screen.getByText('desk')).toHaveStyle({ flexGrow: 1 });
    expect(screen.getByText('Not connected')).toBeOnTheScreen();
    expect(screen.getAllByText('Does not offer terminals')).toHaveLength(2);
    expect(screen.getAllByText(/^Turn on "Shell" in the app/)).toHaveLength(1);
    const names = screen.getAllByText(/^(off|plain|bare|lacks|strange|desk)$/);
    expect(names.map(({ props }) => props.children as string)).toEqual([
      'desk',
      'off',
      'lacks',
      'strange',
      'plain',
      'bare',
    ]);
    expect(screen.getByText('No shell was found.')).toBeOnTheScreen();
    expect(
      screen.getByText(/hub\.sh trust terminal:n-strange on the computer of the hub/),
    ).toBeOnTheScreen();
    expect(screen.getAllByRole('button', { name: /^Open a terminal on/ })).toHaveLength(1);
  });

  test('a tailnet without computers offers to add one', async () => {
    hub.answer('get', '/nodes', { items: [] });
    await openTerminalTab(hub);
    expect(await screen.findByText('No computers yet')).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Add a computer' })).toBeOnTheScreen();
  });

  test('a failure is shown and can be tried again', async () => {
    hub.fail('get', '/terminals', 422, { detail: 'the list is broken' });
    await openTerminalTab(hub);
    expect(await screen.findByText('Could not load your terminals')).toBeOnTheScreen();
    expect(screen.getByText(/the list is broken/)).toBeOnTheScreen();
    hub.answer('get', '/terminals', { items: [one] });
    press('Retry');
    expect(await screen.findByText('Open terminals')).toBeOnTheScreen();
  });

  test('a device that may not see them reads why, without another try', async () => {
    const detail = 'a terminal belongs to a person, and this device has no owner';
    hub.fail('get', '/terminals', 403, { detail });
    await openTerminalTab(hub);
    expect(await screen.findByText('Not allowed')).toBeOnTheScreen();
    expect(
      screen.getByText('A terminal belongs to a person, and this device has no owner.'),
    ).toBeOnTheScreen();
    expect(screen.queryByRole('button', { name: 'Retry' })).toBeNull();
  });

  test('a hub that cannot be reached is not an empty list', async () => {
    hub.reachable = false;
    await openTerminalTab(hub);
    expect(await screen.findByText('The hub cannot be reached')).toBeOnTheScreen();
  });
});

describe('opening', () => {
  test('shows the new terminal and tells the hub how much fits', async () => {
    useTerminalStore.setState({ lastSize: { columns: 47, rows: 30 } });
    hub.answer('post', '/terminals', one);
    await openTerminalTab(hub);
    await pressLater('Open a terminal on desk');
    expect(await header('desk')).toBeOnTheScreen();
    expect(hub.requests.find(({ method }) => method === 'POST')?.body).toMatchObject({
      nodeId: 'desk',
      columns: 47,
      rows: 30,
    });
    expect(streamOf('one').url).toMatch(
      /^ws:\/\/hub\.test:7420\/api\/v1\/terminals\/one\/stream\?window=262144&viewer=app-[a-z\d]+&takeover=true$/,
    );
  });

  test('twice in a row opens one', async () => {
    const gate = createGate();
    hub.answer('post', '/terminals', async () => {
      await gate.pass();
      return one;
    });
    await openTerminalTab(hub);
    await pressLater('Open a terminal on desk');
    expect(await screen.findByText('Opening on desk…')).toBeOnTheScreen();
    press('Open a terminal on desk');
    act(gate.open);
    expect(await header('desk')).toBeOnTheScreen();
    expect(hub.countOf('post', '/terminals')).toBe(1);
  });

  test.each([
    [
      'page',
      () => act(() => router.navigate('/settings')),
      () => act(() => Promise.resolve().then(() => router.back())),
    ],
    ['tab', () => pressTab('Devices'), () => openTab('Terminals')],
  ])('goes on while another %s is looked at, and ends there', async (_, leave, comeBack) => {
    const gate = createGate();
    hub.answer('post', '/terminals', async () => {
      await gate.pass();
      return one;
    });
    const app = await openTerminalTab(hub);
    await pressLater('Open a terminal on desk');
    leave();
    const elsewhere = app.getPathnameWithParams();
    expect(elsewhere).toMatch(/^\/(settings|devices)$/);
    act(gate.open);
    await waitFor(() => expect(streamsOf('one')).toHaveLength(1));
    expect(app.getPathnameWithParams()).toBe(elsewhere);
    await comeBack();
    expect(await header('desk')).toBeOnTheScreen();
  });

  test.each([
    [409, 'close one of your 32 terminals first'],
    [503, 'the node is not connected'],
  ])('that the hub refuses with %s says why and stays on the list', async (status, detail) => {
    hub.fail('post', '/terminals', status, { detail });
    await openTerminalTab(hub);
    await pressLater('Open a terminal on desk');
    expect(await screen.findByText('Could not open a terminal on desk')).toBeOnTheScreen();
    expect(screen.getByText(new RegExp(detail, 'i'))).toBeOnTheScreen();
    expect(screen.getByText('Open a new one on')).toBeOnTheScreen();
    expect(emulators()).toHaveLength(0);
  });

  test('in a folder asks for it, and keeps it when the hub refuses', async () => {
    hub.fail('post', '/terminals', 422, { detail: 'there is no folder /srv/typo' });
    await openTerminalTab(hub);
    await pressLater('Open in a folder on desk');
    const field = await screen.findByLabelText('Folder');
    press('Open');
    expect(await screen.findByText('Enter a folder.')).toBeOnTheScreen();
    fireEvent.changeText(field, ' /srv/typo ');
    press('Open');
    expect(await screen.findByText(/there is no folder \/srv\/typo/i)).toBeOnTheScreen();
    hub.answer('post', '/terminals', { ...one, directory: '/srv/typo' });
    press('Open');
    expect(await header('desk')).toBeOnTheScreen();
    expect(hub.requests.findLast(({ method }) => method === 'POST')?.body).toMatchObject({
      nodeId: 'desk',
      directory: '/srv/typo',
    });
  });

  test('in a folder offers those used last and the repositories, and one press opens', async () => {
    hub.answer('get', '/nodes', { items: [{ ...desk, capabilities: ['terminal', 'agent'] }] });
    hub.answer('get', '/agent-folders', {
      complete: true,
      items: [{ path: '/code/shop' }, { path: '/code/weather' }, { path: '/code/notes' }],
    });
    useFolderStore.getState().remember(`${hub.url} desk`, '/srv/site');
    useFolderStore.getState().remember(`${hub.url} desk`, '/code/notes/');
    hub.answer('post', '/terminals', { ...one, directory: '/code/shop' });
    await openTerminalTab(hub);
    await pressLater('Open in a folder on desk');
    await screen.findByRole('button', { name: 'Open in /code/shop' });
    const offered = () =>
      screen
        .getAllByRole('button', { name: /^Open in \// })
        .map(({ props }) => props['aria-label'] as string);
    expect(offered()).toEqual(
      ['/code/notes', '/srv/site', '/code/shop', '/code/weather'].map((path) => `Open in ${path}`),
    );
    fireEvent.changeText(screen.getByLabelText('Folder'), 'sho');
    expect(offered()).toEqual(['Open in /code/shop']);
    press('Open in /code/shop');
    expect(await header('desk')).toBeOnTheScreen();
    expect(hub.requests.findLast(({ method }) => method === 'POST')?.body).toMatchObject({
      nodeId: 'desk',
      directory: '/code/shop',
    });
    expect(savedFolders()).toEqual({
      [`${hub.url} desk`]: ['/code/shop', '/code/notes', '/srv/site'],
    });
  });

  test('in a folder completes what is typed', async () => {
    hub.answer('get', '/terminal-folders', ({ query }) => ({
      complete: true,
      items: query['prefix'] === '~/pro' ? ['~/projects', '~/prototypes'] : [],
    }));
    hub.answer('post', '/terminals', { ...one, directory: '~/projects/' });
    await openTerminalTab(hub);
    await pressLater('Open in a folder on desk');
    const field = await screen.findByLabelText('Folder');
    fireEvent.changeText(field, '~/pro');
    await pressLater('Use ~/projects');
    expect(screen.getByLabelText('Folder').props['value']).toBe('~/projects/');
    press('Open');
    expect(await header('desk')).toBeOnTheScreen();
    expect(hub.requests.findLast(({ method }) => method === 'POST')?.body).toMatchObject({
      directory: '~/projects/',
    });
  });
});

describe('several terminals', () => {
  const appState = installFakeAppState();
  beforeEach(() => answerTerminals(hub, [one, two]));

  test('keep running while another one is shown', async () => {
    await openTerminalTab(hub, 'one');
    fireEvent.press(await header('desk'));
    await pressLater(/^laptop, since .* · \/srv\/site$/);
    expect(await header('laptop')).toBeOnTheScreen();
    connectTo('two');
    expect(streamsOf('one').map(({ closed }) => closed)).toEqual([false]);
    expect(emulators()).toHaveLength(2);
  });

  test('beyond the views a phone can hold stay connected and take their output', async () => {
    const ids = ['a', 'b', 'c', 'd'];
    answerTerminals(
      hub,
      ids.map((id) => createTerminal(id, { directory: `/${id}` })),
    );
    await openTerminalTab(hub, 'a');
    for (const id of ids.slice(1)) {
      fireEvent.press(await header('desk'));
      await pressLater(new RegExp(`^desk, since .* · /${id}$`));
      await waitFor(() => expect(streamsOf(id)).toHaveLength(1));
      connectTo(id);
    }
    expect(emulators()).toHaveLength(3);
    expect(streamsOf('a').map(({ closed }) => closed)).toEqual([true, false]);
    expect(streamOf('a').url).toMatch(/&takeover=false$/);
    connectTo('a');
    act(() => streamOf('a').receive(new Uint8Array(4096).buffer));
    expect(streamOf('a').sent).toContain('{"acknowledged":4096}');
  });

  test('are not taken from another device when the app comes back', async () => {
    await openTerminalTab(hub, 'one');
    fireEvent.press(await header('desk'));
    await pressLater(/^laptop, since/);
    await header('laptop');
    connectTo('two');
    pressTab('Devices');
    appState.change('background');
    appState.change('active');
    for (const id of ['one', 'two']) {
      expect(streamsOf(id)).toHaveLength(2);
      expect(streamOf(id).url).toMatch(/&takeover=false$/);
    }
    act(() => streamOf('two').end(4001));
    openTab('Terminals');
    expect(await screen.findByText('Open somewhere else')).toBeOnTheScreen();
    press('Take it back');
    expect(streamOf('two').url).toMatch(/&takeover=true$/);
  });

  test('that one ended is read again from the hub', async () => {
    await openTerminalTab(hub, 'one');
    const before = hub.countOf('get', '/terminals');
    act(() => streamOf('one').receive('{"exitCode":0}'));
    expect(await screen.findByText('The shell ended')).toBeOnTheScreen();
    await waitFor(() => expect(hub.countOf('get', '/terminals')).toBeGreaterThan(before));
  });
});

test('a list that could not be read again says so, but not above a terminal', async () => {
  answerTerminals(hub, [one]);
  const app = await openTerminalTab(hub);
  await screen.findByText('Open terminals');
  hub.fail('get', '/terminals', 500, { detail: 'the hub is busy' });
  await act(() => jest.advanceTimersByTimeAsync(60_000));
  expect(await screen.findByText(/Showing saved data/)).toBeOnTheScreen();
  await pressLater(/^desk, since/);
  expect(await header('desk')).toBeOnTheScreen();
  expect(app.getPathname()).toBe('/terminal');
  expect(screen.queryByText(/Showing saved data/)).toBeNull();
});

describe('with a real keyboard', () => {
  beforeEach(() => {
    jest.mocked(usesTouch).mockReturnValue(false);
    answerTerminals(hub, [one]);
  });

  const focusAsked = () =>
    lastEmulator().commands.filter(({ do: what }) => what === 'focus').length;

  test('a terminal has no key bar and is typed into at once', async () => {
    await openTerminalTab(hub, 'one');
    expect(screen.queryByRole('toolbar', { name: 'Terminal keys' })).toBeNull();
    expect(focusAsked()).toBe(1);
  });

  test.each(['Terminal options', 'Terminal: desk'])('typing goes on after %s', async (sheet) => {
    await openTerminalTab(hub, 'one');
    await pressLater(sheet);
    await pressLater('Close');
    await waitFor(() => expect(focusAsked()).toBe(2));
  });

  test('a terminal opened in a folder is typed into once the sheet is gone', async () => {
    hub.answer('post', '/terminals', two);
    await openTerminalTab(hub);
    await pressLater('Open in a folder on laptop');
    fireEvent.changeText(await screen.findByLabelText('Folder'), '/srv/site');
    press('Open');
    await waitFor(() => expect(streamsOf('two')).toHaveLength(1));
    connectTo('two');
    const before = focusAsked();
    await waitFor(() => expect(screen.queryByLabelText('Folder')).not.toBeOnTheScreen());
    await waitFor(() => expect(focusAsked()).toBeGreaterThan(before));
  });
});

describe('closing', () => {
  beforeEach(() => answerTerminals(hub, [one, two]));

  const closeFromOptions = async () => {
    press('Terminal options');
    await pressLater('Close the terminal');
    await pressLater('Close terminal');
  };

  test('is asked about first', async () => {
    await openTerminalTab(hub);
    await pressLater(/^Close the terminal on laptop/);
    expect(await screen.findByText('Close this terminal?')).toBeOnTheScreen();
    press('Cancel');
    await waitFor(() => expect(screen.queryByText('Close this terminal?')).not.toBeOnTheScreen());
    expect(hub.countOf('delete', '/terminals/two')).toBe(0);
  });

  test('names the program that runs, and a computer that is away', async () => {
    answerTerminals(hub, [
      { ...one, running: 'make' },
      { ...two, away: true },
    ]);
    await openTerminalTab(hub, 'one');
    fireEvent.press(await header('desk'));
    expect(
      await screen.findByRole('button', { name: /^laptop, computer offline · since/ }),
    ).toBeOnTheScreen();
    await pressLater(/^Close the terminal on desk/);
    expect(await screen.findByText('make runs in it on desk and is ended.')).toBeOnTheScreen();
  });

  test('ends it and goes back to the list, also when the hub had lost it', async () => {
    hub.respond('delete', '/terminals/{terminalId}', () => problem(404));
    await openTerminalTab(hub, 'one');
    hub.answer('get', '/terminals', { items: [two] });
    await closeFromOptions();
    expect(await screen.findByText('Open a new one on')).toBeOnTheScreen();
    expect(hub.countOf('delete', '/terminals/one')).toBe(1);
    expect(streamOf('one').closed).toBe(true);
  });

  test('leaves it when the hub confirms with an empty answer', async () => {
    hub.respond('delete', '/terminals/{terminalId}', () => {
      hub.answer('get', '/terminals', { items: [two] });
      act(() => streamOf('one').end(4004));
      return json(204, undefined);
    });
    await openTerminalTab(hub, 'one');
    await closeFromOptions();
    expect(await screen.findByText('Open a new one on')).toBeOnTheScreen();
    expect(screen.queryByText('Terminal options')).toBeNull();
  });

  test('that fails keeps the terminal', async () => {
    hub.fail('delete', '/terminals/{terminalId}', 500, { detail: 'the hub is busy' });
    await openTerminalTab(hub, 'one');
    await closeFromOptions();
    expect(await screen.findByText('Could not close the terminal')).toBeOnTheScreen();
    expect(streamOf('one').closed).toBe(false);
  });
});

test('a title of a program is plain text with nothing hidden in it', async () => {
  answerTerminals(hub, [one]);
  await openTerminalTab(hub, 'one');
  emulate(({ onTitle }) => onTitle(`vim\u202Egpj${'x'.repeat(500)}`));
  const name = screen.getByRole('button', { name: /^Terminal: desk · vim/ });
  const label = String(name.props['aria-label'] ?? name.props['accessibilityLabel']);
  expect(label).not.toContain('\u202E');
  expect(label.length).toBeLessThan(120);
});

test('the size of the text reaches the terminal, on top of what the system asks for', async () => {
  const usual = Dimensions.get('window');
  Dimensions.set({ window: { ...usual, fontScale: 2 } });
  answerTerminals(hub, [one]);
  await openTerminalTab(hub, 'one');
  press('Terminal options');
  await pressLater('Larger text');
  expect(screen.getByLabelText('Text size 14')).toBeOnTheScreen();
  expect(lastEmulator().props().settings.fontSize).toBe(28);
  act(() => Dimensions.set({ window: usual }));
});
