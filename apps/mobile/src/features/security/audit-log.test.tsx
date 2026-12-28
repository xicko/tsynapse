import type { AuditEntry } from '@tsynapse/api';
import { screen } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { renderWithHub } from '@/testing/render-with-hub';

import { AuditLogScreen } from './audit-log-screen';

const now = new Date(2026, 4, 4, 18, 0);
const hub = installFakeHub();

function entryAt(hour: number, given: Partial<AuditEntry>): AuditEntry {
  return {
    id: `at ${hour}`,
    at: new Date(2026, 4, 4, hour, 5).toISOString(),
    actorLogin: 'someone@example.com',
    deviceId: 'phone',
    action: 'device.wake',
    title: 'Wake a device',
    target: 'desktop',
    outcome: 'succeeded',
    ...given,
  };
}

beforeEach(() => {
  jest.useFakeTimers({ now });
  hub.answer('get', '/devices', () => ({
    items: [
      createDevice({ id: 'phone', displayName: 'Phone' }),
      createDevice({ id: 'desktop', displayName: 'Desktop' }),
    ],
  }));
});

afterEach(() => jest.useRealTimers());

test('an entry says when, who, with what and how it ended', async () => {
  hub.answer('get', '/audit-entries', () => ({
    items: [
      entryAt(14, {}),
      entryAt(13, { title: 'Open a terminal', action: 'terminal.open', outcome: 'refused' }),
      entryAt(12, { title: 'Run a rule', deviceId: '', actorLogin: 'system', target: 'an-id' }),
    ],
  }));
  renderWithHub(hub, <AuditLogScreen />);
  expect(await screen.findByText('14:05 · Phone · Desktop')).toBeOnTheScreen();
  expect(screen.getByText('13:05 · Phone · Desktop')).toBeOnTheScreen();
  expect(screen.getByText('Refused')).toBeOnTheScreen();
  expect(screen.getByText('12:05 · The hub by itself')).toBeOnTheScreen();
  expect(screen.getByRole('heading', { name: 'Today' })).toBeOnTheScreen();
});

test('an older hub has no title, so the name of the action stands there', async () => {
  hub.answer('get', '/audit-entries', () => ({ items: [entryAt(14, { title: '' })] }));
  renderWithHub(hub, <AuditLogScreen />);
  expect(await screen.findByText('device.wake')).toBeOnTheScreen();
});
