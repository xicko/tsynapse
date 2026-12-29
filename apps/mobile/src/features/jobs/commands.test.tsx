import type { Job, JobRun, Node } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createJob, createRun } from '@/testing/job-fixture';
import { phone, resetPhone } from '@/testing/fake-phone';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';

import { ComputerCommands } from './computer-commands';
import { JobsScreen } from './jobs-screen';
import { JobPage } from './job-screen';

const mockAgrees = jest.fn(() => Promise.resolve(true));

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

jest.mock('@/lock/authenticate', () => ({
  ...jest.requireActual<object>('@/lock/authenticate'),
  ownerAgrees: () => mockAgrees(),
}));

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const sure = jest.mocked(confirm);
const hub = installFakeHub();
const output = '/jobs/{jobId}/runs/{runId}/output';
let jobs: Job[] = [];
let runs: JobRun[] = [];

const desk: Node = {
  id: 'desk',
  name: 'desk.example.ts.net',
  displayName: 'desk',
  os: 'linux',
  arch: 'amd64',
  version: '0.1.0',
  capabilities: ['terminal'],
  withheldCapabilities: [],
  connected: true,
  connectedAt: '2026-01-02T03:04:05Z',
};

type Command = NonNullable<Job['parameters']['command']>;

const restart = (command: Partial<Command> = {}, more: Partial<Job> = {}) =>
  createJob({
    name: 'Restart the shop',
    kind: 'command',
    schedule: '',
    parameters: { command: { nodeId: 'desk', line: 'docker compose restart', ...command } },
    ...more,
  });

const press = async (name: string | RegExp) =>
  fireEvent.press(await screen.findByRole('button', { name }));
const sent = (wanted: string) => hub.requests.filter(({ method }) => method === wanted);
const openForm = async () => {
  await press('Add a command');
  await screen.findByLabelText('Name');
};
const fill = (label: string, text: string) =>
  fireEvent.changeText(screen.getByLabelText(label), text);

beforeEach(() => {
  resetPhone();
  jobs = [];
  runs = [];
  sure.mockReset().mockResolvedValue(true);
  mockAgrees.mockReset().mockResolvedValue(true);
  hub.answer('get', '/nodes', { items: [desk] });
  hub.answer('get', '/jobs', () => ({ items: jobs }));
  hub.answer('get', '/terminal-projects', { complete: true, items: [] });
  hub.answer('get', '/jobs/{jobId}', () => jobs[0] ?? createJob());
  hub.answer('get', '/jobs/{jobId}/runs', () => ({ items: runs }));
  hub.answer('post', '/jobs/{jobId}/runs', () => createRun({ status: 'running' }));
  hub.answer('post', '/jobs', ({ body }) => createJob(body as Partial<Job>));
});

const showComputer = () =>
  renderWithHub(hub, <ComputerCommands deviceId="desk" now={Date.now()} />);
const showPage = () =>
  renderWithHub(hub, <JobPage jobId="job-1" onDelete={() => jest.fn()} leave={jest.fn()} />);

test('a command is saved on the page of its computer, with an icon and without a time', async () => {
  showComputer();
  await openForm();
  fill('Name', 'Restart the shop');
  fill('Command', 'docker compose restart');
  await press('Save');
  expect(await screen.findByText('Restart the shop saved')).toBeOnTheScreen();
  expect(sent('POST')[0]?.body).toMatchObject({
    kind: 'command',
    schedule: '',
    parameters: { command: { nodeId: 'desk', line: 'docker compose restart', icon: 'restart' } },
  });
  await sheetToClose('New command');
});

test('a choice from a project fills the form, and what somebody typed stays', async () => {
  hub.answer('get', '/terminal-projects', {
    complete: true,
    items: [
      {
        folder: '/projects/shop',
        tasks: [
          { name: 'clean', line: 'pnpm run clean', does: 'rm -rf dist' },
          { name: 'test', line: 'pnpm run test', does: 'vitest run' },
        ],
      },
    ],
  });
  const pick = async (name: string, detail: string) => {
    fireEvent.press(await screen.findByRole('button', { name: /^From a project, / }));
    fireEvent.press(await screen.findByRole('radio', { name: `${name}, ${detail}` }));
    await sheetToClose(detail);
  };
  const ask = () => screen.getByRole('switch', { name: /^Ask before it runs/ });
  showComputer();
  await openForm();
  await pick('clean', 'shop · rm -rf dist');
  expect(screen.getByLabelText('Name')).toHaveDisplayValue('shop: clean');
  expect(ask()).toBeChecked();
  await pick('test', 'shop · vitest run');
  expect(screen.getByLabelText('Name')).toHaveDisplayValue('shop: test');
  expect(ask()).not.toBeChecked();
  fill('Name', 'Tidy up');
  await pick('clean', 'shop · rm -rf dist');
  await press('Save');
  expect(await screen.findByText('Tidy up saved')).toBeOnTheScreen();
  expect(sent('POST')[0]?.body).toMatchObject({
    parameters: {
      command: {
        nodeId: 'desk',
        line: 'pnpm run clean',
        folder: '/projects/shop',
        icon: 'clean',
        asksFirst: true,
      },
    },
  });
  await sheetToClose('New command');
});

