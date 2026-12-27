import type { Job, JobRun } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { createJob, createRun } from '@/testing/job-fixture';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';

import { ComputerCommands } from './computer-commands';
import { JobPage } from './job-screen';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const sure = jest.mocked(confirm);
const hub = installFakeHub();
const inTwoHours = () => new Date(Date.now() + 2 * 3_600_000).toISOString();
let job = createJob();

const saved = (asksFirst: boolean, run: Partial<JobRun>): Job =>
  createJob({
    name: 'Restart the shop',
    kind: 'command',
    schedule: '',
    parameters: { command: { nodeId: 'desk', line: 'true', waitHours: 12, asksFirst } },
    lastRun: createRun({ status: 'running', trigger: 'manual', waitUntil: inTwoHours(), ...run }),
  });

const press = async (name: string | RegExp) =>
  fireEvent.press(await screen.findByRole('button', { name }));
const posted = () => hub.requests.filter(({ method }) => method === 'POST');
const showComputer = () =>
  renderWithHub(hub, <ComputerCommands deviceId="desk" now={Date.now()} />);

beforeEach(() => {
  sure.mockReset().mockResolvedValue(true);
  isLinked(true);
  hub.answer('get', '/jobs', () => ({ items: [job] }));
  hub.answer('get', '/jobs/{jobId}', () => job);
  hub.answer('get', '/jobs/{jobId}/runs', () => ({ items: job.lastRun ? [job.lastRun] : [] }));
  hub.answer('post', '/jobs/{jobId}/runs', () => createRun({ status: 'running' }));
  hub.answer('post', '/jobs', ({ body }) => createJob(body as Partial<Job>));
});

afterEach(() => jest.useRealTimers());

const isLinked = (connected: boolean) =>
  hub.answer('get', '/nodes', {
    items: [
      {
        id: 'desk',
        name: 'desk.example.ts.net',
        displayName: 'desk',
        os: 'linux',
        arch: 'amd64',
        version: '0.1.0',
        capabilities: ['terminal'],
        withheldCapabilities: [],
        connected,
        connectedAt: '2026-01-02T03:04:05Z',
      },
    ],
  });

const fillForm = async () => {
  await press('Add a command');
  fireEvent.changeText(await screen.findByLabelText('Name'), 'Restart the shop');
  fireEvent.changeText(screen.getByLabelText('Command'), 'true');
  await press(/^When the computer is offline/);
  await press('Wait up to 12 h');
  await screen.findByRole('button', { name: 'When the computer is offline, Wait up to 12 h' });
  await press('Save');
};

test('a new command waits for its computer only when somebody wants it', async () => {
  showComputer();
  await fillForm();
  await waitFor(() => expect(posted()).toHaveLength(1));
  expect(posted()[0]?.body).toMatchObject({ parameters: { command: { waitHours: 12 } } });
  await sheetToClose('New command');
});

test('an older hub does not drop that wish in silence', async () => {
  hub.fail('post', '/jobs', 422, {
    errors: [{ location: 'body.parameters.command.waitHours', message: 'unexpected property' }],
  });
  showComputer();
  await fillForm();
  expect(await screen.findByText('The hub needs an update for this.')).toBeOnTheScreen();
});

test('a run that waits says until when, and it can be taken off', async () => {
  job = saved(false, { id: 'run-9', message: 'desk is not connected' });
  hub.answer('post', '/jobs/{jobId}/runs/{runId}/stop', () => undefined);
  showComputer();
  expect(await screen.findByText(/^Runs when it is back, until /)).toBeOnTheScreen();

  renderWithHub(hub, <JobPage jobId="job-1" onDelete={() => jest.fn()} leave={jest.fn()} />);
  expect(await screen.findByText('Waits, because desk is not connected')).toBeOnTheScreen();
  expect(screen.queryByText('Output')).toBeNull();
  sure.mockResolvedValueOnce(false);
  await press('Remove Restart the shop');
  await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
  expect(posted()).toHaveLength(0);
  await press('Remove Restart the shop');
  await waitFor(() => expect(posted()).toHaveLength(1));
  expect(posted()[0]?.path).toBe('/jobs/job-1/runs/run-9/stop');
});

test('one that asks first is pressed again once its computer is back', async () => {
  job = saved(true, { asksSince: new Date().toISOString() });
  showComputer();
  expect(await screen.findByText('The computer is back. Press to run it')).toBeOnTheScreen();
  await press('Run Restart the shop');
  await waitFor(() => expect(posted()).toHaveLength(1));
  expect(sure).toHaveBeenCalledTimes(1);
  expect(posted()[0]?.body).toEqual({ confirmed: true });
});

test('the commands stay when the computers fail, and nothing asks for them on and on', async () => {
  jest.useFakeTimers();
  job = saved(false, {});
  hub.fail('get', '/nodes', 503);
  showComputer();
  await act(() => jest.advanceTimersByTimeAsync(10_000));
  const asked = hub.countOf('get', '/nodes');
  await act(() => jest.advanceTimersByTimeAsync(20_000));
  expect(screen.getByText('Restart the shop')).toBeOnTheScreen();
  expect(hub.countOf('get', '/nodes')).toBe(asked);
});

const missed = (asksFirst: boolean, waitHours?: number): Job => {
  const command = { nodeId: 'desk', line: 'true', asksFirst, ...(waitHours ? { waitHours } : {}) };
  const lastRun = createRun({
    status: 'failed',
    trigger: 'manual',
    message: 'desk is not connected',
    computerAway: true,
  });
  return { ...saved(asksFirst, {}), parameters: { command }, lastRun };
};
const showPage = () =>
  renderWithHub(hub, <JobPage jobId="job-1" onDelete={() => jest.fn()} leave={jest.fn()} />);

test('a run that missed its computer can wait for it once', async () => {
  job = missed(true);
  isLinked(false);
  showPage();
  expect(await screen.findByText('Waits up to 24 h')).toBeOnTheScreen();
  sure.mockResolvedValueOnce(false);
  await press('Run Restart the shop when it is back');
  await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
  expect(posted()).toHaveLength(0);
  await press('Run Restart the shop when it is back');
  await waitFor(() => expect(posted()).toHaveLength(1));
  expect(posted()[0]?.body).toEqual({ confirmed: true, waitHours: 24 });
});

test('it waits as long as its command says', async () => {
  job = missed(false, 2);
  isLinked(false);
  showPage();
  await press('Run Restart the shop when it is back');
  await waitFor(() => expect(posted()).toHaveLength(1));
  expect(posted()[0]?.body).toEqual({ waitHours: 2 });
});

test('nothing waits for a computer that nobody knows to be away', async () => {
  job = missed(false);
  hub.respond('get', '/nodes', () => new Promise(() => undefined));
  const page = showPage();
  expect(await screen.findAllByText('desk is not connected')).not.toHaveLength(0);
  expect(screen.queryByText('Run when it is back')).not.toBeOnTheScreen();
  page.unmount();

  isLinked(true);
  showPage();
  expect(await screen.findByText('On desk')).toBeOnTheScreen();
  expect(screen.queryByText('Run when it is back')).not.toBeOnTheScreen();
});
