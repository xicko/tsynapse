import { act, fireEvent, waitFor, within } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { useHubStore } from '@/hub/hub-store';
import { tabs } from '@/navigation/tabs';
import { storage, storageKeys } from '@/storage/storage';
import { answerConnect } from '@/testing/answer-connect';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { FakeSocket } from '@/testing/fake-socket';
import { createGate } from '@/testing/gate';
import { startApp } from '@/testing/open-app';

const hub = installFakeHub();

const settings = { alertsEnabled: true, wakeEnabled: true, updatedAt: '2026-01-02T03:04:05Z' };

beforeEach(() => {
  answerConnect(hub);
  hub.answer('get', '/devices', { items: [] });
});

const useSavedHub = () => act(() => useHubStore.getState().saveHubUrl(hub.url));
const enterAddress = (address: string) => {
  fireEvent.changeText(screen.getByLabelText('Hub address'), address);
  fireEvent.press(screen.getByRole('button', { name: 'Connect' }));
};

describe('the first run', () => {
  test('asks for the hub, then opens the devices', async () => {
    const app = await startApp();
    enterAddress('hub.test');
    expect(await screen.findByText('No devices yet')).toBeOnTheScreen();
    expect(app.getPathname()).toBe('/devices');
    expect(storage.getString(storageKeys.hubUrl)).toBe(hub.url);
  });

  test.each([
    ['/settings', 'What rings, and how loud'],
    ['/storage', 'No files yet'],
  ])('%s waits for a hub and then opens', async (path, content) => {
    hub.answer('get', '/file-entries', { items: [] });
    const app = await startApp(path);
    expect(screen.getByText('Connect to your hub')).toBeOnTheScreen();
    expect(FakeSocket.opened).toHaveLength(0);
    enterAddress('hub.test');
    expect((await screen.findAllByText(content)).length).toBeGreaterThan(0);
    expect(app.getPathname()).toBe(path);
  });

  test('keeps the address and explains a mistake, then accepts the next try', async () => {
    await startApp();
    const searched = hub.requests.length;
    enterAddress('');
    expect(screen.getByText('Enter the address of your hub.')).toBeOnTheScreen();
    expect(hub.requests).toHaveLength(searched);

    hub.reachable = false;
    enterAddress('hub.test');
    expect(await screen.findByText(/did not answer/)).toBeOnTheScreen();
    expect(screen.getByDisplayValue('hub.test')).toBeOnTheScreen();
    expect(useHubStore.getState().hubUrl).toBeNull();

    hub.reachable = true;
    fireEvent.press(screen.getByRole('button', { name: 'Connect' }));
    expect(await screen.findByText('No devices yet')).toBeOnTheScreen();
  });

  test('an answer to an address that was changed meanwhile is not used', async () => {
    const slow = createGate();
    hub.answer('get', '/settings', async () => {
      await slow.pass();
      return settings;
    });
    await startApp();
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
    const app = await startApp();
    expect(app.getPathname()).toBe('/devices');
    expect(screen.queryByText('Connect to your hub')).toBeNull();
  });

  test('every page opens from the bar and says which one is open', async () => {
    const app = await startApp();
    const bar = () => within(screen.getByTestId('tab-list'));
    for (const { name, title } of tabs) {
      fireEvent.press(bar().getByRole('tab', { name: title }));
      await waitFor(() => expect(app.getPathname()).toBe(`/${name}`));
      expect(bar().getByRole('tab', { name: title })).toBeSelected();
      expect(bar().getAllByRole('tab', { selected: true })).toHaveLength(1);
    }
  });

  test('settings go back to where they were opened, also from a direct link', async () => {
    const app = await startApp('/settings');
    fireEvent.press(screen.getByRole('button', { name: 'Back' }));
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
    fireEvent.press(screen.getByRole('button', { name: 'Settings' }));
    await waitFor(() => expect(app.getPathname()).toBe('/settings'));
  });

  test('the address of the page that held the computers leads to the devices', async () => {
    const app = await startApp('/nodes');
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
    expect(screen.getByRole('tab', { name: 'Devices' })).toBeSelected();
  });

  test('an unknown link offers a way out', async () => {
    const app = await startApp('/nothing/here');
    fireEvent.press(await screen.findByRole('button', { name: 'Go to devices' }));
    await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  });

  test('changing the hub drops the old socket and everything the old hub said', async () => {
    hub.answer('get', '/devices', { items: [createDevice({ displayName: 'old computer' })] });
    await startApp();
    expect(await screen.findByText('old computer')).toBeOnTheScreen();
    const oldSocket = FakeSocket.opened.at(-1);
    hub.answer('get', '/devices', () => new Promise<never>(() => undefined));
    act(() => useHubStore.getState().saveHubUrl('http://other.test:7420'));
    await waitFor(() => expect(screen.queryByText('old computer')).not.toBeOnTheScreen());
    expect(screen.getByLabelText('Fetching devices…')).toBeOnTheScreen();
    expect(oldSocket?.closed).toBe(true);
    expect(FakeSocket.opened.at(-1)?.url).toBe('ws://other.test:7420/api/v1/events');
  });
});
