import { act, fireEvent } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';
import { Dimensions } from 'react-native';

import { installFakeAgents } from '@/features/agents/testing/fake-agents';

const agents = installFakeAgents();
const original = { window: Dimensions.get('window'), screen: Dimensions.get('screen') };

function resize(width: number) {
  const size = { width, height: 800, scale: 2, fontScale: 1 };
  act(() => Dimensions.set({ window: size, screen: size }));
}

const names = ['Upload files', 'New job', 'Start an agent'];
const written = (name: string) => screen.queryAllByText(name).length;
const buttons = (name: string) => screen.queryAllByRole('button', { name }).length;

beforeEach(() => {
  agents.hub.answer('get', '/jobs', { items: [] });
  agents.hub.answer('get', '/files', { items: [] });
});

afterEach(() => act(() => Dimensions.set(original)));

test.each([
  ['/storage', 'Upload files'],
  ['/crons', 'New job'],
  ['/agents', 'Start an agent'],
])('the action of %s has its words in the header of a wide window', async (path, name) => {
  resize(1280);
  await agents.open(path);
  expect([written(name), buttons(name)]).toEqual([1, 1]);
  for (const other of names.filter((label) => label !== name)) expect(buttons(other)).toBe(0);

  resize(390);
  expect(buttons(name)).toBe(1);
  resize(1280);
  expect([written(name), buttons(name)]).toEqual([1, 1]);
});

test('the button in the header does what the round one does', async () => {
  resize(1280);
  await agents.open('/crons');
  fireEvent.press(screen.getByRole('button', { name: 'New job' }));
  expect(await screen.findByTestId('job-sheet')).toBeOnTheScreen();
});
