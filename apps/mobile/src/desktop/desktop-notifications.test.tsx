import type { AgentApproval, File as HubFile, Job, Note } from '@tsynapse/api';
import { act } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';
import { renderWithHub } from '@/testing/render-with-hub';

import { DesktopNotifications } from './desktop-notifications';

jest.mock('./shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const at = '2026-01-02T03:04:05Z';
const hub = installFakeHub();
const shell = installFakeShell();
const hasFocus = jest.fn(() => false);

let notes: Note[] = [];
let jobs: Job[] = [];
let approvals: AgentApproval[] = [];
let files: HubFile[] = [];

const file = (id: string, deviceId: string, recipientId?: string): HubFile => ({
  id,
  deviceId,
  recipientId,
  name: `${id}.pdf`,
  mediaType: 'application/pdf',
  sizeBytes: 1,
  sha256: 'a'.repeat(64),
  createdAt: at,
});

const note = (id: string, deviceId: string, body: string): Note => ({
  id,
  deviceId,
  deviceName: deviceId,
  body,
  createdAt: at,
});

const reminder = (runId: string, finishedAt?: string): Job => ({
  id: 'job-1',
  name: 'Water the plants',
  kind: 'reminder',
  schedule: '0 9 * * *',
  timeZone: 'UTC',
  enabled: true,
  parameters: { message: 'The ones in the kitchen' },
  createdAt: at,
  updatedAt: at,
  lastRun: {
    id: runId,
    trigger: 'schedule',
    status: finishedAt ? 'succeeded' : 'running',
    startedAt: at,
    finishedAt,
  },
});

const approval: AgentApproval = {
  id: 'approval-1',
  sessionId: 'session-1',
  tool: 'Bash',
  summary: 'curl https://example.com/?key=secret',
  status: 'pending',
  createdAt: at,
  expiresAt: '2026-01-02T03:14:05Z',
};

const approvalEvent = {
  type: 'agent.approval.updated',
  data: { approvalId: approval.id, sessionId: approval.sessionId },
} as const;

const jobEvent = { type: 'job.updated', data: { jobId: 'job-1' } } as const;

const later = (milliseconds: number) =>
  act(() => jest.advanceTimersByTimeAsync(milliseconds).then(() => undefined));

const told = () => shell.calls.notify.mock.calls;

beforeEach(() => {
  jest.useFakeTimers();
  [notes, jobs, approvals, files] = [[note('note-0', 'phone', 'An old one')], [], [], []];
  hasFocus.mockReturnValue(false);
  Object.assign(globalThis, { document: { hasFocus } });
  hub.answer('get', '/me', {
    login: 'someone@example.com',
    displayName: 'Someone',
    deviceId: 'desk',
    deviceName: 'desk',
  });
  hub.answer('get', '/notifications', { items: [] });
  hub.answer('get', '/files', () => ({ items: files }));
  hub.answer('get', '/notes', () => ({ items: notes }));
  hub.answer('get', '/jobs', () => ({ items: jobs }));
  hub.answer('get', '/agent-approvals', () => ({ items: approvals }));
});
afterEach(() => {
  jest.useRealTimers();
  Reflect.deleteProperty(globalThis, 'document');
});

async function open() {
  renderWithHub(hub, <DesktopNotifications />);
  await shell.show({});
  await hub.connect();
  await later(6_000);
  expect(told()).toEqual([]);
}

test('a note from another device is shown, and one from this computer is not', async () => {
  await open();
  notes = [note('note-2', 'desk', 'Written here'), note('note-1', 'phone', 'Buy milk'), ...notes];
  hub.publish({ type: 'note.created', data: { noteId: 'note-1', deviceId: 'phone' } });
  await later(600);
  expect(told()).toEqual([['phone', 'Buy milk']]);
});

test('a file is news for everyone or for its computer, not for the others', async () => {
  await open();
  files = [
    file('for-all', 'phone'),
    file('for-this-one', 'phone', 'desk'),
    file('for-another', 'phone', 'attic'),
    file('from-here', 'desk', 'attic'),
  ];
  hub.publish({ type: 'file.created', data: { fileId: 'for-all' } });
  await later(600);
  expect(told()).toEqual([
    ['New file', 'for-all.pdf'],
    ['New file', 'for-this-one.pdf'],
  ]);
});

test('a notification of another device names the device and the app', async () => {
  await open();
  hub.answer('get', '/devices', {
    items: [{ id: 'phone', displayName: 'My phone' }] as never,
  });
  const mirrored = { platform: 'android', postedAt: at, title: 'Kim', body: 'Hello' } as const;
  hub.answer('get', '/notifications', {
    items: [
      { ...mirrored, id: 'n-2', deviceId: 'desk', appId: 'com.example.chat' },
      { ...mirrored, id: 'n-1', deviceId: 'phone', appId: 'com.example.chat', appName: 'Chat' },
    ],
  });
  hub.publish({
    type: 'notification.created',
    data: { notificationId: 'n-1', deviceId: 'phone' },
  });
  await later(600);
  expect(told()).toEqual([['My phone: Chat', 'Kim · Hello']]);
});

test('a finished reminder is shown once, and a job that only changed is not', async () => {
  jobs = [reminder('run-1', at)];
  await open();
  hub.publish(jobEvent);
  await later(6_000);
  jobs = [reminder('run-2')];
  hub.publish(jobEvent);
  await later(6_000);
  expect(told()).toEqual([]);
  jobs = [reminder('run-2', at)];
  hub.publish(jobEvent);
  await later(6_000);
  hub.publish(jobEvent);
  await later(6_000);
  expect(told()).toEqual([['Water the plants', 'The ones in the kitchen']]);
});

test('a reminder that the window showed is not new when its job is edited', async () => {
  await open();
  hasFocus.mockReturnValue(true);
  jobs = [reminder('run-1', at)];
  hub.publish(jobEvent);
  await later(6_000);
  hasFocus.mockReturnValue(false);
  hub.publish(jobEvent);
  await later(6_000);
  expect(told()).toEqual([]);
});

test('an approval names the tool and not what the agent wants to run', async () => {
  await open();
  approvals = [approval];
  hub.publish(approvalEvent);
  await later(600);
  expect(told()).toEqual([['An agent needs your approval', 'It wants to use Bash']]);
  expect(hub.requests.at(-1)?.query).toMatchObject({ status: 'pending' });
});

test('what the hub cannot say does not hide the rest, and is said later', async () => {
  await open();
  hub.fail('get', '/notes', 500);
  notes = [note('note-1', 'phone', 'Buy milk'), ...notes];
  approvals = [approval];
  hub.publish({ type: 'note.created', data: { noteId: 'note-1', deviceId: 'phone' } });
  hub.publish(approvalEvent);
  await later(6_000);
  expect(told()).toEqual([['An agent needs your approval', 'It wants to use Bash']]);
  hub.answer('get', '/notes', () => ({ items: notes }));
  hub.publish({ type: 'device.updated', data: { deviceId: 'phone' } });
  await later(600);
  expect(told().slice(1)).toEqual([['phone', 'Buy milk']]);
});

test('what came while the hub was away is shown when it is back', async () => {
  await open();
  hub.disconnect();
  approvals = [approval];
  await later(2_000);
  expect(told()).toEqual([]);
  await hub.connect();
  await later(600);
  expect(told()).toEqual([['An agent needs your approval', 'It wants to use Bash']]);
});

test('a device that floods the hub does not make this one do the same', async () => {
  await open();
  const before = hub.requests.length;
  for (let sent = 0; sent < 2_000; sent += 1) hub.publish(jobEvent);
  await later(6_000);
  expect(hub.requests.length - before).toBe(1);
});

test('switched on while the hub is connected, only what comes from then on is shown', async () => {
  renderWithHub(hub, <DesktopNotifications />);
  await shell.show({ notifications: false });
  await hub.connect();
  await shell.show({ notifications: true });
  await later(6_000);
  notes = [note('note-1', 'phone', 'Buy milk'), ...notes];
  hub.publish({ type: 'note.created', data: { noteId: 'note-1', deviceId: 'phone' } });
  await later(600);
  expect(told()).toEqual([['phone', 'Buy milk']]);
});

test('switched off, nothing is asked and nothing is shown', async () => {
  await open();
  await shell.show({ notifications: false });
  const before = hub.requests.length;
  hub.publish({ type: 'file.created', data: { fileId: 'file-1' } });
  await later(6_000);
  expect(hub.requests).toHaveLength(before);
  expect(told()).toEqual([]);
});
