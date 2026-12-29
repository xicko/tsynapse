import type { AgentSession, AgentTakeBack, AgentTurn, AgentTurnList } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { holdThenFail } from '@/testing/hold-then-fail';
import { sheetToClose } from '@/testing/sheet-to-close';

import { installFakeAgents, noChanges } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;

const path = '/agent-sessions/{sessionId}/take-back';
const worktree = { from: 'main', directory: '/w/one', branch: 'agent-one' };

const turn = (number: number, fields: Partial<AgentTurn> = {}): AgentTurn => ({
  number,
  last: number,
  prompt: `Do step ${number}`,
  beganAt: '2026-01-02T04:00:00Z',
  endedAt: '2026-01-02T04:05:00Z',
  files: 1,
  added: 10,
  removed: 2,
  ...fields,
});

const look = (fields: Partial<AgentTakeBack> = {}): AgentTakeBack => ({
  takenBack: false,
  state: 'as-seen',
  turn: 2,
  prompt: 'Do step 2',
  files: [
    { kind: 'change', path: 'src/total.ts', added: 2, removed: 10, version: '1' },
    { kind: 'delete', path: 'src/new.ts', added: 0, removed: 4, version: '1' },
  ],
  unlisted: 0,
  added: 2,
  removed: 14,
  stays: [],
  staysUnlisted: 0,
  commits: 0,
  pushed: 0,
  ...fields,
});

let list: AgentTurnList;
let shown: AgentTakeBack;

const button = (name: string | RegExp) => screen.findByRole('button', { name });
const sent = () =>
  hub.requests.filter(
    ({ method, path: asked }) => method === 'POST' && asked.endsWith('take-back'),
  );

beforeEach(() => {
  list = { since: '2026-01-02T03:04:05Z', items: [turn(1), turn(2)] };
  shown = look();
  hub.answer('get', '/agent-sessions/{sessionId}/turns', () => list);
  hub.answer('get', '/agent-sessions/{sessionId}/changes', () => ({
    ...noChanges,
    files: [{ kind: 'change', path: 'src/total.ts', added: 10, removed: 2, version: '1' }],
  }));
  hub.answer('get', path, () => shown);
});

function takenBack(): AgentTakeBack {
  list = { ...list, items: [...list.items, turn(3, { prompt: '', takesBack: 2 })] };
  return { ...shown, takenBack: true };
}

async function openChanges(fields: Partial<AgentSession> = {}) {
  const session = agents.session({ state: 'idle', worktree, ...fields });
  await agents.open(`/agents/changes/${session.id}`);
  await button(/^src\/total\.ts/);
}

test('shows what would change, takes the turn back and offers the way back', async () => {
  shown = look({
    stays: [{ path: 'film.mp4', reason: 'large' }],
    arrived: 640,
    commits: 2,
    pushed: 1,
  });
  hub.answer('post', path, () => takenBack());
  await openChanges();
  fireEvent.press(await button('Undo turn 2'));
  expect(await screen.findByText('2 files change')).toBeOnTheScreen();
  expect(screen.getByText('Is as before · src')).toBeOnTheScreen();
  expect(screen.getByText('Is deleted · src')).toBeOnTheScreen();
  expect(screen.getByText('Too large to be kept')).toBeOnTheScreen();
  expect(screen.getByText(/^What you changed by hand while the agent worked/)).toBeOnTheScreen();
  expect(screen.getByText('640 files from commits made elsewhere stay.')).toBeOnTheScreen();
  expect(screen.getByText(/^2 commits stay, 1 pushed\./)).toBeOnTheScreen();
  expect(sent()).toHaveLength(0);
  fireEvent.press(await button('Undo'));
  expect(await screen.findByText('The changes of turn 2 were undone')).toBeOnTheScreen();
  expect(sent().map(({ body }) => body)).toEqual([{ state: 'as-seen' }]);
  await sheetToClose('Undo turn 2');

  expect(await button('Bring turn 2 back')).toBeOnTheScreen();
  fireEvent.press(await button(/^Shown: /));
  expect(await button(/^Turn 3: turn 2 undone, /)).toBeOnTheScreen();
});

test('files that changed since the look are shown again before anything happens', async () => {
  await openChanges();
  fireEvent.press(await button('Undo turn 2'));
  await screen.findByText('2 files change');
  hub.answer('post', path, ({ body }) => {
    shown = look({
      state: 'as-seen-later',
      files: look().files.slice(1),
      stays: [{ path: 'src/total.ts', reason: 'changed_later' }],
    });
    return (body as { state: string }).state === shown.state ? takenBack() : shown;
  });
  fireEvent.press(await button('Undo'));
  expect(await screen.findByText(/^The files have changed since/)).toBeOnTheScreen();
  expect(screen.getByText('1 file changes')).toBeOnTheScreen();
  expect(screen.getByText('Changed again afterwards · src')).toBeOnTheScreen();
  fireEvent.press(await button('Undo'));
  expect(await screen.findByText('The changes of turn 2 were undone')).toBeOnTheScreen();
  expect(sent()).toHaveLength(2);
  await sheetToClose('Undo turn 2');
});

