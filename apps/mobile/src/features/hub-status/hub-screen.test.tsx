import type { AppTrial, HubStatus, ProblemList } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import * as Clipboard from 'expo-clipboard';

import type { DesktopState } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { useHubStore } from '@/hub/hub-store';
import desktopState from '@/testing/desktop-state.json';
import { installFakeHub, problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const gigabyte = 1_000_000_000;

const status: HubStatus = {
  version: '1.4.0',
  startedAt: '2026-01-02T03:04:05Z',
  disk: { freeBytes: 12 * gigabyte, totalBytes: 40 * gigabyte },
  database: {
    sizeBytes: 23_000_000,
    connections: 1,
    mostConnections: 10,
    largestTables: [{ name: 'notifications', sizeBytes: 12_000_000 }],
  },
  push: [{ name: 'Firebase', state: 'refused' }],
  computers: [{ deviceId: 'desk', name: 'desk', version: '1.3.0', linked: false }],
  devices: [
    {
      deviceId: 'phone',
      name: 'phone',
      online: true,
      appVersion: '1.4.0',
      batteryAt: new Date(Date.now() - 3_600_000).toISOString(),
    },
  ],
  text: 'tsynapse hub 1.4.0\n',
};
const problems: ProblemList = { items: [], kinds: [] };

beforeEach(() => {
  hub.answer('get', '/hub/status', status);
  hub.answer('get', '/problems', problems);
  hub.fail('get', '/app-trial', 404);
});

test('the page leads from the settings and says how the hub is doing', async () => {
  const app = await openApp(hub, '/settings');
  fireEvent.press(await screen.findByRole('button', { name: /^Hub/ }));
  await waitFor(() => expect(app.getPathname()).toBe('/hub'));
  expect(await screen.findByText('1.4.0')).toBeOnTheScreen();
  expect(screen.getByText('Refuses the key of the hub')).toBeOnTheScreen();
  expect(screen.getByText('1.3.0 · not linked')).toBeOnTheScreen();
  expect(screen.getByText('phone · 1.4.0')).toBeOnTheScreen();
  expect(screen.getByText('Battery: 1 h ago')).toBeOnTheScreen();
  expect(screen.queryByText(/^Notifications:/)).toBeNull();
  expect(screen.getByText('Last request: none since the hub started')).toBeOnTheScreen();
});

test('a hub that does not say how it is doing still leads to its backups', async () => {
  hub.fail('get', '/hub/status', 500, { detail: 'the database is away' });
  const app = await openApp(hub, '/hub');
  expect(await screen.findByText('the database is away')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^Backups/ }));
  await waitFor(() => expect(app.getPathname()).toBe('/hub/backups'));
});

test('Wake on LAN stands in its place while the settings load, and says when they fail', async () => {
  const slow = createGate();
  hub.respond('get', '/settings', async () => {
    await slow.pass();
    return problem(500, { detail: 'the database is away' });
  });
  await openApp(hub, '/hub');
  const wake = () => screen.getByRole('switch', { name: 'Wake on LAN' });
  await waitFor(() => expect(wake()).toBeBusy());
  expect(wake()).toBeDisabled();
  slow.open();
  expect(await screen.findByText(/^Did not load: .*the settings/)).toBeOnTheScreen();
  expect(wake()).not.toBeBusy();
  expect(wake()).toBeDisabled();
});

test('the page says what takes the room, and an older hub leaves that out', async () => {
  hub.answer('get', '/hub/status', {
    ...status,
    storage: [
      { kind: 'files', sizeBytes: 435_000_000 },
      { kind: 'changes', sizeBytes: 64_000_000 },
    ],
  });
  await openApp(hub, '/hub');
  expect(await screen.findByText('What takes the room')).toBeOnTheScreen();
  expect(screen.getByText('Files')).toBeOnTheScreen();
  expect(screen.getByText('435 MB')).toBeOnTheScreen();
  expect(screen.getByText('Change log')).toBeOnTheScreen();
  expect(screen.getByText('64 MB')).toBeOnTheScreen();
  screen.unmount();

  hub.answer('get', '/hub/status', status);
  await openApp(hub, '/hub');
  expect(await screen.findByText('This hub')).toBeOnTheScreen();
  expect(screen.queryByText('What takes the room')).toBeNull();
});

const trial: AppTrial = {
  state: 'trying',
  version: '1.5.0',
  versionCode: 200,
  triedBy: { deviceId: 'tablet', name: 'Tablet' },
  installed: true,
  onScreenSeconds: 190,
  neededSeconds: 300,
  passesAt: new Date(Date.now() + 3_600_000).toISOString(),
  waiting: [{ deviceId: 'phone', name: 'Phone' }],
};

