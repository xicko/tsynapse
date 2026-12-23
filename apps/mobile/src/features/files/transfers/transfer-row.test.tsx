import { act, fireEvent, screen } from '@testing-library/react-native';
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

test('a large file that waits for Wi-Fi can use mobile data', async () => {
  renderWithHub(
    hub,
    <>
      <TransferRunner />
      <TransfersPanel />
    </>,
  );
  shows({ phase: 'waiting-for-wifi' });
  expect(await screen.findByText('Waits for Wi-Fi, 380 B of 1.46 KB')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Pause holiday.mp4' })).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', useMobileData));
  expect(calls.allowMobileData).toHaveBeenCalledWith('upload-1');
  shows({ phase: 'moving', phaseBytes: 380 });
  expect(screen.queryByRole('button', useMobileData)).toBeNull();
});