test('an undo that fails after its sheet was closed says so', async () => {
  const answer = holdThenFail(hub, 'post', path, 'The folder cannot be written.');
  await openChanges();
  fireEvent.press(await button('Undo turn 2'));
  await screen.findByText('2 files change');
  fireEvent.press(await button('Undo'));
  await waitFor(() => expect(answer.wasReached()).toBe(true));
  fireEvent.press(await button('Cancel'));
  await waitFor(() => expect(screen.queryByText('2 files change')).not.toBeOnTheScreen());
  answer.open();
  expect(await screen.findByText('Undo turn 2 did not work')).toBeOnTheScreen();
  expect(screen.getByText('The folder cannot be written.')).toBeOnTheScreen();
});

test.each([
  ['another agent works in it', { obstacle: 'shared', files: [] }, 'Another agent works there'],
  [
    'the folder is too large',
    { obstacle: 'slow', files: [] },
    'The folder is too large to compare',
  ],
  [
    'the folder was not looked at in time',
    { obstacle: 'not_looked', files: [] },
    'Your own changes could go back too',
  ],
  ['a new turn has ended', { turn: 3 }, 'Another turn has ended'],
] as const)('nothing can be pressed when %s', async (_, fields, said) => {
  shown = look(fields);
  await openChanges();
  fireEvent.press(await button('Undo turn 2'));
  expect(await screen.findByText(said)).toBeOnTheScreen();
  expect(await button('Undo')).toBeDisabled();
});

test('a worktree that somebody made by hand has the button and says who else is there', async () => {
  list = { ...list, apart: true };
  shown = look({ obstacle: 'not_alone', files: [] });
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/changes/${session.id}`);
  fireEvent.press(await button('Undo turn 2'));
  expect(await screen.findByText('Another session is open here')).toBeOnTheScreen();
  expect(await button('Undo')).toBeDisabled();
});

test('a folder of the owner has no button and says why at the turn', async () => {
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/changes/${session.id}`);
  fireEvent.press(await button(/^Shown: /));
  fireEvent.press(await button(/^Turn 2: /));
  expect(await screen.findByText(/^A turn can only be undone in a Git worktree/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Undo turn/ })).toBeNull();
});

test('there is no button while the agent works or for an older turn', async () => {
  await openChanges({ state: 'working' });
  expect(screen.queryByRole('button', { name: /^Undo turn/ })).toBeNull();
});

test('the way back is there when nothing is left to show', async () => {
  list = { ...list, items: [turn(1), turn(2, { takesBack: 1 })] };
  hub.answer('get', '/agent-sessions/{sessionId}/changes', noChanges);
  const session = agents.session({ state: 'idle', worktree });
  await agents.open(`/agents/changes/${session.id}`);
  expect(await screen.findByText('Nothing is different')).toBeOnTheScreen();
  expect(await button('Bring turn 1 back')).toBeOnTheScreen();
});

test('a computer with an older version is named', async () => {
  hub.fail('get', path, 409, { type: 'urn:tsynapse:agents:older-node' });
  await openChanges();
  fireEvent.press(await button('Undo turn 2'));
  expect(await screen.findByText(/needs an update$/)).toBeOnTheScreen();
});

test('a whole session is undone after a look, and comes back as one', async () => {
  const whole = '/agent-sessions/{sessionId}/take-all-back';
  shown = look({ turn: 1 });
  hub.answer('get', path, () => look({ obstacle: 'nothing', files: [] }));
  hub.answer('get', whole, () => shown);
  hub.answer('post', whole, () => {
    const back = turn(3, { prompt: '', takesBack: 1, takesBackLast: 2 });
    list = { ...list, items: [...list.items, back] };
    return { ...shown, takenBack: true };
  });
  await openChanges();
  fireEvent.press(await button('Undo the whole session'));
  expect(await screen.findByText('2 files change')).toBeOnTheScreen();
  fireEvent.press(await button('Undo'));
  expect(await screen.findByText('All changes of the session were undone')).toBeOnTheScreen();
  await sheetToClose('Undo the whole session');
  expect(await button('Bring turns 1 to 2 back')).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'Undo the whole session' })).toBeNull();
});

test('one turn is not offered as a whole session', async () => {
  list = { ...list, items: [turn(1)] };
  await openChanges();
  await button('Undo turn 1');
  expect(screen.queryByRole('button', { name: 'Undo the whole session' })).toBeNull();
});
