import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { SharedContent } from 'tsynapse-native';

import { savedDrafts } from '@/drafts/draft-store';
import { useHubStore } from '@/hub/hub-store';
import { installFakeHub, json, problem } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { startApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const readAt = '2026-01-02T03:04:05Z';
const link = 'https://example.test/page';
const code = '482913';

const sent = () =>
  hub.requests.filter(({ method }) => method === 'POST').map(({ path, body }) => ({ path, body }));

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/file-entries', { items: [] });
  hub.answer('get', '/settings', {
    alertsEnabled: true,
    wakeEnabled: true,
    clipboardShared: true,
    updatedAt: readAt,
  });
  hub.respond('post', '/clips', ({ body }) => {
    const { text, sensitive } = body as { text: string; sensitive: boolean };
    if (text === code && !sensitive) {
      return problem(422, {
        type: 'urn:tsynapse:clip-held',
        errors: [{ location: 'body.text', message: 'code' }],
      });
    }
    const id = '0198c1a2-0000-7000-8000-0000000000c1';
    const from = { deviceId: 'phone', deviceName: 'phone', copiedAt: readAt, expiresAt: readAt };
    return json(201, { id, text, sensitive, ...from });
  });
  act(() => useHubStore.getState().saveHubUrl(hub.url));
});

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

const press = async (name: RegExp | string) =>
  fireEvent.press(await screen.findByRole('button', { name }));

test('a shared page goes into the clipboard without its title, and the app stays where it is', async () => {
  const app = await startApp();
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  share({ title: 'A page', text: link });
  await press(/^Clipboard, For your other devices, without the title/);
  expect(await screen.findByText('Copied for your other devices')).toBeOnTheScreen();
  expect(sent()).toEqual([{ path: '/clips', body: { text: link, sensitive: false } }]);
  expect(app.getPathname()).toBe('/devices');
  expect(savedDrafts()).toEqual({});
});

test('a shared page that goes into the notes keeps its title', async () => {
  await startApp();
  share({ title: 'A page', text: link });
  await press(/^Notes/);
  await waitFor(() => expect(savedDrafts()).toEqual({ [`${hub.url}/note`]: `A page\n${link}` }));
  expect(sent()).toEqual([]);
});

test('what looks like a code is only sent after another press', async () => {
  await startApp();
  share({ text: code });
  await press(/^Clipboard/);
  await press('Send this one');
  expect(await screen.findByText('Copied for your other devices')).toBeOnTheScreen();
  expect(sent().map(({ body }) => body)).toEqual([
    { text: code, sensitive: false },
    { text: code, sensitive: true },
  ]);
});

test('a text that Android cut is not offered to the clipboard, and says so', async () => {
  await startApp();
  share({ text: 'the beginning', isCut: true });
  expect(await screen.findByText('Only the beginning arrived')).toBeOnTheScreen();
  await waitFor(() => expect(savedDrafts()).toEqual({ [`${hub.url}/note`]: 'the beginning' }));
  expect(screen.queryByRole('button', { name: /^Clipboard/ })).toBeNull();
  expect(sent()).toEqual([]);
});