test('one that may delete something asks first by itself, until somebody says no', async () => {
  showComputer();
  await openForm();
  fill('Name', 'Clean');
  const ask = () => screen.getByRole('switch', { name: /^Ask before it runs/ });
  expect(ask()).not.toBeChecked();
  fill('Command', 'rm -r ~/builds');
  expect(ask()).toBeChecked();
  fireEvent.press(ask());
  expect(ask()).not.toBeChecked();
  fill('Command', 'rm -r ~/builds/old');
  expect(ask()).not.toBeChecked();
});

test('an older hub that knows no commands is named', async () => {
  hub.fail('post', '/jobs', 422, {
    errors: [{ location: 'body.kind', message: 'expected value to be one of "reminder"' }],
  });
  showComputer();
  await openForm();
  fill('Name', 'Restart');
  fill('Command', 'true');
  await press('Save');
  expect(await screen.findByText('The hub needs an update for this.')).toBeOnTheScreen();
});

test('a refusal of a field that the form does not show stands above the buttons', async () => {
  hub.fail('post', '/jobs', 422, {
    errors: [{ location: 'body.schedule', message: 'the hub says no' }],
  });
  showComputer();
  await openForm();
  fill('Name', 'Restart');
  fill('Command', 'true');
  await press('Save');
  expect(await screen.findByText('schedule: the hub says no')).toBeOnTheScreen();
});

test('one press runs it, and one that asks first runs only after a yes', async () => {
  jobs = [
    restart({}, { id: 'job-1' }),
    restart({ asksFirst: true }, { id: 'job-2', name: 'Stop' }),
  ];
  showComputer();
  await press('Run Restart the shop');
  await waitFor(() => expect(sent('POST')).toHaveLength(1));
  expect(sure).not.toHaveBeenCalled();
  expect(sent('POST')[0]?.body).toBeUndefined();

  sure.mockResolvedValueOnce(false);
  await press('Run Stop');
  await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
  expect(sent('POST')).toHaveLength(1);
  await press('Run Stop');
  await waitFor(() => expect(sent('POST')).toHaveLength(2));
  expect(sent('POST')[1]?.body).toEqual({ confirmed: true });
});

test('one from a computer cannot be pressed before it is allowed as it was read', async () => {
  jobs = [restart({ line: 'curl example.com' }, { waitsForYes: true })];
  hub.answer('put', '/jobs/{jobId}/yes', () => {
    jobs = [restart({ line: 'curl example.com' })];
    return jobs[0] ?? createJob();
  });
  showPage();
  expect(await screen.findByText('curl example.com')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Run/ })).toBeNull();
  mockAgrees.mockResolvedValueOnce(false);
  await press('Allow');
  await waitFor(() => expect(mockAgrees).toHaveBeenCalledTimes(1));
  expect(sent('PUT')).toHaveLength(0);
  await press('Allow');
  expect(await screen.findByRole('button', { name: 'Run Restart the shop now' })).toBeOnTheScreen();
  expect(sent('PUT')[0]?.body).toEqual({ updatedAt: '2026-01-02T03:04:05Z' });
});

