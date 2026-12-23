import { fireEvent, screen, waitFor } from '@testing-library/react-native';
import { Platform } from 'react-native';
import { tsynapseNative } from 'tsynapse-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { renderWithHub } from '@/testing/render-with-hub';

import { ServicesScreen } from './services-screen';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const testPath = '/devices/{deviceId}/push-tests';

beforeEach(() => {
  resetPhone();
  hub.answer('get', '/me', {
    deviceId: 'n1',
    deviceName: 'phone',
    displayName: 'Someone',
    hubId: '0199a1b2-0000-7000-8000-000000000001',
    login: 'someone@example.com',
  });
});

afterEach(() => jest.restoreAllMocks());

const open = () => renderWithHub(hub, <ServicesScreen />);

test('a test message goes to this phone, and the answer is below the row', async () => {
  hub.answer('post', testPath, undefined);
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Send a test message' }));
  expect(await screen.findByText(/Firebase took the message/)).toBeOnTheScreen();
  expect(hub.requests.at(-1)).toMatchObject({ path: '/devices/n1/push-tests' });
});

test('a failed test says what to do, and a second one can work', async () => {
  hub.fail('post', testPath, 409, { detail: 'The hub has no Firebase key yet.' });
  open();
  fireEvent.press(await screen.findByRole('button', { name: 'Send a test message' }));
  expect(await screen.findByText('The hub has no Firebase key yet.')).toBeOnTheScreen();
  hub.answer('post', testPath, undefined);
  fireEvent.press(screen.getByRole('button', { name: 'Send a test message' }));
  expect(await screen.findByText(/Firebase took the message/)).toBeOnTheScreen();
});

test('there is nothing to test while Android shows no messages', async () => {
  phone.state = { ...phone.state, notificationsAllowed: false };
  open();
  await screen.findByRole('button', { name: 'Notifications: Not allowed' });
  expect(screen.queryByRole('button', { name: 'Send a test message' })).toBeNull();
});

describe('on an iPhone', () => {
  beforeEach(() => {
    jest.replaceProperty(Platform, 'OS', 'ios');
    jest.replaceProperty(tsynapseNative, 'services', null);
  });

  const status = {
    version: '1.4.0',
    startedAt: '2026-01-02T03:04:05Z',
    database: { sizeBytes: 1, connections: 1, mostConnections: 10, largestTables: [] },
    computers: [],
    devices: [],
    text: '',
  };

  test('says how messages get there', async () => {
    hub.answer('get', '/hub/status', { ...status, push: [{ name: 'ntfy', state: 'works' }] });
    open();
    expect(await screen.findByText('Messages come through ntfy')).toBeOnTheScreen();
  });

  test('says what is missing on the hub', async () => {
    hub.answer('get', '/hub/status', { ...status, push: [{ name: 'Firebase', state: 'works' }] });
    open();
    expect(await screen.findByText('This iPhone gets no messages yet')).toBeOnTheScreen();
    await waitFor(() => expect(screen.getByText(/TSYN_NTFY_URL/)).toBeOnTheScreen());
  });
});
