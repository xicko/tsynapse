import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { NativeTransfer } from 'tsynapse-native';

import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { calls, fakePhone } from '../testing/fake-native-transfers';
import { TransferRunner } from './transfer-runner';
import { TransfersPanel } from './transfers-panel';

jest.mock('tsynapse-native', () => jest.requireActual<object>('../testing/fake-native-transfers'));
jest.mock('./create-engine', () => jest.requireActual<object>('./create-engine.android.ts'));

const hub = installFakeHub();
const useMobileData = { name: 'Use mobile data for holiday.mp4' };

beforeEach(() => fakePhone.reset());

function shows(change: Partial<NativeTransfer>) {
  act(() => fakePhone.shows({ hubUrl: hub.url, sizeBytes: 1_500, doneBytes: 380, ...change }));
}

function openPanel() {
  renderWithHub(
    hub,
    <>
      <TransferRunner />
      <TransfersPanel />
    </>,
  );
}

const press = (name: string) => fireEvent.press(screen.getByRole('button', { name }));

test('a large file that waits for Wi-Fi can use mobile data', async () => {
  openPanel();
  shows({ phase: 'waiting-for-wifi' });
  expect(await screen.findByText('Waits for Wi-Fi, 380 B of 1.5 KB')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Pause holiday.mp4' })).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', useMobileData));
  expect(calls.allowMobileData).toHaveBeenCalledWith(['upload-1']);
  shows({ phase: 'moving', phaseBytes: 380 });
  expect(screen.queryByRole('button', useMobileData)).toBeNull();
});

test('a saved file says where it is, and can be opened, shared and dismissed', async () => {
  openPanel();
  const savedUri = 'content://media/external_primary/images/media/1';
  const saved = { savedUri, savedIn: 'Pictures/tsynapse', doneBytes: 1_500 };
  shows({ id: 'download-1', kind: 'download', name: 'photo.jpg', phase: 'finished', ...saved });
  expect(await screen.findByText('Saved in Pictures/tsynapse')).toBeOnTheScreen();
  press('Open photo.jpg');
  await waitFor(() => expect(calls.open).toHaveBeenCalledWith('download-1'));
  await waitFor(() =>
    expect(screen.getByRole('button', { name: 'Share photo.jpg' })).toBeEnabled(),
  );
  press('Share photo.jpg');
  await waitFor(() => expect(calls.share).toHaveBeenCalledWith('download-1'));
  press('Dismiss photo.jpg');
  expect(calls.cancel).toHaveBeenCalledWith(['download-1']);
  fakePhone.fails('ERR_FILE_MISSING');
  await waitFor(() => expect(screen.getByRole('button', { name: 'Open photo.jpg' })).toBeEnabled());
  press('Open photo.jpg');
  expect(await screen.findByText('The file is no longer on this phone.')).toBeOnTheScreen();
});
