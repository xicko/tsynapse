import type { AgentSite } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { confirm } from '@tsynapse/ui';
import { Linking } from 'react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';
import { openGlance } from '../testing/message-field';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const sure = jest.mocked(confirm);
const agents = installFakeAgents();
const { hub } = agents;
const invitation = 'http://100.64.0.7:40001/.tsynapse/open/abc/0';
const listPath = '/agent-sessions/{sessionId}/sites';
const viewPath = '/agent-sessions/{sessionId}/sites/{port}/views';
const openUrl = jest.spyOn(Linking, 'openURL');

const button = (name: string) => ({ name });
const shop: AgentSite = { port: 5173 };
let running: readonly AgentSite[];

const asked = () => hub.requests.findLast(({ method }) => method === 'POST');

async function openSession(text = 'Done') {
  agents.known.nodes.push(computer('desk'));
  const session = agents.session({ state: 'idle' });
  agents.write(session, { kind: 'message', text });
  await agents.open(`/agents/${session.id}`);
  return session;
}

beforeEach(() => {
  sure.mockReset();
  running = [shop];
  openUrl.mockReset().mockResolvedValue(undefined);
  hub.answer('get', listPath, () => ({ items: [...running] }));
  hub.answer('post', viewPath, () => {
    running = [{ ...shop, isOpen: true }];
    return { address: invitation };
  });
});

test('a page the agent runs opens in the browser and can be closed', async () => {
  const session = await openSession();
  await openGlance(/^localhost:5173$/);
  fireEvent.press(await screen.findByRole('button', button('Open localhost:5173')));
  await waitFor(() => expect(openUrl).toHaveBeenCalledWith(invitation));
  expect(asked()?.path).toContain(`/${session.id}/sites/5173/`);

  hub.answer('delete', viewPath, () => {
    running = [];
    return undefined;
  });
  fireEvent.press(
    await screen.findByRole('button', button('Close localhost:5173 for every device')),
  );
  await waitFor(() => expect(screen.queryByText('localhost:5173')).not.toBeOnTheScreen());
});

test('a link to the computer of the agent opens with its path', async () => {
  await openSession('Look at http://localhost:5173/cart?a=1');
  fireEvent.press(await screen.findByRole('link', button('http://localhost:5173/cart?a=1')));
  await waitFor(() => expect(openUrl).toHaveBeenCalledWith(invitation));
  expect(asked()?.body).toEqual({ path: '/cart?a=1' });
  expect(sure).not.toHaveBeenCalled();
});

test('a link that names another address asks where it leads', async () => {
  sure.mockResolvedValueOnce(false).mockResolvedValueOnce(true);
  await openSession('Log in at [bank.example](http://localhost:5173/login)');
  const link = await screen.findByRole('link', button('bank.example'));
  fireEvent.press(link);
  await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
  expect(sure.mock.calls[0]?.[0].message).toContain('It opens localhost:5173.');
  expect(asked()).toBeUndefined();
  fireEvent.press(link);
  await waitFor(() => expect(openUrl).toHaveBeenCalledWith(invitation));
  expect(asked()?.body).toEqual({ path: '/login' });
});

test('a page that no longer runs says so and opens nothing', async () => {
  const detail = 'the agent no longer runs a page on this port';
  hub.fail('post', viewPath, 404, { detail });
  await openSession();
  await openGlance(/^localhost:5173$/);
  fireEvent.press(await screen.findByRole('button', button('Open localhost:5173')));
  expect(await screen.findByText(/no longer runs a page/)).toBeOnTheScreen();
  expect(openUrl).not.toHaveBeenCalled();
});
