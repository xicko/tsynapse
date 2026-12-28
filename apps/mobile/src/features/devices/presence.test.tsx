import type { Node, Presence } from '@tsynapse/api';
import { act, fireEvent, waitFor } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';
import { Text } from 'tamagui';

import { openSheet } from '@/sheets/open-sheet';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { renderWithHub } from '@/testing/render-with-hub';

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

const laptop: Node = {
  id: 'laptop',
  name: 'laptop.example.ts.net',
  displayName: 'laptop',
  os: 'darwin',
  arch: 'arm64',
  version: '0.1.0',
  capabilities: [],
  withheldCapabilities: [],
  connected: true,
  connectedAt: since,
};

beforeEach(() => {
  hub.answer('get', '/devices', { items: [phone, spare, ...others] });
  hub.answer('get', '/nodes', { items: [laptop] });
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
    /^It is not clear where Phone is/,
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

test('without the devices no id stands for the name of the phone', async () => {
  hub.answer('get', '/presence', { state: 'home', since, deviceId: 'phone' });
  hub.fail('get', '/devices', 500);
  renderWithHub(hub, <Text>The page behind</Text>);
  act(() => void openSheet('presence-sheet'));
  expect(await screen.findByText('Did not load: devices')).toBeOnTheScreen();
  expect(screen.queryByText(/^phone has been/)).toBeNull();
});

test('an older hub shows nothing about it', async () => {
  hub.fail('get', '/presence', 404);
  await openApp(hub, '/devices');
  expect(await screen.findByRole('button', { name: /^Phone, online/ })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^You:/ })).toBeNull();
});
