import type { FileSearch, FoundFile } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { setStringAsync } from 'expo-clipboard';

import { computer, installFakeAgents } from '@/features/agents/testing/fake-agents';
import { useHubStore } from '@/hub/hub-store';
import { fileAnswers } from '@/testing/every-answer/files';
import { problem } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';

jest.mock('expo-clipboard', () => ({ setStringAsync: jest.fn(() => Promise.resolve(true)) }));

const agents = installFakeAgents();
const { hub, known } = agents;

const file = (path: string, fields: Partial<FoundFile> = {}): FoundFile => {
  const parts = path.split('/');
  return {
    path,
    name: parts.at(-1) ?? '',
    folder: parts.slice(0, -1).join('/'),
    isFolder: false,
    sizeBytes: 1_200,
    changedAt: '2026-01-02T03:04:05Z',
    ...fields,
  };
};
const found = (items: readonly FoundFile[], fields: Partial<FileSearch> = {}): FileSearch => ({
  items,
  source: 'spotlight',
  complete: true,
  ...fields,
});
const many = (count: number) =>
  Array.from({ length: count }, (_, index) => file(`/home/me/plan ${index}.txt`));

const asked = () =>
  hub.requests.filter(({ path }) => path === '/file-search').map(({ query }) => query);
const field = () => screen.getByLabelText('Search files on all computers');
const on = (name: string) => within(screen.getByLabelText(name));
const answerOf = async (name: string) => within(await screen.findByLabelText(name));
const press = (name: string | RegExp) => fireEvent.press(screen.getByRole('button', { name }));

function answer(byComputer: Readonly<Record<string, () => FileSearch | Promise<FileSearch>>>) {
  hub.answer('get', '/file-search', ({ query }) => {
    const respond = byComputer[query['nodeId'] ?? ''];
    if (!respond) throw new Error('A computer was asked that should not be');
    return respond();
  });
}

beforeEach(() => {
  jest.mocked(setStringAsync).mockClear();
  known.nodes = [
    computer('desk', { capabilities: ['terminal', 'agent'] }),
    computer('attic', { capabilities: ['terminal'] }),
    computer('cellar', { capabilities: ['terminal'], connected: false }),
    computer('office', { capabilities: ['agent'] }),
  ];
  hub.answer('get', '/devices', { items: [] });
  hub.answer('get', '/terminals', { items: [] });
});

test('each computer that is on is asked once, and a slow one holds nobody up', async () => {
  const slow = createGate();
  answer({
    desk: () => found([file('/home/me/plan.txt')]),
    attic: async () => {
      await slow.pass();
      return found([], { source: 'locate' });
    },
  });
  await agents.open('/find');
  expect(await screen.findByText('Type a part of the name')).toBeOnTheScreen();
  for (const text of ['p', 'pl', 'plan']) fireEvent.changeText(field(), text);
  expect(await screen.findByRole('button', { name: /^plan\.txt, 1\.2 KB/ })).toBeOnTheScreen();
  expect(on('desk').getByText('1 found')).toBeOnTheScreen();
  expect(screen.getByText('Searching attic…')).toBeOnTheScreen();
  act(() => slow.open());
  expect((await answerOf('attic')).getByText('Nothing found')).toBeOnTheScreen();
  expect(on('attic').getByText(/renewed once a day/)).toBeOnTheScreen();
  expect(asked()).toEqual([
    { nodeId: 'desk', query: 'plan' },
    { nodeId: 'attic', query: 'plan' },
  ]);
  expect(screen.getByText(/^Not connected\./)).toBeOnTheScreen();
  expect(screen.getByText(/^Does not offer terminals\./)).toBeOnTheScreen();
});

