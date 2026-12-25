import type { AgentLoadLimit, HeldLimit } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { State } from 'react-native-gesture-handler';
import { fireGestureHandler, getByGestureTestId } from 'react-native-gesture-handler/jest-utils';

import { computer, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub, known } = agents;

const changedAt = '2026-01-02T03:04:05Z';
const automatic: HeldLimit = { percent: 100, automatic: true, inUse: false, approximate: false };

let limits: AgentLoadLimit[] = [];
let held: HeldLimit | undefined;
let refusal: string | undefined;

beforeEach(() => {
  limits = [];
  held = automatic;
  refusal = undefined;
  known.nodes = [computer('desk')];
  hub.answer('get', '/agent-load-limits', () => ({ items: limits }));
  hub.answer('get', '/agent-load', () => ({
    items: [
      {
        nodeId: 'desk',
        measuredAt: new Date().toISOString(),
        seconds: 3,
        processor: { count: 16, agents: 0, others: 12 },
        memory: { total: 100, agents: 0, others: 60 },
        sessions: [],
        ...(held ? { limit: held } : {}),
      },
    ],
    problems: [],
  }));
  hub.answer('put', '/agent-load-limits/{nodeId}', ({ body }) => {
    const { percent } = body as { percent?: number };
    const limit = { nodeId: 'desk', changedAt, ...(percent === undefined ? {} : { percent }) };
    limits = [limit];
    held = { ...automatic, percent: percent ?? 70, automatic: percent === undefined, inUse: true };
    return { ...limit, holds: !refusal, ...(refusal ? { problem: refusal } : {}) };
  });
});

const open = () => agents.open('/agents/load');
const slider = () => screen.findByRole('slider', { name: 'Limit for the agents of desk' });
const chosen = () => hub.requests.filter(({ method }) => method === 'PUT').map(({ body }) => body);

const drag = (from: number, to: number) =>
  act(() =>
    fireGestureHandler(getByGestureTestId('limit-desk'), [
      { state: State.BEGAN, x: from },
      { state: State.ACTIVE, x: from },
      { x: to },
      { state: State.END, x: to },
    ]),
  );

test('a slider limits the agents of a computer and gives the choice back to it', async () => {
  await open();
  expect(await screen.findByText('No limit')).toBeOnTheScreen();
  expect(screen.getByText(/^Automatic: nobody uses this computer now/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Back to automatic for desk' })).toBeNull();
  fireEvent(await slider(), 'layout', {
    nativeEvent: { layout: { x: 0, y: 0, width: 224, height: 44 } },
  });
  drag(212, 112);
  expect(await screen.findByText('50%')).toBeOnTheScreen();
  expect(screen.getByText(/^For all agents here together/)).toBeOnTheScreen();
  await waitFor(() => expect(chosen()).toEqual([{ percent: 50 }]));
  fireEvent.press(await screen.findByRole('button', { name: 'Back to automatic for desk' }));
  expect(await screen.findByText('70%')).toBeOnTheScreen();
  expect(screen.getByText(/^Automatic: this leaves room/)).toBeOnTheScreen();
  expect(chosen()).toEqual([{ percent: 50 }, {}]);
});

test('the buttons beside it move it by one step, also several times at once', async () => {
  limits = [{ nodeId: 'desk', percent: 7, changedAt }];
  await open();
  const less = await screen.findByRole('button', { name: 'Less for the agents of desk' });
  await screen.findByText('7%');
  fireEvent.press(less);
  expect(await screen.findByText('5%')).toBeOnTheScreen();
  fireEvent.press(less);
  expect(await screen.findByText('Paused')).toBeOnTheScreen();
  expect(screen.getByText(/they go on where they were/)).toBeOnTheScreen();
  await waitFor(() => expect(chosen()).toEqual([{ percent: 5 }, { percent: 0 }]));
  expect(less).toBeDisabled();
  fireEvent.press(screen.getByRole('button', { name: 'More for the agents of desk' }));
  expect(await screen.findByText('5%')).toBeOnTheScreen();
});

test('it says where a limit is approximate and why it does not hold', async () => {
  held = { ...automatic, percent: 30, automatic: false, approximate: true };
  limits = [{ nodeId: 'desk', percent: 30, changedAt }];
  refusal = 'the system of this computer refused the limit';
  await open();
  expect(await screen.findByText(/It is approximate/)).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'More for the agents of desk' }));
  expect(
    await screen.findByText('The system of this computer refused the limit.'),
  ).toBeOnTheScreen();
});

test('a choice that the hub does not take goes back and says why', async () => {
  hub.fail('put', '/agent-load-limits/{nodeId}', 500);
  await open();
  fireEvent.press(await screen.findByRole('button', { name: 'Less for the agents of desk' }));
  expect(await screen.findByRole('alert')).toBeOnTheScreen();
  expect(screen.getByText('No limit')).toBeOnTheScreen();
});

test('a computer without limits has no slider', async () => {
  held = undefined;
  await open();
  expect(await screen.findByText(/^Agents have no limit here/)).toBeOnTheScreen();
  expect(screen.queryByRole('slider')).toBeNull();
});

test('a paused agent says so and leads to the limit', async () => {
  const session = agents.session({ title: 'title works' });
  agents.session({ title: 'title rests', state: 'idle' });
  await agents.open('/agents');
  expect(await screen.findByText('Working')).toBeOnTheScreen();
  await hub.connect();
  limits = [{ nodeId: 'desk', percent: 0, changedAt }];
  hub.publish({ type: 'agent.limits.updated', data: undefined });
  expect(await screen.findByText('Paused, the limit is 0%')).toBeOnTheScreen();
  expect(screen.getByText('Stands still')).toBeOnTheScreen();
  expect(screen.getByText('Your turn')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^title works/ }));
  expect(await screen.findByText('Agents on desk are paused')).toBeOnTheScreen();
  expect(session.state).toBe('working');
  fireEvent.press(screen.getByRole('button', { name: 'Change the limit' }));
  expect(await slider()).toBeOnTheScreen();
});

test('the card of a project and its page say that the limit pauses it', async () => {
  const manager = agents.session({ title: 'Release 4' });
  const worker = agents.session({ title: 'Saved cards', role: 'worker' });
  agents.project(manager, [worker], { name: 'shop' });
  limits = [{ nodeId: 'desk', percent: 0, changedAt }];
  await agents.open('/agents');
  const says = 'Paused, the limit is 0%';
  expect(
    await screen.findByRole('button', { name: new RegExp(`^shop, .*${says}`) }),
  ).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: /^About the project, shop/ }));
  expect(
    await screen.findByRole('button', { name: new RegExp(`^Saved cards, .*${says}`) }),
  ).toBeOnTheScreen();
});
