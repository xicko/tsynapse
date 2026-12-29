import type { AgentMcpServer } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Linking } from 'react-native';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const page = 'https://login.example.com/authorize?state=one';
const arrived = 'http://localhost:4000/callback?code=two&state=one';

const tickets: AgentMcpServer = {
  name: 'tickets',
  enabled: true,
  fixed: false,
  state: 'login',
  host: 'mcp.example.com',
  tools: [],
  moreTools: 0,
};

let known: AgentMcpServer;
let opened: jest.SpiedFunction<typeof Linking.openURL>;
const press = async (name: string) => fireEvent.press(await screen.findByRole('button', { name }));
const sent = (path: string) =>
  hub.requests.filter((request) => request.method === 'POST' && request.path === path);

async function unfold() {
  await agents.open('/settings/skills?tab=servers&computer=desk');
  await press('tickets, Waits for a login');
}

async function begin() {
  await unfold();
  await press('Log in');
  await press('Open');
}

async function paste(address: string) {
  fireEvent.changeText(await screen.findByLabelText('Address of the last page'), address);
  await press('Finish the login');
}

beforeEach(() => {
  known = tickets;
  opened = jest.spyOn(Linking, 'openURL').mockReset().mockResolvedValue(undefined);
  hub.answer('get', '/agent-mcp-servers', () => ({ items: [known], complete: true }));
  hub.answer('post', '/agent-mcp-logins', () => ({
    id: 'first',
    address: page,
    host: 'login.example.com',
  }));
  hub.answer('post', '/agent-mcp-logins/{loginId}/answer', () => {
    known = { ...tickets, state: 'ready' };
    return undefined;
  });
});

test('a login in the browser of this device makes the server ready', async () => {
  await begin();
  await waitFor(() => expect(opened).toHaveBeenCalledWith(page));
  expect(sent('/agent-mcp-logins')[0]?.body).toEqual({
    nodeId: 'desk',
    provider: 'claude',
    name: 'tickets',
  });
  await paste(` ${arrived} `);
  expect(await screen.findByRole('button', { name: 'tickets, 0 tools' })).toBeOnTheScreen();
  expect(sent('/agent-mcp-logins/first/answer')[0]?.body).toEqual({
    nodeId: 'desk',
    address: arrived,
  });
  expect(screen.queryByLabelText('Address of the last page')).toBeNull();
});

test('a wrong address says so below the field, and the login can begin again', async () => {
  hub.fail('post', '/agent-mcp-logins/{loginId}/answer', 422, { detail: 'Not of this login' });
  await begin();
  await paste('http://localhost:4000/other');
  expect(await screen.findByText('Not of this login')).toBeOnTheScreen();
  await press('Begin again');
  await waitFor(() => expect(sent('/agent-mcp-logins')).toHaveLength(2));
  await waitFor(() => expect(screen.queryByText('Not of this login')).not.toBeOnTheScreen());
});

test('a login that does not begin says why and opens no page', async () => {
  hub.fail('post', '/agent-mcp-logins', 409, { detail: 'The computer is too old' });
  await unfold();
  await press('Log in');
  expect(await screen.findByText('The computer is too old')).toBeOnTheScreen();
  expect(opened).not.toHaveBeenCalled();
  expect(screen.queryByLabelText('Address of the last page')).toBeNull();
});

test('a server of the account is logged in to on the computer', async () => {
  known = { ...tickets, from: 'account' };
  await unfold();
  expect(screen.getByText('claude mcp login tickets')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Log in' })).toBeNull();
});
