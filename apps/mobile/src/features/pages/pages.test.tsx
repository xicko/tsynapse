import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { SharedContent } from 'tsynapse-native';

import { useHubStore } from '@/hub/hub-store';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { startApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const link = 'https://example.test/page?a=b#c';
const readAt = '2026-01-02T03:04:05Z';

beforeEach(() => {
  resetPhone();
  act(() => useHubStore.getState().saveHubUrl(hub.url));
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'phone', displayName: 'Pocket', current: true }),
      createDevice({ id: 'attic', displayName: 'Attic', online: false }),
      createDevice({ id: 'desk', displayName: 'Desk' }),
      createDevice({ id: 'server', displayName: 'Server' }),
    ],
  });
  hub.respond(
    'post',
    '/devices/{deviceId}/opened-pages',
    () => new Response(null, { status: 202 }),
  );
});

const showMessagesOn = (...ids: readonly string[]) =>
  hub.answer('get', '/message-computers', {
    items: ids.map((deviceId) => ({ deviceId, readAt })),
  });

function keepNote(body: string) {
  hub.answer('get', '/notes', {
    items: [
      { id: 'n1', body, deviceId: 'phone', deviceName: 'pocket.example.test', createdAt: readAt },
    ],
  });
}

function share(part: Partial<SharedContent>) {
  phone.shared.push({
    files: [],
    leftOut: 0,
    title: null,
    text: null,
    isCut: false,
    target: null,
    ...part,
  });
  act(() => phone.sharedListeners.forEach((listener) => listener()));
}

const button = (name: RegExp | string) => screen.findByRole('button', { name });
const sent = () =>
  hub.requests.filter(({ method }) => method === 'POST').map(({ path, body }) => ({ path, body }));

async function openMenu(body: string) {
  keepNote(body);
  await startApp('/message');
  fireEvent(await button(/^You: |: Look/), 'longPress');
  await button('Copy');
}

test('a shared link is offered on the computers that show messages, also without agents', async () => {
  showMessagesOn('attic', 'desk', 'phone');
  await startApp();
  share({ title: 'A page', text: link });
  expect(await screen.findByText('Open it on')).toBeOnTheScreen();
  await button(/^Attic, Off now/);
  const offered = screen.getAllByRole('button', { name: /, (A message there|Off now)/ });
  expect(offered.map(({ props }) => props['aria-label'] as string)).toEqual([
    'Desk, A message there opens it',
    'Attic, Off now, the message waits a day',
  ]);
  expect(screen.queryByRole('button', { name: /^New agent/ })).toBeNull();
  fireEvent.press(await button(/^Desk, A message/));
  expect(await screen.findByText('Sent to Desk')).toBeOnTheScreen();
  expect(sent()).toEqual([{ path: '/devices/desk/opened-pages', body: { url: link } }]);
});

test('a computer in use is offered first, but not one that is off', async () => {
  const inUseSince = readAt;
  hub.answer('get', '/devices', {
    items: [
      createDevice({ id: 'attic', displayName: 'Attic' }),
      createDevice({ id: 'desk', displayName: 'Desk', inUseSince }),
    ],
  });
  showMessagesOn('attic', 'desk');
  await startApp();
  share({ title: 'A page', text: link });
  await button(/^Desk, In use now/);
  const offered = screen.getAllByRole('button', { name: /message (there )?opens it$/ });
  expect(offered.map(({ props }) => props['aria-label'] as string)).toEqual([
    'Desk, In use now, a message opens it',
    'Attic, A message there opens it',
  ]);
});

test('words without a link go into the note without a question', async () => {
  showMessagesOn('desk');
  const app = await startApp();
  share({ text: 'Milk' });
  await waitFor(() => expect(app.getPathname()).toBe('/message'));
  expect(await screen.findByDisplayValue('Milk')).toBeOnTheScreen();
  expect(hub.countOf('get', '/message-computers')).toBe(0);
});

test('the menu of a note names the only computer', async () => {
  showMessagesOn('desk');
  await openMenu(`Look ${link}`);
  fireEvent.press(await button('Open on Desk'));
  expect(await screen.findByText('Sent to Desk')).toBeOnTheScreen();
  expect(sent()).toEqual([{ path: '/devices/desk/opened-pages', body: { url: link } }]);
});

test('the menu of a note asks which link and which computer', async () => {
  showMessagesOn('attic', 'desk');
  await openMenu(`Look ${link} and http://other.test/`);
  fireEvent.press(await button('Open on a computer'));
  expect(await screen.findByText('other.test')).toBeOnTheScreen();
  const attics = await screen.findAllByRole('button', { name: /^Attic/ });
  expect(attics).toHaveLength(2);
  attics.slice(1).forEach((attic) => fireEvent.press(attic));
  expect(await screen.findByText('Attic is off now')).toBeOnTheScreen();
  expect(sent()).toEqual([
    { path: '/devices/attic/opened-pages', body: { url: 'http://other.test/' } },
  ]);
});

test('a hub that is older offers no computer', async () => {
  hub.fail('get', '/message-computers', 404);
  await openMenu(`Look ${link}`);
  expect(screen.queryByRole('button', { name: /^Open on/ })).toBeNull();
});
