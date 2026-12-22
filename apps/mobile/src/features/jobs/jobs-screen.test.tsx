import type { Job, JobRun } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';

import { installFakeHub } from '@/testing/fake-hub';
import { createJob, createRun } from '@/testing/job-fixture';
import { createGate } from '@/testing/gate';
import { paintedText } from '@/testing/painted-text';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';
import { useThemeStore } from '@/theme/theme-store';

import { JobsScreen } from './jobs-screen';

const hub = installFakeHub();
let jobs: Job[] = [];

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const toggle = (name: string) => screen.getByRole('switch', { name: `${name} enabled` });
const change = (id: string, part: Partial<Job>) => {
  jobs = jobs.map((job) => (job.id === id ? { ...job, ...part } : job));
  return jobs.find((job) => job.id === id) ?? createJob();
};
const lastRun = (part: Partial<JobRun>): Partial<Job> => ({ lastRun: createRun(part) });

beforeEach(() => {
  jest.useFakeTimers();
  jobs = [
    createJob({ id: 'water', name: 'Water', enabled: false }),
    createJob({ id: 'stand', name: 'Stand up' }),
  ];
  hub.answer('get', '/jobs', () => ({ items: jobs }));
  hub.answer('patch', '/jobs/{jobId}', ({ path, body }) =>
    change(path.slice('/jobs/'.length), body as Partial<Job>),
  );
});

afterEach(() => jest.useRealTimers());

async function open() {
  renderWithHub(hub, <JobsScreen />);
  await screen.findByText('Stand up');
}

test('invites to add a job when there are none', async () => {
  jobs = [];
  renderWithHub(hub, <JobsScreen />);
  expect(await screen.findByText('No jobs yet')).toBeOnTheScreen();
  expect(button('New job')).toBeOnTheScreen();
});

test('tells what a job does, when it runs next in its own zone and how it went', async () => {
  jobs = [
    createJob({
      id: 'site',
      name: 'Site',
      kind: 'health_check',
      schedule: '*/5 * * * *',
      timeZone: 'Asia/Tokyo',
      parameters: { url: 'http://example.com/health' },
      nextRunAt: '2030-03-10T23:30:00Z',
      ...lastRun({ status: 'failed', message: 'status 503' }),
    }),
    createJob({
      id: 'move',
      name: 'Move',
      kind: 'day_count',
      enabled: false,
      parameters: { since: '2025-01-01', message: 'days here' },
    }),
  ];
  renderWithHub(hub, <JobsScreen />);
  expect(await screen.findByText('Health check · Every 5 minutes')).toBeOnTheScreen();
  expect(screen.getByText('http://example.com/health')).toBeOnTheScreen();
  expect(screen.getByText(/^Next: .*08:30.*\(Asia\/Tokyo\)/)).toBeOnTheScreen();
  expect(screen.getByText('Failed')).toBeOnTheScreen();
  expect(screen.getByText('status 503')).toBeOnTheScreen();
  expect(screen.getByText('Since 2025-01-01: days here')).toBeOnTheScreen();
  expect(screen.getByText('Paused')).toBeOnTheScreen();
  expect(screen.getByText('Never ran')).toBeOnTheScreen();
});

test('reads the next page of jobs at the end of the list', async () => {
  hub.answer('get', '/jobs', ({ query }) =>
    query['cursor'] === 'water'
      ? { items: jobs.slice(1) }
      : { items: jobs.slice(0, 1), nextCursor: 'water' },
  );
  renderWithHub(hub, <JobsScreen />);
  await screen.findByText('Water');
  fireEvent(screen.getByTestId('query-list'), 'endReached');
  expect(await screen.findByText('Stand up')).toBeOnTheScreen();
  expect(screen.getByText('Water')).toBeOnTheScreen();
});

test('follows a job that changes elsewhere', async () => {
  await open();
  await hub.connect();
  change('stand', { name: 'Stretch' });
  hub.publish({ type: 'job.updated', data: { jobId: 'stand' } });
  expect(await screen.findByText('Stretch')).toBeOnTheScreen();
});

