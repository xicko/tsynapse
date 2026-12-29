import type { UnopenedKind } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, json } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { undoRemoval, untilRemoved } from '@/testing/removal';

const hub = installFakeHub();
let kinds: UnopenedKind[] = [];

const forecast: UnopenedKind = {
  platform: 'android',
  appId: 'com.example.weather',
  appName: 'Weather',
  channelId: 'daily',
  channelName: 'Every morning',
  deviceIds: ['phone'],
  came: 42,
  rang: 40,
  swiped: 41,
  taken: 1,
  example: 'Sampletown 14°, rain',
};
const player: UnopenedKind = {
  platform: 'android',
  appId: 'com.example.player',
  deviceIds: ['tablet'],
  came: 6,
  rang: 0,
  swiped: 6,
  taken: 0,
};

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const sent = () =>
  hub.requests
    .filter(({ method, path }) => method !== 'GET' && /unopened|rules/.test(path))
    .map(({ method, body }) => [method, body]);

beforeEach(() => {
  jest.useFakeTimers();
  kinds = [forecast, player];
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'phone', displayName: 'My phone' }),
      createDevice({ id: 'tablet', displayName: 'Tablet' }),
    ],
  });
  hub.answer('get', '/notifications', { items: [] });
  hub.answer('get', '/unopened-notification-kinds', () => ({ days: 30, items: kinds }));
  hub.answer('post', '/notification-rules', () => {
    kinds = [player];
    return { id: '1', kind: 'channel', pattern: 'x', createdAt: '2026-01-02T03:04:05Z' };
  });
  hub.respond('put', '/unopened-notification-kinds/kept', () => {
    kinds = [player];
    return new Response(null, { status: 204 });
  });
});

afterEach(() => jest.useRealTimers());

async function openPage() {
  await openApp(hub, '/notifications/never-opened');
  await screen.findByText('Every morning');
}

test('the filter leads to what comes often, with its counts and where', async () => {
  await openApp(hub, '/notifications');
  fireEvent.press(await screen.findByRole('button', { name: 'Filter' }));
  fireEvent.press(await screen.findByRole('button', { name: 'Often, and never opened' }));
  await waitFor(() => expect(screen).toHavePathname('/notifications/never-opened'));
  expect(await screen.findByText('Weather · My phone')).toBeOnTheScreen();
  expect(screen.getByText('Came 42 times, rang 40 times, swiped away 41 times')).toBeOnTheScreen();
  expect(screen.getByText('Sampletown 14°, rain')).toBeOnTheScreen();
  expect(screen.getByText('Came 6 times, swiped away 6 times')).toBeOnTheScreen();
});

test('one press blocks the kind, and says how often it came', async () => {
  await openPage();
  fireEvent.press(button('Block Every morning'));
  expect(
    await screen.findByText('Every morning is blocked. It came 42 times in 30 days.'),
  ).toBeOnTheScreen();
  expect(screen.queryByText('Weather · My phone')).toBeNull();
  await untilRemoved();
  await waitFor(() =>
    expect(sent()).toEqual([
      [
        'POST',
        {
          kind: 'channel',
          pattern: 'com.example.weather',
          channelId: 'daily',
          channelName: 'Every morning',
        },
      ],
    ]),
  );
});

test('Undo blocks nothing', async () => {
  await openPage();
  fireEvent.press(button('Block com.example.player'));
  await waitFor(() => expect(screen.queryByText('com.example.player')).not.toBeOnTheScreen());
  await undoRemoval();
  expect(await screen.findByText('com.example.player')).toBeOnTheScreen();
  expect(sent()).toEqual([]);
});

test.each([
  [
    /^Only collect/,
    'POST',
    {
      kind: 'channel',
      pattern: 'com.example.weather',
      channelId: 'daily',
      channelName: 'Every morning',
      onlyCollects: true,
    },
  ],
  [
    /^I want these/,
    'PUT',
    { platform: 'android', appId: 'com.example.weather', channelId: 'daily' },
  ],
])('the menu offers %s', async (choice, method, body) => {
  await openPage();
  fireEvent.press(button('More for Every morning'));
  fireEvent.press(await screen.findByRole('button', { name: choice }));
  await untilRemoved();
  await untilRemoved();
  await waitFor(() => expect(sent()).toEqual([[method, body]]));
});

test.each([
  [
    /^Block/,
    'POST',
    { kind: 'channel', pattern: 'com.example.weather', channelName: 'Every morning' },
  ],
  [/^I want these/, 'PUT', { platform: 'android', appId: 'com.example.weather' }],
])('for a word, %s names the text', async (choice, method, body) => {
  kinds = [{ ...forecast, withText: 'Sampletown' }, forecast];
  await openPage();
  const name = '“Sampletown” in Every morning';
  if (method === 'PUT') {
    fireEvent.press(button(`More for ${name}`));
    fireEvent.press(await screen.findByRole('button', { name: choice }));
    await untilRemoved();
  } else {
    fireEvent.press(button(`Block ${name}`));
  }
  await untilRemoved();
  await waitFor(() =>
    expect(sent()).toEqual([[method, { ...body, channelId: 'daily', withText: 'Sampletown' }]]),
  );
});

test('a refused rule brings the kind back', async () => {
  hub.respond('post', '/notification-rules', () => json(422, { detail: 'the rule is not valid' }));
  await openPage();
  fireEvent.press(button('Block Every morning'));
  await untilRemoved();
  expect(await screen.findByText('Rule not added')).toBeOnTheScreen();
  expect(await screen.findByText('Weather · My phone')).toBeOnTheScreen();
});

test('says when nothing is left', async () => {
  kinds = [];
  await openApp(hub, '/notifications/never-opened');
  expect(await screen.findByText('Nothing comes often without being opened')).toBeOnTheScreen();
});
