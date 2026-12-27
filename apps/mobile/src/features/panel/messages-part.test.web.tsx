import type { DeviceChat, Note } from '@tsynapse/api';

import type * as FakeShell from '@/testing/fake-shell';
import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { readMarkOf } from '@/reading/read-mark';
import { storage } from '@/storage/storage';
import { createDevice } from '@/testing/device-fixture';
import { doing, drawInBrowser } from '@/testing/draw-in-browser';
import { installFakeShell } from '@/testing/fake-shell';
import { pageText, pressNamed } from '@/testing/find-in-browser';

import { Panel } from './panel';

jest.mock('@/testing/open-app', () => ({ openApp: jest.fn() }));
jest.mock('@/desktop/shell', () => jest.requireActual<typeof FakeShell>('@/testing/fake-shell'));

const shell = installFakeShell();
const { hub } = installFakeAgents();

const written = (id: string, deviceId: string, body: string, recipientId?: string): Note => ({
  id,
  body,
  deviceId,
  deviceName: `${deviceId}.example.test`,
  createdAt: '2026-01-02T03:04:05Z',
  ...(recipientId === undefined ? {} : { recipientId }),
});

const chatWith = (deviceId: string, latest: Note): DeviceChat => ({
  deviceId,
  deviceName: `${deviceId}.example.test`,
  takesMessages: true,
  latest,
});

const turn = (kind: 'focus' | 'blur') => doing(() => window.dispatchEvent(new Event(kind)));

let remove: () => Promise<void>;

async function open() {
  await shell.show({ hub: hub.url, panelOpening: { part: 'now', times: 1 } });
  await turn('focus');
  await hub.connect();
  await doing(() => undefined);
}

beforeEach(async () => {
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'here', current: true }), createDevice({ id: 'laptop' })],
  });
  hub.answer('get', '/notes', { items: [written('3', 'here', 'Written here')] });
  hub.answer('get', '/chats', {
    items: [
      chatWith('laptop', written('5', 'laptop', 'Is the export done?', 'here')),
      chatWith('server', written('4', 'here', 'Restart it tonight', 'server')),
    ],
  });
  remove = await drawInBrowser(<Panel />, 400, 600);
});

afterEach(() => remove());

test('a new message has a line, an own one has none, and a press opens its chat', async () => {
  await open();
  expect(pageText()).toContain('New messages');
  expect(pageText()).toContain('Is the export done?');
  expect(pageText()).not.toContain('Written here');
  expect(pageText()).not.toContain('Restart it tonight');
  await pressNamed(/^laptop\. new message/);
  expect(shell.calls.openFromPanel).toHaveBeenLastCalledWith({
    category: 'note',
    chatWith: 'laptop',
  });
});

test('a message for all devices opens the room for all', async () => {
  hub.answer('get', '/notes', { items: [written('6', 'laptop', 'The backup is done')] });
  await open();
  await pressNamed(/^Everyone\. new message/);
  expect(shell.calls.openFromPanel).toHaveBeenLastCalledWith({ category: 'note' });
});

test('what was read in the big window is gone when the panel opens again', async () => {
  const unheard = { remove: () => undefined };
  const listens = jest.spyOn(storage, 'addOnValueChangedListener').mockReturnValue(unheard);
  await open();
  expect(pageText()).toContain('New messages');
  await turn('blur');
  storage.set(readMarkOf(hub.url, 'note', 'laptop'), '5');
  await open();
  expect(pageText()).not.toContain('New messages');
  listens.mockRestore();
});

test('a hub that knows no chats leaves the panel as it was', async () => {
  hub.fail('get', '/chats', 404);
  await open();
  expect(pageText()).toContain('Working now');
  expect(pageText()).not.toContain('New messages');
  expect(pageText()).not.toContain('chats with one device');
});
