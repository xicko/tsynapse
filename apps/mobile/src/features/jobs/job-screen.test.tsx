import type { Job, JobRun } from '@tsynapse/api';
import { act, fireEvent, waitFor } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createJob, createRun } from '@/testing/job-fixture';
import { openApp } from '@/testing/open-app';
import { resizeWindow } from '@/testing/resize-window';

const hub = installFakeHub();
let job: Job;
let runs: JobRun[] = [];

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const list = () => screen.getByTestId('job-runs');

beforeEach(() => {
  job = createJob();
  runs = [
    createRun({ id: 'run-2', trigger: 'manual', finishedAt: '2026-01-02T03:04:06.500Z' }),
    createRun({ id: 'run-1', status: 'failed', message: 'no device answered' }),
  ];
  hub.answer('get', '/jobs', () => ({ items: [job] }));
  hub.answer('get', '/jobs/{jobId}', () => job);
  hub.answer('get', '/jobs/{jobId}/runs', () => ({ items: runs }));
});

afterEach(() => jest.useRealTimers());

const open = async () => {
  const app = await openApp(hub, '/jobs/job-1');
  await screen.findByText('Stretch your legs');
  return app;
};

test('opens the history of a job from the list and goes back', async () => {
  const app = await openApp(hub, '/crons');
  fireEvent.press(await screen.findByRole('button', { name: /^Stand up, / }));
  expect(await screen.findByText('By hand · 1.5 s')).toBeOnTheScreen();
  expect(screen.getByText('no device answered')).toBeOnTheScreen();
  expect(app.getPathname()).toBe('/jobs/job-1');
});

test('the history is one list under each other, also in a wide window', async () => {
  resizeWindow(1440);
  await openApp(hub, '/jobs/job-1');
  expect(await screen.findByText('By hand · 1.5 s')).toBeOnTheScreen();
  const { data, getItemCount } = list().props as {
    readonly data: unknown;
    readonly getItemCount: (data: unknown) => number;
  };
  expect(getItemCount(data)).toBe(runs.length);
});

test('a run that a rule or a tag started names it', async () => {
  runs = [
    createRun({ id: 'run-3', trigger: 'rule', startedBy: 'Coming home' }),
    createRun({ id: 'run-2', trigger: 'tag', startedBy: 'Door' }),
    createRun({ id: 'run-1', trigger: 'manual' }),
  ];
  await open();
  for (const start of ['By “Coming home”', 'By “Door”', 'By hand']) {
    expect(await screen.findByText(start)).toBeOnTheScreen();
  }
});

test('only a run whose prompt went out says that it woke the computer', async () => {
  const wokenAt = '2026-01-02T03:04:06Z';
  runs = [
    createRun({ id: 'run-3', status: 'running', wokenAt, message: 'the computer is waking up' }),
    createRun({ id: 'run-2', status: 'skipped', wokenAt, message: 'nobody came' }),
    createRun({ id: 'run-1', wokenAt }),
  ];
  await open();
  expect(await screen.findAllByText('On schedule')).toHaveLength(2);
  expect(screen.getByText('On schedule · Woke the computer')).toBeOnTheScreen();
});

test('older runs that ended the same way are one entry with their number and both ends', async () => {
  jest.useFakeTimers({ now: new Date(2026, 0, 9, 12), doNotFake: ['queueMicrotask'] });
  const at = (day: number, hour: number) => new Date(2026, 0, day, hour).toISOString();
  runs = [
    createRun({ id: 'run-3', startedAt: at(9, 11), finishedAt: at(9, 11) }),
    createRun({
      id: 'run-1',
      message: 'answered 200 OK',
      startedAt: at(2, 9),
      finishedAt: at(2, 9),
      count: 1435,
      lastStartedAt: at(8, 12),
    }),
  ];
  await open();
  expect(await screen.findByText('Succeeded 1,435 times')).toBeOnTheScreen();
  expect(
    screen.getByText('Fri 2 Jan, 09:00:00 to Thu 8 Jan, 12:00:00 (1 day ago)'),
  ).toBeOnTheScreen();
  expect(screen.getByText('Succeeded')).toBeOnTheScreen();
  expect(screen.getByText('On schedule · 0 ms')).toBeOnTheScreen();
  expect(screen.getByText('On schedule')).toBeOnTheScreen();
});

