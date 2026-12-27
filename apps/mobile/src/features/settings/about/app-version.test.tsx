import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Linking, Platform } from 'react-native';
import { tsynapseNative, type AppUpdateState } from 'tsynapse-native';

import { changeUpdate, phone, resetPhone } from '@/testing/fake-phone';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { AndroidApp } from '../this-device/android-app';
import { AppVersion } from './app-version';

jest.mock('@/releases/own-release', () => ({ ownRelease: () => '2026-12-22-0123456789ab' }));
jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const next = '2026-12-23-ba9876543210';

function hubRuns(version: string) {
  hub.answer('get', '/hub/status', {
    version,
    startedAt: '2026-12-23T03:04:05Z',
    database: { sizeBytes: 1, connections: 1, mostConnections: 10, largestTables: [] },
    push: [],
    computers: [],
    devices: [],
    text: '',
  });
}

beforeEach(() => {
  resetPhone();
  hubRuns(next);
});

afterEach(() => jest.restoreAllMocks());

async function open(state: Partial<AppUpdateState> = {}) {
  phone.update = { ...phone.update, ...state };
  renderWithHub(hub, <AppVersion />);
  await screen.findByRole('switch', { name: 'Update by itself' });
}

const button = (title: string) => screen.queryByRole('button', { name: title });

test('both versions are named, and the app says when it is older', async () => {
  await open({ step: 'switched-off', release: next });
  expect(screen.getByText('This app: 2026-12-22-0123456789ab')).toBeOnTheScreen();
  expect(await screen.findByText(`Hub: ${next}`)).toBeOnTheScreen();
  expect(screen.getByText('This app is older than the hub.')).toBeOnTheScreen();
  expect(phone.updateCalls).toEqual(['look']);
});

test.each([
  ['the same version', '2026-12-22-0123456789ab', 'Up to date'],
  [
    'another one of the day',
    '2026-12-22-ba9876543210',
    'The hub has no newer app for this system.',
  ],
  ['a later one', next, 'The hub has no newer app for this system.'],
  ['an earlier one', '2026-12-21-ba9876543210', 'This app is newer than the hub.'],
])('beside a hub with %s one sentence says it', async (_, version, said) => {
  hubRuns(version);
  await open({ step: 'current' });
  expect(await screen.findByText(`Hub: ${version}`)).toBeOnTheScreen();
  const told = screen.queryAllByText(/^Up to date$|^The hub has no|^This app (is|and)/);
  expect(told.map(({ props }) => String(props.children))).toEqual([said]);
  expect(button('Install now')).toBeNull();
});

test('the way of an update shows as it happens, and a press installs it', async () => {
  await open({ step: 'waits-for-rest', release: next });
  expect(
    screen.getByText(/is ready. It is installed when this app is not on the screen/),
  ).toBeOnTheScreen();
  fireEvent.press(screen.getByText('Install now'));
  expect(phone.updateCalls).toEqual(['look', 'install']);
  act(() => changeUpdate({ step: 'downloading', doneBytes: 20_000_000 }));
  expect(await screen.findByText(`Version ${next} is downloading, 25%.`)).toBeOnTheScreen();
  expect(button('Install now')).toBeNull();
  act(() => changeUpdate({ step: 'refused', detail: 'INSTALL_FAILED_OLDER_SDK' }));
  expect(await screen.findByText(/did not install it: INSTALL_FAILED_OLDER_SDK/)).toBeOnTheScreen();
});

test('a phone that waits says which one tries the version, and a press does not wait', async () => {
  const trial = { state: 'trying', triedBy: 'Tablet', onScreenSeconds: 190, neededSeconds: 300 };
  await open({ step: 'waits-for-trial', release: next, trial });
  const waits = `Version ${next} has run on Tablet for 3 of 5 minutes. Then this phone follows.`;
  expect(screen.getByText(waits)).toBeOnTheScreen();
  act(() => changeUpdate({ trial: { ...trial, state: 'failed' } }));
  expect(await screen.findByText(/fails on Tablet. This phone waits/)).toBeOnTheScreen();
  act(() => changeUpdate({ trial: { ...trial, state: 'silent' } }));
  expect(await screen.findByText(/went to Tablet first, and it has not/)).toBeOnTheScreen();
  fireEvent.press(screen.getByText('Install now'));
  expect(phone.updateCalls).toEqual(['look', 'install']);
});

test('the switch is off until it is pressed again', async () => {
  await open();
  const byItself = () => screen.getByRole('switch', { name: 'Update by itself' });
  expect(byItself()).toBeChecked();
  fireEvent.press(byItself());
  await waitFor(() => expect(byItself()).not.toBeChecked());
});

test('the permission of Android is asked for only when it is missing', async () => {
  await open({ mayInstall: false });
  fireEvent.press(screen.getByText('Allow to install updates'));
  expect(phone.calls).toEqual(['install permission']);
  act(() => changeUpdate({ mayInstall: true }));
  await waitFor(() => expect(screen.queryByText('Allow to install updates')).not.toBeOnTheScreen());
});

test.each(['test-build', 'other-key'] as const)('%s says how to move once', async (step) => {
  phone.update = { ...phone.update, step, mayInstall: false };
  renderWithHub(hub, <AppVersion />);
  expect(await screen.findByText(/To move once: .* uninstall this app/)).toBeOnTheScreen();
  expect(screen.queryByRole('switch')).toBeNull();
  expect(button('Install now')).toBeNull();
});

test('an iPhone only says that it is older', async () => {
  jest.replaceProperty(Platform, 'OS', 'ios');
  jest.replaceProperty(tsynapseNative, 'updates', null);
  renderWithHub(hub, <AppVersion />);
  expect(await screen.findByText('This app is older than the hub.')).toBeOnTheScreen();
  expect(screen.queryByRole('switch')).toBeNull();
});

test('a browser offers the Android app of the hub, and nothing when the hub has none', async () => {
  const openURL = jest.spyOn(Linking, 'openURL').mockResolvedValue();
  hub.answer('get', '/programs', { version: next, items: [] });
  const { unmount } = renderWithHub(hub, <AndroidApp />);
  await waitFor(() => expect(hub.countOf('get', '/programs')).toBe(1));
  expect(screen.queryByText('Get the Android app')).toBeNull();
  unmount();
  const app = {
    name: 'tsynapse-android-arm64.apk',
    os: 'android',
    arch: 'arm64',
    bundle: 'apk',
    versionCode: 514_834,
    certificate: 'c'.repeat(64),
    sizeBytes: 80_000_000,
    sha256: 'a'.repeat(64),
  } as const;
  hub.answer('get', '/programs', { version: next, items: [], apps: [app] });
  renderWithHub(hub, <AndroidApp />);
  fireEvent.press(await screen.findByText('Get the Android app'));
  expect(openURL).toHaveBeenCalledWith(`${hub.url}/api/v1/programs/${app.name}`);
});
