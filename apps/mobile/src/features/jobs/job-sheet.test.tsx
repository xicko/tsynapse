import type { ErrorModel, Job } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { SheetManager } from '@tsynapse/ui/sheets';
import { TextInput } from 'react-native';

import { chooseInPicker, fieldOf } from '@/testing/choose-in-picker';
import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { holdThenFail } from '@/testing/hold-then-fail';
import { createJob } from '@/testing/job-fixture';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';

import { JobsScreen } from './jobs-screen';

const hub = installFakeHub();
let jobs: Job[] = [];

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const fields = () => screen.UNSAFE_getAllByType(TextInput);
const field = (label: string) => {
  const found = fields().find(({ props }) => props['aria-label'] === label);
  if (!found) throw new Error(`There is no field ${label}`);
  return found;
};
const valueOf = (label: string) => field(label).props['value'] as string;
const fill = (label: string, text: string) => fireEvent.changeText(field(label), text);
const choose = (name: string) => fireEvent.press(screen.getByRole('radio', { name }));
const bodies = (wanted: string) =>
  hub.requests.filter(({ method }) => method === wanted).map(({ body }) => body);
const invalidFields = () =>
  fields()
    .filter(({ props }) => props['aria-invalid'] === true)
    .map(({ props }) => props['aria-label'] as string);

beforeEach(() => {
  jobs = [];
  jest.spyOn(Intl.DateTimeFormat.prototype, 'resolvedOptions').mockReturnValue({
    ...new Intl.DateTimeFormat().resolvedOptions(),
    timeZone: 'Europe/Paris',
  });
  jest.useFakeTimers();
  hub.answer('get', '/jobs', () => ({ items: jobs }));
  hub.answer('post', '/jobs', ({ body }: FakeRequest) => {
    const job = createJob({ ...(body as Partial<Job>), nextRunAt: '2030-03-10T08:00:00Z' });
    jobs = [job];
    return job;
  });
});

afterEach(() => {
  jest.useRealTimers();
  jest.restoreAllMocks();
});

async function openNew() {
  renderWithHub(hub, <JobsScreen />);
  await screen.findByText('No jobs yet');
  fireEvent.press(button('New job'));
  await screen.findByRole('button', { name: 'Create job' });
}

async function openEdit(job: Job) {
  jobs = [job];
  renderWithHub(hub, <JobsScreen />);
  await screen.findByText(job.name);
  act(() => void SheetManager.show('job-sheet', { payload: { job } }));
  await screen.findByText('Edit job');
}

async function chooseZone(search: string, name: string) {
  fireEvent.press(button(/^Time zone, /));
  await screen.findAllByRole('radio', { name: /^UTC/ });
  fill('City or country', search);
  fireEvent.press(screen.getByRole('radio', { name }));
  await sheetToClose(name);
}

async function refuse(details: Partial<ErrorModel>, status = 422) {
  hub.fail('post', '/jobs', status, details);
  fireEvent.press(button('Create job'));
  await screen.findAllByRole('alert');
}

test('creates a daily reminder in the time zone of this device, once', async () => {
  await openNew();
  fill('Name', ' Stand up ');
  fill('Message', 'Stretch');
  await chooseInPicker('Time', '730');
  expect(fieldOf('Time')).toHaveAccessibleName('Time, 07:30');
  expect(screen.getByText('Every day at 07:30, Europe/Paris time')).toBeOnTheScreen();
  const create = button('Create job');
  fireEvent.press(create);
  fireEvent.press(create);
  expect(await screen.findByText('Stand up created')).toBeOnTheScreen();
  expect(screen.getByText(/^Next run: \w{3} \d+ \w{3}/)).toBeOnTheScreen();
  expect(bodies('POST')).toEqual([
    {
      name: 'Stand up',
      kind: 'reminder',
      schedule: '30 7 * * *',
      timeZone: 'Europe/Paris',
      parameters: { message: 'Stretch' },
      enabled: true,
    },
  ]);
  expect(await screen.findByText(/^Every day at 07:30/)).toBeOnTheScreen();
  await sheetToClose('New job');
});

