import type { Consent } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub, problem } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { CameraScreen } from './camera-screen';

jest.mock('./view/picture-view', () => ({
  __esModule: true,
  default: ({ ref }: { readonly ref: { current: object | null } }) => {
    ref.current ??= {};
    return null;
  },
}));
jest.mock('@/features/nodes/nodes-queries', () => ({
  ...jest.requireActual<object>('@/features/nodes/nodes-queries'),
  useNode: () => ({ connected: true }),
}));

let mockDeviceId = '';
jest.mock('expo-router', () => ({
  ...jest.requireActual<object>('expo-router'),
  useLocalSearchParams: () => ({ deviceId: mockDeviceId }),
  useIsFocused: () => true,
}));

const hub = installFakeHub();
const consentId = '0197f0a0-0000-7000-8000-000000000001';
const waiting: Consent = {
  id: consentId,
  deviceId: 'desk',
  deviceName: 'desk',
  says: 'Look at the camera of Studio, live',
  state: 'waiting',
  createdAt: '2026-12-29T08:00:00Z',
  expiresAt: '2026-12-29T08:10:00Z',
  onlyPhone: true,
};
const button = (name: string) => screen.findByRole('button', { name });

async function lookAt(deviceId: string) {
  mockDeviceId = deviceId;
  const device = createDevice({ id: deviceId, displayName: 'Studio' });
  hub.answer('get', '/devices', { items: [device] });
  hub.answer('get', '/devices/{deviceId}', device);
  hub.answer('get', '/devices/{deviceId}/cameras', {
    items: [
      { id: 'one', name: 'First camera', isPhone: false },
      { id: 'two', name: 'Second camera', isPhone: false },
    ],
  });
  renderWithHub(hub, <CameraScreen />);
  fireEvent.press(await button('Look'));
}

test('the page opens before the web view on a phone can take a command', async () => {
  hub.respond('post', '/camera-views', () => new Promise<never>(() => undefined));
  await lookAt('early');
  expect(screen.queryByText('This page stopped working')).not.toBeOnTheScreen();
  expect(await screen.findByText('Opening the camera…')).toBeOnTheScreen();
});

test('after a no of the phone the page says when to ask again, and does not offer it', async () => {
  hub.respond('post', '/camera-views', () =>
    problem(403, { type: 'urn:tsynapse:consents:denied', detail: 'your phone said no to this' }),
  );
  await lookAt('denied');
  expect(await screen.findByText('Your phone said no')).toBeOnTheScreen();
  expect(screen.getByText(/^You can ask again from/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Look/ })).not.toBeOnTheScreen();
  expect(hub.countOf('post', '/camera-views')).toBe(1);
});

test('Cancel takes the question back from the phone', async () => {
  hub.respond('post', '/camera-views', () =>
    problem(403, {
      type: 'urn:tsynapse:needs-phone',
      instance: `/api/v1/consents/${consentId}`,
      detail: 'only your phone can approve this',
    }),
  );
  hub.answer('get', '/consents/{consentId}', waiting);
  hub.answer('post', '/consents/{consentId}/decision', { ...waiting, state: 'denied' });
  await lookAt('asked');
  expect(await screen.findByText('Waiting for your phone')).toBeOnTheScreen();
  expect(screen.queryByText('Approve this on your phone')).not.toBeOnTheScreen();
  fireEvent.press(await button('Cancel'));
  await waitFor(() => expect(hub.countOf('post', '/consents/{consentId}/decision')).toBe(1));
  expect(await button('Look')).toBeOnTheScreen();
  expect(hub.countOf('post', '/camera-views')).toBe(1);
});
