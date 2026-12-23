import { act, waitFor } from '@testing-library/react-native';
import { AppState, Platform } from 'react-native';

import { BatteryState, changeBattery } from '@/testing/fake-battery';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { OwnBattery } from './own-battery';

const hub = installFakeHub();

const reports = () =>
  hub.requests.filter(({ method }) => method === 'PUT').map(({ path, body }) => ({ path, body }));

const reported = (level: number, charging: boolean) => ({
  path: '/devices/own/battery',
  body: { level, charging, measuredAt: expect.any(String) as string },
});

beforeEach(() => {
  hub.answer('get', '/me', {
    deviceId: 'own',
    deviceName: 'own.example.test',
    displayName: 'Me',
    hubId: '0198c1a2-0000-7000-8000-000000000001',
    login: 'someone@example.com',
  });
  hub.answer('put', '/devices/{deviceId}/battery', undefined);
});

test('the battery is reported at the start, after a change and on the way back', async () => {
  const states = jest.spyOn(AppState, 'addEventListener');
  changeBattery(0.834, BatteryState.UNPLUGGED);
  renderWithHub(hub, <OwnBattery />);
  await waitFor(() => expect(reports()).toEqual([reported(83, false)]));

  changeBattery(1, BatteryState.FULL);
  await waitFor(() => expect(reports()).toHaveLength(2));
  expect(reports()[1]).toEqual(reported(100, true));

  act(() =>
    states.mock.calls.forEach(([, listener]) => (listener as (state: string) => void)('active')),
  );
  await waitFor(() => expect(reports()).toHaveLength(3));
  expect(hub.countOf('get', '/me')).toBe(1);
});

test('an unknown level is not reported, and a hub that is away does no harm', async () => {
  renderWithHub(hub, <OwnBattery />);
  await act(() => Promise.resolve());
  expect(hub.requests).toEqual([]);

  hub.respond('get', '/me', () => Promise.reject(new TypeError('Network request failed')));
  changeBattery(0.5, BatteryState.CHARGING);
  await waitFor(() => expect(hub.requests).toHaveLength(1));
  expect(reports()).toEqual([]);
});

test('only an iPhone reports from here, because Android does it while the app is closed', async () => {
  jest.replaceProperty(Platform, 'OS', 'android');
  changeBattery(0.5, BatteryState.CHARGING);
  renderWithHub(hub, <OwnBattery />);
  await act(() => Promise.resolve());
  expect(hub.requests).toEqual([]);
});
