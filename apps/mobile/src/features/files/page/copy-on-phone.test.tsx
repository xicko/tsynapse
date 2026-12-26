import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { NativeTransfer } from 'tsynapse-native';

import { useHubStore } from '@/hub/hub-store';
import { installFakeHub } from '@/testing/fake-hub';
import type * as PhoneFake from '@/testing/fake-phone';
import { phone, resetPhone } from '@/testing/fake-phone';
import { startApp } from '@/testing/open-app';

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
let files: FakeFiles;

beforeEach(() => {
  resetPhone();
  fakePhone.reset();
  files = new FakeFiles(hub);
  hub.answer('get', '/settings', { alertsEnabled: true, wakeEnabled: true, updatedAt: '' });
  hub.answer('get', '/devices', { items: [] });
});

function received(isPage = true) {
  const content = new TextEncoder().encode('<p>Plan</p>');
  const { id } = files.store('plan.html', content, isPage ? { isPage } : {});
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
  return id;
}

async function pressNotice(fileId: string) {
  act(() => useHubStore.getState().saveHubUrl(hub.url));
  phone.opened = { category: 'files', fileId, shows: 'page' };
  const app = await startApp();
  await waitFor(() => expect(app.getPathname()).toBe(`/storage/pages/${fileId}`));
}

const waitForTheCopy = () => jest.advanceTimersByTimeAsync(1_800);

test('the notice opens the copy on the phone when the hub is out of reach', async () => {
  const id = received();
  phone.tailnet = 'off';
  hub.reachable = false;
  await pressNotice(id);
  await waitFor(() => expect(calls.open).toHaveBeenCalledWith(`download-${id}`), {
    timeout: 4_000,
  });
  fireEvent.press(await screen.findByRole('button', theButton));
  expect(calls.open).toHaveBeenCalledTimes(2);
});

test('the notice opens the copy of a file that the hub cannot show', async () => {
  const id = received(false);
  await pressNotice(id);
  await waitFor(() => expect(calls.open).toHaveBeenCalledWith(`download-${id}`), {
    timeout: 4_000,
  });
});

test('a page that the hub shows opens no copy, also when it fails later', async () => {
  const id = received();
  await pressNotice(id);
  const view = await screen.findByTestId('web view');
  act(() => fireEvent(view, 'load'));
  act(() => fireEvent(view, 'error'));
  expect(await screen.findByRole('button', theButton)).toBeOnTheScreen();
  await act(waitForTheCopy);
  expect(calls.open).not.toHaveBeenCalled();
});
