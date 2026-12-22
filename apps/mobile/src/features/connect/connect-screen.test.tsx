import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Platform } from 'react-native';

import type { DesktopShell } from '@/desktop/desktop-shell';
import * as desktop from '@/desktop/shell';
import { useHubStore } from '@/hub/hub-store';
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

test('a page that something else serves asks, and names the setting that lets it in', async () => {
  serveFrom('http://localhost:8081');
  hub.reachable = false;
  renderInApp(<ConnectScreen />);
  fireEvent.changeText(await screen.findByLabelText('Hub address'), 'hub.test');
  expect(hubUrl()).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Connect' }));
  expect(
    await screen.findByText(/must list http:\/\/localhost:8081 in TSYN_ALLOWED_ORIGINS/),
  ).toBeOnTheScreen();
});

test.each(['tauri://localhost', 'http://tauri.localhost'])(
  'the desktop app on %s asks',
  (origin) => {
    serveFrom(origin);
    jest.spyOn(desktop, 'findShell').mockReturnValue({} as DesktopShell);
    renderInApp(<ConnectScreen />);
    expect(screen.getByLabelText('Hub address')).toBeOnTheScreen();
    expect(hub.requests).toHaveLength(0);
  },
);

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
  await act(() => new Promise((resolve) => setTimeout(resolve, 20)));
  expect(hubUrl()).toBeNull();
});
