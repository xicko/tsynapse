import type { Device, Node } from '@tsynapse/api';
import {
  act,
  fireEvent,
  screen,
  waitFor,
  waitForElementToBeRemoved,
  within,
} from '@testing-library/react-native';

import { useRemoteStore } from '@/features/remote/remote-store';
import { useHubStore } from '@/hub/hub-store';

import { createDevice } from './device-fixture';
import type { FakeHub } from './fake-hub';
import { openApp } from './open-app';

export const phone = createDevice({ config: { adbPort: 5555 } });
export const tablet = createDevice({
  id: 'tablet',
  addresses: ['192.0.2.20'],
  config: { adbPort: 40_123 },
});

export const adbNode: Node = {
  id: 'desk',
  name: 'desk.example.ts.net',
  displayName: 'desk',
  os: 'linux',
  arch: 'amd64',
  version: '0.1.0',
  capabilities: ['adb'],
  withheldCapabilities: [],
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
};

export function answerAsConnected(hub: FakeHub, devices: readonly Device[] = [phone, tablet]) {
  hub.answer('get', '/devices', { items: devices });
  hub.answer('get', '/nodes', { items: [adbNode] });
  hub.answer('get', '/terminals', { items: [] });
  hub.answer('post', '/adb/cable-checks', { items: [] });
  hub.answer('get', '/adb/connections', {
    items: devices.map(({ id }) => ({
      deviceId: id,
      nodeId: adbNode.id,
      serial: `${id}:5555`,
      state: 'device' as const,
    })),
  });
}

export function pressTab(name: string) {
  fireEvent.press(screen.getByRole('tab', { name }), { preventDefault: () => undefined });
}

export function rememberPhone(hub: FakeHub, deviceId: string) {
  act(() => {
    useHubStore.getState().saveHubUrl(hub.url);
    useRemoteStore.getState().selectDevice(deviceId);
  });
}

export const headerOf = ({ displayName }: Pick<Device, 'displayName'>) =>
  new RegExp(`^Device: ${displayName}, `);

export async function openShellTab(hub: FakeHub, section: 'Terminal' | 'Actions' | 'Tools') {
  rememberPhone(hub, phone.id);
  const app = await openApp(hub, '/shell');
  await screen.findByRole('tab', { name: 'Terminal' });
  pressTab(section);
  return app;
}

export async function leaveShell(app: Awaited<ReturnType<typeof openApp>>) {
  fireEvent.press(screen.getByLabelText('Back'));
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
}

export async function openShellAgain({ displayName }: Pick<Device, 'displayName'> = phone) {
  fireEvent.press(await screen.findByRole('button', { name: `Phone control of ${displayName}` }));
}

export async function closeSheet(id: string) {
  fireEvent.press(within(screen.getByTestId(id)).getByRole('button', { name: 'Close' }));
  await waitForElementToBeRemoved(() => screen.queryByTestId(id));
}

export async function selectDevice(from: Device, to: Device) {
  fireEvent.press(screen.getByRole('button', { name: headerOf(from) }));
  const menu = within(await screen.findByTestId('menu-sheet'));
  fireEvent.press(menu.getByRole('button', { name: new RegExp(`^${to.displayName}`) }));
  await waitForElementToBeRemoved(() => screen.queryByTestId('menu-sheet'));
  expect(screen.getByRole('button', { name: headerOf(to) })).toBeOnTheScreen();
}