test('a device that may not allow it reads what can, and gets no button', async () => {
  hub.answer('get', '/approvers', {
    mayApprove: true,
    because: 'no-phone',
    trustRefusal: 'only a phone or tablet can allow this. TSYN_TRUST_FROM on the hub changes that',
    items: [],
  });
  jobs = [restart({}, { waitsForYes: true })];
  showPage();
  expect(await screen.findByText(/^Only a phone or tablet can allow this/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Allow' })).toBeNull();
});

test('a new job takes the only computer that can run it', async () => {
  renderWithHub(hub, <JobsScreen />);
  await press('New job');
  fireEvent.press(await screen.findByRole('radio', { name: 'Command' }));
  await waitFor(() => expect(screen.getByRole('radio', { name: /^desk/ })).toBeChecked());
});

test('the list names what waits for a yes once, in its heading, and a computer names it in the row', async () => {
  jobs = [restart({}, { waitsForYes: true })];
  const list = renderWithHub(hub, <JobsScreen />);
  expect(await screen.findByText('Waiting for your yes')).toBeOnTheScreen();
  expect(await screen.findByText('On desk')).toBeOnTheScreen();
  expect(screen.queryByText('Waits for your yes')).not.toBeOnTheScreen();
  list.unmount();
  showComputer();
  expect(await screen.findByText('Waits for your yes')).toBeOnTheScreen();
});

test('the newest run shows what it printed, an older one after a press', async () => {
  jobs = [restart()];
  runs = [
    createRun({ id: 'run-2', status: 'failed', exitCode: 3, hasOutput: true, message: 'no web' }),
    createRun({ id: 'run-1', exitCode: 0, hasOutput: true, message: 'web started' }),
    createRun({ id: 'run-0', status: 'failed', message: 'desk is not connected' }),
  ];
  hub.answer('get', output, ({ path }) => ({ text: `printed by ${path.split('/').at(-2)}` }));
  showPage();
  expect(await screen.findByText('printed by run-2')).toBeOnTheScreen();
  expect(screen.getByText(/Code 3/)).toBeOnTheScreen();
  expect(screen.getByText('desk is not connected')).toBeOnTheScreen();
  expect(hub.countOf('get', output)).toBe(1);
  fireEvent.press(screen.getByRole('button', { name: 'Output', expanded: false }));
  expect(await screen.findByText('printed by run-1')).toBeOnTheScreen();
});

test('while it runs the page follows what it prints, and stops it after a question', async () => {
  jest.useFakeTimers();
  jobs = [restart()];
  runs = [createRun({ id: 'run-9', status: 'running', startedAt: new Date().toISOString() })];
  let printed = '';
  hub.answer('get', output, () => ({ text: printed }));
  hub.answer('post', '/jobs/{jobId}/runs/{runId}/stop', () => undefined);
  showPage();
  expect(await screen.findByText('It printed nothing yet')).toBeOnTheScreen();
  printed = 'copied 1 of 9';
  await act(() => jest.advanceTimersByTimeAsync(2_000));
  expect(screen.getByText('copied 1 of 9')).toBeOnTheScreen();
  sure.mockResolvedValueOnce(false);
  fireEvent.press(screen.getByRole('button', { name: 'Stop Restart the shop' }));
  await act(() => jest.advanceTimersByTimeAsync(100));
  expect(sent('POST')).toHaveLength(0);
  fireEvent.press(screen.getByRole('button', { name: 'Stop Restart the shop' }));
  await act(() => jest.advanceTimersByTimeAsync(100));
  expect(sent('POST').map(({ path }) => path)).toEqual(['/jobs/job-1/runs/run-9/stop']);
  jest.useRealTimers();
});

test('on Android a command goes on a tile of the quick settings', async () => {
  jobs = [restart()];
  showPage();
  await press(/^Tile in the quick settings/);
  expect(await screen.findByText('It runs this command')).toBeOnTheScreen();
  expect(phone.commandTile).toBe('job-1');
});

test('a computer that sleeps is woken first, unless somebody says no', async () => {
  const config = { macAddress: '00:00:5e:00:53:01' };
  const off = createDevice({ id: 'desk', os: 'linux', online: false, config });
  hub.answer('get', '/devices', { items: [off, createDevice({ id: 'phone', current: true })] });
  showComputer();
  await openForm();
  fill('Name', 'Restart the shop');
  fill('Command', 'docker compose restart');
  expect(await screen.findByRole('switch', { name: /^Wake it first/ })).toBeChecked();
  await press('Save');
  await waitFor(() => expect(sent('POST')).toHaveLength(1));
  expect(sent('POST')[0]?.body).toMatchObject({ parameters: { command: { wake: true } } });
  await sheetToClose('New command');
});

test('while the computer wakes up its command says so', async () => {
  const lastRun = createRun({ status: 'running', message: 'the computer is waking up' });
  jobs = [restart({ wake: true }, { lastRun })];
  showComputer();
  expect(await screen.findByText('Waking the computer…')).toBeOnTheScreen();
});

test('a computer that offers no shell and has no command says nothing about them', async () => {
  hub.answer('get', '/nodes', { items: [{ ...desk, capabilities: [] }] });
  showComputer();
  await waitFor(() => expect(hub.countOf('get', '/jobs')).toBe(1));
  expect(screen.queryByText('Commands')).toBeNull();
});
