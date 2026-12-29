import { fireEvent, screen } from '@testing-library/react-native';
import { PixelRatio } from 'react-native';

import { installFakeAgents } from '../testing/fake-agents';

import { foldsAfter, unfoldsAfter } from './folding-head';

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
const field = () => screen.getByLabelText('Message to the agent');
const settles = 1_000;

function layOut(height: number) {
  const layout = { x: 0, y: 0, width: 360, height };
  fireEvent(screen.getByTestId('conversation'), 'layout', { nativeEvent: { layout } });
}

async function openBusy({ asks = true } = {}) {
  const session = agents.session({ state: 'waiting', tasks });
  if (asks) agents.approval(session);
  await agents.open(`/agents/${session.id}`);
  const line = await screen.findByRole('button', { name: /^Show the tasks/ });
  if (asks) await screen.findByRole('button', { name: /^Review the request for Bash/ });
  const layout = { x: 0, y: 0, width: 360, height: 45 };
  fireEvent(line, 'layout', { nativeEvent: { layout } });
  layOut(400);
}

const roomAtTheEnd = () => screen.queryByTestId('room at the end', { includeHiddenElements: true });

beforeEach(() => jest.spyOn(PixelRatio, 'getFontScale').mockReturnValue(1));
afterEach(() => jest.restoreAllMocks());

test('without room the tasks go into the details, and come back with the room', async () => {
  await openBusy();
  layOut(80);
  await agents.wait(foldsAfter + settles);
  expect(tasksLine()).toBeNull();
  expect(details()).toHaveAccessibleName(/, 1 of 3 done$/);

  fireEvent.press(details());
  await agents.wait(settles);
  fireEvent.press(screen.getByRole('button', { name: /^Show the tasks/ }));
  await agents.wait(settles);
  expect(screen.getByLabelText('Later: Repair it')).toBeOnTheScreen();

  layOut(400);
  await agents.wait(unfoldsAfter + settles);
  fireEvent.press(details());
  await agents.wait(unfoldsAfter + settles);
  expect(tasksLine()).toBeOnTheScreen();
  expect(details()).not.toHaveAccessibleName(/done$/);
});

test('a short conversation gives up the empty room at its end, and gets it back', async () => {
  await openBusy();
  await agents.wait(settles);
  expect(roomAtTheEnd()).toBeOnTheScreen();
  layOut(160);
  await agents.wait(settles);
  expect(roomAtTheEnd()).toBeNull();
  expect(tasksLine()).toBeOnTheScreen();
  layOut(400);
  await agents.wait(settles);
  expect(roomAtTheEnd()).toBeOnTheScreen();
});

test('nothing folds while somebody types', async () => {
  await openBusy();
  fireEvent(field(), 'focus');
  fireEvent.changeText(field(), 'Wait');
  fireEvent(field(), 'change', { nativeEvent: { text: 'Wait' } });
  layOut(80);
  await agents.wait(foldsAfter + settles);
  expect(tasksLine()).toBeOnTheScreen();
  fireEvent(field(), 'blur');
  await agents.wait(foldsAfter + settles);
  expect(tasksLine()).toBeNull();
});

test('with usual letters a session without a request stays as it is', async () => {
  await openBusy({ asks: false });
  layOut(80);
  await agents.wait(foldsAfter + settles);
  expect(tasksLine()).toBeOnTheScreen();
});
