import type {
  AgentChangedFile,
  AgentFolderChanges,
  AgentMessageInputBody,
  AgentOpinion,
  AgentSession,
} from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { holdsTypedText, tamaguiConfig } from '@tsynapse/ui';
import { router } from 'expo-router';

import { paintedText } from '@/testing/painted-text';
import { useThemeStore } from '@/theme/theme-store';

import { computer, idOf, installFakeAgents, noChanges } from '../testing/fake-agents';

import { savedComments } from './comment-store';

const agents = installFakeAgents();
const { hub } = agents;

const changesPath = '/agent-sessions/{sessionId}/changes';
const filePath = '/agent-sessions/{sessionId}/changes/file';
const messagesPath = '/agent-sessions/{sessionId}/messages';

const file = (path: string, fields: Partial<AgentChangedFile> = {}): AgentChangedFile => ({
  kind: 'change',
  path,
  added: 2,
  removed: 1,
  version: '1',
  ...fields,
});

const changes: AgentFolderChanges = {
  since: '2026-01-02T03:04:05Z',
  files: [
    file('src/cart.ts'),
    file('logo.png', { kind: 'create', hidden: 'binary', added: 0, removed: 0 }),
  ],
  unlisted: 3,
  added: 1_240,
  removed: 7,
  nested: ['vendor/tool'],
};

const diff = '@@ -4,2 +4,3 @@\n const a = 1;\n-old();\n+fresh();\n+more();';

type Shown = ReturnType<typeof screen.getByText>;

const button = (name: string | RegExp) => screen.getByRole('button', { name });
const fileRow = (name: RegExp) => screen.findByRole('button', { name });
const requested = () => hub.requests.filter(({ path }) => path.endsWith('/changes/file'));

async function openChanges(
  answer: Partial<AgentFolderChanges> = changes,
  fields: Partial<AgentSession> = { state: 'idle' },
) {
  hub.answer('get', changesPath, { ...noChanges, ...answer });
  hub.answer('get', filePath, ({ query }) => ({
    kind: 'change',
    path: query['path'] ?? '',
    added: 2,
    removed: 1,
    diff,
  }));
  hub.answer('post', messagesPath, { queued: false });
  const session = agents.session(fields);
  await agents.open(`/agents/changes/${session.id}`);
  return session;
}

async function comment(line: RegExp, note: string) {
  fireEvent.press(await screen.findByRole('button', { name: line }));
  fireEvent.changeText(await screen.findByLabelText('Comment on this line'), note);
  fireEvent.press(button('Add the comment'));
  await screen.findByLabelText('Message to the agent');
}

function measureAround(inside: Shown, outermost: Shown) {
  const layout = { x: 0, y: 0, width: 300, height: 200 };
  for (let view: Shown | null = inside; view && view !== outermost; view = view.parent) {
    fireEvent(view, 'layout', { nativeEvent: { layout } });
  }
}

const sent = () =>
  hub.requests
    .filter(({ method, path }) => method === 'POST' && path.endsWith('/messages'))
    .map(({ body }) => body as AgentMessageInputBody);

test('lists every file and loads a diff only when it is opened', async () => {
  await openChanges();
  expect(await screen.findByText('5 files in shop on desk')).toBeOnTheScreen();
  expect(screen.getByText('+1,240')).toBeOnTheScreen();
  expect(screen.getByText('3 files more changed, which are not listed here.')).toBeOnTheScreen();
  expect(screen.getByText(/repository of their own: vendor\/tool/)).toBeOnTheScreen();
  expect(requested()).toHaveLength(0);
  const row = button(/^src\/cart\.ts, Changed, 2 added, 1 removed$/);
  expect(row).toBeCollapsed();
  fireEvent.press(row);
  expect(await screen.findByText('+ fresh();')).toBeOnTheScreen();
  expect(requested().map(({ query }) => query)).toEqual([{ path: 'src/cart.ts' }]);
  fireEvent.press(button(/^logo\.png/));
  expect(screen.getByText(/^This is not text/)).toBeOnTheScreen();
  expect(requested()).toHaveLength(1);
});

test('looks again while an agent works, and rests behind another page', async () => {
  await openChanges(changes, { state: 'working' });
  expect(await screen.findByText('5 files in shop on desk')).toBeOnTheScreen();
  const looks = () => hub.requests.filter(({ path }) => path.endsWith('/changes')).length;
  const pass = () => act(() => jest.advanceTimersByTimeAsync(31_000));
  const atFirst = looks();
  await pass();
  const whileSeen = looks();
  expect(whileSeen).toBeGreaterThan(atFirst);
  act(() => router.push('/settings'));
  await pass();
  expect(looks()).toBe(whileSeen);
  act(() => router.back());
  await waitFor(() => expect(looks()).toBeGreaterThan(whileSeen));
});

test('says how many files came from elsewhere', async () => {
  await openChanges({ ...changes, leftOut: 3_619 });
  const leftOut = '3,619 files from commits made elsewhere are left out.';
  expect(await screen.findByText(leftOut)).toBeOnTheScreen();
});

