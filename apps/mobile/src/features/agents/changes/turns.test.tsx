import type {
  AgentFolderChanges,
  AgentMessageInputBody,
  AgentSession,
  AgentTurn,
  AgentTurnList,
} from '@tsynapse/api';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { AppState } from 'react-native';

import { installFakeAppState } from '@/testing/fake-app-state';
import { createGate } from '@/testing/gate';
import { sheetToClose } from '@/testing/sheet-to-close';

import { installFakeAgents, noChanges } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const appState = installFakeAppState();

const turnsPath = '/agent-sessions/{sessionId}/turns';
const branchPath = '/agent-sessions/{sessionId}/branch';
const changesPath = '/agent-sessions/{sessionId}/changes';
const filePath = '/agent-sessions/{sessionId}/changes/file';
const messagesPath = '/agent-sessions/{sessionId}/messages';
const newOnes = { name: 'Only what is new since you last looked' };
const sheetTitle = 'Which changes to show';
const since = '2026-01-02T03:04:05Z';

let list: AgentTurnList;

const turn = (number: number, fields: Partial<AgentTurn> = {}): AgentTurn => ({
  number,
  last: number,
  prompt: `Do step ${number}`,
  beganAt: '2026-01-02T04:00:00Z',
  endedAt: '2026-01-02T04:05:00Z',
  files: number,
  added: 10,
  removed: 2,
  ...fields,
});

const changed = (path: string): AgentFolderChanges => ({
  ...noChanges,
  since,
  files: [{ kind: 'change', path, added: 1, removed: 1, version: '1' }],
  added: 1,
  removed: 1,
});

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const row = (name: string | RegExp) => screen.findByRole('button', { name });
const queries = (end: string) =>
  hub.requests.filter(({ path }) => path.endsWith(end)).map(({ query }) => query);

async function openChanges(fields: Partial<AgentSession> = { state: 'idle' }) {
  const session = agents.session(fields);
  await agents.open(`/agents/changes/${session.id}`);
  return session;
}

async function choose(name: string | RegExp) {
  fireEvent.press(await row(/^Shown: /));
  await screen.findByText(sheetTitle);
  fireEvent.press(await row(name));
  await sheetToClose(sheetTitle);
}

function putAway() {
  AppState.currentState = 'background';
  appState.change('background');
}

function comeBack() {
  AppState.currentState = 'active';
  appState.change('active');
}

beforeEach(() => {
  AppState.currentState = 'active';
  list = { since, items: [turn(1), turn(2)] };
  hub.answer('get', turnsPath, () => list);
  hub.answer('get', changesPath, ({ query }) => {
    if (query['turn']) return changed(`turn-${query['turn']}.ts`);
    return query['after'] ? changed('fresh.ts') : changed('all.ts');
  });
  hub.answer('get', filePath, ({ query }) => ({
    kind: 'change',
    path: query['path'] ?? '',
    added: 1,
    removed: 1,
    diff: '@@ -4 +4 @@\n-old();\n+fresh();',
  }));
  hub.answer('post', messagesPath, { queued: false });
});

test('shows everything first, and the changes of one turn when it is chosen', async () => {
  await openChanges();
  expect(await row(/^all\.ts/)).toBeOnTheScreen();
  fireEvent.press(await row('Shown: Everything. Choose other changes'));
  expect(await row(/^Turn 2: Do step 2, 2 files, \+10 −2/)).toBeOnTheScreen();
  expect(button(/^Everything, Since the session began/)).toBeOnTheScreen();
  fireEvent.press(button(/^Turn 1: Do step 1, 1 file, /));
  expect(await row(/^turn-1\.ts/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^all\.ts/ })).not.toBeOnTheScreen();
  expect(screen.getByText(/^What changed during turn 1, /)).toBeOnTheScreen();
  expect(button('Shown: Turn 1. Choose other changes')).toBeOnTheScreen();
  expect(queries('/changes')).toEqual([{}, { turn: '1' }]);
  fireEvent.press(button(/^turn-1\.ts/));
  await screen.findByText('+ fresh();');
  expect(queries('/changes/file')).toEqual([{ path: 'turn-1.ts', turn: '1' }]);
});

test('a comment on a turn says which one, and is not shown on other changes', async () => {
  hub.answer('get', changesPath, changed('same.ts'));
  await openChanges();
  await choose(/^Turn 2: /);
  fireEvent.press(await row(/^same\.ts/));
  fireEvent.press(await row(/^Comment on line 4: \+ fresh/));
  expect(screen.getByText('same.ts, line 4 in turn 2')).toBeOnTheScreen();
  fireEvent.changeText(screen.getByLabelText('Comment on this line'), 'Why?');
  fireEvent.press(button('Add the comment'));
  expect(await row(/^same\.ts.*1 comment$/)).toBeOnTheScreen();
  await choose(/^Everything, /);
  expect(await row(/^same\.ts, Changed, 1 added, 1 removed$/)).toBeOnTheScreen();
  expect(button('1 comment goes with this message')).toBeOnTheScreen();
  fireEvent.press(button('Send the message'));
  await waitFor(() => expect(hub.countOf('post', messagesPath)).toBe(1));
  const body = hub.requests.find(({ method }) => method === 'POST')?.body as AgentMessageInputBody;
  expect(body.text).toBe(
    'Comments on the changes:\n\nsame.ts, line 4 in turn 2:\n> fresh();\nWhy?',
  );
});

