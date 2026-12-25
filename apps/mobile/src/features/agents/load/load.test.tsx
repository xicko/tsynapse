import type { AgentLoadList, ComputerLoad } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { clockTime } from '@/time/format-time';

import { computer, idOf, installFakeAgents } from '../testing/fake-agents';

import { memoryShown, percentShown, takenBy, takenShown } from './load-words';

const agents = installFakeAgents();
const { hub, known } = agents;

const gigabyte = 1024 ** 3;

const loadOf = (nodeId: string, fields: Partial<ComputerLoad> = {}): ComputerLoad => ({
  nodeId,
  measuredAt: new Date().toISOString(),
  seconds: 3,
  processor: { count: 16, agents: 0, others: 12 },
  memory: { total: 16 * gigabyte, agents: 0, others: 6 * gigabyte },
  sessions: [],
  ...fields,
});

const answer = (fields: Partial<AgentLoadList>) =>
  hub.answer('get', '/agent-load', { items: [], problems: [], ...fields });

const looks = () => hub.requests.filter(({ path }) => path === '/agent-load').length;

const open = () => agents.open('/agents/load');

test('each computer says what agents, everything else and nobody takes', async () => {
  known.nodes = [computer('desk')];
  const session = agents.session({ title: 'Fix the checkout' });
  answer({
    items: [
      loadOf('desk', {
        processor: { count: 16, agents: 23.4, others: 11.6 },
        memory: { total: 16 * gigabyte, agents: 1.5 * gigabyte, others: 6 * gigabyte },
        sessions: [
          { sessionId: session.id, processor: 23.4, memory: 1.5 * gigabyte, processes: 9 },
        ],
      }),
    ],
  });
  const app = await open();
  expect(await screen.findByRole('heading', { name: 'desk' })).toBeOnTheScreen();
  const card = within(screen.getByTestId('computer-load'));
  for (const words of ['16 threads', '23%', '12%', '65%', '16 GB', '1.5 GB', '6.0 GB', '8.5 GB']) {
    expect(card.getByText(words)).toBeOnTheScreen();
  }
  fireEvent.press(
    await screen.findByRole('button', {
      name: 'Fix the checkout, shop, 23% of the processor, 1.5 GB of memory',
    }),
  );
  await waitFor(() => expect(app.getPathname()).not.toBe('/agents/load'));
});

test('heavy work stands in its queue and leads to its session', async () => {
  known.nodes = [computer('desk')];
  const session = agents.session({ title: 'Fix the checkout' });
  const since = new Date(Date.now() - 60_000).toISOString();
  answer({
    items: [
      loadOf('desk', {
        heavy: [
          { sessionId: session.id, command: 'pnpm verify', state: 'running', since },
          { command: 'make test', state: 'waiting', since },
        ],
      }),
    ],
  });
  const app = await open();
  const queue = within(await screen.findByTestId('heavy-queue'));
  const at = clockTime(since, Date.now());
  expect(queue.getByText('make test')).toBeOnTheScreen();
  expect(queue.getByText(`Waits since ${at} · Not from an agent`)).toBeOnTheScreen();
  fireEvent.press(
    await queue.findByRole('button', {
      name: `pnpm verify, Runs since ${at} · Fix the checkout`,
    }),
  );
  await waitFor(() => expect(app.getPathname()).not.toBe('/agents/load'));
});

test('it measures again while the page is open', async () => {
  known.nodes = [computer('desk')];
  answer({ items: [loadOf('desk')] });
  await open();
  expect(await screen.findByText('No agent runs here now.')).toBeOnTheScreen();
  const before = looks();
  answer({ items: [loadOf('desk', { processor: { count: 1, agents: 0, others: 41 } })] });
  await agents.wait(3_500);
  expect(await screen.findByText('41%')).toBeOnTheScreen();
  expect(screen.getByText('1 thread')).toBeOnTheScreen();
  expect(looks()).toBe(before + 1);
});

test('a computer that is not measured says why', async () => {
  known.nodes = [
    computer('laptop'),
    computer('mini'),
    computer('attic', { connected: false }),
    computer('nas', { connected: false, capabilities: [] }),
  ];
  answer({
    problems: [
      { nodeId: 'laptop', message: 'too old', outdated: true },
      { nodeId: 'mini', message: 'it did not answer' },
    ],
  });
  await open();
  expect(await screen.findByText(/too old to measure this/)).toBeOnTheScreen();
  expect(screen.getByText('It did not answer.')).toBeOnTheScreen();
  expect(await screen.findByText('Not connected.')).toBeOnTheScreen();
  expect(screen.queryByText('nas')).toBeNull();
});

test('without any computer the page says what appears here', async () => {
  await open();
  expect(await screen.findByText('No computer to measure')).toBeOnTheScreen();
});

test('an older hub is asked once', async () => {
  hub.fail('get', '/agent-load', 404);
  await open();
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
  await agents.wait(10_000);
  expect(looks()).toBe(1);
});

test('a hub that fails can be asked again', async () => {
  hub.fail('get', '/agent-load', 500);
  await open();
  expect(await screen.findByText('Could not measure')).toBeOnTheScreen();
});

test('the list of agents says it in one line that leads to the page', async () => {
  known.nodes = [computer('desk')];
  const { id: sessionId } = agents.session();
  answer({
    items: [
      loadOf('desk', { sessions: [{ sessionId, processor: 30, memory: gigabyte, processes: 1 }] }),
    ],
  });
  const app = await agents.open('/agents');
  fireEvent.press(
    await screen.findByRole('button', { name: /^Agents take 30% of desk\. Show what/ }),
  );
  await waitFor(() => expect(app.getPathname()).toBe('/agents/load'));
});

test('the details of a session say what it takes', async () => {
  known.nodes = [computer('desk')];
  const { id: sessionId } = agents.session();
  answer({
    items: [
      loadOf('desk', {
        sessions: [
          { sessionId: idOf(900), processor: 50, memory: gigabyte, processes: 1 },
          { sessionId, processor: 0.3, memory: gigabyte / 4, processes: 1 },
        ],
      }),
    ],
  });
  await agents.open(`/agents/${sessionId}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
  expect(await screen.findByText('<1% of the processor, 256 MB of memory')).toBeOnTheScreen();
});

test('shares and sizes are written in words', () => {
  expect([-1, 0, 0.4, 1.4, 99.6, 104].map(percentShown)).toEqual([
    '0%',
    '0%',
    '<1%',
    '1%',
    '100%',
    '100%',
  ]);
  expect(
    [0, 5 * 1024 ** 2, 1023.9 * 1024 ** 2, 1.44 * gigabyte, 32 * gigabyte].map(memoryShown),
  ).toEqual(['0 MB', '5 MB', '1.0 GB', '1.4 GB', '32 GB']);
});

test('several sessions are added up for each computer', () => {
  const session = (sessionId: string, processor: number) => ({
    sessionId,
    processor,
    memory: 10,
    processes: 1,
  });
  const items = [
    loadOf('desk', { sessions: [session('a', 5), session('b', 7), session('c', 1)] }),
    loadOf('laptop', { sessions: [session('d', 2)] }),
    loadOf('mini', { sessions: [session('e', 0.2)] }),
    loadOf('barn'),
  ];
  expect(takenBy({ items }, (id) => id !== 'c' && id !== 'd')).toEqual([
    { nodeId: 'desk', processor: 12, memory: 20 },
    { nodeId: 'mini', processor: 0.2, memory: 10 },
  ]);
  expect(takenShown(takenBy({ items }), (id) => id)).toBe('13% of desk, 2% of laptop, 1 more');
});
