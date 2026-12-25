import type { Presence } from '@tsynapse/api';
import { fireEvent, waitFor } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

import { phonesOf, presenceSentence } from './presence';

const hub = installFakeHub();
const since = '2026-01-02T03:04:05Z';
const now = Date.parse(since) + 60_000;

const phone = createDevice({ id: 'phone', displayName: 'Phone' });
const spare = createDevice({ id: 'spare', displayName: 'Spare', os: 'iOS' });
const others = [
  createDevice({ id: 'laptop', os: 'macOS', current: true }),
  createDevice({ id: 'tv', os: 'tvOS' }),
  createDevice({ id: 'guest', ownerLogin: 'friend@example.com' }),
];

beforeEach(() => {
  hub.answer('get', '/devices', { items: [phone, spare, ...others] });
  hub.answer('get', '/nodes', { items: [] });
});

test('only phones and tablets of the owner can be carried', () => {
  expect(phonesOf([phone, spare, ...others]).map(({ id }) => id)).toEqual(['phone', 'spare']);
});

test('the sentence names the phone and says when nothing is known', () => {
  expect(presenceSentence({ state: 'home', since }, 'Phone', now)).toMatch(
    /^Phone has been at home since \d\d:\d\d\.$/,
  );
  expect(presenceSentence({ state: 'away' }, 'Phone', now)).toBe('Phone is away.');
  expect(presenceSentence({ state: 'unknown', since }, 'Phone', now)).toMatch(
    /^tsynapse has not known where Phone is since/,
  );
  expect(presenceSentence({ state: 'unknown' }, undefined, now)).toMatch(/choose your phone here/);
});

test('the list says whether the owner is at home, live, and lets the owner choose the phone', async () => {
  let presence: Presence = { state: 'away', since, deviceId: 'phone' };
  hub.answer('get', '/presence', () => presence);
  hub.answer('patch', '/presence', ({ body }) => {
    presence = { ...presence, ...(body as { deviceId: string }), deviceChosen: true };
    return undefined;
  });
  await openApp(hub, '/devices');
  expect(await screen.findByRole('button', { name: 'You: Away. Show more' })).toBeOnTheScreen();
  await hub.connect();
  presence = { ...presence, state: 'home' };
  hub.publish({ type: 'presence.updated', data: undefined });
  fireEvent.press(await screen.findByRole('button', { name: 'You: At home. Show more' }));

  expect(await screen.findByRole('radio', { name: 'Automatic', checked: true })).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('radio', { name: 'Spare' }));
  await waitFor(() =>
    expect(screen.getByRole('radio', { name: 'Spare', checked: true })).toBeOnTheScreen(),
  );
  expect(await screen.findByText(/^Spare has been at home/)).toBeOnTheScreen();
});

test('an older hub shows nothing about it', async () => {
  hub.fail('get', '/presence', 404);
  await openApp(hub, '/devices');
  expect(await screen.findByRole('button', { name: /^Phone, online/ })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^You:/ })).toBeNull();
});
