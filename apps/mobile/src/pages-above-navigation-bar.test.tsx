import { act } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';
import { StyleSheet, type StyleProp, type ViewStyle } from 'react-native';

import { useHubStore } from '@/hub/hub-store';
import { installFakeHub } from '@/testing/fake-hub';
import { startApp } from '@/testing/open-app';

const navigationBar = 48;

jest.mock('react-native-safe-area-context', () => ({
  ...jest.requireActual<object>('react-native-safe-area-context'),
  useSafeAreaInsets: () => ({ top: 24, bottom: 48, left: 0, right: 0 }),
}));

const hub = installFakeHub();

beforeEach(() => {
  hub.answer('get', '/settings', {
    alertsEnabled: true,
    wakeEnabled: true,
    updatedAt: '2026-01-02T03:04:05Z',
  });
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/devices/{deviceId}/bark', { state: 'off', mirrored: false });
  hub.answer('get', '/me', {
    deviceId: 'n8',
    deviceName: 'phone',
    displayName: 'Someone',
    hubId: '0199a1b2-0000-7000-8000-000000000001',
    login: 'someone@example.com',
  });
  hub.answer('get', '/hub/status', {
    version: '1.4.0',
    startedAt: '2026-01-02T03:04:05Z',
    database: { sizeBytes: 1, connections: 1, mostConnections: 10, largestTables: [] },
    computers: [],
    devices: [],
    push: [],
    text: '',
  });
  act(() => useHubStore.getState().saveHubUrl(hub.url));
});

function roomsBelow(content: string) {
  const rooms: unknown[] = [];
  for (let view = screen.getByText(content).parent; view; view = view.parent) {
    const { style } = view.props as { style?: StyleProp<ViewStyle> };
    if (typeof view.type === 'string') {
      rooms.push(StyleSheet.flatten([style])?.paddingBottom);
    }
  }
  return rooms;
}

test.each([
  ['/settings', 'Change Hub Address'],
  ['/services', 'Get Bark'],
  ['/hub', 'This hub'],
])('%s ends above the navigation bar of the phone', async (path, content) => {
  await startApp(path);
  expect(await screen.findByText(content)).toBeOnTheScreen();
  expect(roomsBelow(content)).toContain(navigationBar);
});
