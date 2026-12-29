import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { confirm } from '@tsynapse/ui';

import { computer, installFakeAgents } from '../testing/fake-agents';

jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const sure = jest.mocked(confirm);
const { hub, known, open } = installFakeAgents();
const path = '/agents/stop';

beforeEach(() => {
  sure.mockReset();
  known.nodes = [computer('desk'), { ...computer('laptop'), connected: false }];
  hub.answer('get', '/agent-load-limits', { items: [] });
  hub.answer('post', path, { stopped: 3, unconfirmed: [] });
});

async function press() {
  await open('/agents?tab=load');
  fireEvent.press(await screen.findByRole('button', { name: 'Stop all agents…' }));
  await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
}

test('nothing stops without a yes', async () => {
  sure.mockResolvedValue(false);
  await press();
  expect(sure).toHaveBeenCalledWith(
    expect.objectContaining({ title: 'Stop all agents?', because: 'lost' }),
  );
  expect(hub.countOf('post', path)).toBe(0);
});

test('one yes stops the agents of every computer', async () => {
  sure.mockResolvedValue(true);
  await press();
  expect(await screen.findByText('3 agents were stopped')).toBeOnTheScreen();
  expect(hub.countOf('post', path)).toBe(1);
});

test('a computer that did not confirm it is named', async () => {
  sure.mockResolvedValue(true);
  hub.answer('post', path, { stopped: 1, unconfirmed: ['laptop'] });
  await press();
  expect(
    await screen.findByText('laptop did not confirm it. Its agents stop as soon as it connects.'),
  ).toBeOnTheScreen();
  expect(screen.getByText('1 agent was stopped')).toBeOnTheScreen();
});

test('a hub that is too old says so', async () => {
  sure.mockResolvedValue(true);
  hub.fail('post', path, 404);
  await press();
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
});
