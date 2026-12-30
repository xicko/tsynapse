import { act, screen, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';
import type { OpenedMessage } from 'tsynapse-native';

import { openPart } from '@/features/agents/testing/open-part';
import { useHubStore } from '@/hub/hub-store';
import { useLockStore } from '@/lock/lock-store';
import { installFakeAppState } from '@/testing/fake-app-state';
import { installFakeHub, json } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { rooted, rootIs } from '@/testing/phone-states';
import { startApp } from '@/testing/open-app';

jest.mock('expo-local-authentication', () => ({
  SecurityLevel: { NONE: 0 },
  getEnrolledLevelAsync: () => Promise.resolve(2),
  authenticateAsync: () => new Promise(() => undefined),
}));
jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const appState = installFakeAppState();

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/settings', { alertsEnabled: true, wakeEnabled: true, updatedAt: '' });
  hub.answer('get', '/devices', { items: [] });
});

const useSavedHub = () => act(() => useHubStore.getState().saveHubUrl(hub.url));

function storedFile(path: string) {
  const id = path.split('/').at(-1) ?? '';
  return {
    id,
    name: `${id}.txt`,
    mediaType: 'text/plain',
    sizeBytes: 4,
    sha256: '0'.repeat(64),
    deviceId: 'device-1',
    createdAt: '2026-01-02T03:04:05Z',
  };
}

const approvalId = '0198c1a2-0000-7000-8000-000000000001';
const sessionId = '0198c1a2-0000-7000-8000-000000000002';
const itemId = '0198c1a2-0000-7000-8000-000000000003';

function openMessage(message: OpenedMessage) {
  phone.opened = message;
  act(() => phone.openedListeners.forEach((listener) => listener()));
}

test('the services start with the app, but not before there is a hub', async () => {
  await startApp();
  expect(phone.calls).toEqual([]);
  useSavedHub();
  await waitFor(() => expect(phone.calls).toEqual(['start']));
});

test('a message that opened the app leads to its screen', async () => {
  useSavedHub();
  phone.opened = { category: 'files', fileId: 'file-1' };
  const app = await startApp();
  await waitFor(() => expect(app.getPathname()).toBe('/storage'));
  expect(phone.opened).toBeNull();
});

test.each([
  ['notification', '/notifications'],
  ['note', '/message'],
  ['jobs', '/crons'],
  ['rules', '/crons'],
  ['problems', '/hub'],
  ['hub-back', '/hub'],
  ['computers', '/devices'],
  ['test', '/services'],
  ['files', '/storage'],
  ['broadcast', '/devices'],
  ['something new', '/devices'],
])('a %s message opened while the app runs leads to %s', async (category, path) => {
  useSavedHub();
  const app = await startApp();
  openMessage({ category });
  await waitFor(() => expect(app.getPathname()).toBe(path));
});

test('a message about Wireless debugging opens the page of Android', async () => {
  useSavedHub();
  const app = await startApp();
  const before = app.getPathname();
  openMessage({ category: 'devices', deviceId: 'device-1', shows: 'wireless-debugging' });
  await waitFor(() => expect(phone.calls).toContain('wireless debugging'));
  expect(app.getPathname()).toBe(before);
});

test('a message about a computer opens the settings of its device', async () => {
  hub.respond('get', '/devices/{deviceId}', () => json(404, { status: 404, title: 'Not Found' }));
  useSavedHub();
  const app = await startApp();
  openMessage({ category: 'computers', deviceId: 'device1' });
  await waitFor(() => expect(app.getPathname()).toBe('/devices/device1'));
  expect(app.getSearchParams()).toMatchObject({ tab: 'settings' });
});

test('a message of a list goes back to the tabs instead of opening them a second time', async () => {
  hub.respond('get', '/devices/{deviceId}', () => json(404, { status: 404, title: 'Not Found' }));
  useSavedHub();
  const app = await startApp();
  openMessage({ category: 'devices', deviceId: 'device1' });
  await waitFor(() => expect(app.getPathname()).toBe('/devices/device1'));
  expect(router.canDismiss()).toBe(true);
  openMessage({ category: 'note' });
  await waitFor(() => expect(app.getPathname()).toBe('/message'));
  expect(router.canDismiss()).toBe(false);
});

