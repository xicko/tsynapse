import { act } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';
import type * as React from 'react';
import { StyleSheet, type StyleProp, type ViewStyle } from 'react-native';
import type * as SafeArea from 'react-native-safe-area-context';

import { useHubStore } from '@/hub/hub-store';
import { installFakeHub } from '@/testing/fake-hub';
import { startApp } from '@/testing/open-app';

const navigationBar = 48;

jest.mock('react-native-safe-area-context', () => {
  const { createElement } = jest.requireActual<typeof React>('react');
  const actual = jest.requireActual<typeof SafeArea>('react-native-safe-area-context');
  const initialMetrics = {
    frame: { x: 0, y: 0, width: 412, height: 915 },
    insets: { top: 24, bottom: 48, left: 0, right: 0 },
  };
  return {
    ...actual,
    SafeAreaProvider: (props: SafeArea.SafeAreaProviderProps) =>
      createElement(actual.SafeAreaProvider, { ...props, initialMetrics }),
  };
});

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
  hub.answer('get', '/jobs', { items: [] });
  hub.answer('get', '/notification-rules', { items: [] });
  act(() => useHubStore.getState().saveHubUrl(hub.url));
});

function stylesAround(view: ReturnType<typeof screen.getByText>) {
  const styles: ViewStyle[] = [];
  for (let around = view.parent; around; around = around.parent) {
    const { style } = around.props as { style?: StyleProp<ViewStyle> };
    if (typeof around.type === 'string') styles.push(StyleSheet.flatten([style]) ?? {});
  }
  return styles;
}

test.each([
  ['/settings/this-device', 'Bottom bar'],
  ['/services', 'Get Bark'],
  ['/hub', 'This hub'],
])('%s ends above the navigation bar of the phone', async (path, content) => {
  await startApp(path);
  expect(await screen.findByText(content)).toBeOnTheScreen();
  const styles = stylesAround(screen.getByText(content));
  expect(styles.map(({ paddingBottom }) => paddingBottom)).toContain(navigationBar);
});

test.each([
  ['/notifications/blocked', 'Add a rule', 24 + navigationBar],
  ['/crons', 'New job', 24],
])('the floating button of %s stands above the bar below it', async (path, name, room) => {
  await startApp(path);
  const button = await screen.findByRole('button', { name });
  const place = stylesAround(button).find(({ position }) => position === 'absolute');
  expect(place?.bottom).toBe(room);
});
