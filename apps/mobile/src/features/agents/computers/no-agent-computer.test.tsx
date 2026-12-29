import type { Node } from '@tsynapse/api';
import { fireEvent, screen } from '@testing-library/react-native';

import { computer, installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const withheld = [
  { capability: 'agent', reason: 'not trusted' },
] satisfies Node['withheldCapabilities'];

const pages = [
  ['/agents?tab=unpushed', 'No computer to check'],
  ['/agents?tab=load', 'No computer to measure'],
  ['/agents?tab=limits', 'No accounts yet'],
  ['/settings/skills', 'No computer runs agents'],
  ['/settings/instructions', 'No computer runs agents'],
] as const;

const addComputer = () => screen.queryByRole('button', { name: 'Add a computer' });

describe.each(pages)('%s', (path, title) => {
  test('offers to add the first computer', async () => {
    agents.known.nodes = [];
    agents.hub.answer('get', '/install-commands', { unix: 'fetch | sh', windows: 'fetch' });
    await agents.open(path);
    expect(await screen.findByText(title)).toBeOnTheScreen();
    fireEvent.press(screen.getByRole('button', { name: 'Add a computer' }));
    expect(await screen.findByText('fetch | sh')).toBeOnTheScreen();
  });

  test('says of a computer without agents how it begins to offer them', async () => {
    agents.known.nodes = [computer('desk', { capabilities: ['battery'] })];
    await agents.open(path);
    expect(await screen.findByText(title)).toBeOnTheScreen();
    expect(screen.getByText('Does not offer agents')).toBeOnTheScreen();
    expect(screen.getByText(/^Turn on "Agents" in the app there/)).toBeOnTheScreen();
    expect(addComputer()).toBeNull();
  });
});

test('says of a computer that the hub does not trust where to allow it', async () => {
  const trust = { mayAllow: true, given: [] };
  agents.known.nodes = [
    computer('desk', { capabilities: [], withheldCapabilities: withheld, trust }),
  ];
  await agents.open('/settings/skills');
  expect(await screen.findByText('Not trusted by the hub')).toBeOnTheScreen();
  expect(screen.getByText('Allow it under Devices > desk > Settings.')).toBeOnTheScreen();
});

test('with a computer for agents the limits can be read again', async () => {
  agents.known.nodes = [computer('desk'), computer('attic', { capabilities: [] })];
  await agents.open('/agents?tab=limits');
  expect(await screen.findByText('No accounts yet')).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Read again' })).toBeOnTheScreen();
  expect(screen.queryByText('Does not offer agents')).toBeNull();
});
