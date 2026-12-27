import { act, fireEvent, screen } from '@testing-library/react-native';
import { router } from 'expo-router';

import * as agentSettings from '@/features/settings/agent-settings-screen';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const broken = 'the page broke';

beforeEach(() => {
  jest.spyOn(console, 'error').mockImplementation(() => undefined);
});
afterEach(() => jest.restoreAllMocks());

test('a page that breaks leaves the others as they are, and can be tried again', async () => {
  const { AgentSettingsScreen: Page } = agentSettings;
  let breaks = true;
  jest.spyOn(agentSettings, 'AgentSettingsScreen').mockImplementation(() => {
    if (breaks) throw new Error(broken);
    return <Page />;
  });
  const app = await openApp(hub, '/settings');
  act(() => router.push('/settings/agents'));
  expect(await screen.findByText('This page stopped working')).toBeOnTheScreen();
  expect(screen.queryByText(broken)).toBeNull();

  act(() => router.back());
  expect(await screen.findByRole('button', { name: 'Change hub address' })).toBeOnTheScreen();
  expect(app.getPathname()).toBe('/settings');

  act(() => router.push('/settings/agents'));
  await screen.findByText('This page stopped working');
  breaks = false;
  fireEvent.press(screen.getByRole('button', { name: 'Retry' }));
  expect(await screen.findByRole('button', { name: /^Accounts and limits/ })).toBeOnTheScreen();
});
