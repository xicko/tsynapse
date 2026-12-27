import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { Text } from 'tamagui';

import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { renderWithHub } from '@/testing/render-with-hub';

import { openSheet } from './open-sheet';

const agents = installFakeAgents();
const { hub } = agents;
const sheet = () => within(screen.getByTestId('artifact-filter-sheet'));

test('a sheet names the part that did not load, and asks for it again', async () => {
  agents.project(agents.session({ title: 'Release' }), [], { name: 'shop' });
  hub.fail('get', '/agent-projects', 500);
  renderWithHub(hub, <Text>The page behind</Text>);
  act(() => void openSheet('artifact-filter-sheet', { filter: {} }));
  expect(await sheet().findByText('Did not load: projects')).toBeOnTheScreen();
  expect(sheet().queryByRole('radio', { name: 'All projects' })).toBeNull();

  hub.answer('get', '/agent-projects', { items: agents.known.projects ?? [] });
  fireEvent.press(sheet().getByRole('button', { name: 'Retry' }));
  expect(await sheet().findByRole('radio', { name: 'shop' })).toBeOnTheScreen();
  await waitFor(() => expect(sheet().queryByText(/^Did not load/)).not.toBeOnTheScreen());
});
