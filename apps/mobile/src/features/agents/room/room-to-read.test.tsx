import { fireEvent, screen } from '@testing-library/react-native';
import { PixelRatio } from 'react-native';

import { installFakeAgents } from '../testing/fake-agents';

const agents = installFakeAgents();

const tasks = {
  done: 1,
  total: 3,
  now: 'Write the test',
  items: [
    { text: 'Read the code', state: 'done' as const },
    { text: 'Write the test', state: 'working' as const },
    { text: 'Repair it', state: 'pending' as const },
  ],
};
const tasksLine = () => screen.queryByRole('button', { name: /^Show the tasks/ });
const details = () => screen.getByRole('button', { name: /^(Show|Hide) the details/ });
const settles = 1_000;

function layOut(height: number) {
  const layout = { x: 0, y: 0, width: 360, height };
  fireEvent(screen.getByTestId('conversation'), 'layout', { nativeEvent: { layout } });
}

async function openBusy() {
  const session = agents.session({ state: 'waiting', tasks });
  agents.approval(session);
  await agents.open(`/agents/${session.id}`);
  await screen.findByRole('button', { name: /^Review the request for Bash/ });
  layOut(400);
}

const roomAtTheEnd = () => screen.queryByTestId('room at the end', { includeHiddenElements: true });

beforeEach(() => jest.spyOn(PixelRatio, 'getFontScale').mockReturnValue(1));
afterEach(() => jest.restoreAllMocks());

test('the title says how far the tasks are, and its details have them', async () => {
  await openBusy();
  expect(tasksLine()).toBeNull();
  expect(details()).toHaveAccessibleName(/, 1 of 3 done$/);
  fireEvent.press(details());
  await agents.wait(settles);
  expect(tasksLine()).toBeOnTheScreen();
});

test('a short conversation gives up the empty room at its end, and gets it back', async () => {
  await openBusy();
  await agents.wait(settles);
  expect(roomAtTheEnd()).toBeOnTheScreen();
  layOut(160);
  await agents.wait(settles);
  expect(roomAtTheEnd()).toBeNull();
  layOut(400);
  await agents.wait(settles);
  expect(roomAtTheEnd()).toBeOnTheScreen();
});
