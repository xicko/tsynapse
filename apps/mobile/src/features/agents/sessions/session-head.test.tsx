import { fireEvent, screen } from '@testing-library/react-native';
import { Dimensions } from 'react-native';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();
const usual = Dimensions.get('window');
const settles = 1_000;

beforeEach(() => Dimensions.set({ window: { ...usual, width: 390, height: 844 } }));
afterEach(() => Dimensions.set({ window: usual }));

test('on a phone the header has the title, the state and the ways on, and nothing twice', async () => {
  const session = agents.session({
    state: 'working',
    title: 'Fix the checkout',
    artifacts: { count: 2, toReview: 1 },
  });
  await agents.open(`/agents/${session.id}`);
  expect(await screen.findByText('Fix the checkout')).toBeOnTheScreen();
  expect(screen.queryByRole('tab', { name: /^Artifacts/ })).toBeNull();

  const details = screen.getAllByRole('button', { name: /^Show the details\. Working/ });
  expect(details).toHaveLength(1);
  for (const button of details) fireEvent.press(button);
  await agents.wait(settles);
  expect(screen.getByRole('button', { name: /^Hide the details/ })).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Show what changed' })).toBeOnTheScreen();

  fireEvent.press(screen.getByRole('button', { name: 'Artifacts, 1 to look at' }));
  await agents.wait(settles);
  fireEvent.press(screen.getByRole('button', { name: 'Back to the conversation' }));
  await agents.wait(settles);
  expect(screen.getByRole('button', { name: 'Artifacts, 1 to look at' })).toBeOnTheScreen();
});