test('a folder where only others changed something says so', async () => {
  await openChanges({ leftOut: 1 });
  expect(await screen.findByText('Nothing else is different')).toBeOnTheScreen();
  expect(screen.getByText('1 file from commits made elsewhere is left out.')).toBeOnTheScreen();
});

test('only a moved file says its path again, and where it was', async () => {
  await openChanges({
    ...changes,
    files: [file('src/cart.ts'), file('src/till.ts', { kind: 'move' })],
  });
  fireEvent.press(await fileRow(/^src\/cart\.ts/));
  await screen.findByText('+ fresh();');
  expect(screen.queryByText('src/cart.ts')).toBeNull();
  hub.answer('get', filePath, {
    kind: 'move',
    from: 'src/shop.ts',
    path: 'src/till.ts',
    added: 0,
    removed: 0,
  });
  fireEvent.press(button(/^src\/till\.ts, Moved/));
  expect(await screen.findByText('src/shop.ts → src/till.ts')).toBeOnTheScreen();
  expect(screen.getByText('Its lines are the same.')).toBeOnTheScreen();
});

test('comments on several lines go to the agent in one message', async () => {
  await openChanges();
  fireEvent.press(await fileRow(/^src\/cart\.ts/));
  await comment(/^Comment on line 5: \+ fresh/, 'Use the other one.');
  await comment(/^Comment on line 5: − old/, 'Why is this gone?');
  expect(screen.getByText('2 comments are sent with this message')).toBeOnTheScreen();
  expect(button(/^src\/cart\.ts.*2 comments$/)).toBeOnTheScreen();
  expect(Object.values(savedComments())[0]).toHaveLength(2);
  fireEvent.changeText(screen.getByLabelText('Message to the agent'), 'Two things.');
  fireEvent.press(button('Send the message'));
  await waitFor(() => expect(sent()).toHaveLength(1));
  expect(sent()[0]?.text).toBe(
    [
      'Two things.',
      'Comments on the changes:',
      'src/cart.ts, line 5:\n> fresh();\nUse the other one.',
      'src/cart.ts, line 5, removed:\n> old();\nWhy is this gone?',
    ].join('\n\n'),
  );
  await waitFor(() => expect(savedComments()).toEqual({}));
  expect(screen.getByLabelText('Message to the agent')).toHaveDisplayValue('');
});

test('comments wait on the page of the session and can go without a text', async () => {
  const session = await openChanges();
  fireEvent.press(await fileRow(/^src\/cart\.ts/));
  await comment(/^Comment on line 4/, 'Good.');
  fireEvent.press(button('Open the session'));
  fireEvent.press(
    await screen.findByRole('button', { name: '1 comment is sent with this message' }),
  );
  expect(screen.getByText('cart.ts, line 4')).toBeOnTheScreen();
  hub.fail('post', messagesPath, 503);
  fireEvent.press(button('Send the message'));
  expect(await screen.findByText('Message: not confirmed')).toBeOnTheScreen();
  expect(Object.keys(savedComments())).toEqual([`${hub.url}/${session.id}`]);
  fireEvent.press(button('Remove the comment on cart.ts, line 4'));
  await waitFor(() => expect(button('Send the message')).toBeDisabled());
  fireEvent.press(await screen.findByRole('button', { name: 'Undo' }));
  await waitFor(() => expect(button('Send the message')).toBeEnabled());
  expect(savedComments()[`${hub.url}/${session.id}`]).toMatchObject([{ line: 4, note: 'Good.' }]);
});

test('the arrows move a comment to the next line, and a comment can be changed', async () => {
  await openChanges();
  fireEvent.press(await fileRow(/^src\/cart\.ts/));
  fireEvent.press(await screen.findByRole('button', { name: /^Comment on line 4/ }));
  expect(button('Choose the line above')).toBeDisabled();
  fireEvent.press(button('Choose the line below'));
  fireEvent.press(button('Choose the line below'));
  expect(screen.getByText('cart.ts, line 5')).toBeOnTheScreen();
  expect(holdsTypedText()).toBe(false);
  fireEvent.changeText(screen.getByLabelText('Comment on this line'), 'Here');
  expect(holdsTypedText()).toBe(true);
  fireEvent.press(button('Add the comment'));
  fireEvent.press(
    await screen.findByRole('button', { name: /^Comment on line 5.*has a comment$/ }),
  );
  expect(screen.getByLabelText('Comment on this line')).toHaveDisplayValue('Here');
  fireEvent.press(button('Choose the line below'));
  fireEvent.press(button('Save'));
  await waitFor(() =>
    expect(Object.values(savedComments())[0]).toEqual([
      { path: 'src/cart.ts', side: 'new', line: 6, content: 'more();', note: 'Here' },
    ]),
  );
});

test('looks again while the agent works, and loads a file again when it changed', async () => {
  const session = await openChanges(changes, { state: 'working' });
  fireEvent.press(await fileRow(/^src\/cart\.ts/));
  await screen.findByText('+ fresh();');
  hub.answer('get', changesPath, { ...changes, files: [file('src/cart.ts', { version: '2' })] });
  await agents.wait(15_000);
  await waitFor(() => expect(requested()).toHaveLength(2));
  agents.change(session, { state: 'idle' });
  hub.publish({ type: 'agent.session.updated', data: { sessionId: session.id } });
});

