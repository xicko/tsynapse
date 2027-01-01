import type { MockLocation } from '@tsynapse/api';
import { fireEvent, screen } from '@testing-library/react-native';

import { installFakeHub } from '@/testing/fake-hub';
import { phone, resetPhone } from '@/testing/fake-phone';
import { renderWithHub } from '@/testing/render-with-hub';

import { FailedPanel } from './failed-panel';

jest.mock('tsynapse-native', () => jest.requireActual<object>('@/testing/fake-phone'));

const hub = installFakeHub();
const opens = { name: 'Open developer options' };
const refused: MockLocation = {
  deviceId: 'phone',
  revision: 1,
  phoneRevision: 1,
  state: 'failed',
  problem: 'not-allowed',
  points: [{ latitude: 52.5163, longitude: 13.3777 }],
  metersPerSecond: 1.4,
  repeat: 'once',
  isPaused: false,
  travelled: 0,
  now: '2026-01-01T12:00:00Z',
  since: '2026-01-01T12:00:00Z',
  endsAt: '2026-01-01T13:00:00Z',
  mayLastUntil: '2026-01-01T13:00:00Z',
};

beforeEach(resetPhone);

const show = (isThisPhone: boolean) =>
  renderWithHub(
    hub,
    <FailedPanel name="Phone" location={refused} isThisPhone={isThisPhone} minutes={60} />,
  );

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