test('a message opens the chat it is in, and one for all devices leaves that chat', async () => {
  useSavedHub();
  const app = await startApp();
  openMessage({ category: 'note', chatWith: 'nDesk1CNTRL' });
  await waitFor(() => expect(app.getSearchParams()).toEqual({ show: 'nDesk1CNTRL' }));
  expect(app.getPathname()).toBe('/message');
  openMessage({ category: 'note' });
  await waitFor(() => expect(app.getSearchParams()).toEqual({}));
  openMessage({ category: 'note', chatWith: '../settings' });
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(app.getSearchParams()).toEqual({});
});

test('a message closes the sheet that is open and then shows its own', async () => {
  const other = itemId.replace(/3$/, '4');
  hub.respond('get', '/files/{fileId}', ({ path }) => json(200, storedFile(path)));
  useSavedHub();
  const app = await startApp();
  openMessage({ category: 'files', fileId: itemId });
  expect(await screen.findByText(`${itemId}.txt`)).toBeOnTheScreen();
  openMessage({ category: 'files', fileId: other });
  expect(await screen.findByText(`${other}.txt`)).toBeOnTheScreen();
  expect(screen.queryByText(`${itemId}.txt`)).not.toBeOnTheScreen();
  openMessage({ category: 'note' });
  await waitFor(() => expect(app.getPathname()).toBe('/message'));
  expect(screen.queryByText(`${other}.txt`)).not.toBeOnTheScreen();
});

test('a locked app opens the message after it was unlocked', async () => {
  useSavedHub();
  act(() => useLockStore.setState({ lockEnabled: true, unlocked: false }));
  phone.opened = { category: 'jobs' };
  const app = await startApp();
  expect(screen.getByRole('button', { name: 'Unlock' })).toBeOnTheScreen();
  expect(phone.opened).not.toBeNull();
  act(() => useLockStore.setState({ unlocked: true }));
  await waitFor(() => expect(app.getPathname()).toBe('/crons'));
});

test('a message that is opened behind the lock waits for the owner', async () => {
  useSavedHub();
  act(() => useLockStore.setState({ lockEnabled: true, unlocked: true }));
  const app = await startApp();
  await waitFor(() => expect(app.getPathname()).not.toBe('/'));
  const before = app.getPathname();
  act(() => useLockStore.setState({ unlocked: false }));
  openMessage({ category: 'files', fileId: itemId });
  await act(() => jest.advanceTimersByTimeAsync(2_000));
  expect(app.getPathname()).toBe(before);
  expect(phone.opened).not.toBeNull();
  act(() => useLockStore.setState({ unlocked: true }));
  await waitFor(() => expect(app.getPathname()).toBe('/storage'));
});

test.each(['devices', 'agents', 'adb', 'wireless-adb', 'open', 'root'])(
  'a %s message never asks for root',
  async (category) => {
    useSavedHub();
    phone.wirelessAdb = rooted;
    phone.state = { ...phone.state, root: rootIs('on') };
    await startApp();
    openMessage({ category, deviceId: 'phone' });
    await act(() => jest.advanceTimersByTimeAsync(5_000));
    expect(phone.rootCalls).toEqual([]);
  },
);

test('a locked app offers nothing that needs root', async () => {
  useSavedHub();
  act(() => useLockStore.setState({ lockEnabled: true, unlocked: false }));
  phone.wirelessAdb = rooted;
  await startApp('/services');
  expect(screen.getByRole('button', { name: 'Unlock' })).toBeOnTheScreen();
  expect(screen.queryByRole('switch')).toBeNull();
  act(() => useLockStore.setState({ unlocked: true }));
  expect(await screen.findByRole('switch', { name: 'Open to your tailnet' })).toBeOnTheScreen();
  expect(phone.rootCalls).toEqual([]);
});

test.each<[string, OpenedMessage, string, string]>([
  ['notification', { category: 'notification', notificationId: itemId }, '/notifications', itemId],
  ['file', { category: 'files', fileId: itemId }, '/storage', itemId],
  [
    'page',
    { category: 'files', fileId: itemId, shows: 'page' },
    `/storage/pages/${itemId}`,
    itemId,
  ],
  ['group of files', { category: 'files', groupId: itemId }, '/storage', itemId],
  ['schedule', { category: 'jobs', jobId: itemId }, `/jobs/${itemId}`, itemId],
  ['rule', { category: 'rules', ruleId: itemId }, `/rules/${itemId}`, itemId],
  [
    'device',
    { category: 'devices', deviceId: 'nPhone1CNTRL' },
    '/devices/nPhone1CNTRL',
    'nPhone1CNTRL',
  ],
])('a message about a %s leads to it', async (_, message, path, wanted) => {
  useSavedHub();
  const app = await startApp();
  openMessage(message);
  await waitFor(() => expect(app.getPathname()).toBe(path));
  await waitFor(() =>
    expect(hub.requests.some((request) => request.path.endsWith(`/${wanted}`))).toBe(true),
  );
  expect(app.getSearchParams()['open']).toBeUndefined();
});