test('without a computer there is no field, only the way to add one', async () => {
  known.nodes = [];
  await agents.open('/find');
  expect(await screen.findByText('No computers yet')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Add a computer' })).toBeOnTheScreen();
  expect(screen.queryByLabelText('Search files on all computers')).toBeNull();
});

test('a computer that cannot answer says why and can be asked again', async () => {
  hub.respond('get', '/file-search', ({ query }) =>
    query['nodeId'] === 'desk'
      ? problem(504, { detail: 'the node did not answer in time' })
      : Response.json({ items: [], complete: false, outdated: true }),
  );
  await agents.open('/find?q=plan');
  expect(await screen.findByText('The node did not answer in time.')).toBeOnTheScreen();
  expect(
    await screen.findByText('Update tsynapse on this computer to see this.'),
  ).toBeOnTheScreen();
  expect(on('attic').getByText('Not searched')).toBeOnTheScreen();
  answer({ desk: () => found(many(60)) });
  press('Ask desk again');
  expect(await on('desk').findByText('60 found')).toBeOnTheScreen();
  expect(screen.queryByText('plan 6.txt')).toBeNull();
  press('Show 50 more (55 left), desk');
  expect(screen.getByText('plan 6.txt')).toBeOnTheScreen();
  expect(screen.queryByText('plan 59.txt')).toBeNull();
  press('Show 5 more, desk');
  expect(screen.getByText('plan 59.txt')).toBeOnTheScreen();
});

test('a result opens a terminal in its folder, and its path can be copied', async () => {
  known.nodes = known.nodes.slice(0, 1);
  answer({ desk: () => found([file('/home/me/projects/plan\n.txt')]) });
  hub.answer('post', '/terminals', {
    id: 'one',
    nodeId: 'desk',
    createdAt: '2026-01-02T03:04:05Z',
  });
  await agents.open('/find?q=plan');
  fireEvent.press(await screen.findByRole('button', { name: /^plan/ }));
  const sheet = within(await screen.findByTestId('found-file-sheet'));
  fireEvent.press(sheet.getByRole('button', { name: 'Copy the path' }));
  await waitFor(() =>
    expect(jest.mocked(setStringAsync).mock.calls).toEqual([['/home/me/projects/plan\n.txt']]),
  );
  fireEvent.press(await screen.findByRole('button', { name: /^plan/ }));
  press('Open a terminal here');
  await waitFor(() =>
    expect(hub.requests.find(({ method }) => method === 'POST')?.body).toMatchObject({
      nodeId: 'desk',
      directory: '/home/me/projects',
    }),
  );
});

test('an agent starts in a folder that was found, but only where agents may work', async () => {
  known.nodes = known.nodes.slice(0, 1);
  answer({
    desk: () =>
      found([
        file('/home/me/projects/plan', { isFolder: true, sizeBytes: undefined }),
        file('/home/me/projects-old/plan b.txt'),
      ]),
  });
  await agents.open('/find?q=plan');
  fireEvent.press(await screen.findByRole('button', { name: /^plan b/ }));
  const button = () => screen.findByRole('button', { name: 'Start an agent here' });
  expect(await button()).toBeDisabled();
  expect(screen.getByText('Agents may not work in this folder.')).toBeOnTheScreen();
  press('Close');
  await waitFor(() => expect(screen.queryByTestId('found-file-sheet')).not.toBeOnTheScreen());
  press(/^plan, /);
  fireEvent.press(await button());
  expect(await screen.findByRole('checkbox', { name: '/home/me/projects/plan' })).toBeChecked();
  expect(screen.getByRole('checkbox', { name: '/home/me/projects' })).not.toBeChecked();
});

test('Files leads to the search with the same words', async () => {
  hub.answer('get', '/file-entries', ({ query }) =>
    query['search'] ? { items: [] } : fileAnswers['/file-entries'],
  );
  answer({ desk: () => found([]), attic: () => found([]) });
  act(() => useHubStore.getState().saveHubUrl(hub.url));
  const app = await agents.open('/storage');
  fireEvent.changeText(await screen.findByLabelText('Search files'), 'plan');
  await screen.findByText('No file found');
  press('Search on all computers');
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/find?q=plan'));
  await waitFor(() => expect(asked()).toHaveLength(2));
});