test('reads older runs at the end and offers to try again when that fails', async () => {
  hub.answer('get', '/jobs/{jobId}/runs', { items: runs.slice(0, 1), nextCursor: 'run-2' });
  await open();
  await screen.findByText('By hand · 1.5 s');
  hub.fail('get', '/jobs/{jobId}/runs', 400, { detail: 'bad cursor' });
  fireEvent(list(), 'endReached');
  const more = await screen.findByRole('button', { name: 'Load more' });
  hub.answer('get', '/jobs/{jobId}/runs', ({ query }) =>
    query['cursor'] === 'run-2' ? { items: runs.slice(1) } : { items: [] },
  );
  fireEvent.press(more);
  expect(await screen.findByText('no device answered')).toBeOnTheScreen();
  expect(screen.getByText('By hand · 1.5 s')).toBeOnTheScreen();
});

test('adds a run when the hub tells that it ended', async () => {
  await open();
  await hub.connect();
  runs = [createRun({ id: 'run-3', message: 'sent to 2 devices' }), ...runs];
  hub.publish({ type: 'job.updated', data: { jobId: 'job-1' } });
  expect(await screen.findByText('sent to 2 devices')).toBeOnTheScreen();
});

test('says where the message of a run went', async () => {
  hub.answer('get', '/devices', { items: [createDevice({ id: 'phone-2', displayName: 'Pixel' })] });
  const targets = [
    { provider: 'fcm', deviceId: 'phone-2', state: 'waiting' },
    { provider: 'fcm', deviceId: 'phone', state: 'sent' },
  ] as const;
  runs = [createRun({ id: 'run-1', delivery: { targets: [...targets] } })];
  await open();
  expect(await screen.findByText('Sent to 1 device · Waits for Pixel')).toBeOnTheScreen();
});

test('follows a run that has not ended', async () => {
  runs = [createRun({ id: 'run-3', status: 'running', startedAt: new Date().toISOString() })];
  await open();
  await screen.findByText('Running…');
  runs = [createRun({ id: 'run-3', status: 'succeeded', message: 'done' })];
  await act(() => jest.advanceTimersByTimeAsync(2_500));
  expect(await screen.findByText('done')).toBeOnTheScreen();
});

test('says so when a job never ran', async () => {
  runs = [];
  await open();
  expect(await screen.findByText('This job never ran')).toBeOnTheScreen();
});

test('shows the job when its runs cannot be read, and reads them again on request', async () => {
  hub.fail('get', '/jobs/{jobId}/runs', 500, { detail: 'the database is away' });
  await open();
  expect(await screen.findByText('the database is away')).toBeOnTheScreen();
  expect(button('Edit Stand up')).toBeOnTheScreen();
  expect(screen.queryByText('This job never ran')).toBeNull();
  hub.answer('get', '/jobs/{jobId}/runs', () => ({ items: runs }));
  fireEvent.press(button('Retry'));
  expect(await screen.findByText('By hand · 1.5 s')).toBeOnTheScreen();
  expect(screen.queryByText('the database is away')).toBeNull();
});

test('keeps the runs on the screen when they cannot be read again', async () => {
  await open();
  await screen.findByText('By hand · 1.5 s');
  await hub.connect();
  hub.fail('get', '/jobs/{jobId}/runs', 500, { detail: 'the database is away' });
  hub.publish({ type: 'job.updated', data: { jobId: 'job-1' } });
  expect(await screen.findByText('The database is away. Showing saved data.')).toBeOnTheScreen();
  expect(screen.getByText('By hand · 1.5 s')).toBeOnTheScreen();
  expect(button('Retry')).toBeOnTheScreen();
});