test('the choice of days and of a zone reaches the hub', async () => {
  await openNew();
  fill('Name', 'Site');
  choose('Health check');
  fill('Address to check', 'http://example.com/health');
  choose('Days of the week');
  fireEvent.press(screen.getByRole('checkbox', { name: 'Mon' }));
  fireEvent.press(button('Create job'));
  expect(screen.getByText('Choose at least one day.')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('checkbox', { name: 'Sat' }));
  fireEvent.press(screen.getByRole('checkbox', { name: 'Sun' }));
  expect(screen.queryByText('Choose at least one day.')).toBeNull();
  await chooseZone('new york', 'America/New_York, United States, Eastern Time');
  fireEvent.press(button('Create job'));
  await screen.findByText('Site created');
  expect(bodies('POST')).toEqual([
    expect.objectContaining({
      kind: 'health_check',
      schedule: '0 9 * * 0,6',
      timeZone: 'America/New_York',
      parameters: { url: 'http://example.com/health' },
    }),
  ]);
  await sheetToClose('New job');
});

test('the raw expression starts from the choice that was made', async () => {
  await openNew();
  choose('Weekdays');
  await chooseInPicker('Time', '18:15');
  choose('Cron expression');
  expect(valueOf('Cron expression')).toBe('15 18 * * 1-5');
  fill('Cron expression', '0 9 * *');
  fireEvent.press(button('Create job'));
  expect(screen.getByText(/^Enter five fields/)).toBeOnTheScreen();
  expect(invalidFields()).toEqual(['Name', 'Message', 'Cron expression']);
});

test('missing fields are marked before the hub is asked', async () => {
  await openNew();
  fireEvent.press(button('Create job'));
  expect(invalidFields()).toEqual(['Name', 'Message']);
  expect(screen.getByText('Please check: Name, Message.')).toBeOnTheScreen();
  fill('Name', 'Stand up');
  expect(invalidFields()).toEqual(['Message']);
  expect(bodies('POST')).toEqual([]);
});

async function fillEverything() {
  fill('Name', 'Stand up');
  choose('Day count');
  await chooseInPicker('Count from', '2025-01-01');
  choose('Cron expression');
  fill('Cron expression', '0 9 * * 1-5');
}

test.each([
  ['name', 'Name', 'Name'],
  ['schedule', 'Cron expression', 'Schedule'],
  ['parameters.message', 'Text after the number (optional)', 'Message'],
])('an error of the hub on %s shows on that field only', async (location, label, name) => {
  await openNew();
  await fillEverything();
  await refuse({ errors: [{ location: `body.${location}`, message: 'the hub says no' }] });
  expect(invalidFields()).toEqual([label]);
  expect(screen.getAllByText('the hub says no')).toHaveLength(1);
  expect(screen.getByText(`Please check: ${name}.`)).toBeOnTheScreen();
  expect(valueOf('Name')).toBe('Stand up');
  fill(label, 'something else');
  expect(screen.queryByRole('alert')).toBeNull();
});

test('an error of the hub on the time zone shows there, until another one is chosen', async () => {
  await openNew();
  await fillEverything();
  await refuse({ errors: [{ location: 'body.timeZone', message: 'the hub says no' }] });
  expect(invalidFields()).toEqual([]);
  expect(screen.getAllByText('the hub says no')).toHaveLength(1);
  expect(screen.getByText('Please check: Time zone.')).toBeOnTheScreen();
  await chooseZone('utc', 'UTC, Without summer time');
  expect(screen.queryByRole('alert')).toBeNull();
});

test('an error of the hub on a day is said by its field until another day is chosen', async () => {
  await openNew();
  await fillEverything();
  await refuse({ errors: [{ location: 'body.parameters.since', message: 'the hub says no' }] });
  expect(fieldOf('Count from')).toHaveAccessibleName(
    'Count from, Wednesday, 1 January 2025, the hub says no',
  );
  await chooseInPicker('Count from', '2025-02-01');
  expect(fieldOf('Count from')).toHaveAccessibleName('Count from, Saturday, 1 February 2025');
});

