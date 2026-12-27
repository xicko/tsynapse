import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { useTerminalStore } from '../terminal-store';
import { emulators } from '../testing/fake-emulator';
import {
  answerTerminals,
  connectTo,
  createTerminal,
  laptop,
  streamOf,
  streamsOf,
} from '../testing/open-terminals';
import { usesTouch } from '../uses-touch';

jest.mock('@/navigation/split/can-divide', () => ({ canDivide: true }));
jest.mock('../emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>('../testing/fake-emulator')
    .FakeEmulatorView,
}));
jest.mock('../uses-touch');

const hub = installFakeHub();
const one = createTerminal('one', { directory: '/srv/shop' });
const two = createTerminal('two', { nodeId: laptop.id });
const three = createTerminal('three');

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await button(name));
const shownOn = () =>
  screen.queryAllByLabelText(/^Terminal on /).map((view) => String(view.props['aria-label']));
const hide = (name: string) => `Hide ${name}. It runs on`;

async function openAt(address: string, ...ids: readonly string[]) {
  const app = await openApp(hub, address);
  await screen.findAllByLabelText(/^Terminal on /);
  for (const id of ids) connectTo(id);
  return app;
}

beforeEach(() => {
  resizeWindow(1280);
  jest.mocked(usesTouch).mockReturnValue(false);
  useTerminalStore.setState(useTerminalStore.getInitialState(), true);
  answerTerminals(hub, [one, two]);
});

afterEach(restoreWindow);

test('a new terminal opens beside the shown one, in the same folder', async () => {
  hub.answer('post', '/terminals', three);
  const app = await openAt('/terminal?id=one', 'one');
  await press('Divide to the right');
  await press('New terminal on desk');
  await waitFor(() =>
    expect(app.getSearchParams()).toEqual({ id: 'three', view: 'r50(one,three)' }),
  );
  expect(hub.requests.findLast(({ method }) => method === 'POST')?.body).toMatchObject({
    nodeId: 'desk',
    directory: '/srv/shop',
  });
  expect(shownOn()).toEqual(['Terminal on desk', 'Terminal on desk']);
  expect(streamsOf('one').map(({ closed }) => closed)).toEqual([false]);
});

test('one that runs already is put below, and hidden again without ending it', async () => {
  const app = await openAt('/terminal?id=one', 'one');
  await press('Divide downwards');
  await press('laptop');
  await waitFor(() => expect(app.getSearchParams()).toEqual({ id: 'two', view: 'd50(one,two)' }));
  connectTo('two');
  await press(hide('laptop'));
  await waitFor(() => expect(app.getSearchParams()).toEqual({ id: 'one' }));
  expect(shownOn()).toEqual(['Terminal on desk']);
  expect(streamsOf('two').map(({ closed }) => closed)).toEqual([false]);
  expect(hub.countOf('delete', '/terminals/{terminalId}')).toBe(0);
});

test('the address brings both back, and only the chosen one is typed into', async () => {
  const app = await openAt('/terminal?id=one&view=r40(one,two)', 'one', 'two');
  expect(shownOn()).toEqual(['Terminal on desk', 'Terminal on laptop']);
  const focused = () =>
    emulators().map(({ commands }) => commands.filter(({ do: what }) => what === 'focus').length);
  expect(focused()).toEqual([1, 0]);
  const beside = screen.getByText('laptop');
  fireEvent(beside, 'pointerDown');
  await waitFor(() => expect(app.getSearchParams()).toMatchObject({ id: 'two' }));
  expect(focused()).toEqual([1, 1]);
  expect(within(await button('Terminal: laptop')).getByText('laptop')).toBeOnTheScreen();
});

test('a new one takes the place of the one that ended, and not of the chosen one', async () => {
  hub.answer('post', '/terminals', three);
  const app = await openAt('/terminal?id=one&view=r50(one,two)', 'one', 'two');
  act(() => streamOf('two').receive('{"exitCode":0}'));
  fireEvent(await screen.findByText('The shell ended'), 'pointerDown');
  await waitFor(() => expect(app.getSearchParams()).toMatchObject({ id: 'two' }));
  await press('Open a new one');
  await waitFor(() =>
    expect(app.getSearchParams()).toEqual({ id: 'three', view: 'r50(one,three)' }),
  );
});

test('a narrow window shows the chosen one and forgets nothing', async () => {
  const app = await openAt('/terminal?id=two&view=r50(one,two)', 'one', 'two');
  act(() => resizeWindow(600));
  expect(shownOn()).toEqual(['Terminal on laptop']);
  expect(screen.queryByRole('button', { name: /^Divide/ })).not.toBeOnTheScreen();
  act(() => resizeWindow(1280));
  expect(shownOn()).toEqual(['Terminal on desk', 'Terminal on laptop']);
  expect(app.getSearchParams()).toEqual({ id: 'two', view: 'r50(one,two)' });
});

test('without room the button says why, and a terminal that is gone leaves its place', async () => {
  resizeWindow(1700);
  answerTerminals(hub, [one, two, three]);
  await openAt('/terminal?id=two&view=r50(one,r50(two,r50(three,gone)))', 'two');
  expect(shownOn()).toHaveLength(3);
  expect(await button('Divide to the right. There is no space for another one')).toBeDisabled();
  expect(await button('Divide downwards')).toBeEnabled();
});