test('a switch moves at once and sends only that it is on', async () => {
  const saving = createGate();
  hub.answer('patch', '/jobs/{jobId}', async ({ body }) => {
    await saving.pass();
    return change('water', body as Partial<Job>);
  });
  await open();
  fireEvent.press(toggle('Water'));
  await waitFor(() => expect(toggle('Water')).toBeChecked());
  expect(toggle('Water')).toBeBusy();
  expect(toggle('Stand up')).not.toBeBusy();
  saving.open();
  await waitFor(() => expect(toggle('Water')).not.toBeBusy());
  expect(toggle('Water')).toBeChecked();
  expect(hub.requests.find(({ method }) => method === 'PATCH')).toMatchObject({
    path: '/jobs/water',
    body: { enabled: true },
  });
});

test('a refused switch goes back and says why', async () => {
  await open();
  hub.fail('patch', '/jobs/{jobId}', 500, { detail: 'the database is away' });
  fireEvent.press(toggle('Water'));
  expect(await screen.findByText('Water was not changed')).toBeOnTheScreen();
  expect(screen.getByText('the database is away')).toBeOnTheScreen();
  await waitFor(() => expect(toggle('Water')).not.toBeChecked());
});

test('runs a job once and follows it until it ends, without an event', async () => {
  hub.respond('post', '/jobs/{jobId}/runs', () => {
    change('stand', lastRun({ status: 'running' }));
    return Response.json(createRun({ status: 'running' }), { status: 202 });
  });
  await open();
  const run = button('Run Stand up now');
  fireEvent.press(run);
  fireEvent.press(run);
  expect(await screen.findByText('Stand up started')).toBeOnTheScreen();
  await waitFor(() => expect(button('Run Stand up now')).toBeDisabled());
  fireEvent.press(button('Run Stand up now'));
  expect(hub.countOf('post', '/jobs/{jobId}/runs')).toBe(1);
  change('stand', lastRun({ status: 'succeeded' }));
  await act(() => jest.advanceTimersByTimeAsync(2_500));
  expect(await screen.findByText('Succeeded')).toBeOnTheScreen();
  expect(button('Run Stand up now')).toBeEnabled();
  const settled = hub.countOf('get', '/jobs');
  await act(() => jest.advanceTimersByTimeAsync(20_000));
  expect(hub.countOf('get', '/jobs')).toBe(settled);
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

test('deletes a job after a question, also when it is already gone', async () => {
  await open();
  hub.respond('delete', '/jobs/{jobId}', () => {
    jobs = jobs.slice(0, 1);
    return new Response('{"detail":"job not found"}', { status: 404 });
  });
  fireEvent.press(button('Delete Stand up'));
  expect(await screen.findByText('Its history goes too.')).toBeOnTheScreen();
  expect(hub.countOf('delete', '/jobs/{jobId}')).toBe(0);
  fireEvent.press(screen.getAllByRole('button', { name: 'Delete' }).at(-1) ?? button('Delete'));
  expect(await screen.findByText('Stand up deleted')).toBeOnTheScreen();
  await waitFor(() => expect(screen.queryByText('Stand up')).not.toBeOnTheScreen());
  expect(screen.getByText('Water')).toBeOnTheScreen();
  await sheetToClose('Its history goes too.');
});

test.each(['light', 'dark'] as const)('every text is readable on the %s theme', async (theme) => {
  act(() => useThemeStore.setState({ theme }));
  change('water', lastRun({ status: 'failed', message: 'status 503' }));
  change('stand', lastRun({ status: 'succeeded' }));
  await open();
  const texts = paintedText(tamaguiConfig.themes[theme].background.val);
  expect(texts.map(({ text }) => text)).toEqual(
    expect.arrayContaining(['Failed', 'Succeeded', 'Delete', 'Run now', 'Paused']),
  );
  expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
});
