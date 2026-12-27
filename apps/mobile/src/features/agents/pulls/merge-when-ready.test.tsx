import type {
  AgentMergeWhenReady,
  AgentPullRequestDone,
  AgentWholePullRequest,
} from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';
import { answered, wholePull } from '../testing/fake-pull';

const agents = installFakeAgents();
const { hub } = agents;
const onePath = '/agent-projects/{projectId}/pull-requests/{number}';
const switchPath = '/agent-projects/{projectId}/pull-requests/{number}/merge-when-ready';

const theSwitch = () => screen.findByRole('switch', { name: 'Merge when ready' });
const press = async (name: string) => fireEvent.press(await screen.findByRole('button', { name }));
const sent = (method: string) =>
  hub.requests
    .filter((request) => request.method === method && request.path.endsWith('/merge-when-ready'))
    .map(({ body }) => body);

type Beginning = {
  readonly pull?: Partial<AgentWholePullRequest>;
  readonly merge?: AgentMergeWhenReady | undefined;
  readonly done?: AgentPullRequestDone;
};

const squash = {
  commitsInAll: 3,
  merge: { method: 'squash' },
  checks: { passed: 2, failed: 0, running: 1 },
} as const;

async function openPull({ pull = squash, merge, done = {} }: Beginning) {
  agents.known.nodes = [computer('desk')];
  const shown = { merge };
  const turnTo = (on: boolean) => {
    shown.merge = { ...shown.merge, on, by: 'phone', since: new Date().toISOString() };
  };
  hub.answer('get', onePath, () =>
    answered(wholePull(pull), {
      mayChange: true,
      ...(shown.merge ? { mergeWhenReady: shown.merge } : {}),
    }),
  );
  hub.answer('put', switchPath, () => {
    if (!done.hindrance) turnTo(true);
    return done;
  });
  hub.answer('delete', switchPath, () => {
    turnTo(false);
    return undefined;
  });
  const project = agents.project(agents.session({ title: 'Release', state: 'idle' }), [], {
    repository: 'github.com/someone/shop',
  });
  return agents.open(`/agents/pulls/${project.id}/12`);
}

const turnOn = async () => {
  const found = await theSwitch();
  await waitFor(() => expect(found).toBeEnabled());
  act(() => fireEvent.press(found));
};

test('it is turned on after one question, and then says what it waits for and who did it', async () => {
  await openPull({ merge: { on: false, waitsFor: 'checks_running' } });
  await turnOn();
  expect(await screen.findByText('Merge #12 when it is ready?')).toBeOnTheScreen();
  expect(
    screen.getByText(/one commit on main\.\s+It happens once every check passed.*\s+.*of desk\.$/),
  ).toBeOnTheScreen();
  expect(sent('PUT')).toEqual([]);
  await press('Turn on');
  expect(
    await screen.findByText('Waits: 1 of 3 checks still run\nTurned on by phone, now'),
  ).toBeOnTheScreen();
  expect(sent('PUT')).toEqual([
    { nodeId: 'desk', directory: '/home/me/projects', head: 'abc', method: 'squash' },
  ]);
  expect(await theSwitch()).toBeChecked();
});

test('a no leaves it off', async () => {
  await openPull({ merge: { on: false } });
  await turnOn();
  expect(await screen.findByText(/so it happens in a moment/)).toBeOnTheScreen();
  await press('Cancel');
  await agents.wait(1_000);
  expect(sent('PUT')).toEqual([]);
});

test('a push in between leaves it off and says so', async () => {
  await openPull({ merge: { on: false, atGitHub: true }, done: { hindrance: 'moved' } });
  await turnOn();
  await press('Turn on');
  expect(await screen.findByText('It was not turned on')).toBeOnTheScreen();
  expect(await theSwitch()).not.toBeChecked();
});

test('it is turned off with one press, and stays on when GitHub could not be told', async () => {
  const merge = { on: true, by: 'phone', since: new Date().toISOString(), atGitHub: true };
  await openPull({ merge });
  expect(await screen.findByText(/^GitHub merges it by its rules/)).toBeOnTheScreen();
  hub.fail('delete', switchPath, 503, { detail: 'GitHub may still merge it' });
  act(() => fireEvent.press(screen.getByRole('switch', { name: 'Merge when ready' })));
  expect(await screen.findByText('It is still on')).toBeOnTheScreen();
  expect(await theSwitch()).toBeChecked();
  hub.answer('delete', switchPath, undefined);
  act(() => fireEvent.press(screen.getByRole('switch', { name: 'Merge when ready' })));
  await waitFor(() => expect(sent('DELETE')).toHaveLength(2));
});

test('a project with its own command shows why it cannot be turned on', async () => {
  const command = { line: 'pnpm run merge 12', script: 'node merge.mjs', directory: '/shop' };
  await openPull({ pull: { merge: { method: 'merge', command } } });
  expect(await theSwitch()).toBeDisabled();
  expect(screen.getByText('Has its own merge command')).toBeOnTheScreen();
});

test('without the right to merge, or on an older computer, there is no switch', async () => {
  await openPull({ pull: { merge: { method: 'merge' } } });
  expect(await screen.findByRole('button', { name: 'Merge…' })).toBeOnTheScreen();
  expect(screen.queryByRole('switch', { name: 'Merge when ready' })).toBeNull();
});
