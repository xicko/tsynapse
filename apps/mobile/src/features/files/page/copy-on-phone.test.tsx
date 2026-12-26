import type { File } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { NativeTransfer } from 'tsynapse-native';

import { useHubStore } from '@/hub/hub-store';
import { installFakeHub } from '@/testing/fake-hub';
import type * as PhoneFake from '@/testing/fake-phone';
import { phone, resetPhone } from '@/testing/fake-phone';
import { openApp, startApp } from '@/testing/open-app';

import { FakeFiles } from '../testing/fake-files';
import type * as FilesFake from '../testing/fake-native-transfers';
import { calls, fakePhone } from '../testing/fake-native-transfers';

jest.mock('tsynapse-native', () => {
  const services = jest.requireActual<typeof PhoneFake>('@/testing/fake-phone');
  const files = jest.requireActual<typeof FilesFake>('../testing/fake-native-transfers');
  const { transfers } = files.tsynapseNative;
  return { tsynapseNative: { ...services.tsynapseNative, transfers } };
});
jest.mock('../transfers/create-engine', () =>
  jest.requireActual<object>('../transfers/create-engine.android.ts'),
);
jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));

const hub = installFakeHub();
const theButton = { name: 'Open the copy on this phone' };
const id = '0198c1a2-0000-7000-8000-000000000009';
let files: FakeFiles;

beforeEach(() => {
  resetPhone();
  fakePhone.reset();
  files = new FakeFiles(hub);
  hub.answer('get', '/settings', { alertsEnabled: true, wakeEnabled: true, updatedAt: '' });
  hub.answer('get', '/devices', { items: [] });
});

function receive(isPage = true, details: Partial<File> = {}) {
  const content = new TextEncoder().encode('<p>Plan</p>');
  files.store('plan.html', content, { id, ...(isPage ? { isPage } : {}), ...details });
  const saved: Partial<NativeTransfer> = {
    id: `download-${id}`,
    kind: 'download',
    fileId: id,
    name: 'plan.html',
    mediaType: 'text/html',
    phase: 'finished',
    savedUri: 'content://media/external/downloads/1',
    savedIn: 'Download/tsynapse',
  };
  fakePhone.shows({ hubUrl: hub.url, ...saved });
}

async function pressNotice() {
  act(() => useHubStore.getState().saveHubUrl(hub.url));
  phone.opened = { category: 'files', fileId: id, shows: 'page' };
  const app = await startApp();
  await waitFor(() => expect(app.getPathname()).toBe(`/storage/pages/${id}`));
}

const waitForTheCopy = () => jest.advanceTimersByTimeAsync(1_800);

test('the notice opens the copy on the phone when the hub is out of reach', async () => {
  receive();
  phone.tailnet = 'off';
  hub.reachable = false;
  await pressNotice();
  await waitFor(() => expect(calls.open).toHaveBeenCalledWith(`download-${id}`), {
    timeout: 4_000,
  });
  fireEvent.press(await screen.findByRole('button', theButton));
  expect(calls.open).toHaveBeenCalledTimes(2);
});

test('the notice opens the copy of a file that the hub cannot show', async () => {
  receive(false);
  await pressNotice();
  await waitFor(() => expect(calls.open).toHaveBeenCalledWith(`download-${id}`), {
    timeout: 4_000,
  });
});

test('a page that the hub shows opens no copy, also when it fails later', async () => {
  receive();
  await pressNotice();
  const view = await screen.findByTestId('web view');
  act(() => fireEvent(view, 'load'));
  act(() => fireEvent(view, 'error'));
  expect(await screen.findByRole('button', theButton)).toBeOnTheScreen();
  await act(waitForTheCopy);
  expect(calls.open).not.toHaveBeenCalled();
});

test('a page among the files that arrived opens in the app, and another app stays in its menu', async () => {
  receive();
  const app = await openApp(hub, '/storage?tab=arrived');
  const row = await screen.findByRole('button', { name: /^plan\.html, / });
  const actions = row.props['accessibilityActions'] as readonly { readonly label: string }[];
  expect(actions.map(({ label }) => label)).toEqual(
    expect.arrayContaining(['Open the page', 'Open in another app', 'Share']),
  );
  fireEvent(row, 'accessibilityAction', { nativeEvent: { actionName: 'open' } });
  await waitFor(() => expect(calls.open).toHaveBeenCalledTimes(1));
  fireEvent.press(row);
  await waitFor(() => expect(app.getPathname()).toBe(`/storage/pages/${id}`));
  expect(await screen.findByTestId('web view')).toBeOnTheScreen();
  expect(calls.open).toHaveBeenCalledTimes(1);
});

test('a PDF that is on the phone opens in the app with one button and elsewhere with another', async () => {
  receive(false, { viewType: 'application/pdf' });
  await openApp(hub, '/storage');
  fireEvent.press(await screen.findByRole('button', { name: /^plan\.html, / }));
  expect(await screen.findByRole('button', { name: 'Open' })).toBeOnTheScreen();
  fireEvent.press(await screen.findByRole('button', { name: 'Open plan.html in another app' }));
  expect(screen.getAllByText('Open')).toHaveLength(1);
  expect(screen.getByText('Open in another app')).toBeOnTheScreen();
  await waitFor(() => expect(calls.open).toHaveBeenCalledTimes(1));
});
