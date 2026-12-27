import { act, fireEvent, screen } from '@testing-library/react-native';
import { Button } from '@tsynapse/ui';
import { useState } from 'react';
import { Text } from 'react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { useDevices } from './devices-queries';
import { useInUseFirst } from './use-in-use-first';

const hub = installFakeHub();
const inUseSince = '2026-01-02T03:04:05Z';
const items = ['attic', 'desk', 'laptop'].map((id) => ({ id }));

const devicesWith = (used: string) => ({
  items: items.map(({ id }) => createDevice({ id, ...(id === used && { inUseSince }) })),
});

function List() {
  const { inUse, inOrder } = useInUseFirst(items);
  const words = inOrder.map(({ id }) => (inUse.includes(id) ? `${id} in use` : id));
  return <Text testID="list">{words.join(', ')}</Text>;
}

function Page() {
  const [isOpen, setIsOpen] = useState(false);
  useDevices();
  return isOpen ? <List /> : <Button onPress={() => setIsOpen(true)}>Open</Button>;
}

const pass = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));
const words = () => screen.getByTestId('list').props['children'] as string;

const open = () => fireEvent.press(screen.getByRole('button', { name: 'Open' }));

beforeEach(async () => {
  jest.useFakeTimers();
  hub.answer('get', '/devices', devicesWith('laptop'));
  renderWithHub(hub, <Page />);
  await pass(1_000);
});
afterEach(() => jest.useRealTimers());

test('the order and the words stay as they were when the list opened', async () => {
  open();
  expect(words()).toBe('laptop in use, attic, desk');
  await hub.connect();
  hub.answer('get', '/devices', devicesWith('desk'));
  hub.publish({ type: 'device.updated', data: { deviceId: 'desk' } });
  await pass(5_000);
  expect(hub.countOf('get', '/devices')).toBeGreaterThan(1);
  expect(words()).toBe('laptop in use, attic, desk');
});

test.each([
  ['waits a moment for the new answer', 100, 'desk in use, attic, laptop'],
  ['moves nothing when that comes late', 1_000, 'attic, desk, laptop'],
])('a list that opens on old data %s', async (_, delay, expected) => {
  await pass(60_000);
  const gate = createGate();
  hub.answer('get', '/devices', async () => {
    await gate.pass();
    return devicesWith('desk');
  });
  open();
  expect(words()).toBe('attic, desk, laptop');
  await pass(delay);
  gate.open();
  await pass(1_000);
  expect(words()).toBe(expected);
});
