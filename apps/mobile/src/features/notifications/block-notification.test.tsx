import type { Notification } from '@tsynapse/api';
import { fireEvent, screen } from '@testing-library/react-native';

import { installFakeHub, json } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const id = '0198c1a2-0000-7000-8000-000000000007';
const channel = { channelId: 'weather_daily', channelName: 'Daily forecast' };
const forecast: Notification = {
  id,
  deviceId: 'phone',
  platform: 'android',
  appId: 'com.example.weather',
  appName: 'Weather',
  title: 'Sampletown',
  body: '14° and rain',
  postedAt: '2026-01-02T03:04:05Z',
};
const press = (name: string) => fireEvent.press(screen.getByRole('button', { name }));
const choose = (name: string) => fireEvent.press(screen.getByRole('radio', { name }));

beforeEach(() => {
  jest.useFakeTimers();
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/notifications', { items: [] });
});

afterEach(() => jest.useRealTimers());

async function open(notification: Notification) {
  hub.answer('get', '/notifications/{notificationId}', notification);
  await openApp(hub, `/notifications?open=${id}`);
  await screen.findByText('14° and rain');
}

test('starts a rule for the app of a notification without a channel', async () => {
  await open(forecast);
  press('Block this app');
  expect(await screen.findByDisplayValue('com.example.weather')).toBeOnTheScreen();
  expect(screen.getByRole('radio', { name: 'App' })).toBeChecked();
  expect(screen.queryByRole('radio', { name: 'Kind' })).toBeNull();
});

test('blocks only the kind of a notification, and offers its whole app, too', async () => {
  hub.respond('post', '/notification-rules', () => json(201, {}));
  await open({ ...forecast, ...channel });
  expect(screen.getByText('Kind: Daily forecast')).toBeOnTheScreen();
  press('Block this kind');
  expect(await screen.findByRole('radio', { name: 'Kind' })).toBeChecked();
  choose('App');
  expect(screen.getByDisplayValue('com.example.weather')).toBeOnTheScreen();
  choose('Kind');
  choose('Only collect');
  press('Add');
  expect(await screen.findByText('Rule added')).toBeOnTheScreen();
  expect(hub.requests.find(({ method }) => method === 'POST')?.body).toEqual({
    kind: 'channel',
    pattern: 'com.example.weather',
    onlyCollects: true,
    ...channel,
  });
});
