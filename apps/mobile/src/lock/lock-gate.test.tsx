import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import * as LocalAuthentication from 'expo-local-authentication';
import { useEffect } from 'react';
import { Text } from 'tamagui';

import { LockSetting } from '@/features/settings/this-device/lock-setting';
import { storage, storageKeys } from '@/storage/storage';
import { installFakeAppState } from '@/testing/fake-app-state';
import { phone, resetPhone } from '@/testing/fake-phone';
import { renderInApp } from '@/testing/render-in-app';

import { LockGate } from './lock-gate';
import { useLockStore } from './lock-store';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));
jest.mock('expo-local-authentication', () => ({
  SecurityLevel: { NONE: 0, SECRET: 1 },
  authenticateAsync: jest.fn(),
  getEnrolledLevelAsync: jest.fn(),
  hasHardwareAsync: jest.fn(),
  isEnrolledAsync: jest.fn(),
}));

const device = jest.mocked(LocalAuthentication);
const appState = installFakeAppState();
const minute = 60_000;

beforeEach(() => {
  jest.clearAllMocks();
  resetPhone();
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

test('another device locks the open app at once, also when the lock was off', async () => {
  open();
  expect(screen.getByText('private')).toBeOnTheScreen();
  device.authenticateAsync.mockResolvedValue({ success: false, error: 'user_cancel' });
  phone.lockIsAsked = true;
  act(() => phone.lockListeners.forEach((listener) => listener()));
  expect(await screen.findByRole('button', { name: 'Unlock' })).toBeOnTheScreen();
  await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
  expect(storage.getString(storageKeys.biometricLock)).toBe('on');
  expect(phone.bubbleLock).toBe(5);

  device.authenticateAsync.mockResolvedValue({ success: true });
  fireEvent.press(screen.getByRole('button', { name: 'Unlock' }));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: 'Unlock' })).not.toBeOnTheScreen(),
  );
});

test('a request that came while the app was away locks it when it comes back', async () => {
  open();
  device.authenticateAsync.mockResolvedValue({ success: false, error: 'user_cancel' });
  appState.change('background');
  phone.lockIsAsked = true;
  appState.change('active');
  expect(await screen.findByRole('button', { name: 'Unlock' })).toBeOnTheScreen();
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
  const row = () => screen.getByRole('switch', { name: 'Biometric lock' });
  expect(row()).not.toBeChecked();

  device.authenticateAsync.mockResolvedValueOnce({ success: false, error: 'user_cancel' });
  fireEvent.press(row());
  await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
  expect(row()).not.toBeChecked();

  fireEvent.press(row());
  await waitFor(() => expect(row()).toBeChecked());
  expect(storage.getString(storageKeys.biometricLock)).toBe('on');
  expect(screen.getByText('private')).toBeOnTheScreen();
});

test('a device without a fingerprint says why the lock is not available', async () => {
  device.isEnrolledAsync.mockResolvedValue(false);
  open();
  fireEvent.press(screen.getByRole('switch', { name: 'Biometric lock' }));
  expect(await screen.findByText(/Set up a fingerprint/)).toBeOnTheScreen();
  expect(useLockStore.getState().lockEnabled).toBe(false);
});