test('an error on a schedule that was chosen shows at the choices', async () => {
  await openNew();
  fill('Name', 'Stand up');
  fill('Message', 'Stretch');
  await refuse({ errors: [{ location: 'body.schedule', message: 'the hub says no' }] });
  expect(invalidFields()).toEqual([]);
  expect(screen.getByText('the hub says no')).toBeOnTheScreen();
  choose('Weekdays');
  expect(screen.queryByText('the hub says no')).toBeNull();
});

test('a name that is taken shows on the name', async () => {
  await openNew();
  fill('Name', 'Stand up');
  fill('Message', 'Stretch');
  const message = 'another job already has this name';
  await refuse({ detail: message, errors: [{ location: 'body.name', message }] }, 409);
  expect(invalidFields()).toEqual(['Name']);
  expect(screen.getByText(message)).toBeOnTheScreen();
});

test('an error without a field shows above the buttons', async () => {
  await openNew();
  fill('Name', 'Stand up');
  fill('Message', 'Stretch');
  await refuse({ detail: 'there are already 100 jobs, delete one first' }, 409);
  expect(invalidFields()).toEqual([]);
  expect(screen.getByRole('alert')).toHaveTextContent(
    'there are already 100 jobs, delete one first',
  );
  expect(button('Create job')).toBeEnabled();
});

test('a failure after the form was closed is told with a toast', async () => {
  const saving = holdThenFail(hub, 'post', '/jobs', 'the database is away');
  await openNew();
  fill('Name', 'Stand up');
  fill('Message', 'Stretch');
  fireEvent.press(button('Create job'));
  await waitFor(() => expect(saving.wasReached()).toBe(true));
  expect(button('Create job')).toBeDisabled();
  fireEvent.press(button('Cancel'));
  await sheetToClose('New job');
  saving.open();
  expect(await screen.findByText('The job was not created')).toBeOnTheScreen();
  expect(screen.getByText('the database is away')).toBeOnTheScreen();
});

describe('editing', () => {
  const answerChange = (job: Job) =>
    hub.answer('patch', '/jobs/{jobId}', ({ body }) => {
      const changed = { ...job, ...(body as Partial<Job>) };
      jobs = [changed];
      return changed;
    });

  test('shows the job as it is and sends only what changed', async () => {
    const job = createJob({ schedule: '30 18 * * 1-5' });
    answerChange(job);
    await openEdit(job);
    expect(screen.queryByRole('radio', { name: 'Reminder' })).toBeNull();
    expect(screen.getByRole('radio', { name: 'Weekdays' })).toBeChecked();
    expect(button('Time zone, Europe/London')).toBeOnTheScreen();
    expect(fieldOf('Time')).toHaveAccessibleName('Time, 18:30');
    await chooseInPicker('Time', '8:00');
    fireEvent.press(button('Save'));
    expect(await screen.findByText('Stand up saved')).toBeOnTheScreen();
    expect(bodies('PATCH')).toEqual([{ schedule: '0 8 * * 1-5' }]);
    expect(await screen.findByText(/^Weekdays at 08:00/)).toBeOnTheScreen();
    await sheetToClose('Edit job');
  });

  test('keeps an expression that no choice can show', async () => {
    const job = createJob({ schedule: '0 9 * * mon-fri' });
    answerChange(job);
    await openEdit(job);
    expect(valueOf('Cron expression')).toBe('0 9 * * mon-fri');
    fill('Name', 'Stretch');
    fireEvent.press(button('Save'));
    expect(await screen.findByText('Stretch saved')).toBeOnTheScreen();
    expect(bodies('PATCH')).toEqual([{ name: 'Stretch' }]);
    await sheetToClose('Edit job');
  });

  test('asks the hub nothing when nothing changed', async () => {
    await openEdit(createJob());
    fireEvent.press(button('Save'));
    expect(await screen.findByText('Nothing changed')).toBeOnTheScreen();
    expect(bodies('PATCH')).toEqual([]);
    await sheetToClose('Edit job');
  });

  test('says so when the job was deleted meanwhile', async () => {
    await openEdit(createJob());
    hub.fail('patch', '/jobs/{jobId}', 404, { detail: 'job not found' });
    fill('Name', 'Stretch');
    fireEvent.press(button('Save'));
    expect(await screen.findByRole('alert')).toHaveTextContent('job not found');
  });
});
