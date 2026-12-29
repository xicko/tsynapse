import type { AgentInstructionFile } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const { hub } = agents;
const ofShop = '/settings/instructions?computer=laptop&folder=/work/shop';

function file(name: AgentInstructionFile['name'], fields: Partial<AgentInstructionFile> = {}) {
  return {
    name,
    personal: false,
    path: `/work/shop/${name}`,
    text: 'Use tabs.',
    version: 'one',
    ...fields,
  } satisfies AgentInstructionFile;
}

const missing = (name: AgentInstructionFile['name']): AgentInstructionFile => ({
  name,
  personal: false,
  path: `/work/shop/${name}`,
  text: '',
});

let items: AgentInstructionFile[];
const sent = () => hub.requests.filter(({ method }) => method === 'PUT');
const edit = async (name: string) =>
  fireEvent.press(await screen.findByRole('button', { name: `Edit ${name}` }));
const field = () => screen.findByLabelText('Text');
const save = () => fireEvent.press(screen.getByRole('button', { name: 'Save' }));

beforeEach(() => {
  items = [
    file('CLAUDE.md'),
    missing('AGENTS.md'),
    file('CLAUDE.md', { personal: true, path: '/home/me/.claude/CLAUDE.md', text: 'Be brief.' }),
  ];
  hub.answer('get', '/agent-notes', { items: [], complete: true });
  hub.answer('get', '/agent-instructions', () => ({ items }));
  hub.answer('put', '/agent-instructions', ({ body }) => {
    const { name, text } = body as { name: string; text: string };
    items = items.map((one) =>
      one.name === name && !one.personal ? { ...one, text, version: 'two' } : one,
    );
    return undefined;
  });
});

test('the settings lead to the personal files', async () => {
  items = items.filter(({ personal }) => personal);
  await agents.open('/settings/agents');
  fireEvent.press(await screen.findByRole('button', { name: 'Instructions' }));
  expect(await screen.findByText('Be brief.')).toBeOnTheScreen();
  expect(screen.getByText(/^In every folder on /)).toBeOnTheScreen();
  expect(screen.queryByText(/^In the folder /)).toBeNull();
});

test('a file of a folder is changed as it was read', async () => {
  items = items.filter(({ personal }) => !personal);
  await agents.open(ofShop);
  expect(await screen.findByText('In the folder shop')).toBeOnTheScreen();
  await edit('CLAUDE.md');
  expect((await field()).props['value']).toBe('Use tabs.');
  expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
  fireEvent.changeText(await field(), 'Use spaces.');
  save();
  expect(await screen.findByText('Use spaces.')).toBeOnTheScreen();
  expect(sent().map(({ body }) => body)).toEqual([
    {
      nodeId: 'laptop',
      directory: '/work/shop',
      name: 'CLAUDE.md',
      version: 'one',
      text: 'Use spaces.',
    },
  ]);
});

test('a file that does not exist yet is written without a version', async () => {
  await agents.open(ofShop);
  fireEvent.press(await screen.findByRole('button', { name: 'Write it' }));
  fireEvent.changeText(await field(), 'New rules.');
  save();
  expect(await screen.findByText('New rules.')).toBeOnTheScreen();
  expect(sent()[0]?.body).toEqual({
    nodeId: 'laptop',
    directory: '/work/shop',
    name: 'AGENTS.md',
    text: 'New rules.',
  });
});

test('what an agent wrote meanwhile is shown and stays, and so does the own text', async () => {
  items = [file('CLAUDE.md')];
  await agents.open(ofShop);
  await edit('CLAUDE.md');
  fireEvent.changeText(await field(), 'Mine.');
  items = [file('CLAUDE.md', { text: 'Written by an agent.', version: 'agent' })];
  hub.fail('put', '/agent-instructions', 412);
  save();
  expect(await screen.findByText(/^The file changed on the computer/)).toBeOnTheScreen();
  expect((await field()).props['value']).toBe('Written by an agent.');
  expect(screen.getByText('What you wrote')).toBeOnTheScreen();
  expect(screen.getByText('Mine.')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Save' })).toBeDisabled();
  hub.answer('put', '/agent-instructions', undefined);
  fireEvent.changeText(await field(), 'Written by an agent. Mine.');
  save();
  await waitFor(() => expect(sent()).toHaveLength(2));
  expect(sent()[1]?.body).toEqual(
    expect.objectContaining({ version: 'agent', text: 'Written by an agent. Mine.' }),
  );
});

test('a change that arrived although its answer was lost is no conflict', async () => {
  items = [file('CLAUDE.md')];
  await agents.open(ofShop);
  await edit('CLAUDE.md');
  fireEvent.changeText(await field(), 'Mine.');
  items = [file('CLAUDE.md', { text: 'Mine.', version: 'two' })];
  hub.fail('put', '/agent-instructions', 412);
  save();
  await waitFor(() => expect(screen.queryByLabelText('Text')).not.toBeOnTheScreen());
  expect(screen.queryByText(/^The file changed/)).toBeNull();
});

test('a link to the other file is told, and a file that cannot be shown says why', async () => {
  items = [
    file('CLAUDE.md', { path: '/work/shop/AGENTS.md' }),
    file('AGENTS.md'),
    { ...missing('AGENTS.md'), personal: true, obstacle: 'elsewhere' },
  ];
  await agents.open(ofShop);
  expect(await screen.findByText('The same file as CLAUDE.md.')).toBeOnTheScreen();
  expect(screen.getAllByText('Use tabs.')).toHaveLength(1);
  expect(screen.getByText(/^This file leads to a place/)).toBeOnTheScreen();
  expect(screen.getAllByRole('button', { name: /^Edit / })).toHaveLength(1);
});

test('another computer is not asked for the folder of the first one', async () => {
  agents.known.nodes = [computer('laptop'), computer('desk')];
  const app = await agents.open(ofShop);
  await screen.findByText('In the folder shop');
  fireEvent.press(screen.getByRole('radio', { name: 'desk' }));
  await waitFor(() =>
    expect(hub.requests).toContainEqual(expect.objectContaining({ query: { nodeId: 'desk' } })),
  );
  await waitFor(() => expect(app.getSearchParams()).toEqual({ computer: 'desk' }));
});

test('an older computer is told', async () => {
  hub.fail('get', '/agent-instructions', 409, { type: 'urn:tsynapse:agents:older-node' });
  await agents.open(ofShop);
  expect(await screen.findByText('laptop needs an update')).toBeOnTheScreen();
});
