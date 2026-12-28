import type {
  Folder,
  FolderCheck,
  FolderPlace,
  FolderState,
  FolderStateList,
  Node,
} from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';
import { act, fireEvent, screen, waitFor } from '@testing-library/react-native';
import { TextInput } from 'react-native';

import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { FoldersTab } from './folders-tab';

jest.mock('expo-router', () => ({
  ...jest.requireActual<object>('expo-router'),
  useIsFocused: () => true,
}));
jest.mock('@tsynapse/ui', () => ({
  ...jest.requireActual<object>('@tsynapse/ui'),
  confirm: jest.fn(),
}));

const hub = installFakeHub();
const together = 'Join the files';
let folders: Folder[] = [];
let filesOn: Record<string, Partial<FolderCheck>> = {};
let states: Record<string, Partial<FolderState>> = {};

function computer(id: string, fields: Partial<Node> = {}): Node {
  return {
    id,
    name: `${id}.example.ts.net`,
    displayName: id,
    os: 'linux',
    arch: 'amd64',
    version: '9.9.9',
    capabilities: ['folders'],
    withheldCapabilities: [],
    trust: { mayAllow: true, given: [] },
    connected: true,
    connectedAt: '2026-01-02T03:04:05Z',
    ...fields,
  };
}

const personal: Folder = {
  id: '01940000-0000-7000-8000-000000000001',
  name: 'Personal',
  createdAt: '2026-01-02T03:04:05Z',
  computers: [
    { nodeId: 'studio', path: '~/Synced/Personal', kept: true },
    { nodeId: 'tower', path: '~/Papers', kept: false, problem: 'the folder is gone' },
  ],
};

type Asked = { readonly name: string; readonly computers: readonly FolderPlace[] };

beforeEach(() => {
  jest.mocked(confirm).mockReset();
  folders = [];
  filesOn = {};
  states = {};
  hub.answer('get', '/folder-states', (): FolderStateList => ({
    items: Object.entries(states).map(([nodeId, state]) => ({
      folderId: personal.id,
      nodeId,
      state: 'in_sync',
      ...state,
    })),
  }));
  hub.answer('get', '/nodes', { items: ['studio', 'tower', 'attic'].map((id) => computer(id)) });
  hub.answer('get', '/folders', () => ({ items: folders }));
  hub.answer('post', '/folder-checks', ({ body }: FakeRequest) => {
    const { name, computers } = body as Asked;
    const usual = `~/Synced/${name}`;
    return {
      items: computers.map(({ nodeId, path = usual }) => ({
        nodeId,
        path,
        files: 0,
        bytes: 0,
        ...filesOn[nodeId],
      })),
    };
  });
  hub.answer('post', '/folders', () => personal);
  hub.answer('patch', '/folders/{folderId}', () => personal);
});

afterEach(() => jest.useRealTimers());

const button = (name: string) => screen.getByRole('button', { name });
const box = (name: string) => screen.getByRole('checkbox', { name: new RegExp(`^${name}`) });
const bodies = (method: string, path: string) =>
  hub.requests
    .filter((request) => request.method === method && request.path.startsWith(path))
    .map(({ body }) => body);

function field(label: string) {
  const found = screen
    .UNSAFE_getAllByType(TextInput)
    .find(({ props }) => props['aria-label'] === label);
  if (!found) throw new Error(`There is no field ${label}`);
  return found;
}

async function openNew() {
  renderWithHub(hub, <FoldersTab />);
  fireEvent.press(await screen.findByRole('button', { name: 'New folder' }));
  await screen.findByText('Sync a folder');
}

async function openChange() {
  folders = [personal];
  renderWithHub(hub, <FoldersTab />);
  fireEvent.press(await screen.findByRole('button', { name: 'Change Personal' }));
  await screen.findByRole('checkbox', { name: /^studio/ });
}

test.each([[[]], [['studio']]])('with the computers %j it offers to add one', async (names) => {
  hub.answer('get', '/nodes', { items: names.map((id) => computer(id)) });
  renderWithHub(hub, <FoldersTab />);
  expect(await screen.findByText('It needs two computers with tsynapse.')).toBeOnTheScreen();
  expect(button('Add a computer')).toBeOnTheScreen();
  expect(screen.queryByText('This is not a backup')).toBeNull();
  expect(screen.queryByRole('button', { name: 'New folder' })).toBeNull();
});

test('the page says that it is no backup and what is wrong on a computer', async () => {
  folders = [personal];
  renderWithHub(hub, <FoldersTab />);
  expect(await screen.findByText('This is not a backup')).toBeOnTheScreen();
  expect(screen.getByText('A deletion on one computer deletes the file on all.')).toBeOnTheScreen();
  expect(screen.getByText('Turned on')).toBeOnTheScreen();
  expect(screen.queryByText(/in sync/i)).toBeNull();
  expect(screen.getByText('The folder no longer exists.')).toBeOnTheScreen();
});

const held: Folder = {
  ...personal,
  computers: ['studio', 'tower', 'attic'].map((nodeId) => ({ nodeId, path: '~/P', kept: true })),
};

