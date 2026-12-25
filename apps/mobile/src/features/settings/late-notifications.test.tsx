import type { Settings, SummaryApp } from '@tsynapse/api';
import { fireEvent, screen, waitFor, within } from '@testing-library/react-native';

import { installFakeHub, type FakeRequest } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { HubSettings } from './hub-settings';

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
const summing = () => screen.queryByRole('switch', { name: 'Sum up late notifications' });
const sheet = () => within(screen.getByTestId('summary-apps-sheet'));
const patches = (path: string) =>
  hub.requests
    .filter((request) => request.method === 'PATCH' && request.path === path)
    .map(({ body }) => body);

beforeEach(() => {
  settings = {
    alertsEnabled: true,
    wakeEnabled: true,
    sumUpNotifications: false,
    updatedAt: '2026-01-02T03:04:05Z',
  };
  apps = [
    app('Mail', { platform: 'macos' }),
    app('Chat'),
    app('Savings', { sent: false, leftOutFor: 'money' }),
    app('Unknown', { sent: false, leftOutFor: 'unlisted' }),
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
  renderWithHub(hub, <HubSettings />);
  await waitFor(() => expect(summing()).toBeOnTheScreen());
  expect(summing()).not.toBeChecked();
  expect(
    screen.getByText(/the texts of the notifications go to Anthropic or OpenAI/),
  ).toBeOnTheScreen();
  fireEvent.press(screen.getByRole('switch', { name: 'Sum up late notifications' }));
  await waitFor(() => expect(patches('/settings')).toEqual([{ sumUpNotifications: true }]));
  await waitFor(() => expect(summing()).toBeChecked());
});

test('an older hub offers no summary', async () => {
  const { sumUpNotifications, ...older } = settings;
  settings = older;
  renderWithHub(hub, <HubSettings />);
  await waitFor(() => expect(screen.getByRole('switch', { name: 'Device alerts' })).toBeChecked());
  expect(sumUpNotifications).toBe(false);
  expect(summing()).not.toBeOnTheScreen();
});

test('the owner leaves out an app and allows another one, but never a bank', async () => {
  renderWithHub(hub, <HubSettings />);
  fireEvent.press(await screen.findByRole('button', { name: /Apps in a Summary/ }));
  const choice = (name: string) => sheet().getByRole('switch', { name });
  await waitFor(() => expect(choice('Chat')).toBeChecked());
  expect(sheet().getAllByRole('switch')).toHaveLength(3);
  expect(sheet().getByText('Savings')).toBeOnTheScreen();
  expect(sheet().queryByRole('switch', { name: 'Savings' })).toBeNull();
  expect(sheet().getByText('macOS')).toBeOnTheScreen();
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
