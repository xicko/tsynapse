import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { useEffect } from 'react';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import type { ChosenFile } from '../on-device/types';
import { sendFiles } from '../send-files';
import { contentOf } from '../testing/content';
import { resetFileSystem } from '../testing/engine-harness';
import { FakeFiles } from '../testing/fake-files';
import { pickFile } from '../testing/fake-picker';
import { TransferRunner } from './transfer-runner';
import { TransfersPanel } from './transfers-panel';
import { useTransferEngine } from './use-transfers';

jest.mock('expo-document-picker', () => jest.requireActual<object>('../testing/fake-picker'));
jest.mock('../on-device/native-digest', () => jest.requireActual<object>('../testing/fake-digest'));
const hub = installFakeHub();
let files: FakeFiles;
let send: (chosen: readonly ChosenFile[]) => Promise<void>;

function Sender() {
  const engine = useTransferEngine();
  useEffect(() => {
    send = (chosen) => sendFiles(engine, chosen, { keepSeconds: undefined, recipient: undefined });
  }, [engine]);
  return null;
}

beforeEach(() => {
  jest.useFakeTimers();
  resetFileSystem();
  files = new FakeFiles(hub);
  renderWithHub(
    hub,
    <>
      <TransferRunner />
      <Sender />
      <TransfersPanel />
    </>,
  );
});

afterEach(() => jest.useRealTimers());

const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));

const inTrip = async (name: string, folder = 'Trip', seed = 1): Promise<ChosenFile> => ({
  ...(await pickFile(name, contentOf(1_000, seed))),
  folder,
});

async function sendTrip() {
  const trip = await Promise.all([inTrip('a.jpg'), inTrip('b.jpg', 'Trip/sea'), inTrip('c.jpg')]);
  await act(() => send(trip));
}

test('a group has one bar, pauses as one and says what stays when it is stopped', async () => {
  files.beforeAppend = ({ path }) =>
    path.endsWith('/upload-1') ? undefined : new Promise(() => undefined);
  await sendTrip();
  expect(await screen.findByText('Uploading, 1 of 3 files, 1 KB of 3 KB')).toBeOnTheScreen();
  expect(screen.getAllByRole('progressbar')).toHaveLength(1);
  expect(screen.getByRole('progressbar', { name: 'Progress of Trip' })).toHaveAccessibilityValue({
    min: 0,
    max: 100,
    now: 33,
  });
  expect(screen.queryByText('b.jpg')).toBeNull();
  press('Pause Trip');
  expect(await screen.findByText('Paused at 1 of 3 files, 1 KB of 3 KB.')).toBeOnTheScreen();
  press('Remove Trip');
  expect(await screen.findByText('1 of 3 files of "Trip" are sent and stay.')).toBeOnTheScreen();
  files.beforeAppend = () => undefined;
  press('Stop upload');
  await waitFor(() => expect(screen.queryByText('Trip')).not.toBeOnTheScreen());
  await waitFor(() => expect(files.uploads.size).toBe(1));
});

test('unfolds only the files with a problem, and starts them again as one', async () => {
  files.beforeAppend = ({ path, bytes }) => {
    if (!path.endsWith('/upload-1')) bytes[0] = (bytes[0] ?? 0) ^ 1;
    return undefined;
  };
  await sendTrip();
  expect(await screen.findByText('1 of 3 files sent.')).toBeOnTheScreen();
  expect(screen.queryByText('b.jpg')).toBeNull();
  press('2 files need your help');
  expect(await screen.findByText('b.jpg')).toBeOnTheScreen();
  expect(screen.getByText('c.jpg')).toBeOnTheScreen();
  expect(screen.queryByText('a.jpg')).toBeNull();
  files.beforeAppend = () => undefined;
  press('Start Trip again');
  expect(await screen.findByText('Files uploaded')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Remove Trip' })).toBeNull();
});
