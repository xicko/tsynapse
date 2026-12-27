import type { AgentRepairByItself } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';
import { answered, wholePull } from '../testing/fake-pull';

const agents = installFakeAgents();
const { hub } = agents;
const onePath = '/agent-projects/{projectId}/pull-requests/{number}';
const switchPath = '/agent-projects/{projectId}/pull-requests/{number}/repair-by-itself';
const off: AgentRepairByItself = { on: false, repairs: 0, most: 3 };

const theSwitch = () => screen.findByRole('switch', { name: 'Repair by itself' });
const sent = (method: string) =>
  hub.requests
    .filter((request) => request.method === method && request.path.endsWith('/repair-by-itself'))
    .map(({ body }) => body);

async function openPull(repair: AgentRepairByItself | undefined) {
  agents.known.nodes = [computer('desk')];
  const shown = { repair };
  hub.answer('get', onePath, () =>
    answered(wholePull(), shown.repair ? { repairByItself: shown.repair } : {}),
  );
  hub.answer('put', switchPath, () => {
    shown.repair = { ...off, on: true, by: 'phone', since: new Date().toISOString() };
    return undefined;
  });
  hub.answer('delete', switchPath, () => {
    shown.repair = off;
    return undefined;
  });
  const session = agents.session({ title: 'Release', state: 'idle' });
  const project = agents.project(session, [], { repository: 'github.com/someone/shop' });
  return { app: await agents.open(`/agents/pulls/${project.id}/12`), session };
}

test('it is turned on after a question that says who hears what', async () => {
  await openPull(off);
  const found = await theSwitch();
  await waitFor(() => expect(found).toBeEnabled());
  act(() => fireEvent.press(found));
  expect(await screen.findByText('Repair #12 by itself?')).toBeOnTheScreen();
  expect(
    screen.getByText(
      /Claude Code starts in a new worktree on desk\. It asks first\.[\s\S]+After 3/,
    ),
  ).toBeOnTheScreen();
  expect(sent('PUT')).toEqual([]);
  fireEvent.press(await screen.findByRole('button', { name: 'Turn on' }));
  expect(
    await screen.findByText('Nothing to repair now\nTurned on by phone, now'),
  ).toBeOnTheScreen();
  expect(sent('PUT')).toEqual([
    { nodeId: 'desk', directory: '/home/me/projects', provider: 'claude' },
  ]);
  act(() => fireEvent.press(screen.getByRole('switch', { name: 'Repair by itself' })));
  expect(await screen.findByText('For failed checks and comments')).toBeOnTheScreen();
  expect(sent('DELETE')).toHaveLength(1);
});

test('while an agent repairs, its session is one press away', async () => {
  const { id } = agents.session({ title: 'Cart' });
  const { app } = await openPull({ ...off, on: true, repairs: 2, running: true, sessionId: id });
  expect(await screen.findByText('Repair 2 of 3 is on its way')).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Open the session' }));
  await waitFor(() => expect(app.getPathname()).toBe(`/agents/${id}`));
});

test('a pull request that cannot be repaired by itself has no switch', async () => {
  await openPull(undefined);
  expect(await screen.findByRole('button', { name: 'Work on this' })).toBeOnTheScreen();
  expect(screen.queryByRole('switch', { name: 'Repair by itself' })).toBeNull();
});