test.each<[Partial<FolderState>, string | RegExp]>([
  [{ others: ['tower', 'attic'] }, 'In sync'],
  [{ others: ['tower'] }, 'In sync with tower'],
  [{ state: 'ahead' }, 'Everything is here. Another computer is not done yet.'],
  [{ state: 'behind', files: 12, bytes: 3_400_000 }, '12 changes left, 3.4 MB'],
  [{ state: 'behind', files: 1 }, '1 change left'],
  [{ state: 'working' }, 'Comparing the files…'],
  [{ state: 'stuck', files: 2 }, /^2 files cannot be written here\./],
  [{ state: 'stuck' }, /^Syncthing stopped here\./],
  [{ state: 'stuck', files: 1, unread: 1 }, /^1 file cannot be read here, so the others do not/],
  [
    { state: 'stuck', files: 4, unread: 2, leftovers: 1 },
    /^1 file cannot be written here\. .* 2 files cannot be read here, .* 1 folder was deleted/,
  ],
  [
    { state: 'stuck', files: 1, leftovers: 1 },
    /^1 folder was deleted elsewhere, but files that stay on this computer are still in it\./,
  ],
  [
    { state: 'stuck', files: 3, leftovers: 2 },
    /^1 file cannot be written here\. .* 2 folders were deleted elsewhere, .* delete them here, too\.$/,
  ],
  [{ state: 'apart', others: ['tower'] }, 'Looking for tower…'],
  [
    { state: 'apart', others: ['tower', 'attic'], reason: 'silent' },
    'Cannot reach tower and attic. Nothing answers there. Often a firewall blocks Syncthing. It was never reached.',
  ],
  [
    { state: 'apart', others: ['tower'], reason: 'refused', since: '2026-01-02T03:04:05Z' },
    /^Cannot reach tower\. The computer answers.* Not reached since .*\d\d:\d\d\.$/,
  ],
  [{ state: 'unwatched' }, /^Changes are noticed here only once a day\./],
  [{ state: 'alone' }, 'No other computer of this folder is on.'],
  [{ state: 'paused' }, 'Paused'],
  [{ state: 'untold' }, 'Turned on'],
])('%j is shown as %s', async (state, words) => {
  folders = [held];
  states = { studio: state };
  renderWithHub(hub, <FoldersTab />);
  expect((await screen.findAllByText(words)).length).toBeGreaterThan(0);
  expect(screen.queryAllByText(/in sync/i)).toHaveLength(state.state === undefined ? 1 : 0);
});

test('the same reason is told once in a folder, and another one is told, too', async () => {
  folders = [held];
  const cut = { state: 'apart', others: ['attic'], reason: 'silent' } as const;
  states = { studio: cut, tower: cut, attic: { ...cut, others: ['tower'], reason: 'refused' } };
  renderWithHub(hub, <FoldersTab />);
  expect(
    await screen.findByText(/^Cannot reach attic\. Nothing answers there\./),
  ).toBeOnTheScreen();
  expect(screen.getByText('Cannot reach attic.')).toBeOnTheScreen();
  expect(screen.getByText(/^Cannot reach tower\. The computer answers/)).toBeOnTheScreen();
});

test.each([
  ['an error', () => Response.json({ status: 500 }, { status: 500 })],
  ['no answer', () => new Promise<Response>(() => undefined)],
])('after %s about the state nothing is in sync', async (_, respond) => {
  jest.useFakeTimers();
  folders = [held];
  states = { studio: { others: ['tower', 'attic'] } };
  renderWithHub(hub, <FoldersTab />);
  expect(await screen.findByText('In sync')).toBeOnTheScreen();
  hub.respond('get', '/folder-states', respond);
  await act(() => jest.advanceTimersByTimeAsync(35_000));
  expect(screen.queryByText('In sync')).toBeNull();
  expect(screen.getAllByText('Turned on')).toHaveLength(3);
});

test('a hub that does not know the state is asked once', async () => {
  jest.useFakeTimers();
  folders = [held];
  hub.respond('get', '/folder-states', () => Response.json({ status: 404 }, { status: 404 }));
  renderWithHub(hub, <FoldersTab />);
  expect(await screen.findAllByText('Turned on')).toHaveLength(3);
  await act(() => jest.advanceTimersByTimeAsync(20_000));
  expect(hub.countOf('get', '/folder-states')).toBe(1);
});

test('a new folder lies on every computer that may hold one', async () => {
  await openNew();
  expect(await screen.findAllByText('~/Synced/Personal\nNo files there yet')).toHaveLength(3);
  fireEvent.press(box('attic'));
  fireEvent.press(button('Choose other places'));
  fireEvent.changeText(field('Place on tower'), ' ~/Papers ');
  fireEvent.press(button('Sync folder'));
  expect(await screen.findByText('Personal is turned on')).toBeOnTheScreen();
  expect(bodies('POST', '/folders')).toEqual([
    {
      name: 'Personal',
      computers: [{ nodeId: 'studio' }, { nodeId: 'tower', path: '~/Papers' }],
      join: false,
    },
  ]);
});

