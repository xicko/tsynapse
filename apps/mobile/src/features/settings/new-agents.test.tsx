import type { Settings } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { computer } from '@/features/agents/testing/fake-agents';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';
import { sheetToClose } from '@/testing/sheet-to-close';

import { AgentSettingsScreen } from './agent-settings-screen';
import { withChange, type SettingsChange } from './settings-change';

const hub = installFakeHub();
let saved: Settings;

const group = (name: string) => within(screen.getByLabelText(name));
const sheet = () => within(screen.getByTestId('computer-policy-sheet'));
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

test('one computer gets an exception, and loses it again', async () => {
  await open();
  fireEvent.press(screen.getByRole('button', { name: 'Choose for a computer' }));
  await screen.findByTestId('computer-policy-sheet');
  expect(sheet().queryByRole('radio', { name: 'media' })).toBeNull();
  fireEvent.press(sheet().getByRole('radio', { name: 'laptop' }));
  fireEvent.press(sheet().getByRole('radio', { name: 'Only read' }));
  fireEvent.press(sheet().getByRole('button', { name: 'Save' }));
  await sheetToClose('New sessions on one computer');
  expect(sent()).toEqual([{ agentPolicyExceptions: { laptop: 'read_only' } }]);

  fireEvent.press(await screen.findByRole('button', { name: /^laptop/ }));
  await screen.findByTestId('computer-policy-sheet');
  expect(sheet().getByRole('radio', { name: /^Only read/ })).toBeChecked();
  fireEvent.press(sheet().getByRole('radio', { name: 'Like all others' }));
  fireEvent.press(sheet().getByRole('button', { name: 'Save' }));
  await sheetToClose('New sessions on one computer');
  expect(saved.agentPolicyExceptions).toEqual({});
  await waitFor(() =>
    expect(screen.queryByRole('button', { name: /^laptop/ })).not.toBeOnTheScreen(),
  );
});

test('no computer is said to be missing before the hub named them', async () => {
  hub.fail('get', '/nodes', 500);
  await open();
  fireEvent.press(screen.getByRole('button', { name: 'Choose for a computer' }));
  await screen.findByTestId('computer-policy-sheet');
  expect(await sheet().findByText('Could not load your computers')).toBeOnTheScreen();
  expect(sheet().queryByText('No other computer offers agents.')).toBeNull();
  hub.answer('get', '/nodes', { items: [computer('desk')] });
  fireEvent.press(sheet().getByRole('button', { name: 'Retry' }));
  expect(await sheet().findByRole('radio', { name: 'desk' })).toBeChecked();
});

test('an older hub shows none of it', async () => {
  const { updatedAt } = saved;
  saved = { alertsEnabled: true, wakeEnabled: true, agentAnswerMinutes: 60, updatedAt };
  renderWithHub(hub, <AgentSettingsScreen />);
  await screen.findByText(/^Without an answer/);
  expect(screen.queryByText('New agent sessions')).toBeNull();
});
