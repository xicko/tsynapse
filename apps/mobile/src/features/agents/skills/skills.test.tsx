import type { AgentSkill, AgentSkillList } from '@tsynapse/api';
import { onlineManager } from '@tanstack/react-query';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';

import { computer, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

function skill(id: string, fields: Partial<AgentSkill> = {}): AgentSkill {
  return {
    id,
    name: id,
    about: `About ${id}`,
    sizeBytes: 2_000,
    scripts: false,
    hooks: false,
    enabled: true,
    tokens: 50,
    ...fields,
  };
}

let known: Record<string, AgentSkillList>;
const toggle = (name: string) => screen.getByRole('switch', { name });
const sent = () => hub.requests.filter(({ method }) => method === 'PATCH');
const holds = (nodeId: string, items: AgentSkill[], fields: Partial<AgentSkillList> = {}) => {
  known[nodeId] = { items, complete: true, ...fields };
};

beforeEach(() => {
  known = {};
  holds('desk', [], { obstacle: 'no_codex' });
  holds('laptop', [
    skill('tidy', { scripts: true, hooks: true }),
    skill('quick'),
    skill('silent', { enabled: false, leftOut: 'no_description', about: '' }),
  ]);
  hub.answer('get', '/agent-skills', ({ query }) => {
    const list = known[query['nodeId'] ?? ''];
    if (!list) throw new Error('an unknown computer was asked');
    return list;
  });
  hub.answer('patch', '/agent-skills', ({ query, body }) => {
    const { enabled } = body as { enabled: Record<string, boolean> };
    const list = known[query['nodeId'] ?? ''];
    if (list) {
      holds(
        query['nodeId'] ?? '',
        list.items.map((item) => ({ ...item, enabled: enabled[item.id] ?? item.enabled })),
      );
    }
    return undefined;
  });
});

test('the owner finds the page in the settings and turns a skill off', async () => {
  await agents.open('/settings/agents');
  fireEvent.press(await screen.findByRole('button', { name: 'Skills and MCP servers' }));
  expect(await screen.findByRole('switch', { name: 'tidy' })).toBeChecked();
  expect(screen.getByRole('radio', { name: 'laptop' })).toBeChecked();
  expect(screen.getByText('2 of 2 skills are on')).toBeOnTheScreen();
  expect(screen.getByText('Their list takes about 100 tokens of every conversation.')).toBeTruthy();
  expect(screen.getByText('Has scripts')).toBeOnTheScreen();
  expect(screen.getByText('Has hooks')).toBeOnTheScreen();
  expect(screen.getByText(/Codex does not run the hooks of a skill\.$/)).toBeOnTheScreen();
  fireEvent.press(toggle('tidy'));
  await waitFor(() => expect(toggle('tidy')).not.toBeChecked());
  await waitFor(() =>
    expect(sent()).toEqual([
      expect.objectContaining({ query: { nodeId: 'laptop' }, body: { enabled: { tidy: false } } }),
    ]),
  );
  expect(await screen.findByText('1 of 2 skills are on')).toBeOnTheScreen();
  await waitFor(() => expect(toggle('tidy')).not.toBeBusy());
  expect(toggle('quick')).toBeChecked();
  expect(screen.queryByText('Not saved')).not.toBeOnTheScreen();
});

test('a skill that no session gets says why and has no switch', async () => {
  await agents.open('/settings/skills');
  expect(await screen.findByText('silent')).toBeOnTheScreen();
  expect(screen.getByText('Codex does not get these')).toBeOnTheScreen();
  expect(screen.getByText(/^No description/)).toBeOnTheScreen();
  expect(screen.queryByRole('switch', { name: 'silent' })).not.toBeOnTheScreen();
});

test('the search looks at names and descriptions', async () => {
  holds('laptop', [skill('tidy'), skill('quick', { about: 'Makes a **Report**' })]);
  await agents.open('/settings/skills');
  const field = await screen.findByRole('searchbox', { name: 'Search skills' });
  fireEvent.changeText(field, 'report');
  await waitFor(() => expect(screen.queryByText('tidy')).not.toBeOnTheScreen());
  expect(screen.getByText('Makes a **Report**')).toBeOnTheScreen();
  fireEvent.changeText(field, 'nowhere');
  expect(await screen.findByText('No skill found')).toBeOnTheScreen();
});

test.each([
  [80, 'Their list takes about 2,000 of the 4,000 tokens that Codex keeps for it.'],
  [400, /^Their list needs about 10,000 tokens, but Codex keeps 4,000\./],
] as const)('skills of %i tokens each tell the room that they take', async (tokens, words) => {
  const many = Array.from({ length: 25 }, (_, index) => skill(`skill-${index}`, { tokens }));
  holds('laptop', many, { room: 4_000, complete: false });
  await agents.open('/settings/skills');
  expect(await screen.findByText(words)).toBeOnTheScreen();
  expect(screen.getByText('Codex gets only the skills that you see here.')).toBeOnTheScreen();
});

test('without a network a choice shows at once and waits', async () => {
  await agents.open('/settings/skills');
  await screen.findByRole('switch', { name: 'quick' });
  act(() => onlineManager.setOnline(false));
  fireEvent.press(toggle('quick'));
  expect(await screen.findByText('Waits for the hub. About quick')).toBeOnTheScreen();
  expect(toggle('quick')).not.toBeChecked();
  expect(sent()).toHaveLength(0);
  act(() => onlineManager.setOnline(true));
  await waitFor(() => expect(sent()).toHaveLength(1));
  await waitFor(() => expect(screen.queryByText(/^Waits for the hub/)).not.toBeOnTheScreen());
  expect(toggle('quick')).not.toBeChecked();
});

test('a choice that is refused goes back', async () => {
  hub.fail('patch', '/agent-skills', 409, { detail: 'Too many skills are off' });
  await agents.open('/settings/skills');
  fireEvent.press(await screen.findByRole('switch', { name: 'quick' }));
  expect(await screen.findByText('Too many skills are off')).toBeOnTheScreen();
  await waitFor(() => expect(toggle('quick')).toBeChecked());
});

test.each([
  ['no_codex', 'laptop has no Codex'],
  ['old_codex', 'Codex on laptop needs an update'],
  ['unreadable', 'The skills on laptop cannot be read'],
] as const)('%s is told instead of switches', async (obstacle, title) => {
  holds('laptop', [], { obstacle });
  await agents.open('/settings/skills');
  expect(await screen.findByText(title)).toBeOnTheScreen();
  expect(screen.queryByRole('switch')).not.toBeOnTheScreen();
  expect(screen.queryByRole('searchbox')).not.toBeOnTheScreen();
});

test('a computer without skills says where they belong', async () => {
  holds('laptop', []);
  await agents.open('/settings/skills');
  expect(await screen.findByText('No skills on laptop')).toBeOnTheScreen();
});

test.each([
  ['computer', 409, 'urn:tsynapse:agents:older-node', 'laptop needs an update'],
  ['hub', 404, undefined, 'The hub needs an update'],
] as const)('an older %s is told', async (_, status, type, title) => {
  hub.fail('get', '/agent-skills', status, type ? { type } : {});
  await agents.open('/settings/skills');
  expect(await screen.findByText(title)).toBeOnTheScreen();
});

test('a failure can be tried again', async () => {
  hub.fail('get', '/agent-skills', 500, { detail: 'The database is away' });
  await agents.open('/settings/skills');
  expect(await screen.findByText('Could not read your skills')).toBeOnTheScreen();
  hub.answer('get', '/agent-skills', { items: [skill('quick')], complete: true });
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByRole('switch', { name: 'quick' })).toBeOnTheScreen();
});

