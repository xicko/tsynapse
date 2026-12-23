import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { PickedDocument, SharedContent } from 'tsynapse-native';

import { savedDrafts, useDraftStore } from '@/drafts/draft-store';
import { useHubStore } from '@/hub/hub-store';
import { useLockStore } from '@/lock/lock-store';
import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { startApp } from '@/testing/open-app';

jest.mock('expo-local-authentication', () => ({
  SecurityLevel: { NONE: 0 },
  getEnrolledLevelAsync: () => Promise.resolve(2),
  authenticateAsync: () => new Promise(() => undefined),
}));
jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/files', { items: [] });
});

const useSavedHub = () => act(() => useHubStore.getState().saveHubUrl(hub.url));

const file = (name: string): PickedDocument => ({
  uri: `content://gallery.test/${name}`,
  name,
  mediaType: 'image/jpeg',
  sizeBytes: 5,
  modifiedAt: null,
  lasts: false,
});

const shareOf = (part: Partial<SharedContent>): SharedContent => ({
  files: [],
  leftOut: 0,
  text: null,
  ...part,
});

function share(part: Partial<SharedContent>) {
  phone.shared.push(shareOf(part));
  act(() => phone.sharedListeners.forEach((listener) => listener()));
}

test('three files that start the app wait in the upload sheet', async () => {
  useSavedHub();
  phone.shared = [shareOf({ files: ['a.jpg', 'b.jpg', 'c.jpg'].map(file) })];
  const app = await startApp();
  expect(await screen.findByText('Upload files')).toBeOnTheScreen();
  for (const name of ['a.jpg', 'b.jpg', 'c.jpg']) {
    expect(screen.getByText(name)).toBeOnTheScreen();
  }
  expect(app.getPathname()).toBe('/storage');
  expect(screen.getByRole('button', { name: 'Upload' })).toBeOnTheScreen();
  expect(hub.requests.filter(({ method }) => method !== 'GET')).toEqual([]);
});

test('files that are shared while a sheet is open take its place', async () => {
  useSavedHub();
  await startApp();
  share({ files: [file('first.jpg')] });
  expect(await screen.findByText('first.jpg')).toBeOnTheScreen();
  share({ files: [file('second.jpg')] });
  expect(await screen.findByText('second.jpg')).toBeOnTheScreen();
  expect(screen.queryByText('first.jpg')).toBeNull();
});

test('a link comes after what was already written in the note', async () => {
  useSavedHub();
  act(() => useDraftStore.getState().write(`${hub.url}/note`, 'Read this'));
  const app = await startApp();
  share({ text: 'https://example.test/page' });
  await waitFor(() => expect(app.getPathname()).toBe('/message'));
  const note = 'Read this\nhttps://example.test/page';
  expect(screen.getByLabelText('Message')).toHaveDisplayValue(note);
  expect(savedDrafts()).toEqual({ [`${hub.url}/note`]: note });
  expect(hub.countOf('post', '/notes')).toBe(0);
});

test('a shared link waits for the hub after Send', async () => {
  useSavedHub();
  hub.reachable = false;
  await startApp();
  share({ text: 'https://example.test/page' });
  expect(await screen.findByDisplayValue('https://example.test/page')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Send' }));
  expect(screen.queryByDisplayValue('https://example.test/page')).toBeNull();
  expect(await screen.findByText(/example\.test\/page/)).toBeOnTheScreen();
});

test('a locked app shows what was shared after it was unlocked', async () => {
  useSavedHub();
  act(() => useLockStore.setState({ lockEnabled: true, unlocked: false }));
  phone.shared = [shareOf({ files: [file('a.jpg')] })];
  await startApp();
  expect(screen.getByRole('button', { name: 'Unlock' })).toBeOnTheScreen();
  expect(phone.shared).toHaveLength(1);
  act(() => useLockStore.setState({ unlocked: true }));
  expect(await screen.findByText('a.jpg')).toBeOnTheScreen();
});

test('without a hub what was shared waits until there is one', async () => {
  phone.shared = [shareOf({ text: 'Milk' })];
  await startApp();
  expect(phone.shared).toHaveLength(1);
  useSavedHub();
  expect(await screen.findByDisplayValue('Milk')).toBeOnTheScreen();
});

test('says how many files could not be taken', async () => {
  useSavedHub();
  await startApp();
  share({ files: [file('a.jpg')], leftOut: 2 });
  expect(await screen.findByText('2 files were left out')).toBeOnTheScreen();
  expect(await screen.findByText('a.jpg')).toBeOnTheScreen();
});
