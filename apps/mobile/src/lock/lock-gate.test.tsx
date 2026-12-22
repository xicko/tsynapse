import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import * as LocalAuthentication from 'expo-local-authentication';
import { Text } from 'tamagui';

import { LockSetting } from '@/features/settings/lock-setting';
import { storage, storageKeys } from '@/storage/storage';
import { renderInApp } from '@/testing/render-in-app';

import { LockGate } from './lock-gate';
import { useLockStore } from './lock-store';

jest.mock('expo-local-authentication', () => ({
  SecurityLevel: { NONE: 0, SECRET: 1 },
  authenticateAsync: jest.fn(),
  getEnrolledLevelAsync: jest.fn(),
  hasHardwareAsync: jest.fn(),
  isEnrolledAsync: jest.fn(),
}));

const device = jest.mocked(LocalAuthentication);

beforeEach(() => {
  jest.clearAllMocks();
  device.authenticateAsync.mockResolvedValue({ success: true });
  device.getEnrolledLevelAsync.mockResolvedValue(LocalAuthentication.SecurityLevel.SECRET);
  device.hasHardwareAsync.mockResolvedValue(true);
  device.isEnrolledAsync.mockResolvedValue(true);
});

const lockApp = () => act(() => useLockStore.setState({ lockEnabled: true, unlocked: false }));

function open() {
  renderInApp(
    <LockGate>
      <Text>private</Text>
      <LockSetting />
    </LockGate>,
  );
}

test('a locked app shows nothing until the owner is recognised', async () => {
  device.authenticateAsync.mockResolvedValueOnce({ success: false, error: 'user_cancel' });
  lockApp();
  open();
  expect(screen.queryByText('private')).toBeNull();
  await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
  expect(screen.queryByText('private')).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Unlock' }));
  expect(await screen.findByText('private')).toBeOnTheScreen();
});

test('a device that lost its screen lock does not lock the owner out', async () => {
  device.getEnrolledLevelAsync.mockResolvedValue(LocalAuthentication.SecurityLevel.NONE);
  lockApp();
  open();
  expect(await screen.findByText('private')).toBeOnTheScreen();
  expect(screen.getByText('Lock turned off')).toBeOnTheScreen();
  expect(storage.getString(storageKeys.biometricLock)).toBe('off');
});

test('the lock is turned on and off only by the owner', async () => {
  open();
  const row = () => screen.getByText(/Biometric lock/);
  expect(row()).toHaveTextContent('Biometric lock: Disabled');

  device.authenticateAsync.mockResolvedValueOnce({ success: false, error: 'user_cancel' });
  fireEvent.press(row());
  await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
  expect(row()).toHaveTextContent('Biometric lock: Disabled');

  fireEvent.press(row());
  await waitFor(() => expect(row()).toHaveTextContent('Biometric lock: Enabled'));
  expect(storage.getString(storageKeys.biometricLock)).toBe('on');
  expect(screen.getByText('private')).toBeOnTheScreen();
});

test('a device without a fingerprint says why the lock is not available', async () => {
  device.isEnrolledAsync.mockResolvedValue(false);
  open();
  fireEvent.press(screen.getByText(/Biometric lock/));
  expect(await screen.findByText(/Set up a fingerprint/)).toBeOnTheScreen();
  expect(useLockStore.getState().lockEnabled).toBe(false);
});
