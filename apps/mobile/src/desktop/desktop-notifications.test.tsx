import { act, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { installFakeShell } from '@/testing/fake-shell';
import { renderWithHub } from '@/testing/render-with-hub';

import { DesktopNotifications } from './desktop-notifications';

jest.mock('./shell', () => jest.requireActual<object>('@/testing/fake-shell'));

const at = '2026-01-02T03:04:05Z';
const hub = installFakeHub();
const shell = installFakeShell();
const hasFocus = jest.fn(() => false);

beforeEach(() => {
  hasFocus.mockReturnValue(false);
  Object.assign(globalThis, { document: { hasFocus } });
  hub.answer('get', '/me', {
    login: 'someone@example.com',
    displayName: 'Someone',
    deviceId: 'desk',
    deviceName: 'desk',
  });
});
afterEach(() => {
  Reflect.deleteProperty(globalThis, 'document');
});

async function open() {
  renderWithHub(hub, <DesktopNotifications />);
  await shell.show({});
  await hub.connect();
}

async function expectNews(...news: readonly (readonly [string, string])[]) {
  await waitFor(() => expect(shell.calls.notify.mock.calls).toEqual(news));
}

test('a note from another device is shown, and one from this computer is not', async () => {
  const note = { deviceName: 'phone', createdAt: at };
  hub.answer('get', '/notes', {
    items: [
      { ...note, id: 'note-1', deviceId: 'phone', body: 'Buy milk' },
      { ...note, id: 'note-2', deviceId: 'desk', body: 'Written here' },
      { ...note, id: 'note-0', deviceId: 'phone', body: 'An old one' },
    ],
  });
  await open();
  hub.publish({ type: 'note.created', data: { noteId: 'note-1', deviceId: 'phone' } });
  hub.publish({ type: 'note.created', data: { noteId: 'note-2', deviceId: 'desk' } });
  await expectNews(['phone', 'Buy milk']);
});

test('a finished reminder is shown once, and a job that only changed is not', async () => {
  const job = {
    id: 'job-1',
    name: 'Water the plants',
    kind: 'reminder' as const,
    schedule: '0 9 * * *',
    timeZone: 'UTC',
    enabled: true,
    parameters: { message: 'The ones in the kitchen' },
    createdAt: at,
    updatedAt: at,
  };
  const run = {
    id: 'run-1',
    trigger: 'schedule' as const,
    status: 'succeeded' as const,
    startedAt: at,
  };
  hub.answer('get', '/jobs/{jobId}', ({ path }) => {
    if (path.endsWith('running'))
      return { ...job, lastRun: { ...run, id: 'run-2', status: 'running' } };
    if (path.endsWith('old')) {
      return { ...job, lastRun: { ...run, id: 'run-0', finishedAt: '2026-01-01T03:04:05Z' } };
    }
    return { ...job, lastRun: { ...run, finishedAt: at } };
  });
  await open();
  for (const jobId of ['running', 'old', 'job-1']) {
    hub.publish({ type: 'job.updated', data: { jobId } });
  }
  await expectNews(['Water the plants', 'The ones in the kitchen']);
});

test('an approval names the tool and not what the agent wants to run', async () => {
  hub.answer('get', '/agent-approvals', {
    items: [
      {
        id: 'approval-1',
        sessionId: 'session-1',
        tool: 'Bash',
        summary: 'curl https://example.com/?key=secret',
        status: 'pending',
        createdAt: at,
      },
    ],
  });
  await open();
  const data = { approvalId: 'approval-1', sessionId: 'session-1' };
  hub.publish({ type: 'agent.approval.updated', data });
  await expectNews(['An agent needs your approval', 'It wants to use Bash']);
  expect(hub.requests.at(-1)?.query).toMatchObject({ status: 'pending' });
});

test('switched off, nothing is asked and nothing is shown', async () => {
  await open();
  await shell.show({ notifications: false });
  hub.publish({ type: 'file.created', data: { fileId: 'file-1' } });
  await act(() => new Promise((resolve) => setTimeout(resolve, 700)));
  expect(hub.countOf('get', '/files/{fileId}')).toBe(0);
  expect(shell.calls.notify).not.toHaveBeenCalled();
});