test('shows the skills and asks no more when the hub cannot tell which agents there are', async () => {
  hub.fail('get', '/agent-providers', 500);
  await agents.open('/settings/skills');
  expect(await screen.findByRole('radio', { name: 'desk' })).toBeOnTheScreen();
  const asked = hub.countOf('get', '/agent-providers');
  await agents.wait(2_000);
  expect(hub.countOf('get', '/agent-providers')).toBe(asked);
  expect(screen.getByRole('radio', { name: 'desk' })).toBeOnTheScreen();
});

test('every computer has its own list, and one that is off says so', async () => {
  agents.known.nodes = [
    computer('desk'),
    computer('laptop'),
    computer('tower', { connected: false }),
  ];
  const app = await agents.open('/settings/skills');
  await screen.findByRole('switch', { name: 'quick' });
  fireEvent.press(screen.getByRole('radio', { name: 'desk' }));
  expect(await screen.findByText('desk has no Codex')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('radio', { name: 'tower' }));
  expect(await screen.findByText('tower is not connected')).toBeOnTheScreen();
  await waitFor(() => expect(app.getSearchParams()).toEqual({ computer: 'tower' }));
  expect(hub.requests.some(({ query }) => query['nodeId'] === 'tower')).toBe(false);
});

describe('a computer that is off', () => {
  const show = async (config: { macAddress?: string }) => {
    agents.known.nodes = [computer('laptop', { connected: false })];
    hub.answer('get', '/devices', {
      items: [createDevice({ id: 'laptop', displayName: 'laptop', online: false, config })],
    });
    await agents.open('/settings/skills');
    expect(await screen.findByText('laptop is not connected')).toBeOnTheScreen();
  };

  test('is woken, and its skills appear by themselves', async () => {
    await show({ macAddress: '00:00:5e:00:53:01' });
    await hub.connect();
    hub.respond('post', '/devices/{deviceId}/wake', () => new Response(null, { status: 202 }));
    fireEvent.press(await screen.findByRole('button', { name: 'Wake laptop' }));
    expect(await screen.findByText(/Then its skills show up here\.$/)).toBeOnTheScreen();
    expect(hub.countOf('post', '/devices/{deviceId}/wake')).toBe(1);
    agents.known.nodes = [computer('laptop')];
    hub.publish({ type: 'node.updated', data: { nodeId: 'laptop' } });
    expect(await screen.findByRole('switch', { name: 'quick' })).toBeOnTheScreen();
    expect(screen.queryByText('laptop is not connected')).not.toBeOnTheScreen();
  });

  test('shows no button when nothing can wake it', async () => {
    await show({});
    await agents.wait(1_000);
    expect(screen.queryByRole('button', { name: 'Wake laptop' })).not.toBeOnTheScreen();
  });
});

test('without a computer for agents there is nothing to choose', async () => {
  agents.known.nodes = [computer('desk', { capabilities: ['files'] })];
  await agents.open('/settings/skills');
  expect(await screen.findByText('No computer runs agents')).toBeOnTheScreen();
});
