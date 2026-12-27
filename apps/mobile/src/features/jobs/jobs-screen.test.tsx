import type { Job, JobRun } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { tamaguiConfig } from '@tsynapse/ui';

import { installFakeHub } from '@/testing/fake-hub';
import { createJob, createRun } from '@/testing/job-fixture';
import { createGate } from '@/testing/gate';
import { paintedText } from '@/testing/painted-text';
import { renderWithHub } from '@/testing/render-with-hub';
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

const nameOf = ({ props }: { readonly props: Record<string, unknown> }) =>
  String(props['aria-label'] ?? props['children']).replace(/ enabled$/, '');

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

test('the actions of a row switch, edit and delete its job', async () => {
  hub.answer('delete', '/jobs/{jobId}', () => undefined);
  await open();
  const actionsOf = (name: RegExp) =>
    (button(name).props['accessibilityActions'] as { label: string }[]).map(({ label }) => label);
  const choose = (actionName: string) =>
    fireEvent(button(/^Stand up/), 'accessibilityAction', { nativeEvent: { actionName } });
  expect(actionsOf(/^Stand up/)).toEqual([
    'History',
    'Run now',
    'Edit',
    'Pause',
    'Make a rule',
    'Delete',
  ]);
  expect(actionsOf(/^Water/)).toContain('Turn on');

  choose('switch');
  await waitFor(() => expect(toggle('Stand up').props['aria-checked']).toBe(false));
  choose('delete');
  fireEvent.press(await screen.findByRole('button', { name: 'Delete' }));
  await waitFor(() => expect(hub.countOf('delete', '/jobs/{jobId}')).toBe(1));
  choose('edit');
  expect(await screen.findByTestId('job-sheet')).toBeOnTheScreen();
});

test.each([
  { status: 'failed', starts: 'A job fails' },
  { status: 'succeeded', starts: 'A job is done' },
] as const)('makes a rule of a job that $status', async ({ status, starts }) => {
  change('stand', lastRun({ status }));
  await open();
  fireEvent(button(/^Stand up/), 'accessibilityAction', { nativeEvent: { actionName: 'rule' } });
  expect(await screen.findByRole('radio', { name: starts })).toBeChecked();
  expect(screen.getByRole('radio', { name: 'Stand up' })).toBeChecked();
});

test('puts what fails first and what is off last, each with its plan', async () => {
  const soon = new Date(Date.now() + 3 * 3_600_000).toISOString();
  jobs = [
    createJob({ id: 'move', name: 'Move', enabled: false, ...lastRun({ status: 'failed' }) }),
    createJob({ id: 'stand', name: 'Stand up', nextRunAt: soon }),
    createJob({
      id: 'site',
      name: 'Site',
      kind: 'health_check',
      schedule: '*/5 * * * *',
      timeZone: 'America/New_York',
      ...lastRun({ status: 'failed', message: 'status 503' }),
    }),
  ];
  await open();
  const shown = screen.getAllByRole(/^(heading|switch)$/).map(nameOf);
  expect(shown).toEqual(['Failing', 'Site', 'On', 'Stand up', 'Off', 'Move']);
  expect(button(/^Site, Failed .* · status 503, Every 5 minutes \(New York\)/)).toBeOnTheScreen();
  expect(button(/^Stand up, .* · next in 3 h$/)).toBeOnTheScreen();
  expect(button(/^Move, (?!.*(Failed|next))/)).toBeOnTheScreen();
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

test.each(['light', 'dark'] as const)('every text is readable on the %s theme', async (theme) => {
  act(() => useThemeStore.setState({ theme }));
  change('water', lastRun({ status: 'failed', message: 'status 503' }));
  change('stand', lastRun({ status: 'failed', message: 'status 502' }));
  await open();
  const texts = paintedText(tamaguiConfig.themes[theme].background.val);
  expect(texts.map(({ text }) => text)).toEqual(
    expect.arrayContaining(['Failing', 'Off', 'Water', 'Stand up']),
  );
  expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
});
