import type { AgentNote } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const ofShop = '/settings/instructions?computer=laptop&folder=/work/shop';
const place = { nodeId: 'laptop', directory: '/work/shop' };

const noteOf = (index: number): AgentNote => ({
  name: `note-${index}.md`,
  title: `Note ${index}`,
  about: `About ${index}`,
});

let items: AgentNote[];
const deleted = () => hub.requests.filter(({ method }) => method === 'DELETE');
const open = async (title: string) =>
  fireEvent.press(await screen.findByRole('button', { name: new RegExp(`^${title},`) }));
const confirmDelete = async () => {
  fireEvent.press(await screen.findByRole('button', { name: 'Delete' }));
  expect(await screen.findByText('Delete this note?')).toBeOnTheScreen();
  const buttons = screen.getAllByRole('button', { name: 'Delete' });
  fireEvent.press(buttons[buttons.length - 1] as (typeof buttons)[number]);
};

beforeEach(() => {
  items = [1, 2, 3, 4, 5, 6].map(noteOf);
  hub.answer('get', '/agent-instructions', {
    items: [{ name: 'CLAUDE.md', personal: false, path: '/work/shop/CLAUDE.md', text: '' }],
  });
  hub.answer('get', '/agent-notes', () => ({ items, complete: true }));
  hub.answer('get', '/agent-notes/{name}', { text: 'Always **pnpm**.', version: 'one' });
  hub.answer('delete', '/agent-notes/{name}', () => {
    items = items.filter(({ name }) => name !== 'note-1.md');
    return undefined;
  });
});

test('a note is read and deleted as it was read', async () => {
  await agents.open(ofShop);
  await open('Note 1');
  expect(await screen.findByText(/^Always/)).toBeOnTheScreen();
  await confirmDelete();
  await waitFor(() => expect(screen.queryByText('Note 1')).not.toBeOnTheScreen());
  expect(deleted().map(({ query }) => query)).toEqual([{ ...place, version: 'one' }]);
  expect(screen.getByText('Note 2')).toBeOnTheScreen();
});

test('a note that Claude Code changed meanwhile stays and says so', async () => {
  hub.fail('delete', '/agent-notes/{name}', 412, { detail: 'Claude Code changed this note' });
  await agents.open(ofShop);
  await open('Note 1');
  hub.answer('get', '/agent-notes/{name}', { text: 'Newer.', version: 'two' });
  await confirmDelete();
  expect(await screen.findByText('Claude Code changed this note')).toBeOnTheScreen();
  expect(await screen.findByText('Newer.')).toBeOnTheScreen();
});

test('five notes are shown at first, and the others after a press', async () => {
  await agents.open(ofShop);
  expect(await screen.findByText('Note 5')).toBeOnTheScreen();
  expect(screen.queryByText('Note 6')).not.toBeOnTheScreen();
  fireEvent.press(screen.getByRole('button', { name: 'Show 1 more' }));
  expect(await screen.findByText('Note 6')).toBeOnTheScreen();
});

test('a project without notes says so', async () => {
  items = [];
  await agents.open(ofShop);
  expect(await screen.findByText(/^Claude Code has noted nothing/)).toBeOnTheScreen();
});

test('a failure of the notes leaves the instructions', async () => {
  hub.fail('get', '/agent-notes', 500, { detail: 'The disk is away' });
  await agents.open(ofShop);
  expect(await screen.findByText('Could not read the notes')).toBeOnTheScreen();
  expect(screen.getByText('CLAUDE.md')).toBeOnTheScreen();
});
