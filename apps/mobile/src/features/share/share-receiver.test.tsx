import type { Node } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { PickedDocument, SharedContent } from 'tsynapse-native';

import { savedDrafts, useDraftStore } from '@/drafts/draft-store';
import { lastTarget, rememberTarget } from '@/features/files/last-target';
import * as sending from '@/features/files/send-files';
import { useHubStore } from '@/hub/hub-store';
import { useLockStore } from '@/lock/lock-store';
import { createDevice } from '@/testing/device-fixture';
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
  hub.answer('get', '/file-entries', { items: [] });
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
  title: null,
  text: null,
  isCut: false,
  target: null,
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

const facts = { kind: 'phone', model: '', system: '', chosenName: '', appVersion: '' } as const;
const fetching = { ...facts, receivesFiles: true, reportedAt: '2026-01-02T03:04:05Z' };

const desk: Node = {
  id: 'desk',
  name: 'desk.example.test',
  displayName: 'Desk',
  os: 'linux',
  arch: 'amd64',
  version: '1',
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
  capabilities: ['files'],
  withheldCapabilities: [],
};

function answerWithRecipients() {
  hub.answer('get', '/me', {
    login: 'someone@example.com',
    displayName: 'Someone',
    deviceId: 'phone',
    deviceName: 'phone.example.test',
    hubId: '0198c1a2-0000-7000-8000-0000000000a1',
  });
  hub.answer('get', '/nodes', { items: [desk] });
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'pixel', displayName: 'Pixel', facts: fetching })],
  });
}

test('offers the other devices in the share sheet, the last one first', async () => {
  answerWithRecipients();
  rememberTarget(hub.url, { id: 'pixel', name: 'Pixel', way: 'hub' });
  useSavedHub();
  await startApp();
  await waitFor(() =>
    expect(phone.directTargets).toEqual([
      [
        { id: 'pixel', name: 'Pixel', isPhone: true },
        { id: 'desk', name: 'Desk', isPhone: false },
      ],
    ]),
  );
});

test('offers nothing new while the hub cannot be reached', async () => {
  answerWithRecipients();
  hub.reachable = false;
  useSavedHub();
  await startApp();
  expect(phone.directTargets).toEqual([]);
});

test('files for a device in the share sheet are sent without another question', async () => {
  const send = jest.spyOn(sending, 'sendFiles').mockResolvedValue(undefined);
  useSavedHub();
  const app = await startApp();
  share({
    files: [file('a.jpg'), file('b.jpg')],
    target: { id: 'pixel', name: 'Pixel', isPhone: true },
  });
  await waitFor(() => expect(send).toHaveBeenCalledTimes(1));
  const [, files, delivery] = send.mock.calls[0] ?? [];
  expect(files?.map(({ name }) => name)).toEqual(['a.jpg', 'b.jpg']);
  expect(delivery?.recipient).toEqual({ id: 'pixel', name: 'Pixel', way: 'hub' });
  await waitFor(() => expect(app.getPathname()).toBe('/storage'));
  expect(screen.queryByText('Upload files')).toBeNull();
  expect(lastTarget(hub.url)?.recipient?.id).toBe('pixel');
});
