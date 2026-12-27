import type { AgentSession, CreateJobInputBody, Job, UpdateJobInputBody } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { holdsTypedText } from '@tsynapse/ui';

import { chooseInPicker } from '@/testing/choose-in-picker';
import { createDevice, wiredCard } from '@/testing/device-fixture';
import { json, problem } from '@/testing/fake-hub';
import { createJob, createRun } from '@/testing/job-fixture';

import { installFakeAgents } from '../agents/testing/fake-agents';

import { dateText } from './moments';

const agents = installFakeAgents();
const { hub } = agents;

let jobs: Job[] = [];

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const radio = (name: string | RegExp) => screen.getByRole('radio', { name });
const sheet = () => screen.findByTestId('later-sheet');
const composer = () => screen.getByLabelText('Message to the agent');

function bodiesOf<Body>(method: string): Body[] {
  return hub.requests
    .filter((request) => request.method === method && request.path.startsWith('/jobs'))
    .map(({ body }) => body as Body);
}
const created = () => bodiesOf<CreateJobInputBody>('POST');

const inThreeDays = () => new Date(Date.now() + 3 * 86_400_000).toISOString();

const planFor = (session: AgentSession, part: Partial<Job> = {}) =>
  createJob({
    id: 'plan-1',
    kind: 'agent_prompt',
    name: session.title,
    schedule: '',
    nextRunAt: inThreeDays(),
    ...(part.schedule ? {} : { runAt: inThreeDays() }),
    parameters: { agent: { text: 'look at the logs', sessionId: session.id } },
    ...part,
  });

beforeEach(() => {
  jobs = [];
  hub.answer('get', '/jobs', () => ({ items: jobs }));
  hub.answer('post', '/jobs', ({ body }) => {
    const { name = 'Prompt', ...rest } = body as CreateJobInputBody;
    const job = createJob({ id: `plan-${jobs.length + 1}`, name, ...rest, schedule: '' });
    jobs = [...jobs, { ...job, ...(job.runAt ? { nextRunAt: job.runAt } : {}) }];
    return jobs.at(-1) ?? job;
  });
});

async function openSession(fields: Partial<AgentSession> = {}) {
  const session = agents.session(fields);
  await agents.open(`/agents/${session.id}`);
  await screen.findByLabelText('Message to the agent');
  return session;
}

test('a message for a session that works can go out later, and shows on its page', async () => {
  const session = await openSession();
  fireEvent.changeText(composer(), 'then write the notes');
  fireEvent.press(await screen.findByRole('button', { name: 'Send later' }));
  const form = within(await sheet());
  expect(form.getByLabelText('What should it do?').props['value']).toBe('then write the notes');
  fireEvent.press(radio('Pick a time'));
  await screen.findByRole('button', { name: /^Day and time, / });
  fireEvent.press(button('Plan it'));
  expect(await screen.findByText('Choose a day and a time.')).toBeOnTheScreen();
  const at = new Date();
  at.setDate(at.getDate() + 1);
  at.setHours(23, 51, 0, 0);
  await chooseInPicker('Day and time', `${dateText(at)} 23:51`);
  fireEvent.press(button('Plan it'));
  await waitFor(() => expect(created()).toHaveLength(1));
  expect(created()[0]).toMatchObject({
    kind: 'agent_prompt',
    enabled: true,
    runAt: at.toISOString(),
    parameters: { agent: { text: 'then write the notes', sessionId: session.id, waitHours: 12 } },
  });
  await screen.findByRole('button', { name: /^Edit: then write the notes/ });
  await waitFor(() => expect(composer().props['value']).toBe(''));
});

test('what is missing is said, and a refusal of the hub keeps the text', async () => {
  await openSession();
  fireEvent.changeText(composer(), 'go');
  fireEvent.press(await screen.findByRole('button', { name: 'Send later' }));
  await sheet();
  fireEvent.changeText(screen.getByLabelText('What should it do?'), '');
  fireEvent.press(radio(/ 07:00$/));
  fireEvent.press(button('Plan it'));
  expect(await screen.findByText('Write what the agent should do.')).toBeOnTheScreen();
  expect(created()).toHaveLength(0);
  hub.respond('post', '/jobs', () => problem(422, { detail: 'there is no such session' }));
  fireEvent.changeText(screen.getByLabelText('What should it do?'), 'go on');
  expect(holdsTypedText()).toBe(true);
  fireEvent.press(button('Plan it'));
  expect(await screen.findByText(/there is no such session/)).toBeOnTheScreen();
  expect(screen.getByLabelText('What should it do?').props['value']).toBe('go on');
});

