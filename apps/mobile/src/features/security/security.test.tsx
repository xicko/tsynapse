import type { SecurityEvent, SecurityKind } from '@tsynapse/api';
import { act, fireEvent, screen, waitFor, within } from '@testing-library/react-native';
import { router } from 'expo-router';

import { computer } from '@/features/agents/testing/fake-agents';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { createGate } from '@/testing/gate';
import { renderWithHub } from '@/testing/render-with-hub';

import { NotedScreen } from './noted-screen';
import { SecurityScreen } from './security-screen';

jest.mock('expo-router', () => ({
  ...jest.requireActual<object>('expo-router'),
  router: { push: jest.fn() },
}));

const now = new Date(2026, 4, 4, 18, 0);
const hub = installFakeHub();
const missing = 'Its account may not read the system journal';

const failed: SecurityEvent = {
  id: 'failed',
  kind: 'failed-logins',
  deviceId: 'server',
  deviceName: 'server',
  address: '192.168.1.9',
  title: 'Failed logins on server',
  detail: 'Over SSH from 192.168.1.9.',
  count: 7,
  firstAt: new Date(2026, 4, 4, 13, 0).toISOString(),
  lastAt: new Date(2026, 4, 4, 14, 5).toISOString(),
};
const joined: SecurityEvent = {
  id: 'joined',
  kind: 'new-device',
  deviceId: 'tablet',
  deviceName: 'tablet',
  title: 'New device: tablet',
  detail: 'It joined the tailnet.',
  count: 1,
  firstAt: new Date(2026, 4, 3, 9, 30).toISOString(),
  lastAt: new Date(2026, 4, 3, 9, 30).toISOString(),
};

beforeEach(() => {
  jest.useFakeTimers({ now });
  hub.answer('get', '/devices', () => ({ items: [createDevice({ id: 'server', os: 'linux' })] }));
  hub.answer('get', '/nodes', {
    items: [computer('server', { os: 'linux' }), computer('mac', { os: 'macos' })],
  });
});

afterEach(() => jest.useRealTimers());

test('what happened stands under its day with its time and number', async () => {
  hub.answer('get', '/security-events', () => ({ items: [failed, joined] }));
  renderWithHub(hub, <SecurityScreen />);
  expect(
    await screen.findByText('7 times, the last at 14:05 · Over SSH from 192.168.1.9.'),
  ).toBeOnTheScreen();
  expect(screen.getByText('09:30 · It joined the tailnet.')).toBeOnTheScreen();
  expect(screen.getByRole('heading', { name: 'Today' })).toBeOnTheScreen();
  expect(screen.getByRole('heading', { name: 'Yesterday' })).toBeOnTheScreen();

  fireEvent.press(screen.getByText('New device: tablet'));
  expect(router.push).toHaveBeenLastCalledWith({
    pathname: '/devices/[deviceId]',
    params: { deviceId: 'tablet' },
  });
});

test.each([
  ['server', false, 1],
  ['server', true, 0],
  ['mac', false, 0],
])(
  'the page says when more logins could be seen on %s, failed ones too: %s',
  async (deviceId, failedLogins, said) => {
    hub.answer('get', '/security-events', () => ({ items: [failed] }));
    hub.answer('get', '/security-watchers', () => ({
      items: [{ deviceId, logins: true, failedLogins }],
    }));
    renderWithHub(hub, <SecurityScreen />);
    expect(await screen.findByText('Failed logins on server')).toBeOnTheScreen();
    await waitFor(() =>
      expect(screen.queryAllByText('Not every login is seen')).toHaveLength(said),
    );
  },
);

test('the list does not move down when that answer comes a little later', async () => {
  const gate = createGate();
  hub.answer('get', '/security-events', () => ({ items: [failed] }));
  hub.answer('get', '/security-watchers', async () => {
    await gate.pass();
    return { items: [{ deviceId: 'server', logins: true, failedLogins: false }] };
  });
  renderWithHub(hub, <SecurityScreen />);
  const pass = (time: number) => act(() => jest.advanceTimersByTimeAsync(time));
  await pass(200);
  expect(screen.getByLabelText('Loading what happened…')).toBeOnTheScreen();
  gate.open();
  await pass(200);
  expect(screen.queryByLabelText('Loading what happened…')).not.toBeOnTheScreen();
  expect(screen.getByText('Not every login is seen')).toBeOnTheScreen();
});

test('an older hub asks for an update', async () => {
  hub.fail('get', '/security-events', 404);
  renderWithHub(hub, <SecurityScreen />);
  expect(await screen.findByText('The hub needs an update')).toBeOnTheScreen();
});

test('each kind has its choice, and a computer that cannot see everything is named', async () => {
  let kinds: SecurityKind[] = [
    { kind: 'new-device', label: 'A new device is in the tailnet', choice: 'message' },
    { kind: 'known-login', label: 'A login from a device of the tailnet', choice: 'list' },
  ];
  hub.answer('get', '/security-kinds', () => ({ items: kinds }));
  let failedLogins = false;
  hub.answer('get', '/security-watchers', () => ({
    items: [
      { deviceId: 'server', logins: true, failedLogins },
      { deviceId: 'mac', logins: true, failedLogins: false },
      { deviceId: 'old', logins: false, failedLogins: false, screens: false },
    ],
  }));
  hub.answer('patch', '/security-kinds/{kind}', ({ body }) => {
    const [device, login] = kinds as [SecurityKind, SecurityKind];
    const changed = { ...login, ...(body as Pick<SecurityKind, 'choice'>) };
    kinds = [device, changed];
    return changed;
  });
  renderWithHub(hub, <NotedScreen />);
  const logins = within(await screen.findByLabelText('A login from a device of the tailnet'));
  expect(logins.getByRole('radio', { name: 'List' })).toBeChecked();

  fireEvent.press(logins.getByRole('radio', { name: 'Off' }));
  await waitFor(() => expect(logins.getByRole('radio', { name: 'Off' })).toBeChecked());
  expect(kinds.map(({ choice }) => choice)).toEqual(['message', 'off']);

  expect(await screen.findByText(missing)).toBeOnTheScreen();
  expect(screen.getAllByText('Logins, but not failed ones')).toHaveLength(2);
  expect(screen.getByText('Nothing')).toBeOnTheScreen();

  failedLogins = true;
  hub.publish({ type: 'security.updated', data: undefined });
  expect(await screen.findByText('Logins, also failed ones')).toBeOnTheScreen();
  expect(screen.queryByText(missing)).toBeNull();
});
