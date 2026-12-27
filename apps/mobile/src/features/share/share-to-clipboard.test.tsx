import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { File, Paths } from 'expo-file-system';
import type { PickedDocument, SharedContent } from 'tsynapse-native';

import { savedDrafts } from '@/drafts/draft-store';
import { useHubStore } from '@/hub/hub-store';
import { installFakeHub, json, problem } from '@/testing/fake-hub';
import { phone, resetPhone, tsynapseNative } from '@/testing/fake-phone';
import { startApp } from '@/testing/open-app';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const readAt = '2026-01-02T03:04:05Z';
const link = 'https://example.test/page';
const code = '482913';
const putDown = jest.fn(() => Promise.resolve());
let withPictures = true;

const clip = (text: string, more: object) => ({
  id: '0198c1a2-0000-7000-8000-0000000000c1',
  text,
  deviceId: 'phone',
  deviceName: 'phone',
  copiedAt: readAt,
  expiresAt: readAt,
  ...more,
});

async function fileWith(name: string, mediaType: string, size?: number): Promise<PickedDocument> {
  const file = new File(Paths.cache, name);
  await file.write('pixels');
  const sizeBytes = size ?? file.size;
  return { uri: file.uri, name, mediaType, sizeBytes, modifiedAt: null, lasts: false };
}

const sent = () =>
  hub.requests.filter(({ method }) => method === 'POST').map(({ path, body }) => ({ path, body }));

beforeEach(() => {
  resetPhone();
  withPictures = true;
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/file-entries', { items: [] });
  hub.answer('get', '/settings', () => ({
    alertsEnabled: true,
    wakeEnabled: true,
    clipboardShared: true,
    clipboardPictures: withPictures,
    updatedAt: readAt,
  }));
  hub.respond('post', '/clips/pictures', () => json(201, clip('', {})));
  hub.respond('post', '/clips', ({ body }) => {
    const { text, sensitive } = body as { text: string; sensitive: boolean };
    if (text === code && !sensitive) {
      return problem(422, {
        type: 'urn:tsynapse:clip-held',
        errors: [{ location: 'body.text', message: 'code' }],
      });
    }
    return json(201, clip(text, { sensitive }));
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
  await press(/^Clipboard, For your other devices, no title/);
  expect(await screen.findByText('Copied for your other devices')).toBeOnTheScreen();
  expect(sent()).toEqual([{ path: '/clips', body: { text: link, sensitive: false } }]);
  expect(app.getPathname()).toBe('/devices');
  expect(savedDrafts()).toEqual({});
});

test('a shared page that goes into the notes keeps its title', async () => {
  await startApp();
  share({ title: 'A page', text: link });
  await press(/^Chat/);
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

test('one shared picture goes into the clipboard, and its copy on the phone is let go', async () => {
  const app = await startApp();
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  const picture = await fileWith('shot.png', 'image/png');
  Object.assign(tsynapseNative, { documents: { putDown } });
  share({ files: [picture], text: 'Look at this' });
  await press(/^Clipboard, For your other devices, no text/);
  expect(await screen.findByText('Copied for your other devices')).toBeOnTheScreen();
  expect(sent().map(({ path }) => path)).toEqual(['/clips/pictures']);
  expect(putDown.mock.calls).toEqual([[picture.uri]]);
  expect(app.getPathname()).toBe('/devices');
});

test('a shared picture that its app took back is not sent, and says so', async () => {
  await startApp();
  const picture = await fileWith('back.png', 'image/png');
  share({ files: [{ ...picture, uri: `${picture.uri}.gone` }] });
  await press(/^Clipboard/);
  expect(await screen.findByText('What was shared could not be opened')).toBeOnTheScreen();
  expect(sent()).toEqual([]);
});

test.each([
  ['two pictures', () => [fileWith('1.png', 'image/png'), fileWith('2.png', 'image/png')]],
  ['another file', () => [fileWith('song.mp3', 'audio/mpeg')]],
  ['a very large picture', () => [fileWith('1.png', 'image/png', 11 * 1024 * 1024)]],
  ['a picture while only texts are shared', () => [fileWith('1.png', 'image/png')], false],
])('%s only goes to the files', async (_, files, pictures = true) => {
  withPictures = pictures;
  const app = await startApp();
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  share({ files: await Promise.all(files()) });
  await waitFor(() => expect(app.getPathname()).toBe('/storage'));
  expect(screen.queryByRole('button', { name: /^Clipboard/ })).toBeNull();
});
