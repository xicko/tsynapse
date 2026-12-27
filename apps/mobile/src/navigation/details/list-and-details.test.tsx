import type { Job, Notification } from '@tsynapse/api';
import { fireEvent, waitFor } from '@testing-library/react-native';
import { router } from 'expo-router';
import { screen } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createJob } from '@/testing/job-fixture';
import { openApp } from '@/testing/open-app';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

const hub = installFakeHub();
const jobId = '0198c1a2-0000-7000-8000-000000000001';
const devices = [createDevice({ id: 'phone' }), createDevice({ id: 'desk', os: 'windows' })];

beforeEach(() => {
  hub.answer('get', '/devices', { items: devices });
  hub.answer('get', '/nodes', { items: [] });
  hub.answer('get', '/devices/{deviceId}', ({ path }) => {
    const found = devices.find(({ id }) => path.endsWith(id));
    if (!found) throw new Error(`no device at ${path}`);
    return found;
  });
  hub.answer('get', '/jobs', { items: [createJob({ id: jobId, name: 'Backup' })] });
  hub.answer('get', '/jobs/{jobId}', createJob({ id: jobId, name: 'Backup' }));
  hub.answer('get', '/jobs/{jobId}/runs', { items: [] });
});

afterEach(restoreWindow);

const row = (name: RegExp) => screen.getByRole('button', { name });
const isCurrent = (name: RegExp) => row(name).props['aria-current'] as unknown;

test('a wide window shows a device beside the list and keeps it in the address', async () => {
  resizeWindow(1280);
  const app = await openApp(hub, '/devices');
  await screen.findByRole('button', { name: /^desk.*Show details$/ });
  expect(screen.getByText('Choose a device')).toBeOnTheScreen();
  expect(isCurrent(/^desk.*Show details$/)).toBe(false);
  fireEvent.press(row(/^desk.*Show details$/));
  expect(await screen.findByRole('button', { name: 'Copy IP' })).toBeOnTheScreen();
  expect(app.getPathnameWithParams()).toBe('/devices?show=desk');
  expect(isCurrent(/^desk.*Show details$/)).toBe(true);
  expect(isCurrent(/^phone.*Show details$/)).toBe(false);
});

test('a narrow window opens a page, which moves beside the list when the window grows', async () => {
  const app = await openApp(hub, '/devices');
  await screen.findByRole('button', { name: /^desk.*Show details$/ });
  expect(isCurrent(/^desk.*Show details$/)).toBeUndefined();
  fireEvent.press(row(/^desk.*Show details$/));
  await waitFor(() => expect(app.getPathname()).toBe('/devices/desk'));
  resizeWindow(1280);
  await waitFor(() => expect(app.getPathname()).toBe('/devices'));
  expect(await screen.findByRole('button', { name: 'Copy IP' })).toBeOnTheScreen();
  expect(isCurrent(/^desk.*Show details$/)).toBe(true);
});

test('an empty list has nothing to choose from until something is in it', async () => {
  resizeWindow(1280);
  let jobs: Job[] = [];
  hub.answer('get', '/jobs', () => ({ items: jobs }));
  hub.answer('get', '/rules', { items: [] });
  await openApp(hub, '/crons');
  expect(await screen.findByText('No jobs yet')).toBeOnTheScreen();
  expect(screen.queryByText('Choose a job')).toBeNull();
  jobs = [createJob({ id: jobId, name: 'Backup' })];
  await hub.connect();
  hub.publish({ type: 'job.updated', data: { jobId } });
  expect(await screen.findByText('Choose a job')).toBeOnTheScreen();
});

test('a list that did not load offers nothing to choose', async () => {
  resizeWindow(1280);
  hub.fail('get', '/jobs', 500);
  hub.answer('get', '/rules', { items: [] });
  await openApp(hub, '/crons');
  expect(await screen.findByText('Could not load jobs')).toBeOnTheScreen();
  expect(screen.queryByText('Choose a job')).toBeNull();
});

test('a link to a job opens it beside the list', async () => {
  resizeWindow(1280);
  await openApp(hub, `/jobs/${jobId}`);
  await waitFor(() => expect(screen.getAllByText('Backup')).toHaveLength(2));
});

test('a link to a device leads to the same place, and Back does not trap', async () => {
  resizeWindow(1280);
  await openApp(hub, '/devices/desk');
  expect(await screen.findByRole('button', { name: 'Copy IP' })).toBeOnTheScreen();
  expect(isCurrent(/^desk.*Show details$/)).toBe(true);
  expect(router.canDismiss()).toBe(false);
});

test('a link to the settings of a device opens them beside the list, and another device at Now', async () => {
  resizeWindow(1280);
  const app = await openApp(hub, '/devices/desk?tab=settings');
  expect(await screen.findByRole('button', { name: 'Rename' })).toBeOnTheScreen();
  expect(app.getPathname()).toBe('/devices');
  expect(app.getSearchParams()).toMatchObject({ tab: 'settings', show: 'desk' });
  fireEvent.press(row(/^phone.*Show details$/));
  expect(await screen.findByRole('button', { name: 'Copy IP' })).toBeOnTheScreen();
  expect(app.getSearchParams()['tab']).toBeUndefined();
});

describe('notifications in a wide window', () => {
  const mirrored: Notification = {
    id: 'one',
    deviceId: 'phone',
    platform: 'android',
    appId: 'com.example.chat',
    appName: 'Example Chat',
    title: 'Family',
    body: 'Dinner at six',
    postedAt: '2026-01-02T03:04:05Z',
  };

  beforeEach(() => {
    resizeWindow(1280);
    hub.answer('get', '/notifications', { items: [mirrored] });
    hub.answer('get', '/notifications/{notificationId}', mirrored);
    hub.answer('get', '/notification-rules', { items: [] });
    hub.respond(
      'delete',
      '/notifications/{notificationId}',
      () => new Response(null, { status: 204 }),
    );
  });

  test('a tap shows one beside the list, and a deletion leaves nothing chosen', async () => {
    const app = await openApp(hub, '/notifications');
    fireEvent.press(await screen.findByRole('button', { name: /Family/ }));
    expect(await screen.findByText('com.example.chat')).toBeOnTheScreen();
    expect(isCurrent(/Family/)).toBe(true);
    expect(app.getPathnameWithParams()).toBe('/notifications?show=one');
    fireEvent.press(row(/^Delete$/));
    expect(await screen.findByText('Choose a notification')).toBeOnTheScreen();
  });

  test('a link to one shows it beside the list', async () => {
    await openApp(hub, '/notifications?open=one');
    expect(await screen.findByText('com.example.chat')).toBeOnTheScreen();
    await waitFor(() => expect(isCurrent(/Family/)).toBe(true));
  });
});
