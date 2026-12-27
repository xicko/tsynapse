import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { storage, storageKeys } from '@/storage/storage';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

import { rememberComputer } from '../last-computer';
import { useTerminalStore } from '../terminal-store';
import {
  answerTerminals,
  connectTo,
  createTerminal,
  laptop,
  streamOf,
  streamsOf,
} from '../testing/open-terminals';
import { usesTouch } from '../uses-touch';

import { saveTabs } from './tabs';

jest.mock('@/navigation/split/can-divide', () => ({ canDivide: true }));
jest.mock('../emulator/emulator-view', () => ({
  __esModule: true,
  default: jest.requireActual<{ FakeEmulatorView: unknown }>('../testing/fake-emulator')
    .FakeEmulatorView,
}));
jest.mock('../uses-touch');

const hub = installFakeHub();
const one = createTerminal('one', { running: 'vim' });
const two = createTerminal('two', { running: 'top' });
const three = createTerminal('three', { nodeId: laptop.id });

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const press = async (name: string | RegExp) => fireEvent.press(await button(name));
const strip = () => screen.queryByLabelText('Open terminals');
const closes = (name: string) => `Close the tab ${name}. It runs on`;
const write = (terminalId: string) =>
  act(() => streamOf(terminalId).receive(new TextEncoder().encode('done').buffer));

async function openAt(address: string, ...ids: readonly string[]) {
  const app = await openApp(hub, address);
  await screen.findAllByLabelText(/^Terminal on /);
  for (const id of ids) connectTo(id);
  return app;
}

beforeEach(() => {
  resizeWindow(1280);
  jest.mocked(usesTouch).mockReturnValue(false);
  storage.delete(storageKeys.terminalTabs);
  useTerminalStore.setState(useTerminalStore.getInitialState(), true);
  answerTerminals(hub, [one, two, three]);
});

afterEach(restoreWindow);

test('one terminal needs no tabs', async () => {
  await openAt('/terminal?id=one', 'one');
  expect(strip()).not.toBeOnTheScreen();
});

test('a press on a tab shows its terminal, and both keep running', async () => {
  saveTabs(['one', 'two']);
  const app = await openAt('/terminal?id=one', 'one');
  expect((await button('vim')).props['aria-current']).toBe('true');
  await press('top');
  await waitFor(() => expect(app.getSearchParams()).toEqual({ id: 'two' }));
  expect((await button('top')).props['aria-current']).toBe('true');
  expect(streamsOf('one').map(({ closed }) => closed)).toEqual([false]);
});

test('closing the shown tab shows the one beside it and ends nothing', async () => {
  saveTabs(['one', 'two', 'three']);
  const app = await openAt('/terminal?id=two', 'two');
  await press(closes('desk · top'));
  await waitFor(() => expect(app.getSearchParams()).toEqual({ id: 'three' }));
  expect(screen.queryByRole('button', { name: 'desk · top' })).not.toBeOnTheScreen();
  expect(streamsOf('two').map(({ closed }) => closed)).toEqual([true]);
  expect(hub.countOf('delete', '/terminals/{terminalId}')).toBe(0);
});

test('closing another tab leaves the shown one where it is', async () => {
  saveTabs(['one', 'two', 'three']);
  const app = await openAt('/terminal?id=two', 'two');
  await press(closes('laptop'));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: 'laptop' })).not.toBeOnTheScreen(),
  );
  expect(app.getSearchParams()).toEqual({ id: 'two' });
  await press(closes('vim'));
  await waitFor(() => expect(strip()).not.toBeOnTheScreen());
  expect(app.getSearchParams()).toEqual({ id: 'two' });
});

test('a tab in the background says that there is new output, until it is shown', async () => {
  saveTabs(['one', 'two']);
  await openAt('/terminal?id=one', 'one');
  await press('top');
  await screen.findByRole('button', { name: 'vim' });
  connectTo('two');
  write('two');
  expect(screen.queryByRole('button', { name: 'top. New output' })).not.toBeOnTheScreen();
  write('one');
  await press('vim. New output');
  await button('vim');
});

test('a narrow window has no tabs and forgets none', async () => {
  saveTabs(['one', 'two']);
  await openAt('/terminal?id=one', 'one');
  act(() => resizeWindow(600));
  expect(strip()).not.toBeOnTheScreen();
  act(() => resizeWindow(1280));
  await button('top');
});

test('a terminal that is gone has no tab after a start', async () => {
  saveTabs(['gone', 'one', 'two']);
  await openAt('/terminal?id=one', 'one');
  await button('top');
  expect(screen.getAllByRole('button', { name: /^Close the tab/ })).toHaveLength(2);
});

test('without a terminal out of sight there are no tabs, and hiding one brings them', async () => {
  await openAt('/terminal?id=one&view=r50(one,three)', 'one', 'three');
  expect(strip()).not.toBeOnTheScreen();
  await press('Hide laptop. It runs on');
  await button('laptop');
  expect(strip()).toBeOnTheScreen();
});

test('a new terminal from the tabs keeps what stands beside the chosen one', async () => {
  saveTabs(['one', 'two', 'three']);
  rememberComputer('desk');
  hub.answer('post', '/terminals', createTerminal('four'));
  const app = await openAt('/terminal?id=one&view=r50(one,three)', 'one', 'three');
  await press('New terminal');
  await waitFor(() =>
    expect(app.getSearchParams()).toEqual({ id: 'four', view: 'r50(four,three)' }),
  );
  await button('desk · vim');
});

test('a tab without a title has the name of its folder, not the whole path', async () => {
  saveTabs(['one', 'five']);
  answerTerminals(hub, [one, createTerminal('five', { directory: '/srv/shop' })]);
  await openAt('/terminal?id=one', 'one');
  await button('shop');
});