test('offers the reset of the usage limit that the hub knows', async () => {
  const resetsAt = new Date(Date.now() + 2 * 3_600_000).toISOString();
  agents.known.providers = {
    problems: [],
    items: [
      {
        nodeId: 'desk',
        name: 'claude',
        version: '2.1.0',
        directories: ['/home/me/projects'],
        limits: [{ name: '5 hours', used: 100, resetsAt }],
      },
    ],
  };
  await openSession();
  fireEvent.changeText(composer(), 'go on');
  fireEvent.press(await screen.findByRole('button', { name: 'Send later' }));
  await sheet();
  fireEvent.press(await screen.findByRole('radio', { name: /^When the limit resets, / }));
  fireEvent.press(button('Plan it'));
  await waitFor(() => expect(created()).toHaveLength(1));
  expect(created()[0]?.runAt).toBe(new Date(Date.parse(resetsAt) + 60_000).toISOString());
});

test('several planned prompts are one line that names the next one', async () => {
  const session = agents.session();
  const at = (hours: number) => new Date(Date.now() + hours * 3_600_000).toISOString();
  const plan = planFor(session);
  jobs = [
    { ...plan, id: 'plan-late', nextRunAt: at(50) },
    { ...plan, id: 'plan-soon', nextRunAt: at(1) },
  ];
  await agents.open(`/agents/${session.id}`);
  const line = await screen.findByRole('button', { name: /^Show them\. 2 planned, next: To/ });
  expect(screen.queryByRole('button', { name: /^Edit: / })).toBeNull();
  fireEvent.press(line);
  expect(await screen.findAllByRole('button', { name: /^Edit: / })).toHaveLength(2);
});

test('a planned prompt can be changed and taken away on the page of its session', async () => {
  const session = agents.session();
  jobs = [planFor(session)];
  hub.answer('patch', '/jobs/{jobId}', ({ body }) => {
    jobs = jobs.map((job) => ({ ...job, ...(body as Partial<Job>) }));
    return jobs[0] ?? createJob();
  });
  hub.answer('delete', '/jobs/{jobId}', () => {
    jobs = [];
    return undefined;
  });
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Edit: look at the logs/ }));
  await sheet();
  fireEvent.changeText(screen.getByLabelText('What should it do?'), 'look at the tests');
  fireEvent.press(button('Save'));
  await waitFor(() => expect(bodiesOf<UpdateJobInputBody>('PATCH')).toHaveLength(1));
  expect(Object.keys(bodiesOf<UpdateJobInputBody>('PATCH')[0] ?? {})).toEqual(['parameters']);
  fireEvent.press(await screen.findByRole('button', { name: 'Remove: look at the tests' }));
  expect(await screen.findByText('Its text is deleted: look at the tests')).toBeOnTheScreen();
  expect(jobs).toHaveLength(1);
  fireEvent.press(button('Remove'));
  await waitFor(() =>
    expect(
      screen.queryByRole('button', { name: 'Remove: look at the tests' }),
    ).not.toBeOnTheScreen(),
  );
});

