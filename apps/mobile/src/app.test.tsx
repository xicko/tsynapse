import { act, fireEvent, waitFor } from '@testing-library/react-native';
import { renderRouter, screen } from 'expo-router/testing-library';

import { useHubStore } from '@/hub/hub-store';
import { tabs } from '@/navigation/tabs';
import { storage, storageKeys } from '@/storage/storage';
import { installFakeHub } from '@/testing/fake-hub';
import { FakeSocket } from '@/testing/fake-socket';
import { createGate } from '@/testing/gate';

const hub = installFakeHub();
const settings = { alertsEnabled: true, wakeEnabled: true, updatedAt: '2026-01-02T03:04:05Z' };
const node = {
  id: 'node-1',
  os: 'linux',
  arch: 'amd64',
  version: '0.1.0',
  capabilities: [],
  withheldCapabilities: [],
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
};

beforeEach(() => hub.answer('get', '/settings', settings));

async function openApp(initialUrl = '/') {
  const app = renderRouter('./src/app', { initialUrl });
  await act(() => jest.advanceTimersByTimeAsync(100));
  return app;
}

const useSavedHub = () => act(() => useHubStore.getState().saveHubUrl(hub.url));
const enterAddress = (address: string) => {
  fireEvent.changeText(screen.getByLabelText('Hub address'), address);
  fireEvent.press(screen.getByRole('button', { name: 'Connect' }));
};

describe('the first run', () => {
  test('asks for the hub, then opens the devices', async () => {
    const app = await openApp();
    enterAddress('hub.test');
    expect(await screen.findByText('Devices: not here yet')).toBeOnTheScreen();
    expect(app.getPathname()).toBe('/devices');
    expect(storage.getString(storageKeys.hubUrl)).toBe(hub.url);
  });

  test.each([
    ['/settings', 'Wake-on-LAN'],
    ['/nodes', 'No computers yet'],
    ['/storage', 'Storage: not here yet'],
  ])('%s waits for a hub and then opens', async (path, content) => {
    hub.answer('get', '/nodes', { items: [] });
    const app = await openApp(path);
    expect(screen.getByText('Connect to your hub')).toBeOnTheScreen();
    expect(FakeSocket.opened).toHaveLength(0);
    enterAddress('hub.test');
    expect((await screen.findAllByText(content)).length).toBeGreaterThan(0);
    expect(app.getPathname()).toBe(path);
  });

  test('keeps the address and explains a mistake, then accepts the next try', async () => {
    await openApp();
    enterAddress('');
    expect(screen.getByText('Enter the address of your hub.')).toBeOnTheScreen();
    expect(hub.requests).toHaveLength(0);

    hub.reachable = false;
    enterAddress('hub.test');
    expect(await screen.findByText(/did not answer/)).toBeOnTheScreen();
    expect(screen.getByDisplayValue('hub.test')).toBeOnTheScreen();
    expect(useHubStore.getState().hubUrl).toBeNull();

    hub.reachable = true;
    fireEvent.press(screen.getByRole('button', { name: 'Connect' }));
    expect(await screen.findByText('Devices: not here yet')).toBeOnTheScreen();
  });

  test('an answer to an address that was changed meanwhile is not used', async () => {
    const slow = createGate();
    hub.answer('get', '/settings', async () => {
      await slow.pass();
      return settings;
    });
    await openApp();
    enterAddress('first.test');
    await waitFor(() => expect(slow.wasReached()).toBe(true));
    expect(screen.getByRole('button', { name: 'Checking…' })).toBeDisabled();
    fireEvent.changeText(screen.getByLabelText('Hub address'), 'second.test');
    expect(screen.getByRole('button', { name: 'Connect' })).toBeEnabled();
    slow.open();
    await act(() => jest.advanceTimersByTimeAsync(1_000));
    expect(useHubStore.getState().hubUrl).toBeNull();
    expect(screen.queryByRole('alert')).toBeNull();
  });
});

describe('with a hub', () => {
  beforeEach(useSavedHub);

  test('the first screen does not open again', async () => {
    const app = await openApp();
    expect(app.getPathname()).toBe('/devices');
    expect(screen.queryByText('Connect to your hub')).toBeNull();
  });

  test('every tab opens from the bar and says which one is open', async () => {
    const app = await openApp();
    for (const { name, title } of tabs) {
      fireEvent.press(screen.getByRole('tab', { name: title }));
      await waitFor(() => expect(app.getPathname()).toBe(`/${name}`));
      expect(screen.getByRole('tab', { name: title })).toBeSelected();
      expect(screen.getAllByRole('tab', { selected: true })).toHaveLength(1);
    }
  });

  test('settings go back to where they were opened, also from a direct link', async () => {
    const app = await openApp('/settings');
    fireEvent.press(screen.getByRole('button', { name: 'Back' }));
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
    fireEvent.press(screen.getByRole('button', { name: 'Settings' }));
    await waitFor(() => expect(app.getPathname()).toBe('/settings'));
    fireEvent.press(screen.getByRole('button', { name: 'Computers' }));
    await waitFor(() => expect(app.getPathname()).toBe('/nodes'));
    fireEvent.press(screen.getAllByRole('button', { name: 'Back' }).at(-1) ?? screen.root);
    await waitFor(() => expect(app.getPathname()).toBe('/settings'));
  });

  test('an unknown link offers a way out', async () => {
    const app = await openApp('/nothing/here');
    fireEvent.press(await screen.findByRole('button', { name: 'Go to devices' }));
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  });

  test('changing the hub drops the old socket and everything the old hub said', async () => {
    hub.answer('get', '/nodes', { items: [{ ...node, name: 'old computer' }] });
    await openApp('/nodes');
    expect(await screen.findByText('old computer')).toBeOnTheScreen();
    const oldSocket = FakeSocket.opened.at(-1);
    hub.answer('get', '/nodes', () => new Promise<never>(() => undefined));
    act(() => useHubStore.getState().saveHubUrl('http://other.test:7420'));
    await waitFor(() => expect(screen.queryByText('old computer')).toBeNull());
    expect(screen.getByText('Loading computers…')).toBeOnTheScreen();
    expect(oldSocket?.closed).toBe(true);
    expect(FakeSocket.opened.at(-1)?.url).toBe('ws://other.test:7420/api/v1/events');
  });
});
