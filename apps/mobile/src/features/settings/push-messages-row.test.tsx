import { act, screen } from '@testing-library/react-native';
import { Platform } from 'react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { PushMessagesRow } from './push-messages-row';

const hub = installFakeHub();

afterEach(() => jest.restoreAllMocks());

function openOn(system: 'web' | 'ios' | 'android', current: string) {
  jest.replaceProperty(Platform, 'OS', system);
  const items = ['iOS', 'macOS'].map((os) => createDevice({ id: os, os, current: os === current }));
  hub.answer('get', '/devices', { items });
  renderWithHub(hub, <PushMessagesRow />);
}

const row = () => screen.queryByRole('button', { name: 'Push messages' });
const wait = () => act(() => new Promise((resolve) => setTimeout(resolve, 50)));

test('the browser of an iPhone has the row, because the hub knows what asks', async () => {
  openOn('web', 'iOS');
  expect(await screen.findByRole('button', { name: 'Push messages' })).toBeOnTheScreen();
});

test('the browser of a computer does not, also with an iPhone in the list', async () => {
  openOn('web', 'macOS');
  await wait();
  expect(hub.requests).toHaveLength(1);
  expect(row()).toBeNull();
});

test('an Android phone has no row and asks nothing', async () => {
  openOn('android', 'macOS');
  await wait();
  expect(hub.requests).toEqual([]);
  expect(row()).toBeNull();
});
