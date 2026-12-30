import { fireEvent } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { resizeWindow, restoreWindow } from '@/testing/resize-window';

const agents = installFakeAgents();

const names = ['Upload files', 'New job', 'Start an agent'];
const written = (name: string) => screen.queryAllByText(name).length;
const buttons = (name: string) => screen.queryAllByRole('button', { name }).length;

beforeEach(() => {
  agents.hub.answer('get', '/jobs', { items: [] });
  agents.hub.answer('get', '/file-entries', { items: [] });
});

afterEach(restoreWindow);

test.each([
  ['/storage', 'Upload files'],
  ['/crons', 'New job'],
])('the action of %s has its words in the header of a wide window', async (path, name) => {
  resizeWindow(1280);
  await agents.open(path);
  expect([written(name), buttons(name)]).toEqual([1, 1]);
  for (const other of names.filter((label) => label !== name)) expect(buttons(other)).toBe(0);

  resizeWindow(390);
  expect(buttons(name)).toBe(1);
  resizeWindow(1280);
  expect([written(name), buttons(name)]).toEqual([1, 1]);
});

test('an agent is started with one round button in the list, in every window', async () => {
  const name = 'Start an agent';
  resizeWindow(1280);
  await agents.open('/agents');
  expect([written(name), buttons(name)]).toEqual([0, 1]);
  resizeWindow(390);
  expect([written(name), buttons(name)]).toEqual([0, 1]);
});

test('the button in the header does what the round one does', async () => {
  resizeWindow(1280);
  await agents.open('/crons');
  fireEvent.press(screen.getByRole('button', { name: 'New job' }));
  expect(await screen.findByTestId('job-sheet')).toBeOnTheScreen();
});
