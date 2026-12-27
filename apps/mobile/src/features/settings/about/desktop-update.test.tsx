import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import type { DesktopState } from '@/desktop/desktop-shell';
import { useDesktopStore } from '@/desktop/desktop-store';
import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';
import { renderWithHub } from '@/testing/render-with-hub';

import { DesktopVersion } from './desktop-update';

jest.mock('@/desktop/shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const hub = installFakeHub();
const shell = installFakeShell();
const own = '2026-12-22-0123456789ab';
const next = '2026-12-23-ba9876543210';
const byItself = () => screen.queryByRole('switch', { name: 'Update by itself' });

function Shown() {
  const state = useDesktopStore((store) => store.state);
  return state ? <DesktopVersion shell={shell.calls} state={state} /> : null;
}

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

async function open(state: Partial<DesktopState>) {
  renderWithHub(hub, <Shown />);
  await shell.show({ updates: true, system: 'macos', ...state });
}

beforeEach(() => hubRuns(next));

test('the app says that it is older than the hub, and installs with one press', async () => {
  await open({ update: { step: 'ready', release: next, reason: 'the window is open' } });
  expect(await screen.findByText('This app is older than the hub.')).toBeOnTheScreen();
  expect(screen.getByText(`This app: ${own}`)).toBeOnTheScreen();
  expect(
    screen.getByText(`Version ${next} is ready and waits: the window is open.`),
  ).toBeOnTheScreen();
  fireEvent.press(screen.getByText('Install and start again'));
  await waitFor(() => expect(shell.calls.installUpdate).toHaveBeenCalledTimes(1));
  await shell.show({ update: { step: 'downloading', release: next, percent: 40 } });
  expect(screen.getByText(`Version ${next} is downloading, 40%.`)).toBeOnTheScreen();
  const install = screen.getByRole('button', { name: 'Install and start again' });
  expect(install).toBeBusy();
  expect(install).toBeDisabled();
});

test('a hub without an app for this system says how to get one', async () => {
  await open({ system: 'linux', update: { step: 'nothing-newer' } });
  expect(await screen.findByText('The hub has no newer app for this system.')).toBeOnTheScreen();
  expect(screen.getByText('This app is older than the hub.')).toBeOnTheScreen();
  fireEvent.press(screen.getByText('Look for an update'));
  await waitFor(() => expect(shell.calls.checkForUpdate).toHaveBeenCalledTimes(1));
});

test('a Mac takes it for normal that its app comes later than the rest', async () => {
  for (const version of [next, own.replace(/\w{12}$/, 'ba9876543210')]) {
    hubRuns(version);
    await open({ update: { step: 'nothing-newer' } });
    expect(await screen.findByText(`Hub: ${version}`)).toBeOnTheScreen();
    expect(screen.getByText(/newest app for a Mac that the hub has/)).toBeOnTheScreen();
    expect(screen.queryByText(/older than the hub|not the same version|no newer/)).toBeNull();
    screen.unmount();
  }
});

test('the same version needs no words, and a failed one says why', async () => {
  hubRuns(own);
  await open({ update: { step: 'nothing-newer' } });
  expect(await screen.findByText(`Hub: ${own}`)).toBeOnTheScreen();
  expect(screen.queryByText(/older|no newer|newest/)).toBeNull();
  await shell.show({ update: { step: 'failed', release: next, reason: 'it did not start' } });
  expect(
    screen.getByText(`Version ${next} was not installed: it did not start.`),
  ).toBeOnTheScreen();
  expect(screen.getByText('Install and start again')).toBeOnTheScreen();
});

test('the switch is there where the app can go back to the version before', async () => {
  await open({});
  expect(byItself()).toBeChecked();
  fireEvent.press(screen.getByRole('switch', { name: 'Update by itself' }));
  await waitFor(() => expect(shell.calls.setUpdateByItself).toHaveBeenCalledWith(false));
  await shell.show({ system: 'windows' });
  expect(byItself()).toBeNull();
  expect(screen.getByText('Look for an update')).toBeOnTheScreen();
});

test('a copy without the key for updates offers none and says what to do', async () => {
  await open({ updates: false });
  expect(await screen.findByText(/^This copy cannot update itself/)).toBeOnTheScreen();
  expect(screen.queryByRole('button')).toBeNull();
  expect(byItself()).toBeNull();
});
