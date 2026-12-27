import type { Settings } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { computer } from '@/features/agents/testing/fake-agents';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { AgentSettingsScreen } from './agent-settings-screen';
import { withChange, type SettingsChange } from './settings-change';

const hub = installFakeHub();
let saved: Settings;

const group = (name: string) => within(screen.getByLabelText(name));
const sent = () => hub.requests.filter(({ method }) => method === 'PATCH').map(({ body }) => body);

beforeEach(() => {
  saved = {
    alertsEnabled: true,
    wakeEnabled: true,
    updatedAt: '2026-01-02T03:04:05Z',
    agentPolicies: {},
    agentPolicyExceptions: {},
  };
  hub.answer('get', '/settings', () => saved);
  hub.answer('patch', '/settings', ({ body }) => {
    saved = withChange(saved, body as SettingsChange);
    return saved;
  });
  hub.answer('get', '/nodes', {
    items: [computer('desk'), computer('laptop'), computer('media', { capabilities: ['battery'] })],
  });
});

async function open() {
  renderWithHub(hub, <AgentSettingsScreen />);
  await screen.findByLabelText('What Claude Code may do');
}

test('Auto takes one press for each agent, and the other one keeps its own', async () => {
  await open();
  const claude = () => group('What Claude Code may do');
  const codex = () => group('What Codex may do');
  expect(claude().getByRole('radio', { name: 'Ask me first' })).toBeChecked();
  fireEvent.press(claude().getByRole('radio', { name: 'Auto, with a safety check' }));
  fireEvent.press(codex().getByRole('radio', { name: 'Change files on its own' }));
  await waitFor(() =>
    expect(sent()).toEqual([
      { agentPolicies: { claude: 'auto' } },
      { agentPolicies: { codex: 'edit' } },
    ]),
  );
  expect(claude().getByRole('radio', { name: 'Auto, with a safety check' })).toBeChecked();
  expect(codex().getByRole('radio', { name: 'Change files on its own' })).toBeChecked();
  expect(claude().getByText(/Its safety check can be wrong\.$/)).toBeOnTheScreen();
});

test('each computer with agents says what new sessions may do there', async () => {
  saved = { ...saved, agentPolicyExceptions: { laptop: 'read_only' } };
  await open();
  expect(await screen.findByRole('button', { name: 'desk, Like all others' })).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'laptop, Only read' })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^media/ })).toBeNull();
});

test('the choice for a computer that is gone can be forgotten', async () => {
  saved = { ...saved, agentPolicyExceptions: { attic: 'auto' } };
  await open();
  fireEvent.press(await screen.findByRole('button', { name: /^Forget the choice for / }));
  await waitFor(() => expect(sent()).toEqual([{ agentPolicyExceptions: { attic: 'default' } }]));
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: /^Forget the choice for / })).not.toBeOnTheScreen(),
  );
});

test('nothing is said to be gone before the hub named the computers', async () => {
  saved = { ...saved, agentPolicyExceptions: { laptop: 'auto' } };
  hub.fail('get', '/nodes', 500);
  await open();
  expect(
    await screen.findByRole('button', { name: /Auto, with a safety check$/ }),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Forget the choice for / })).toBeNull();
});

test('an older hub shows none of it', async () => {
  const { updatedAt } = saved;
  saved = { alertsEnabled: true, wakeEnabled: true, agentAnswerMinutes: 60, updatedAt };
  renderWithHub(hub, <AgentSettingsScreen />);
  await screen.findByText(/^Without an answer/);
  expect(screen.queryByText('New agent sessions')).toBeNull();
});
