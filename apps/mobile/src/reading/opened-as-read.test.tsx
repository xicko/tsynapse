import type { File as HubFile, Notification } from '@tsynapse/api';
import { act, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createJob, createRun } from '@/testing/job-fixture';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const now = () => new Date().toISOString();
const readings = '/devices/{deviceId}/read-messages';
let told: unknown[] = [];

const line = (part: Partial<Notification>): Notification => ({
  id: 'line-3',
  deviceId: 'phone',
  platform: 'android',
  appId: 'com.example.chat',
  title: 'Kim',
  body: 'See you at six',
  postedAt: now(),
  ...part,
});

const file = (part: Partial<HubFile>): HubFile => ({
  id: 'file-1',
  deviceId: 'phone',
  name: 'plan.bin',
  mediaType: 'application/octet-stream',
  sizeBytes: 10,
  sha256: 'a'.repeat(64),
  createdAt: now(),
  ...part,
});

beforeEach(() => {
  told = [];
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'tablet', current: true }), createDevice({ id: 'phone' })],
  });
  hub.answer('get', '/notifications', { items: [] });
  hub.answer('get', '/file-entries', { items: [] });
  hub.answer('post', readings, ({ body }) => void told.push(body));
});

test('a chat that is opened is read with its earlier lines, on every phone that has it', async () => {
  const copy = { id: 'copy-3', deviceId: 'other', appId: 'com.example.chat' };
  hub.answer('get', '/notifications/{notificationId}', line({ alsoOn: [copy] }));
  await openApp(hub, '/notifications?open=line-3');
  expect(await screen.findByText('See you at six')).toBeOnTheScreen();
  await waitFor(() =>
    expect(told).toEqual([
      {
        items: [
          { key: 'notification:line-3', id: '', withEarlier: true },
          { key: 'notification:copy-3', id: '', withEarlier: true },
        ],
      },
    ]),
  );
});

test('an old notification is not worth a word', async () => {
  hub.answer(
    'get',
    '/notifications/{notificationId}',
    line({ id: 'old', postedAt: '2026-01-02T03:04:05Z' }),
  );
  await openApp(hub, '/notifications?open=old');
  expect(await screen.findByText('See you at six')).toBeOnTheScreen();
  expect(told).toEqual([]);
});

test('a job is read again when it ended again while its page is open', async () => {
  const ended = (id: string, finishedAt: string) =>
    createJob({ lastRun: createRun({ id, finishedAt }) });
  let job = ended('run-1', new Date(Date.now() - 60_000).toISOString());
  hub.answer('get', '/jobs', () => ({ items: [job] }));
  hub.answer('get', '/jobs/{jobId}', () => job);
  hub.answer('get', '/jobs/{jobId}/runs', { items: [] });
  await openApp(hub, '/jobs/job-1');
  await waitFor(() => expect(told).toEqual([{ items: [{ key: 'job:job-1', id: '' }] }]));
  await hub.connect();
  expect(told).toHaveLength(1);
  job = ended('run-2', now());
  act(() => hub.publish({ type: 'job.updated', data: { jobId: 'job-1' } }));
  await waitFor(() => expect(told).toHaveLength(2));
});

test.each([
  ['of another device is read', 'phone', 1],
  ['that this device sent stays news for the others', 'tablet', 0],
])('a file %s', async (_, deviceId, times) => {
  const id = `from-${deviceId}`;
  hub.answer('get', '/files/{fileId}', file({ id, deviceId }));
  await openApp(hub, `/storage?open=${id}`);
  expect(await screen.findByText('SHA-256')).toBeOnTheScreen();
  await waitFor(() => expect(told).toHaveLength(times));
});