test('files of two computers come together only after a yes to exactly these computers', async () => {
  filesOn = { studio: { files: 3 }, tower: { files: 4 }, attic: { files: 5 } };
  await openNew();
  fireEvent.press(box('attic'));
  const join = await screen.findByRole('switch', { name: together });
  await screen.findByText(/^studio and tower have files there already/);
  expect(button('Sync folder')).toBeDisabled();
  fireEvent.press(join);
  expect(button('Sync folder')).toBeEnabled();
  fireEvent.press(box('attic'));
  await screen.findByText(/^studio, tower and attic have files there already/);
  expect(screen.getByRole('switch', { name: together })).not.toBeChecked();
  expect(button('Sync folder')).toBeDisabled();
  fireEvent.press(screen.getByRole('switch', { name: together }));
  fireEvent.press(button('Sync folder'));
  expect(await screen.findByText('Personal is turned on')).toBeOnTheScreen();
  expect(bodies('POST', '/folders')).toEqual([expect.objectContaining({ join: true })]);
});

test('a place that a computer refuses is not chosen', async () => {
  filesOn = { tower: { refusal: 'there is a Git repository in this folder' } };
  await openNew();
  expect(await screen.findByText('There is a Git repository in this folder.')).toBeOnTheScreen();
  expect(button('Sync folder')).toBeDisabled();
  fireEvent.press(box('tower'));
  await waitFor(() => expect(button('Sync folder')).toBeEnabled());
});

test('a change keeps the places of the computers that stay', async () => {
  filesOn = { attic: { files: 1 } };
  await openChange();
  fireEvent.press(box('studio'));
  fireEvent.press(box('attic'));
  fireEvent.press(await screen.findByRole('switch', { name: together }));
  fireEvent.press(button('Save'));
  expect(await screen.findByText('Personal was changed')).toBeOnTheScreen();
  expect(bodies('PATCH', '/folders/')).toEqual([
    {
      name: 'Personal',
      computers: [{ nodeId: 'tower', path: '~/Papers' }, { nodeId: 'attic' }],
      join: true,
    },
  ]);
});

test('a computer with a problem begins anew after a yes, with one press', async () => {
  folders = [personal];
  const sure = jest.mocked(confirm).mockResolvedValueOnce(true);
  renderWithHub(hub, <FoldersTab />);
  fireEvent.press(await screen.findByRole('button', { name: 'Add tower to Personal again' }));
  await waitFor(() =>
    expect(bodies('PATCH', '/folders/')).toEqual([
      {
        computers: [
          { nodeId: 'studio', path: '~/Synced/Personal' },
          { nodeId: 'tower', path: '~/Papers', again: true },
        ],
        join: true,
      },
    ]),
  );
  expect(sure.mock.calls[0]?.[0].message).toMatch(
    /Files that are already at ~\/Papers there are sent to the others/,
  );
  expect(screen.queryByRole('button', { name: /^Add studio/ })).not.toBeOnTheScreen();
});

test('a folder is only given up after a question that says where the files stay', async () => {
  folders = [personal];
  hub.answer('delete', '/folders/{folderId}', () => {
    folders = [];
    return undefined;
  });
  const sure = jest.mocked(confirm).mockResolvedValueOnce(false).mockResolvedValueOnce(true);
  renderWithHub(hub, <FoldersTab />);
  const stop = await screen.findByRole('button', { name: 'Stop syncing Personal' });
  fireEvent.press(stop);
  await waitFor(() => expect(sure).toHaveBeenCalledTimes(1));
  expect(sure.mock.calls[0]?.[0].message).toMatch(/The files stay on every computer/);
  expect(hub.countOf('delete', '/folders/{folderId}')).toBe(0);
  fireEvent.press(stop);
  expect(await screen.findByText('The same files on several computers')).toBeOnTheScreen();
  expect(hub.countOf('delete', '/folders/{folderId}')).toBe(1);
});

test('a computer that offers it can be allowed on the page', async () => {
  const withheldCapabilities = [{ capability: 'folders', reason: 'not yet' }] as const;
  hub.answer('get', '/nodes', {
    items: [
      computer('studio'),
      computer('office', { capabilities: [], withheldCapabilities }),
      computer('attic', { capabilities: [] }),
      computer('cellar', { capabilities: [] }),
    ],
  });
  renderWithHub(hub, <FoldersTab />);
  expect(await screen.findByText(/It needs two computers that you allow/)).toBeOnTheScreen();
  expect(button('Allow office to sync folders')).toBeOnTheScreen();
  expect(screen.getAllByText('Not turned on there')).toHaveLength(2);
  expect(screen.getByText(/^Turn on "Sync folders" in the app there/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: 'New folder' })).not.toBeOnTheScreen();
});

test('an older hub is named as the reason', async () => {
  hub.fail('get', '/folders', 404);
  renderWithHub(hub, <FoldersTab />);
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
});