test('a new app says which phone tries it, and one press gives it to all', async () => {
  hub.answer('get', '/app-trial', trial);
  hub.answer('put', '/app-trial/given', undefined);
  await openApp(hub, '/hub');
  expect(await screen.findByText('3 of 5 minutes')).toBeOnTheScreen();
  expect(screen.getByText(/sooner when you open tsynapse on Tablet/)).toBeOnTheScreen();
  hub.answer('get', '/app-trial', { ...trial, state: 'given' });
  fireEvent.press(screen.getByRole('button', { name: 'Give it to all now' }));
  await waitFor(() => expect(screen.queryByText('New Android app')).not.toBeOnTheScreen());
  expect(hub.requests.find(({ method }) => method === 'PUT')?.body).toEqual({ versionCode: 200 });
});

test('a new app that fails goes to all only after a question', async () => {
  hub.answer('get', '/app-trial', { ...trial, state: 'failed' });
  await openApp(hub, '/hub');
  expect(await screen.findByText('Fails')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Give it to all now' }));
  expect(await screen.findByText(/It fails on Tablet/)).toBeOnTheScreen();
  expect(hub.countOf('put', '/app-trial/given')).toBe(0);
});

test('a phone that never came back says so, and the others wait for it', async () => {
  hub.answer('get', '/app-trial', { ...trial, state: 'silent', installed: false });
  await openApp(hub, '/hub');
  expect(await screen.findByText('Not connected since the install')).toBeOnTheScreen();
  expect(screen.getByText(/^Open tsynapse on Tablet/)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Give it to all now' }));
  expect(await screen.findByText(/may not start on the others/)).toBeOnTheScreen();
  expect(hub.countOf('put', '/app-trial/given')).toBe(0);
});

test('one button copies the text of the hub', async () => {
  const copy = jest.spyOn(Clipboard, 'setStringAsync').mockResolvedValue(true);
  await openApp(hub, '/hub');
  fireEvent.press(await screen.findByRole('button', { name: 'Copy as text' }));
  expect(copy).toHaveBeenCalledWith(status.text);
  expect(await screen.findByRole('button', { name: 'Copied' })).toBeOnTheScreen();
});

test('an older hub and a failing one are told apart', async () => {
  hub.fail('get', '/hub/status', 404);
  await openApp(hub, '/hub');
  expect(await screen.findByText('This hub is older than the app')).toBeOnTheScreen();
});

test('a failure can be tried again', async () => {
  hub.fail('get', '/hub/status', 500, { detail: 'the database is away' });
  await openApp(hub, '/hub');
  expect(await screen.findByText('the database is away')).toBeOnTheScreen();
  hub.answer('get', '/hub/status', status);
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByText('1.4.0')).toBeOnTheScreen();
});

test('the hub address changes only after the new one was checked', async () => {
  hub.answer('get', '/settings', { alertsEnabled: true, wakeEnabled: true, updatedAt: '' });
  await openApp(hub, '/hub');
  fireEvent.press(await screen.findByRole('button', { name: /^Address, / }));
  const field = await screen.findByLabelText('Hub address');

  hub.reachable = false;
  fireEvent.changeText(field, 'other');
  fireEvent.press(screen.getByText('Check and use'));
  expect(await screen.findByText(/did not answer/)).toBeOnTheScreen();
  expect(useHubStore.getState().hubUrl).toBe(hub.url);

  hub.reachable = true;
  fireEvent.press(screen.getByText('Check and use'));
  await waitFor(() => expect(useHubStore.getState().hubUrl).toBe('http://other:7420'));
});

test('a computer where agents work changes its hub only after a yes', async () => {
  hub.answer('get', '/settings', { alertsEnabled: true, wakeEnabled: true, updatedAt: '' });
  await openApp(hub, '/hub');
  const state = { ...(desktopState as DesktopState), node: true, agent: true };
  act(() => useDesktopStore.setState({ state }));
  fireEvent.press(await screen.findByRole('button', { name: /^Address, / }));
  fireEvent.changeText(await screen.findByLabelText('Hub address'), 'other');
  const question = () => within(screen.getByTestId('confirm-sheet'));
  for (const [answer, address] of [
    ['Cancel', hub.url],
    ['Change hub', 'http://other:7420'],
  ] as const) {
    fireEvent.press(screen.getByText('Check and use'));
    expect(await screen.findByText('Use another hub?')).toBeOnTheScreen();
    fireEvent.press(question().getByText(answer));
    await waitFor(() => expect(screen.queryByText('Use another hub?')).not.toBeOnTheScreen());
    await waitFor(() => expect(useHubStore.getState().hubUrl).toBe(address));
  }
  act(() => useDesktopStore.setState({ state: undefined }));
});