test.each([404, 422])('a link to a job that answers %i leads to the list', async (status) => {
  hub.fail('get', '/jobs/{jobId}', status, { detail: 'job not found' });
  const app = await openApp(hub, '/jobs/old');
  expect(await screen.findByText('This job no longer exists')).toBeOnTheScreen();
  fireEvent.press(button('Go to schedules'));
  await waitFor(() => expect(app.getPathname()).toBe('/crons'));
});

test('a job that is deleted elsewhere while it is open says that it is gone', async () => {
  await open();
  await hub.connect();
  hub.fail('get', '/jobs/{jobId}', 404, { detail: 'job not found' });
  hub.publish({ type: 'job.updated', data: { jobId: 'job-1' } });
  expect(await screen.findByText('This job no longer exists')).toBeOnTheScreen();
});

test('tells what the job does and when it runs next, here and in its own zone', async () => {
  job = createJob({
    kind: 'health_check',
    schedule: '*/5 * * * *',
    timeZone: 'Asia/Tokyo',
    parameters: { url: 'http://example.com/health' },
    nextRunAt: '2030-03-10T23:30:00Z',
    lastRun: createRun({ status: 'failed', message: 'status 503' }),
  });
  await openApp(hub, '/jobs/job-1');
  expect(await screen.findByText('Health check · Every 5 minutes')).toBeOnTheScreen();
  expect(screen.getByText('http://example.com/health')).toBeOnTheScreen();
  expect(screen.getByText(/^Next: .* 2030, .*, in \d+ years$/)).toBeOnTheScreen();
  expect(screen.getByText('status 503')).toBeOnTheScreen();
});

test('runs a job once and follows it until it ends, without an event', async () => {
  hub.respond('post', '/jobs/{jobId}/runs', () => {
    const run = createRun({ status: 'running', startedAt: new Date().toISOString() });
    job = createJob({ lastRun: run });
    return Response.json(run, { status: 202 });
  });
  await open();
  const run = button('Run Stand up now');
  fireEvent.press(run);
  fireEvent.press(run);
  expect(await screen.findByText('Stand up started')).toBeOnTheScreen();
  await waitFor(() => expect(button('Run Stand up now')).toBeDisabled());
  fireEvent.press(button('Run Stand up now'));
  expect(hub.countOf('post', '/jobs/{jobId}/runs')).toBe(1);
  job = createJob({ lastRun: createRun({ status: 'succeeded' }) });
  await act(() => jest.advanceTimersByTimeAsync(2_500));
  await waitFor(() => expect(button('Run Stand up now')).toBeEnabled());
  const settled = hub.countOf('get', '/jobs/{jobId}');
  await act(() => jest.advanceTimersByTimeAsync(20_000));
  expect(hub.countOf('get', '/jobs/{jobId}')).toBe(settled);
});

test.each([
  [409, 'this job is already running'],
  [503, 'the hub is stopping'],
  [404, 'job not found'],
])('a run that is refused with %i says why', async (status, detail) => {
  await open();
  hub.fail('post', '/jobs/{jobId}/runs', status, { detail });
  fireEvent.press(button('Run Stand up now'));
  expect(await screen.findByText('Stand up did not start')).toBeOnTheScreen();
  expect(screen.getByText(detail)).toBeOnTheScreen();
  await waitFor(() => expect(button('Run Stand up now')).toBeEnabled());
});

test.each([204, 404])('goes to the list after a deletion that answers %i', async (status) => {
  const app = await open();
  hub.respond('delete', '/jobs/{jobId}', () => {
    hub.fail('get', '/jobs/{jobId}', 404);
    hub.answer('get', '/jobs', { items: [] });
    return new Response(status === 204 ? null : '{"detail":"job not found"}', { status });
  });
  fireEvent.press(button('Delete Stand up'));
  await screen.findByText('Its history is deleted, too.');
  expect(hub.countOf('delete', '/jobs/{jobId}')).toBe(0);
  fireEvent.press(screen.getAllByRole('button', { name: 'Delete' }).at(-1) ?? button('Delete'));
  await waitFor(() => expect(app.getPathname()).toBe('/crons'));
  expect(await screen.findByText('No jobs yet')).toBeOnTheScreen();
});
