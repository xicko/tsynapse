import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Platform } from 'react-native';

import type { DesktopShell } from '@/desktop/desktop-shell';
import * as desktop from '@/desktop/shell';
import { rememberPlace } from '@/hub/hub-places';
import { useHubStore } from '@/hub/hub-store';
import { answerConnect } from '@/testing/answer-connect';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderInApp } from '@/testing/render-in-app';

import { ConnectScreen } from './connect-screen';

const hub = installFakeHub();
const settings = { alertsEnabled: true, wakeEnabled: true, updatedAt: '2026-01-02T03:04:05Z' };
const hubUrl = () => useHubStore.getState().hubUrl;

function serveFrom(origin: string) {
  jest.replaceProperty(Platform, 'OS', 'web');
  Object.assign(globalThis, { location: { origin } });
}

afterEach(() => {
  jest.useRealTimers();
  jest.restoreAllMocks();
  Reflect.deleteProperty(globalThis, 'location');
});

test('a page that a hub serves uses that hub without asking', async () => {
  serveFrom(hub.url);
  hub.answer('get', '/settings', settings);
  renderInApp(<ConnectScreen />);
  expect(screen.getByText('Looking for the hub…')).toBeOnTheScreen();
  await waitFor(() => expect(hubUrl()).toBe(hub.url));
});

test('a page that something else serves asks, and says where the hub opens instead', async () => {
  serveFrom('http://localhost:8081');
  hub.reachable = false;
  renderInApp(<ConnectScreen />);
  fireEvent.changeText(await screen.findByLabelText('Hub address'), 'hub.test');
  expect(hubUrl()).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Connect' }));
  expect(
    await screen.findByText(/Or open http:\/\/hub\.test(:\d+)? in a browser\.$/),
  ).toBeOnTheScreen();
});

describe('the desktop app', () => {
  function startWith(findHubs: DesktopShell['findHubs'], origin = 'tauri://localhost') {
    serveFrom(origin);
    jest.spyOn(desktop, 'findShell').mockReturnValue({ findHubs } as DesktopShell);
    return renderInApp(<ConnectScreen />);
  }

  test.each(['tauri://localhost', 'http://tauri.localhost'])(
    'on %s looks for the hub, and the field can be used meanwhile',
    (origin) => {
      startWith(() => new Promise(() => undefined), origin);
      expect(screen.getByText('Looking for your hub on the tailnet…')).toBeOnTheScreen();
      expect(screen.getByLabelText('Hub address')).toBeOnTheScreen();
      expect(hub.requests).toHaveLength(0);
    },
  );

  test('connects to the hub it found with one press', async () => {
    answerConnect(hub);
    startWith(() => Promise.resolve([{ name: 'attic', address: hub.url }]));
    fireEvent.press(await screen.findByRole('button', { name: /^Connect to attic/ }));
    expect(hubUrl()).toBeNull();
    await waitFor(() => expect(hubUrl()).toBe(hub.url));
  });

  test('says why a hub it found does not take this device', async () => {
    hub.fail('get', '/settings', 403, { detail: 'not on the list' });
    startWith(() =>
      Promise.resolve([
        { name: 'attic', address: hub.url },
        { name: 'cellar', address: 'http://cellar.test:7420' },
      ]),
    );
    expect(await screen.findByRole('button', { name: /^Connect to cellar/ })).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: /^Connect to attic/ }));
    expect(await screen.findByText(/refused this device: not on the list/)).toBeOnTheScreen();
    expect(hubUrl()).toBeNull();
  });

  test('shows which of the hubs it asks, and lets nobody ask the other one meanwhile', async () => {
    const slow = createGate();
    answerConnect(hub);
    hub.answer('get', '/settings', async () => {
      await slow.pass();
      return settings;
    });
    startWith(() =>
      Promise.resolve([
        { name: 'attic', address: hub.url },
        { name: 'cellar', address: 'http://cellar.test:7420' },
      ]),
    );
    const attic = await screen.findByRole('button', { name: /^Connect to attic/ });
    const cellar = screen.getByRole('button', { name: /^Connect to cellar/ });
    fireEvent.press(attic);
    await waitFor(() => expect(attic).toBeBusy());
    expect(cellar).not.toBeBusy();
    expect(cellar).toBeDisabled();
    slow.open();
    await waitFor(() => expect(hubUrl()).toBe(hub.url));
  });

  test('only shows the field when nothing was found or the search failed', async () => {
    startWith(() => Promise.reject(new Error('Tailscale is off')));
    await waitFor(() => expect(screen.queryByText(/Looking for your hub/)).not.toBeOnTheScreen());
    expect(screen.queryByRole('button', { name: /^Connect to/ })).toBeNull();
    expect(screen.getByLabelText('Hub address')).toBeOnTheScreen();
  });

  test('looks again until it finds one, such as after Tailscale was turned on', async () => {
    jest.useFakeTimers();
    const attic = { name: 'attic', address: hub.url };
    const findHubs = jest.fn(() => Promise.reject<readonly (typeof attic)[]>(new Error('off')));
    const view = startWith(findHubs);
    await act(() => jest.advanceTimersByTimeAsync(5_500));
    expect(findHubs).toHaveBeenCalledTimes(2);
    expect(screen.queryByRole('button', { name: /^Connect to/ })).toBeNull();
    findHubs.mockResolvedValue([attic]);
    await act(() => jest.advanceTimersByTimeAsync(5_500));
    expect(screen.getByRole('button', { name: /^Connect to attic/ })).toBeOnTheScreen();
    await act(() => jest.advanceTimersByTimeAsync(20_000));
    expect(findHubs).toHaveBeenCalledTimes(3);
    view.unmount();
  });
});

test('a phone that has the work of a hub but no address asks before it goes along', async () => {
  answerConnect(hub);
  rememberPlace('http://first.test:7420', 'hub-1');
  renderInApp(<ConnectScreen />);
  fireEvent.changeText(screen.getByLabelText('Hub address'), hub.url);
  fireEvent.press(screen.getByRole('button', { name: 'Connect' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Yes, take all along' }));
  await waitFor(() => expect(hubUrl()).toBe(hub.url));
});

test('leaving during the check saves nothing', async () => {
  const slow = createGate();
  hub.answer('get', '/settings', async () => {
    await slow.pass();
    return settings;
  });
  const view = renderInApp(<ConnectScreen />);
  fireEvent.changeText(screen.getByLabelText('Hub address'), 'hub.test');
  fireEvent.press(screen.getByRole('button', { name: 'Connect' }));
  await waitFor(() => expect(slow.wasReached()).toBe(true));
  view.unmount();
  slow.open();
  await hub.untilQuiet();
  expect(hubUrl()).toBeNull();
});
