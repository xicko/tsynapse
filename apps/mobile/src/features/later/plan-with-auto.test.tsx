import type { CreateJobInputBody, Settings } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createJob } from '@/testing/job-fixture';
import { sheetToClose } from '@/testing/sheet-to-close';

import { savedStarts, useLastStartStore } from '../agents/start/last-start-store';
import { computer, installFakeAgents } from '../agents/testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const radio = (name: string | RegExp) => screen.getByRole('radio', { name });
const auto = /^Auto, with a safety check/;
const noAuto = 'This computer has no Auto. It would wait for your answer at night.';
const noAutoHere = 'This model has no Auto. It would wait for your answer at night.';

let settings: Settings;

const planned = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path === '/jobs')
    .map(({ body }) => (body as CreateJobInputBody).parameters.agent);

const claudeOn = (nodeId: string, ...offers: readonly string[]) => ({
  nodeId,
  name: 'claude',
  version: '2.3.0',
  directories: ['/code'],
  offers: ['settings', ...offers],
});

beforeEach(() => {
  settings = {
    alertsEnabled: true,
    wakeEnabled: true,
    updatedAt: '2026-01-02T03:04:05Z',
    agentPolicies: { claude: 'auto' },
    agentPolicyExceptions: { attic: 'edit' },
  };
  agents.known.nodes = [computer('desk'), computer('laptop'), computer('attic')];
  agents.known.providers = {
    items: [claudeOn('desk', 'auto'), claudeOn('laptop'), claudeOn('attic', 'auto')],
    problems: [],
  };
  hub.answer('get', '/settings', () => settings);
  hub.answer('post', '/jobs', ({ body }) => {
    const { name = 'Prompt', ...rest } = body as CreateJobInputBody;
    return createJob({ id: 'plan-1', name, ...rest, schedule: '' });
  });
});

async function planOn(nodeId: string) {
  const app = await agents.open('/agents/start');
  fireEvent.changeText(await screen.findByLabelText('What should it do?'), 'run every test');
  fireEvent.press(screen.getByRole('checkbox', { name: new RegExp(`^${nodeId}`) }));
  fireEvent.press(button('Plan for later'));
  await screen.findByTestId('later-sheet');
  return app;
}

async function confirm(app: Awaited<ReturnType<typeof planOn>>) {
  fireEvent.press(button('Plan it'));
  await sheetToClose('Start later');
  await waitFor(() => expect(app.getPathname()).toBe('/agents'));
  app.unmount();
  useLastStartStore.setState({ byHub: savedStarts() });
}

test('a plan takes the policy of the settings, says it, and leaves the start page alone', async () => {
  const app = await planOn('desk');
  expect(screen.getByText('desk · code · Claude Code auto with a safety check')).toBeOnTheScreen();
  expect(screen.queryByText(noAuto)).toBeNull();
  await confirm(app);
  expect(planned()).toMatchObject([{ nodeId: 'desk', approvalPolicy: 'auto' }]);
  settings = { ...settings, agentPolicies: {} };
  await agents.open('/agents/start');
  await waitFor(() => expect(radio(/^Ask me first/)).toBeChecked());
  expect(radio(auto)).not.toBeChecked();
});

test('a computer with a choice of its own plans with that one', async () => {
  const app = await planOn('attic');
  expect(screen.getByText('attic · code · Claude Code changes files on its own')).toBeOnTheScreen();
  await confirm(app);
  expect(planned()).toMatchObject([{ nodeId: 'attic', approvalPolicy: 'edit' }]);
});

test('a computer without Auto says that the plan would wait', async () => {
  await planOn('laptop');
  expect(await screen.findByText(noAuto)).toBeOnTheScreen();
});

test('a model that had no Auto there says so before the night', async () => {
  agents.session({
    nodeId: 'desk',
    approvalPolicy: 'auto',
    runningPolicy: 'ask',
    withoutAuto: 'model',
  });
  await planOn('desk');
  expect(await screen.findByText(noAutoHere)).toBeOnTheScreen();
});

test('a later message to a session that has no Auto says so', async () => {
  const session = agents.session({
    approvalPolicy: 'auto',
    runningPolicy: 'ask',
    withoutAuto: 'model',
  });
  await agents.open(`/agents/${session.id}`);
  fireEvent.changeText(await screen.findByLabelText('Message to the agent'), 'go on');
  fireEvent.press(await screen.findByRole('button', { name: 'Send later' }));
  await screen.findByTestId('later-sheet');
  expect(await screen.findByText(noAutoHere)).toBeOnTheScreen();
});