test.each([
  ['no_repository', 'The folder has no Git repository'],
  ['not_begun', 'The beginning is not known'],
] as const)('says why nothing can be compared: %s', async (obstacle, title) => {
  await openChanges({ obstacle });
  expect(await screen.findByText(title)).toBeOnTheScreen();
  expect(screen.getByLabelText('Message to the agent')).toBeOnTheScreen();
});

test.each([
  ['an old computer', 409, 'urn:tsynapse:agents:older-node', 'desk needs an update'],
  ['an old hub', 404, 'about:blank', 'The hub needs an update'],
])('%s is told to be updated', async (_, status, type, title) => {
  hub.fail('get', changesPath, status, { type });
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/changes/${session.id}`);
  expect(await screen.findByText(title)).toBeOnTheScreen();
});

test('a computer that is away has the changes', async () => {
  agents.known.nodes = [computer('desk', { connected: false })];
  hub.fail('get', changesPath, 503, { detail: 'the node is not connected' });
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/changes/${session.id}`);
  expect(await screen.findByText('desk is not connected')).toBeOnTheScreen();
  await hub.connect();
  agents.known.nodes = [computer('desk')];
  hub.answer('get', changesPath, changes);
  hub.publish({ type: 'node.updated', data: { nodeId: 'desk' } });
  expect(await screen.findByText('5 files in shop on desk')).toBeOnTheScreen();
});

test('the session counts its changed files and leads to them', async () => {
  hub.answer('get', changesPath, changes);
  const session = agents.session({ state: 'idle' });
  await agents.open(`/agents/${session.id}`);
  fireEvent.press(await screen.findByRole('button', { name: /^Show the details/ }));
  expect(await screen.findByText('5 files, +1,240 −7')).toBeOnTheScreen();
  fireEvent.press(button('Show what changed'));
  expect(await screen.findByText('5 files in shop on desk')).toBeOnTheScreen();
});

test.each(['light', 'dark'] as const)('can be read in the %s theme', async (theme) => {
  act(() => useThemeStore.setState({ theme }));
  await openChanges();
  fireEvent.press(await fileRow(/^src\/cart\.ts/));
  await comment(/^Comment on line 4/, 'Good.');
  fireEvent.press(await screen.findByRole('button', { name: /^Comment on line 6/ }));
  const list = await screen.findByTestId('changed-files');
  expect(within(list).getByText('1 comment')).toBeOnTheScreen();
  measureAround(within(list).getByText('+ more();'), list);
  const texts = paintedText(tamaguiConfig.themes[theme].background.val, 'changed-files');
  expect(texts.map(({ text }) => text)).toEqual(expect.arrayContaining(['− old();', '+ more();']));
  expect(texts.filter(({ contrast }) => contrast < 4.5)).toEqual([]);
});

describe('a review by another agent', () => {
  const review: AgentOpinion = {
    sessionId: idOf(900),
    provider: 'codex',
    state: 'done',
    text: 'They cannot stay.',
    createdAt: '2026-01-02T03:10:00Z',
    changes: true,
  };

  test('is asked for from here', async () => {
    hub.answer('get', '/agent-sessions/{sessionId}/opinion-choices', {
      items: [{ provider: 'codex' }],
      textTokens: 3_200,
    });
    const session = await openChanges();
    hub.respond('post', '/agent-sessions/{sessionId}/opinions', () => {
      const made: AgentOpinion = { ...review, state: 'working' };
      hub.answer('get', '/agent-sessions/{sessionId}/opinions', { items: [made] });
      agents.change(session, { opinions: 1 });
      return Response.json(made, { status: 201 });
    });
    await fileRow(/cart\.ts/);
    fireEvent.press(button('Let an agent review them'));
    expect(
      await screen.findByText('The task and the changes go to OpenAI. It only reads.'),
    ).toBeOnTheScreen();
    fireEvent.press(button('Ask'));
    expect(await screen.findByText('Codex reviews the changes')).toBeOnTheScreen();
    expect(button('Let an agent review them')).toBeDisabled();
    const asked = hub.requests.find(
      ({ method, path }) => method === 'POST' && path.endsWith('/opinions'),
    );
    expect(asked?.body).toEqual({ provider: 'codex', changes: true });
  });

  test('is handed on with one press, and once', async () => {
    hub.answer('get', '/agent-sessions/{sessionId}/opinions', { items: [review] });
    await openChanges(changes, { state: 'idle', opinions: 1 });
    fireEvent.press(await screen.findByRole('button', { name: /^Review of Codex/ }));
    fireEvent.press(await screen.findByRole('button', { name: 'Let the agent repair it' }));
    expect(await screen.findByRole('button', { name: 'Handed on' })).toBeDisabled();
    const sent = hub.requests.filter(
      ({ method, path }) => method === 'POST' && path.endsWith('/messages'),
    );
    expect(sent.map(({ body }) => body)).toEqual([
      {
        text: 'Another agent reviewed your changes. Repair what is right, and say which points are not.\n\n> They cannot stay.',
      },
    ]);
  });
});
