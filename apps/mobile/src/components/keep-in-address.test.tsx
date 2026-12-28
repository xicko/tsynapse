import { act, fireEvent, waitFor } from '@testing-library/react-native';
import { screen } from 'expo-router/testing-library';

import { installFakeAgents } from '@/features/agents/testing/fake-agents';
import { fileAnswers } from '@/testing/every-answer/files';

const agents = installFakeAgents();

const lastQuery = (wanted: string) =>
  agents.hub.requests.filter(({ method, path }) => method === 'GET' && path === wanted).at(-1)
    ?.query;
const settle = () => act(() => jest.advanceTimersByTimeAsync(400));

beforeEach(() => {
  agents.hub.answer('get', '/notifications', { items: [] });
  agents.hub.answer('get', '/file-entries', fileAnswers['/file-entries']);
});

test('a filtered address opens the filtered notifications, and clearing it cleans the address', async () => {
  const app = await agents.open('/notifications?app=com.example.chat&appName=Chat&time=today&os=x');
  expect(await screen.findByRole('button', { name: 'Remove filter App: Chat' })).toBeOnTheScreen();
  expect(screen.getByRole('button', { name: 'Remove filter Today' })).toBeOnTheScreen();
  expect(lastQuery('/notifications')).toMatchObject({ appId: 'com.example.chat' });
  await waitFor(() => expect(app.getPathnameWithParams()).not.toContain('os='));

  fireEvent.press(screen.getByRole('button', { name: 'Clear all' }));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/notifications'));
});

test('a search is in the address after a pause, and stays while another page is open', async () => {
  const app = await agents.open('/storage');
  fireEvent.changeText(screen.getByLabelText('Search files'), 'holiday');
  expect(app.getPathnameWithParams()).toBe('/storage');
  await settle();
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/storage?q=holiday'));

  fireEvent.press(screen.getByRole('tab', { name: /^Chat/ }));
  await waitFor(() => expect(app.getPathname()).toBe('/message'));
  fireEvent.press(screen.getByRole('tab', { name: /^Files/ }));
  await waitFor(() => expect(app.getPathnameWithParams()).toBe('/storage?q=holiday'));
  expect(screen.getByLabelText('Search files')).toHaveDisplayValue('holiday');
});