test('an agent for one folder can start later', async () => {
  const app = await agents.open('/agents/start');
  fireEvent.changeText(await screen.findByLabelText('What should it do?'), 'run every test');
  fireEvent.press(button('Plan for later'));
  expect(await screen.findByText('Pick a computer and a folder')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('checkbox', { name: /^desk/ }));
  fireEvent.press(button('Plan for later'));
  await sheet();
  expect(screen.getByText('desk · projects · Claude Code, asks first')).toBeOnTheScreen();
  fireEvent.press(radio('Repeat'));
  fireEvent.press(await screen.findByRole('radio', { name: 'A number of times' }));
  fireEvent.changeText(await screen.findByLabelText('How many times'), '3');
  fireEvent.press(radio('Skip it when the computer is off'));
  fireEvent.press(button('Plan it'));
  await waitFor(() => expect(created()).toHaveLength(1));
  expect(created()[0]).toMatchObject({
    schedule: '30 23 * * *',
    limits: { mostRuns: 3 },
    parameters: {
      agent: {
        text: 'run every test',
        nodeId: 'desk',
        provider: 'claude',
        directory: '/home/me/projects',
        approvalPolicy: 'ask',
        whenAway: 'skip',
      },
    },
  });
  await waitFor(() => expect(app.getPathname()).toBe('/agents'));
});

test('the schedules show what became of a prompt', async () => {
  const session = agents.session();
  const lastRun = createRun({ status: 'succeeded', sessionId: session.id });
  jobs = [
    planFor(session, {
      name: 'Night',
      enabled: false,
      over: 'done',
      lastRun,
      parameters: { agent: { text: '', sessionId: session.id } },
    }),
    planFor(session, {
      id: 'plan-2',
      name: 'Every night',
      enabled: false,
      over: 'failures',
      schedule: '30 23 * * *',
    }),
  ];
  hub.answer('get', '/jobs/{jobId}', () => jobs[0] ?? createJob());
  hub.answer('get', '/jobs/{jobId}/runs', { items: [lastRun] });
  const app = await agents.open('/crons');
  expect(await screen.findByText('Over')).toBeOnTheScreen();
  expect(screen.getByText(/3 runs in a row failed/)).toBeOnTheScreen();
  expect(screen.queryByRole('switch', { name: 'Night enabled' })).toBeNull();
  fireEvent.press(button(/^Night/));
  expect(await screen.findByText(/^Done/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Run Night now' })).toBeNull();
  const [link] = await screen.findAllByRole('button', { name: 'Open the session' });
  if (link) fireEvent.press(link);
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${session.id}`));
});

const wakeSwitch = { name: 'Wake the computer first' };

function haveDesk() {
  hub.answer('get', '/devices', {
    items: [createDevice({ id: 'desk', networkCards: [wiredCard] })],
  });
}

async function planTonight(text: string) {
  fireEvent.changeText(composer(), text);
  fireEvent.press(await screen.findByRole('button', { name: 'Send later' }));
  await sheet();
  expect(await screen.findByRole('switch', wakeSwitch)).toBeChecked();
}

test.each([true, false])(
  'a new prompt wakes its computer unless the owner says no: %s',
  async (wakes) => {
    haveDesk();
    await openSession({ nodeId: 'desk' });
    await planTonight('go on');
    if (!wakes) fireEvent.press(screen.getByRole('switch', wakeSwitch));
    fireEvent.press(button('Plan it'));
    await waitFor(() => expect(created()).toHaveLength(1));
    expect(created()[0]?.parameters.agent?.wake).toBe(wakes || undefined);
  },
);

test('an older hub plans the prompt without waking, and the app says so', async () => {
  haveDesk();
  const errors = [{ message: 'unexpected property', location: 'body.parameters.agent.wake' }];
  hub.respond('post', '/jobs', ({ body }) => {
    const { parameters } = body as CreateJobInputBody;
    if (parameters.agent?.wake) return problem(422, { errors });
    return json(201, createJob({ kind: 'agent_prompt', runAt: inThreeDays(), parameters }));
  });
  await openSession({ nodeId: 'desk' });
  await planTonight('go on');
  fireEvent.press(button('Plan it'));
  expect(await screen.findByText(/The hub needs an update to wake the computer/)).toBeOnTheScreen();
  expect(created().map(({ parameters }) => parameters.agent?.wake)).toEqual([true, undefined]);
});

test('a new job for an agent goes on where agents start', async () => {
  const app = await agents.open('/crons');
  fireEvent.press(await screen.findByRole('button', { name: 'New job' }));
  fireEvent.press(await screen.findByRole('radio', { name: 'Prompt for an agent' }));
  fireEvent.press(button('Go on'));
  await waitFor(() => expect(app.getPathname()).toBe('/agents/start'));
});
