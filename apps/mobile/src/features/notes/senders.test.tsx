import type { Note } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const hidden = { includeHiddenElements: true } as const;

const written = (id: number, deviceId: string): Note => ({
  id: String(id),
  body: `Words ${id}`,
  deviceId,
  deviceName: `${deviceId}.example.test`,
  createdAt: new Date(Date.UTC(2026, 0, 2, 3, id)).toISOString(),
});

const faces = () =>
  screen.queryAllByTestId(/^face of/, hidden).map(({ props }) => String(props['testID']).slice(8));

async function openChat(...notes: readonly Note[]) {
  hub.answer('get', '/notes', { items: notes });
  const app = await openApp(hub, '/message');
  await screen.findByText(notes[0]?.body ?? '');
  await waitFor(() => expect(screen.getAllByText(/^Dr\. Desk$/, hidden).length).toBeGreaterThan(0));
  return app;
}

beforeEach(() => {
  const desk = createDevice({
    id: 'desk',
    displayName: 'Dr. Desk',
    os: 'linux',
    config: { character: 'penguin' },
  });
  hub.answer('get', '/devices', { items: [createDevice({ current: true }), desk] });
  hub.answer('get', '/devices/{deviceId}', desk);
});

test('the character of a device stands once beside its messages in a row, and never beside own ones', async () => {
  await openChat(written(4, 'phone'), written(3, 'desk'), written(2, 'desk'), written(1, 'gone'));
  expect(faces()).toEqual(['penguin', 'unknown']);
  expect(screen.getAllByText('Dr. Desk')).toHaveLength(1);
  expect(screen.queryAllByTestId(/^face of/)).toEqual([]);
});

test.each([
  ['name', () => screen.getByRole('link', { name: 'Dr. Desk, show the device' })],
  ['character', () => screen.getByTestId('face of penguin', hidden)],
])('a press on the %s opens the page of the device', async (_, part) => {
  const app = await openChat(written(1, 'desk'));
  fireEvent.press(part());
  await waitFor(() => expect(app.getPathname()).toBe('/devices/desk'));
});

test('a removed device keeps its name, which leads nowhere', async () => {
  await openChat(written(2, 'gone'), written(1, 'desk'));
  expect(screen.getByText('gone')).toBeOnTheScreen();
  expect(screen.queryByRole('link', { name: /gone/ })).toBeNull();
});
