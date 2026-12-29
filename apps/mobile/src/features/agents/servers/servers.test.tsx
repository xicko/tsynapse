import type { AgentMcpServer } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const server = (name: string, fields: Partial<AgentMcpServer> = {}): AgentMcpServer => ({
  name,
  enabled: true,
  fixed: false,
  state: 'ready',
  tools: [],
  moreTools: 0,
  ...fields,
});

const good = server('weather', {
  tools: [
    {
      name: 'forecast',
      title: 'Forecast',
      about: 'Of tomorrow',
      readOnly: true,
      destructive: false,
    },
    { name: 'erase', readOnly: false, destructive: true },
  ],
  moreTools: 2,
});

let known: readonly AgentMcpServer[];
const open = () => agents.open('/settings/skills?tab=servers&computer=desk');
const unfold = async (name: string) =>
  fireEvent.press(await screen.findByRole('button', { name: new RegExp(`^${name}, `) }));
const asked = () =>
  hub.requests.filter(({ method, path }) => method === 'GET' && path === '/agent-mcp-servers');

beforeEach(() => {
  known = [good];
  hub.answer('get', '/agent-mcp-servers', () => ({ items: [...known], complete: true }));
});

test('the page of the skills leads to the servers and shows the tools of each', async () => {
  await agents.open('/settings/agents');
  fireEvent.press(await screen.findByRole('button', { name: 'Skills and MCP servers' }));
  fireEvent.press(await screen.findByRole('tab', { name: 'MCP servers' }));
  expect(await screen.findByRole('button', { name: 'weather, 4 tools' })).toBeOnTheScreen();
  await unfold('weather');
  expect(screen.getByText('Forecast')).toBeOnTheScreen();
  expect(screen.getByText('Of tomorrow')).toBeOnTheScreen();
  expect(screen.getByText('Only reads')).toBeOnTheScreen();
  expect(screen.getByText('Can delete')).toBeOnTheScreen();
  expect(screen.getByText('And 2 more tools.')).toBeOnTheScreen();
});

test('a server that failed says why and what helps', async () => {
  known = [server('notes', { state: 'failed', reason: 'no_program' })];
  await open();
  await unfold('notes');
  expect(screen.getByText(/^The program that its settings name is not on/)).toBeOnTheScreen();
  expect(screen.getByText('Runs on desk.')).toBeOnTheScreen();
});

test.each([
  ['tickets', 'claude mcp login tickets'],
  ['claude.ai Tickets', 'claude mcp login "claude.ai Tickets"'],
  ['a; rm -rf ~', undefined],
  ['--help', undefined],
])('the login of %s is the command %s', async (name, command) => {
  known = [server(name, { state: 'login', host: 'mcp.example.com' })];
  await open();
  fireEvent.press(await screen.findByRole('button', { name: `${name}, Waits for a login` }));
  expect(screen.getByText(/mcp\.example\.com/)).toBeOnTheScreen();
  if (command) expect(screen.getByText(command)).toBeOnTheScreen();
  else expect(screen.queryByRole('button', { name: 'Copy the command' })).toBeNull();
});

test('only the agents of this computer are asked, and again only when pressed', async () => {
  await open();
  expect(await screen.findByRole('button', { name: 'weather, 4 tools' })).toBeOnTheScreen();
  expect(asked().map(({ query }) => query)).toEqual([{ nodeId: 'desk', provider: 'claude' }]);
  known = [];
  fireEvent.press(screen.getByRole('button', { name: 'Check again' }));
  expect(await screen.findByText(/^Claude Code has no MCP servers here/)).toBeOnTheScreen();
  await waitFor(() => expect(asked()).toHaveLength(2));
});

test('a computer without an agent says what to install', async () => {
  agents.known.nodes = [computer('desk')];
  agents.known.providers = { items: [], problems: [] };
  await open();
  expect(await screen.findByText('No agent installed')).toBeOnTheScreen();
  expect(asked()).toHaveLength(0);
});

test('a new connection to the hub does not start the servers again', async () => {
  await open();
  expect(await screen.findByRole('button', { name: 'weather, 4 tools' })).toBeOnTheScreen();
  const others = () => hub.requests.filter(({ path }) => path === '/agent-providers').length;
  await hub.connect();
  const before = others();
  hub.disconnect();
  await agents.wait(5_000);
  await hub.connect();
  await waitFor(() => expect(others()).toBeGreaterThan(before));
  expect(asked()).toHaveLength(1);
});

describe('the switch of a server', () => {
  const toggle = () => screen.getByRole('switch', { name: 'New sessions get it' });
  const sent = () => hub.requests.filter(({ method }) => method === 'PATCH');

  beforeEach(() => {
    hub.answer('patch', '/agent-mcp-servers', ({ body }) => {
      const { enabled } = body as { enabled: Record<string, boolean> };
      known = known.map((one) => {
        const isOn = enabled[one.name] ?? one.enabled;
        return server(
          one.name,
          isOn ? { ...good, name: one.name } : { state: 'off', enabled: false },
        );
      });
      return undefined;
    });
  });

  test('turning a server off asks no program again', async () => {
    await open();
    await unfold('weather');
    fireEvent.press(toggle());
    expect(
      await screen.findByRole('button', { name: 'weather, Off for new sessions' }),
    ).toBeOnTheScreen();
    await waitFor(() => expect(sent()).toHaveLength(1));
    expect(sent()[0]).toMatchObject({
      query: { nodeId: 'desk', provider: 'claude' },
      body: { enabled: { weather: false } },
    });
    fireEvent.press(toggle());
    await waitFor(() => expect(sent()).toHaveLength(2));
    expect(await screen.findByRole('button', { name: 'weather, 4 tools' })).toBeOnTheScreen();
    expect(asked()).toHaveLength(1);
  });

  test('a server that was off is looked at when it is turned on', async () => {
    known = [server('weather', { state: 'off', enabled: false })];
    await open();
    await unfold('weather');
    const looked = Promise.withResolvers<undefined>();
    hub.answer('get', '/agent-mcp-servers', async () => {
      await looked.promise;
      return { items: [...known], complete: true };
    });
    fireEvent.press(toggle());
    await waitFor(() => expect(asked()).toHaveLength(2));
    expect(screen.getByRole('button', { name: 'weather, On for new sessions' })).toBeOnTheScreen();
    expect(toggle()).toBeChecked();
    looked.resolve(undefined);
    expect(await screen.findByRole('button', { name: 'weather, 4 tools' })).toBeOnTheScreen();
  });

  test('a choice that is refused goes back', async () => {
    hub.fail('patch', '/agent-mcp-servers', 409, { detail: 'Too many are off' });
    await open();
    await unfold('weather');
    fireEvent.press(toggle());
    expect(await screen.findByText('Too many are off')).toBeOnTheScreen();
    await waitFor(() => expect(toggle()).toBeChecked());
  });

  test.each([
    ['its own settings turn it off', { state: 'off' }],
    ['it comes with a plugin', { fixed: true }],
  ] as const)('there is none when %s', async (_, fields) => {
    known = [server('weather', fields)];
    await open();
    await unfold('weather');
    expect(await screen.findByText('Runs on desk.')).toBeOnTheScreen();
    expect(screen.queryByRole('switch')).toBeNull();
  });
});
