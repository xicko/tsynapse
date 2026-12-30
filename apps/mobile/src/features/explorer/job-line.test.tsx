import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import type { ExplorerEntry, ExplorerJob } from '@tsynapse/api';

import { installFakeHub } from '@/testing/fake-hub';
import { resetPhone } from '@/testing/fake-phone';
import { openApp } from '@/testing/open-app';

import { useSeenJobsStore } from './seen-jobs';
import { useStartedJobsStore } from './started-jobs';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const folder = '/storage/browse?on=laptop&place=home&path=';
const elsewhere = '/settings/licenses';
const film: ExplorerEntry = { name: 'film.mkv', kind: 'file', sizeBytes: 1_500 };
const away = {
  path: 'Films/film.mkv',
  code: 'unreachable',
  reason: 'the server does not answer',
};

const jobOf = (more: Partial<ExplorerJob> = {}): ExplorerJob => ({
  id: 'job-1',
  deviceId: 'laptop',
  kind: 'copy',
  state: 'done',
  names: ['film.mkv'],
  itemCount: 1,
  doneFiles: 0,
  doneBytes: 0,
  problems: [],
  problemCount: 0,
  canUndo: false,
  startedAt: '2026-01-01T00:00:00Z',
  ...more,
});

const failed = jobOf({
  state: 'failed',
  canRetry: true,
  problems: [away],
  problemCount: 1,
  endedAt: '2026-01-01T00:05:00Z',
});

const offerJobs = (...items: readonly ExplorerJob[]) =>
  hub.answer('get', '/explorer/jobs', { items: [...items] });

const jobChanged = (isNews?: boolean) => {
  jest.advanceTimersByTime(1);
  const about = { deviceId: 'laptop', jobId: 'job-1' };
  hub.publish({
    type: 'explorer.job.updated',
    data: isNews === undefined ? about : { ...about, isNews },
  });
};

const follow = (job: ExplorerJob) =>
  act(() => useStartedJobsStore.getState().follow('laptop', job));

const press = async (name: string) => fireEvent.press(await screen.findByRole('button', { name }));

beforeEach(() => {
  resetPhone();
  act(() => {
    useSeenJobsStore.setState({ seen: [] });
    useStartedJobsStore.setState({ started: [], told: [] });
  });
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/nodes', { items: [] });
  hub.answer('get', '/agent-approvals', { items: [] });
  hub.answer('get', '/explorer/places', {
    items: [{ id: 'home', kind: 'home', state: 'ready', can: ['write'] }],
  });
  hub.answer('get', '/explorer/entries', {
    items: [film],
    total: 1,
    mark: 'as-it-is',
    canWrite: true,
  });
  offerJobs();
});

test('a job that failed stays with its reason until it is closed', async () => {
  offerJobs(failed);
  await openApp(hub, folder);
  expect(await screen.findByText('Nothing was copied')).toBeOnTheScreen();
  expect(screen.getByText('film.mkv: The server does not answer.')).toBeOnTheScreen();
  await press('Close');
  await waitFor(() => expect(screen.queryByText('Nothing was copied')).not.toBeOnTheScreen());
  act(() => offerJobs({ ...failed, endedAt: '2026-01-01T00:09:00Z' }));
  act(() => jobChanged());
  expect(await screen.findByText('Nothing was copied')).toBeOnTheScreen();
});

test('a job that failed is tried again and waits for its server', async () => {
  offerJobs(failed);
  const again = jobOf({ state: 'running', isAway: true });
  hub.answer('post', '/explorer/jobs/{jobId}/retry', () => {
    offerJobs(again);
    return again;
  });
  await openApp(hub, folder);
  await press('Try again');
  await act(() => jest.advanceTimersByTimeAsync(1_000));
  expect(await screen.findByText('No answer, tries again')).toBeOnTheScreen();
  expect(screen.queryByText('Nothing was copied')).not.toBeOnTheScreen();
  expect(hub.requests.filter(({ path }) => path === '/explorer/jobs/job-1/retry')).toHaveLength(1);
});

test('a job that cannot be repeated has no button for it', async () => {
  offerJobs({ ...failed, canRetry: false });
  await openApp(hub, folder);
  expect(await screen.findByText('Nothing was copied')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Try again' })).not.toBeOnTheScreen();
});

describe('the end of a job that can be undone', () => {
  const ended = jobOf({ kind: 'trash', canUndo: true });
  const sentence = '1 item is in the trash';

  test('stands only in the line of its open folder', async () => {
    await openApp(hub, folder);
    await screen.findByText('film.mkv');
    follow(jobOf({ kind: 'trash', state: 'running' }));
    offerJobs(ended);
    act(() => jobChanged());
    expect(await screen.findByText(sentence)).toBeOnTheScreen();
    await waitFor(() => expect(useStartedJobsStore.getState().started).toHaveLength(0));
    expect(screen.getAllByText(sentence)).toHaveLength(1);
    expect(screen.getAllByRole('button', { name: 'Undo' })).toHaveLength(1);
  });

  test('is a message on another page', async () => {
    await openApp(hub, elsewhere);
    follow(jobOf({ kind: 'trash', state: 'running' }));
    offerJobs(ended);
    act(() => jobChanged());
    expect(await screen.findByText(sentence)).toBeOnTheScreen();
    expect(screen.getByRole('button', { name: 'Undo' })).toBeOnTheScreen();
  });
});

test('a long job of another device is told once on every page', async () => {
  offerJobs(failed);
  await openApp(hub, elsewhere);
  act(() => jobChanged());
  act(() => jobChanged(true));
  expect(await screen.findByText('Nothing was copied')).toBeOnTheScreen();
  act(() => jobChanged(true));
  await act(() => jest.advanceTimersByTimeAsync(100));
  expect(screen.getAllByText('Nothing was copied')).toHaveLength(1);
});

describe('the question about a name that is taken', () => {
  const asks = (more: Partial<ExplorerJob>) =>
    jobOf({ state: 'asks', question: { name: film.name, here: film, there: film }, ...more });

  test.each([
    ['one file', asks({ files: 1 }), false],
    ['the last of three files', asks({ files: 3, doneFiles: 2, itemCount: 3 }), false],
    ['one file before it is counted', asks({}), false],
    ['one of three files', asks({ files: 3, itemCount: 3 }), true],
    ['a file in a folder', asks({ names: ['Films'] }), true],
  ])('for %s', async (_, job, speaksOfOthers) => {
    offerJobs(job);
    await openApp(hub, folder);
    await act(() => jest.advanceTimersByTimeAsync(1_000));
    await press('Choose');
    expect(await screen.findByRole('button', { name: 'Keep both' })).toBeOnTheScreen();
    const others = screen.queryAllByRole('checkbox', { name: 'The same for all others' });
    expect(others).toHaveLength(speaksOfOthers ? 1 : 0);
  });
});
