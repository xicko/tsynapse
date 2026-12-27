import type {
  AgentSession,
  ChangeHandOverRuleInputBody,
  ChangeSessionInputBody,
  Settings,
} from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const label = 'If Claude Code reaches its limit, go on with Codex';
const button = (name: string | RegExp) => screen.getByRole('button', { name });
const radio = (name: string) => screen.getByRole('radio', { name });

function bodiesOf<Body>(method: string, start: string): Body[] {
  return hub.requests
    .filter((request) => request.method === method && request.path.startsWith(start))
    .map(({ body }) => body as Body);
}
const rulesSent = () => bodiesOf<ChangeHandOverRuleInputBody>('PUT', '/agent-hand-overs/claude');

function install(...names: readonly string[]) {
  agents.known.providers = {
    problems: [],
    items: names.map((name) => ({
      nodeId: 'desk',
      name,
      version: '1.0.0',
      directories: ['/home/me/projects'],
      offers: ['settings'],
      models: [{ id: `${name}-large`, name: `${name} large`, efforts: ['low', 'high'] }],
    })),
  };
}

beforeEach(() => {
  install('claude', 'codex');
  const settings: Settings = {
    alertsEnabled: true,
    wakeEnabled: true,
    agentsGoOn: true,
    updatedAt: '2026-01-02T03:04:05Z',
  };
  hub.answer('get', '/settings', settings);
  hub.answer('put', '/agent-hand-overs/{provider}', ({ path, body }) => {
    const provider = path.split('/').at(-1) ?? '';
    const rule = { provider, ...(body as ChangeHandOverRuleInputBody) };
    agents.known.rules = agents.known.rules.map((known) =>
      known.provider === provider ? rule : known,
    );
    return rule;
  });
});

test('the owner turns the hand-over on and chooses how the other agent works', async () => {
  await agents.open('/settings/agents');
  const toggle = await screen.findByRole('switch', { name: label });
  expect(toggle).not.toBeChecked();
  expect(
    screen.getByText(
      /^Codex then reads the prompts, the attachments and the last answers of the session, so they go to OpenAI\./,
    ),
  ).toBeOnTheScreen();
  fireEvent.press(toggle);
  await waitFor(() => expect(rulesSent()).toEqual([{ target: 'codex', enabled: true }]));
  fireEvent.press(await screen.findByRole('button', { name: /^How Codex works, Default model/ }));
  fireEvent.press(await screen.findByRole('radio', { name: 'codex large' }));
  fireEvent.press(await screen.findByRole('radio', { name: 'High' }));
  expect(radio('Auto, with a safety check')).toBeOnTheScreen();
  fireEvent.press(radio('Only read'));
  fireEvent.press(button('Save'));
  await waitFor(() => expect(rulesSent()).toHaveLength(2));
  expect(rulesSent()[1]).toEqual({
    target: 'codex',
    enabled: true,
    model: 'codex-large',
    effort: 'high',
    approvalPolicy: 'read_only',
  });
});

test('nothing is offered where only one agent is installed', async () => {
  install('claude');
  await agents.open('/settings/agents');
  await screen.findByRole('switch', { name: 'Agents go on after a restart or a limit' });
  await waitFor(() => expect(hub.countOf('get', '/agent-hand-overs')).toBe(1));
  await act(() => Promise.resolve());
  expect(screen.queryByRole('switch', { name: label })).not.toBeOnTheScreen();
});

test('one session can hand over although the settings say no', async () => {
  const session = agents.session({ begunPolicy: 'ask' });
  const changes: ChangeSessionInputBody[] = [];
  hub.answer('patch', '/agent-sessions/{sessionId}', ({ body }) => {
    changes.push(body as ChangeSessionInputBody);
    agents.change(session, { handOver: { choice: 'on' } });
    return { ...session, handOver: { choice: 'on' } } satisfies AgentSession;
  });
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Change this session/ }));
  expect(await screen.findByText('In the settings, it waits for the reset.')).toBeOnTheScreen();
  expect(radio('As in the settings')).toBeChecked();
  fireEvent.press(radio('Codex goes on'));
  expect(screen.getByText(/last answers of this session, so they go to OpenAI/)).toBeOnTheScreen();
  fireEvent.press(button('Change'));
  await waitFor(() => expect(changes).toEqual([{ handOver: 'on' }]));
});

test('both sessions of a task say who works on it, and lead to each other', async () => {
  const continuesAt = new Date(Date.now() + 3 * 3_600_000).toISOString();
  const second = agents.session({ provider: 'codex', state: 'working' });
  const first = agents.session({
    state: 'idle',
    continues: 'limit',
    continuesAt,
    handOver: { toId: second.id, toProvider: 'codex', waits: true },
  });
  agents.change(second, { handOver: { fromId: first.id, fromProvider: 'claude' } });
  agents.write(second, { kind: 'prompt', text: 'Go on with the task', detail: 'hand_over' });
  const app = await agents.open(`/agents/${first.id}`);
  expect(await screen.findByText('Usage limit, handed over')).toBeOnTheScreen();
  fireEvent.press(button('Codex goes on with this task. Claude Code waits for it'));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${second.id}`));
  expect(await screen.findByText(/^Sent by the hub at the usage limit, /)).toBeOnTheScreen();
  expect(await screen.findByRole('button', { name: 'Took over from Claude Code' })).toBeTruthy();
});
