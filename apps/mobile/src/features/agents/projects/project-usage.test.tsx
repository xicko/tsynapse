import type { AgentSession, ComputerLoad } from '@tsynapse/api';
import { screen, within } from '@testing-library/react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';
import { gigabyte, loadOf } from '../testing/fake-load';

const agents = installFakeAgents();
const { hub, known } = agents;

const other = '0197a000-0000-7000-8000-00000000ffff';
const inPlace = { kept: false, pinned: false, archived: false } as const;
const sessionOn = (nodeId: string) => agents.session({ ...inPlace, nodeId, state: 'working' });

const taking = ({ id }: AgentSession, projectId: string | undefined, processor: number) => ({
  sessionId: id,
  ...(projectId ? { projectId } : {}),
  processor,
  memory: gigabyte,
  processes: 2,
});

const limit = { percent: 50, approximate: false, automatic: false, inUse: false };

const answer = (items: ComputerLoad[]) => hub.answer('get', '/agent-load', { items, problems: [] });

const card = () => screen.findByRole('button', { name: /^shop, Working/ });

beforeEach(() => {
  known.nodes = [computer('desk'), computer('laptop')];
});

test('the line of a project adds up its sessions and tells the limit that holds', async () => {
  const [manager, worker, stranger] = [sessionOn('desk'), sessionOn('desk'), sessionOn('desk')];
  const { id } = agents.project(manager, [worker]);
  answer([
    loadOf('desk', {
      limit,
      sessions: [taking(manager, id, 4), taking(worker, id, 40), taking(stranger, other, 30)],
    }),
  ]);
  await agents.open('/agents');
  const line = '44% · 2.0 GB · limit 50%';
  expect(await within(await card()).findByText(line)).toBeOnTheScreen();
  await agents.open(`/agents/projects/${id}`);
  expect(await screen.findByText(line)).toBeOnTheScreen();
});

test('shares of two computers are named and never added up, and a limit that fails is not told', async () => {
  const [manager, worker] = [sessionOn('desk'), sessionOn('laptop')];
  const { id } = agents.project(manager, [worker]);
  answer([
    loadOf('desk', { sessions: [taking(manager, id, 9)] }),
    loadOf('laptop', {
      limit: { ...limit, problem: 'no access' },
      sessions: [taking(worker, id, 31)],
    }),
  ]);
  await agents.open('/agents');
  expect(await within(await card()).findByText('31% of laptop, 9% of desk')).toBeOnTheScreen();
  await agents.open(`/agents/projects/${id}`);
  expect(await screen.findByText('31% of laptop · 1.0 GB')).toBeOnTheScreen();
  expect(screen.getByText('9% of desk · 1.0 GB')).toBeOnTheScreen();
});

test('an older hub names no project, and the card has no line', async () => {
  const manager = sessionOn('desk');
  agents.project(manager);
  answer([loadOf('desk', { sessions: [taking(manager, undefined, 31)] })]);
  await agents.open('/agents');
  expect(await screen.findByRole('button', { name: /^Agents take 31% of desk/ })).toBeOnTheScreen();
  expect(within(await card()).queryByText(/31%/)).not.toBeOnTheScreen();
});