test.each<[OpenedMessage, string]>([
  [{ category: 'notification', notificationId: '../settings' }, '/notifications'],
  [{ category: 'files', fileId: '' }, '/storage'],
  [{ category: 'files', fileId: '../settings', shows: 'page' }, '/storage'],
  [{ category: 'files', groupId: '../settings' }, '/storage'],
  [{ category: 'jobs', jobId: '../../settings' }, '/crons'],
  [{ category: 'rules', ruleId: '../../settings' }, '/crons'],
  [{ category: 'devices', deviceId: '../settings' }, '/devices'],
])('a message with an id that is a path leads to the list: %j', async (message, path) => {
  useSavedHub();
  const app = await startApp();
  openMessage(message);
  await waitFor(() => expect(app.getPathname()).toBe(path));
  expect(hub.requests.filter((request) => request.path.includes('settings/'))).toEqual([]);
});

describe('a message about an agent', () => {
  test.each<[string, Partial<OpenedMessage>, string]>([
    ['the request it asks about', { approvalId, sessionId }, `/agents/approvals/${approvalId}`],
    ['its session', { sessionId }, `/agents/${sessionId}`],
    ['the agents without an id', {}, '/agents'],
    ['the agents with an id that is a path', { approvalId: '../../settings' }, '/agents'],
    ['the agents with an empty id', { approvalId: '', sessionId: '' }, '/agents'],
  ])('leads to %s and answers nothing', async (_, ids, path) => {
    useSavedHub();
    const app = await startApp();
    openMessage({ category: 'agents', ...ids });
    await waitFor(() => expect(app.getPathname()).toBe(path));
    await act(() => jest.advanceTimersByTimeAsync(5_000));
    expect(hub.requests.filter(({ method }) => method !== 'GET')).toEqual([]);
  });

  test('waits until the app was unlocked', async () => {
    useSavedHub();
    act(() => useLockStore.setState({ lockEnabled: true, unlocked: false }));
    phone.opened = { category: 'agents', approvalId, sessionId };
    const app = await startApp();
    expect(screen.getByRole('button', { name: 'Unlock' })).toBeOnTheScreen();
    expect(hub.requests.filter(({ path }) => path.includes('agent-approvals/'))).toEqual([]);
    act(() => useLockStore.setState({ unlocked: true }));
    await waitFor(() => expect(app.getPathname()).toBe(`/agents/approvals/${approvalId}`));
  });
});

test('the phone knows which page is on the screen, but not while the app is away or locked', async () => {
  useSavedHub();
  await startApp('/message');
  await waitFor(() => expect(phone.pageOnScreen).toBe('/message'));
  act(() => router.navigate('/devices'));
  await waitFor(() => expect(phone.pageOnScreen).toBe('/devices'));
  appState.change('background');
  expect(phone.pageOnScreen).toBeNull();
  appState.change('active');
  expect(phone.pageOnScreen).toBe('/devices');
  act(() => useLockStore.setState({ lockEnabled: true, unlocked: false }));
  await waitFor(() => expect(phone.pageOnScreen).toBe(null));
});

test('the phone is told when another tab covers the jobs or the files', async () => {
  useSavedHub();
  await startApp('/crons');
  for (const [address, page] of [
    ['/crons', '/crons'],
    ['/crons?tab=rules', '/rules'],
    ['/storage', '/storage'],
    ['/storage?tab=sent', '/storage/sent'],
  ] as const) {
    act(() => router.navigate(address));
    await waitFor(() => expect(phone.pageOnScreen).toBe(page));
  }
});

test('the phone is told which part of the agents is open, because only their list has the requests', async () => {
  useSavedHub();
  await startApp('/agents');
  await waitFor(() => expect(phone.pageOnScreen).toBe('/agents'));
  for (const [part, page] of [
    ['Load', '/agents/load'],
    ['Archive', '/agents/archive'],
    ['Agents', '/agents'],
  ] as const) {
    await openPart(part);
    await waitFor(() => expect(phone.pageOnScreen).toBe(page));
    await act(() => jest.advanceTimersByTimeAsync(1_000));
  }
});
