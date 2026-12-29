import type { Settings, SummaryApp } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';
import { renderWithHub } from '@/testing/render-with-hub';

import { AgentSettingsScreen } from './agent-settings-screen';

const hub = installFakeHub();
let settings: Settings;
let apps: SummaryApp[];

const app = (appId: string, part: Partial<SummaryApp> = {}): SummaryApp => ({
  platform: 'android',
  appId,
  appName: appId,
  sent: true,
  ...part,
});
const whereTheyGo = () => screen.getAllByText('The texts go to Anthropic or OpenAI');
const summing = () => screen.queryByRole('switch', { name: 'Sum up late notifications' });
const reading = () => screen.queryByRole('switch', { name: 'Let agents read them' });
const patches = (path: string) =>
  hub.requests
    .filter((request) => request.method === 'PATCH' && request.path === path)
    .map(({ body }) => body);

beforeEach(() => {
  settings = {
    alertsEnabled: true,
    wakeEnabled: true,
    sumUpNotifications: false,
    agentsReadNotifications: false,
    updatedAt: '2026-01-02T03:04:05Z',
  };
  apps = [
    app('Mail', { platform: 'macos' }),
    app('Chat'),
    app('Savings', { sent: false, leftOutFor: 'money' }),
    app('Unknown', { sent: false, leftOutFor: 'unlisted' }),
    app('Sideloaded', { sent: false, leftOutFor: 'unlisted' }),
    app('com.example.old', { appName: undefined, sent: false, leftOutFor: 'unlisted' }),
    app('com.example.allowed', { appName: undefined, leftOutFor: 'unlisted' }),
    app('Fresh', { sent: false, leftOutFor: 'unchecked' }),
  ];
  hub.answer('get', '/settings', () => settings);
  hub.answer('patch', '/settings', ({ body }: FakeRequest) => {
    settings = { ...settings, ...(body as object) };
    return settings;
  });
  hub.answer('get', '/notification-summary-apps', () => ({ items: apps }));
  hub.answer('patch', '/notification-summary-apps', ({ body }: FakeRequest) => {
    const { appId, sent } = body as SummaryApp;
    apps = apps.map((one) => (one.appId === appId ? { ...one, sent } : one));
    return undefined;
  });
});

test('the switch is off at first and names who gets the texts', async () => {
  renderWithHub(hub, <AgentSettingsScreen />);
  await waitFor(() => expect(summing()).toBeOnTheScreen());
  expect(summing()).not.toBeChecked();
  expect(whereTheyGo()).toHaveLength(2);
  fireEvent.press(screen.getByRole('switch', { name: 'Sum up late notifications' }));
  await waitFor(() => expect(patches('/settings')).toEqual([{ sumUpNotifications: true }]));
  await waitFor(() => expect(summing()).toBeChecked());
});

test('agents read notifications only after the owner turned it on', async () => {
  renderWithHub(hub, <AgentSettingsScreen />);
  await waitFor(() => expect(reading()).toBeOnTheScreen());
  expect(reading()).not.toBeChecked();
  expect(whereTheyGo()).toHaveLength(2);
  fireEvent.press(screen.getByRole('switch', { name: 'Let agents read them' }));
  await waitFor(() => expect(patches('/settings')).toEqual([{ agentsReadNotifications: true }]));
  await waitFor(() => expect(reading()).toBeChecked());
  expect(summing()).not.toBeChecked();
});

test('a hub that cannot let agents read says nothing about it', async () => {
  const { agentsReadNotifications, ...older } = settings;
  settings = older;
  renderWithHub(hub, <AgentSettingsScreen />);
  await waitFor(() => expect(summing()).toBeOnTheScreen());
  expect(agentsReadNotifications).toBe(false);
  expect(reading()).not.toBeOnTheScreen();
});

test('an older hub offers no summary', async () => {
  const { sumUpNotifications, ...older } = settings;
  settings = older;
  renderWithHub(hub, <AgentSettingsScreen />);
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
  expect(sumUpNotifications).toBe(false);
  expect(summing()).not.toBeOnTheScreen();
});

test('before any notification the page says how an app gets there', async () => {
  apps = [];
  await openApp(hub, '/settings/agent-apps');
  expect(await screen.findByText('No apps yet')).toBeOnTheScreen();
  expect(screen.queryByText(/^Codes, passwords/)).toBeNull();
});

test('the owner leaves out an app and allows another one, but never a bank', async () => {
  await openApp(hub, '/settings/agents');
  fireEvent.press(await screen.findByRole('button', { name: /Apps for agents/ }));
  await waitFor(() => expect(screen).toHavePathname('/settings/agent-apps'));
  const choice = (name: string) => screen.getByRole('switch', { name });
  await waitFor(() => expect(choice('Chat')).toBeChecked());
  expect(screen.getAllByRole('switch').map(({ props }) => props['aria-label'] as string)).toEqual([
    'Chat',
    'Fresh',
    'Mail',
    'com.example.allowed',
    'Sideloaded',
    'Unknown',
  ]);
  expect(screen.getAllByText('The hub does not know whether one of these is a bank.')).toHaveLength(
    1,
  );
  expect(choice('Fresh')).not.toBeChecked();
  expect(screen.getByText('Off until its kind is known')).toBeOnTheScreen();
  expect(screen.getByText('Savings')).toBeOnTheScreen();
  expect(
    screen.getByText('Known by the name, the publisher or the category in Google Play.'),
  ).toBeOnTheScreen();
  expect(screen.queryByRole('switch', { name: 'Savings' })).toBeNull();
  expect(screen.getByText('macOS')).toBeOnTheScreen();
  expect(choice('Unknown')).not.toBeChecked();

  fireEvent.press(choice('Chat'));
  fireEvent.press(choice('Unknown'));
  await waitFor(() =>
    expect(patches('/notification-summary-apps')).toEqual([
      { platform: 'android', appId: 'Chat', sent: false },
      { platform: 'android', appId: 'Unknown', sent: true },
    ]),
  );
  await waitFor(() => expect(choice('Unknown')).toBeChecked());
  expect(choice('Chat')).not.toBeChecked();
});

test('a device that may not turn them on says why, and can turn off what is on', async () => {
  hub.answer('get', '/approvers', {
    mayApprove: true,
    because: 'no-phone',
    trustRefusal: 'only a phone or tablet can allow this. TSYN_TRUST_FROM on the hub changes that',
    items: [],
  });
  settings = { ...settings, agentsReadNotifications: true };
  renderWithHub(hub, <AgentSettingsScreen />);
  expect(await screen.findByText(/^Only a phone or tablet can allow this/)).toBeOnTheScreen();
  expect(summing()).toBeDisabled();
  expect(reading()).toBeEnabled();
});