test('what is new since the last look is one press away', async () => {
  const session = await openChanges();
  await row(/^all\.ts/);
  await row(/^Shown: Everything/);
  expect(screen.queryByRole('togglebutton', newOnes)).not.toBeOnTheScreen();
  fireEvent.press(button('Open the session'));
  await screen.findByLabelText('Message to the agent');

  list = { since, items: [turn(1), turn(2), turn(3)] };
  fireEvent.press(await row(/^Show the details/));
  fireEvent.press(await row('Show what changed'));
  fireEvent.press(await screen.findByRole('togglebutton', newOnes));
  expect(await row(/^fresh\.ts/)).toBeOnTheScreen();
  expect(button('Shown: Since you last looked. Choose other changes')).toBeOnTheScreen();
  expect(screen.getByText(/^What is different since turn 2 ended/)).toBeOnTheScreen();
  expect(queries('/changes').at(-1)).toEqual({ after: '2' });
  fireEvent.press(screen.getByRole('togglebutton', newOnes));
  expect(await row(/^all\.ts/)).toBeOnTheScreen();
  expect(session.id).toBeTruthy();
});

test('a phone that was put away on this page counts the turns from then', async () => {
  const session = await openChanges({ state: 'working' });
  await hub.connect();
  await row(/^Shown: Everything/);
  expect(screen.queryByRole('togglebutton', newOnes)).not.toBeOnTheScreen();
  putAway();
  list = { since, items: [turn(1), turn(2), turn(3), turn(4)] };
  agents.change(session, { state: 'idle' });
  comeBack();
  await hub.connect();
  fireEvent.press(await screen.findByRole('togglebutton', newOnes));
  expect(await row(/^fresh\.ts/)).toBeOnTheScreen();
  expect(queries('/changes').at(-1)).toEqual({ after: '2' });
  putAway();
  comeBack();
  expect(await row('Shown: Since you last looked. Choose other changes')).toBeOnTheScreen();
});

test('turns that a slow computer keeps together, a running one and one without changes', async () => {
  const running: AgentTurn = {
    number: 5,
    last: 5,
    prompt: '',
    beganAt: since,
    files: 0,
    added: 0,
    removed: 0,
  };
  list = {
    since,
    items: [turn(1, { last: 3 }), turn(4, { files: 0, added: 0, removed: 0 }), running],
  };
  hub.answer('get', changesPath, ({ query }) => (query['turn'] ? noChanges : changed('all.ts')));
  await openChanges({ state: 'working' });
  fireEvent.press(await row(/^Shown: Everything/));
  expect(await row(/^Turns 1 to 3: Do step 1/)).toBeOnTheScreen();
  expect(button('Turn 5, Goes on now')).toBeOnTheScreen();
  fireEvent.press(button(/^Turn 4: Do step 4, Changed nothing/));
  expect(await screen.findByText('This turn changed nothing')).toBeOnTheScreen();
});

test('a turn that the computer no longer knows does not blame the hub', async () => {
  hub.respond('get', changesPath, ({ query }) =>
    query['turn']
      ? new Response(JSON.stringify({ status: 404, detail: 'this turn is no longer known' }), {
          status: 404,
          headers: { 'content-type': 'application/problem+json' },
        })
      : Response.json(changed('all.ts')),
  );
  await openChanges();
  await choose(/^Turn 1: /);
  expect(await screen.findByText('this turn is no longer known')).toBeOnTheScreen();
  expect(screen.queryByText('The hub needs an update')).not.toBeOnTheScreen();
  await choose(/^Everything, /);
  expect(await row(/^all\.ts/)).toBeOnTheScreen();
});

test.each([
  ['an older computer', 409, 'urn:tsynapse:agents:older-node', /^Update tsynapse on desk/],
  ['an older hub', 404, 'about:blank', /^The hub needs an update for this/],
])('%s still shows everything, and is told to be updated', async (_, status, type, told) => {
  hub.fail('get', turnsPath, status, { type });
  await openChanges();
  expect(await row(/^all\.ts/)).toBeOnTheScreen();
  expect(await screen.findByText(told)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Shown: / })).not.toBeOnTheScreen();
});

test('the list of turns grows when a turn ends', async () => {
  const session = await openChanges({ state: 'working' });
  await row(/^Shown: Everything/);
  list = { since, items: [turn(1), turn(2), turn(3)] };
  agents.change(session, { state: 'idle' });
  await hub.connect();
  act(() => hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } }));
  await waitFor(() => expect(hub.countOf('get', turnsPath)).toBeGreaterThan(1));
  await agents.wait(100);
  fireEvent.press(button(/^Shown: Everything/));
  expect(await row(/^Turn 3: Do step 3/)).toBeOnTheScreen();
});

test('the choice of changes and the branch have their place before they are known', async () => {
  const slow = createGate();
  hub.answer('get', turnsPath, async () => {
    await slow.pass();
    return list;
  });
  hub.answer('get', branchPath, async () => {
    await slow.pass();
    return { name: 'fix/cart', main: 'main', uncommitted: 0, unpushed: 0 };
  });
  await openChanges();
  expect(await row(/^all\.ts/)).toBeOnTheScreen();
  expect(button('Shown: Everything. Choose other changes')).toBeDisabled();
  expect(await screen.findByLabelText('Loading the branch…')).toBeOnTheScreen();
  slow.open();
  await waitFor(() => expect(button('Shown: Everything. Choose other changes')).toBeEnabled());
  expect(await screen.findByText('fix/cart')).toBeOnTheScreen();
  expect(screen.queryByLabelText('Loading the branch…')).not.toBeOnTheScreen();
});
