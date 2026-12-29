import { act, screen } from '@testing-library/react-native';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

const hub = installFakeHub();
const hour = 3_600_000;
const before = (time: number) => new Date(Date.now() - time).toISOString();

async function openPhone(tab: string, measuredBefore: number, online = true) {
  const phone = createDevice({
    id: 'phone',
    os: 'android',
    online,
    phoneState: {
      freeBytes: 20e9,
      totalBytes: 128e9,
      startedAt: before(measuredBefore + 49 * hour),
      measuredAt: before(measuredBefore),
    },
  });
  hub.answer('get', '/devices', { items: [phone] });
  hub.answer('get', '/devices/{deviceId}', phone);
  await openApp(hub, `/devices/phone${tab}`);
  await act(() => jest.advanceTimersByTimeAsync(500));
}

test('a phone shows how much of its storage is free', async () => {
  await openPhone('', 0);
  expect(screen.getByText('20 GB of 128 GB')).toBeOnTheScreen();
  expect(screen.queryByText('Measured')).not.toBeOnTheScreen();
});

test('storage that was measured long ago says when', async () => {
  await openPhone('', 5 * hour, false);
  expect(screen.getByText('Measured')).toBeOnTheScreen();
});

test('a phone says how long it runs only while that is known', async () => {
  await openPhone('?tab=facts', 0);
  expect(screen.getByText('Running for')).toBeOnTheScreen();
  expect(screen.getByText('2 days')).toBeOnTheScreen();
});

test('a phone that may have been turned off since does not say how long it runs', async () => {
  await openPhone('?tab=facts', 5 * hour, false);
  expect(screen.getByText('Last seen')).toBeOnTheScreen();
  expect(screen.queryByText('Running for')).not.toBeOnTheScreen();
});