describe('after the app was away', () => {
  const life = jest.fn<undefined, [string]>();

  function Work() {
    useEffect(() => {
      life('begins');
      return () => life('ends');
    }, []);
    return <Text>private</Text>;
  }

  async function openUnlocked() {
    act(() => useLockStore.setState({ lockEnabled: true, unlocked: false }));
    renderInApp(
      <LockGate>
        <Work />
        <LockSetting />
      </LockGate>,
    );
    await screen.findByText('private');
    device.authenticateAsync.mockClear();
    device.authenticateAsync.mockResolvedValue({ success: false, error: 'user_cancel' });
  }

  function beAway(time: number) {
    phone.uptime = () => 1_000;
    appState.change('background');
    phone.uptime = () => 1_000 + time;
    appState.change('active');
  }

  const unlockButton = () => screen.queryByRole('button', { name: 'Unlock' });

  test('a short time asks nothing, a longer one does, and the work goes on behind it', async () => {
    await openUnlocked();
    beAway(5 * minute - 1);
    expect(unlockButton()).toBeNull();
    expect(device.authenticateAsync).not.toHaveBeenCalled();

    beAway(5 * minute);
    await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
    expect(unlockButton()).toBeOnTheScreen();
    expect(life.mock.calls).toEqual([['begins']]);

    device.authenticateAsync.mockResolvedValue({ success: true });
    fireEvent.press(screen.getByRole('button', { name: 'Unlock' }));
    await waitFor(() => expect(unlockButton()).not.toBeOnTheScreen());
    expect(life.mock.calls).toEqual([['begins']]);
  });

  test('a clock that ran backwards counts as too long', async () => {
    await openUnlocked();
    beAway(-1);
    await waitFor(() => expect(unlockButton()).toBeOnTheScreen());
  });

  test('is asked only once it is in front again, not while it is away', async () => {
    await openUnlocked();
    act(() => useLockStore.getState().setLockAfter(0));
    appState.change('background');
    expect(unlockButton()).toBeNull();
    expect(device.authenticateAsync).not.toHaveBeenCalled();
    appState.change('active');
    await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
  });

  async function closeWhileAway(time: number) {
    await openUnlocked();
    phone.uptime = () => 1_000;
    phone.isInFront = false;
    appState.change('background');
    screen.unmount();
    phone.uptime = () => 1_000 + time;
    appState.change('active');
  }

  test('a new screen that missed how the app came back asks, too', async () => {
    await closeWhileAway(5 * minute);
    phone.isInFront = true;
    open();
    expect(screen.queryByText('private')).toBeNull();
    await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
    expect(unlockButton()).toBeOnTheScreen();
    expect(screen.queryByText('private')).toBeNull();
  });

  test('a new screen after a short time opens without a question', async () => {
    await closeWhileAway(5 * minute - 1);
    phone.isInFront = true;
    open();
    expect(await screen.findByText('private')).toBeOnTheScreen();
    expect(unlockButton()).toBeNull();
    expect(device.authenticateAsync).not.toHaveBeenCalled();
  });

  test('a new screen that is not in front shows and asks nothing, until somebody taps it', async () => {
    await closeWhileAway(5 * minute);
    open();
    expect(screen.queryByText('private')).toBeNull();
    expect(unlockButton()).toBeNull();
    expect(device.authenticateAsync).not.toHaveBeenCalled();

    fireEvent.press(screen.getByTestId('lock-screen'));
    await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
    expect(unlockButton()).toBeOnTheScreen();
    expect(screen.queryByText('private')).toBeNull();
  });

  test('the focus of the window helps when the app missed how it came back', async () => {
    await openUnlocked();
    phone.uptime = () => 1_000;
    phone.isInFront = false;
    appState.change('background');
    phone.uptime = () => 1_000 + 5 * minute;
    appState.focus();
    expect(device.authenticateAsync).not.toHaveBeenCalled();
    phone.isInFront = true;
    appState.focus();
    await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
  });

  test('the screen for the PIN of the device is no time away', async () => {
    await openUnlocked();
    act(() => useLockStore.getState().setLockAfter(0));
    beAway(1);
    await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
    let answer: (result: LocalAuthentication.LocalAuthenticationResult) => void = () => undefined;
    device.authenticateAsync.mockClear();
    device.authenticateAsync.mockReturnValue(new Promise((resolve) => (answer = resolve)));
    fireEvent.press(screen.getByRole('button', { name: 'Unlock' }));
    await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
    beAway(10_000);
    await act(() => {
      answer({ success: true });
      return Promise.resolve();
    });
    expect(unlockButton()).toBeNull();
    expect(device.authenticateAsync).toHaveBeenCalledTimes(1);
  });

  test('without the lock nothing is covered or asked', () => {
    open();
    beAway(1_000 * minute);
    expect(screen.getByText('private')).toBeOnTheScreen();
    expect(unlockButton()).toBeNull();
    expect(phone.calls).toEqual([]);
  });

  test('the list of recent apps shows nothing while the lock is on', async () => {
    await openUnlocked();
    expect(phone.calls).toEqual(['recent apps hidden']);
    device.authenticateAsync.mockResolvedValue({ success: true });
    fireEvent.press(screen.getByRole('switch', { name: 'Biometric lock' }));
    await waitFor(() => expect(phone.calls.at(-1)).toBe('recent apps shown'));
  });

  test('a longer time needs the owner, a shorter one does not', async () => {
    await openUnlocked();
    const choice = (name: string) => screen.getByRole('radio', { name });
    expect(choice('5 minutes')).toBeChecked();
    fireEvent.press(choice('30 minutes'));
    await waitFor(() => expect(device.authenticateAsync).toHaveBeenCalledTimes(1));
    expect(choice('5 minutes')).toBeChecked();

    fireEvent.press(choice('1 minute'));
    await waitFor(() => expect(choice('1 minute')).toBeChecked());
    expect(storage.getNumber(storageKeys.lockAfter)).toBe(1);

    device.authenticateAsync.mockResolvedValue({ success: true });
    fireEvent.press(choice('Immediately'));
    fireEvent.press(choice('30 minutes'));
    await waitFor(() => expect(choice('30 minutes')).toBeChecked());
  });
});

test('the bubbles know whether the lock is on and after how many minutes', () => {
  act(() => useLockStore.setState({ lockEnabled: false, lockAfter: 5 }));
  open();
  expect(phone.bubbleLock).toBeNull();
  act(() => useLockStore.setState({ lockEnabled: true, unlocked: true }));
  expect(phone.bubbleLock).toBe(5);
  act(() => useLockStore.setState({ lockAfter: 0 }));
  expect(phone.bubbleLock).toBe(0);
});
