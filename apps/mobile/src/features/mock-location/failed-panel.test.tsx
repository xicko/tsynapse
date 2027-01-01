import type { MockLocation } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { aLocation } from '@/testing/mock-location-fixture';
import { renderWithHub } from '@/testing/render-with-hub';

import { FailedPanel } from './failed-panel';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const opens = { name: 'Open developer options' };
const path = '/devices/{deviceId}/mock-location';
const refused: MockLocation = { ...aLocation, state: 'failed', problem: 'not-allowed' };

beforeEach(resetPhone);

const show = (isThisPhone: boolean, location = refused) =>
  renderWithHub(hub, <FailedPanel name="Phone" location={location} isThisPhone={isThisPhone} />);

test('the phone itself opens the choice of the mock location app', async () => {
  show(true);
  fireEvent.press(await screen.findByRole('button', opens));
  expect(phone.calls).toContain('mock location app');
});

test('another device says to do it on the phone', async () => {
  show(false);
  expect(await screen.findByText(/^On the phone, choose/)).toBeOnTheScreen();
  expect(screen.queryByRole('button', opens)).toBeNull();
});

test('another try lasts as long as the first one', async () => {
  hub.answer('put', path, aLocation);
  hub.answer('get', '/mock-locations', { items: [] });
  show(false, { ...refused, endsAt: '2026-01-01T12:45:00Z' });
  fireEvent.press(await screen.findByRole('button', { name: 'Try again' }));
  await waitFor(() =>
    expect(hub.requests.find(({ method }) => method === 'PUT')?.body).toMatchObject({
      minutes: 45,
    }),
  );
});

test('a right that was taken away has words of its own', async () => {
  show(false, { ...refused, problem: 'taken-away' });
  expect(await screen.findByText(/is not the mock location app any more/)).toBeOnTheScreen();
});
