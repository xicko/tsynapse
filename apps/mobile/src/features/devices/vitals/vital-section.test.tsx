import type { ComputerVitals, VitalMinute } from '@tsynapse/api';
import { fireEvent, screen, waitFor } from 'expo-router/testing-library';

import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';
import { openApp } from '@/testing/open-app';

import { lineOf } from './vital-line';

const hub = installFakeHub();

const gibibyte = 1024 ** 3;
const title = 'Now and the last hour';

const everything: ComputerVitals = {
  measuredAt: '2026-12-26T12:00:00Z',
  seconds: 3,
  uptimeSeconds: 12 * 86_400,
  processor: { count: 16, percent: 23.4 },
  memory: { usedBytes: 9.2 * gibibyte, totalBytes: 16 * gibibyte },
  temperature: { celsius: 61.3, limitCelsius: 100 },
  network: { receivedPerSecond: 1_240_000, sentPerSecond: 40_000 },
};

async function openComputer(connected = true) {
  const computer = createDevice({ id: 'desk', os: 'linux' });
  hub.answer('get', '/devices', { items: [computer] });
  hub.answer('get', '/devices/{deviceId}', computer);
  hub.answer('get', '/devices/{deviceId}/vital-history', {
    from: '2026-12-26T11:00:00Z',
    until: '2026-12-26T12:00:00Z',
    items: [],
  });
  hub.answer('get', '/nodes', {
    items: [
      {
        id: 'desk',
        name: 'desk.example.test',
        displayName: 'Desk',
        version: '1',
        os: 'linux',
        arch: 'amd64',
        capabilities: [],
        withheldCapabilities: [],
        connected,
        connectedAt: '2026-01-02T03:04:05Z',
      },
    ],
  });
  await openApp(hub, '/devices/desk');
  await screen.findByRole('button', { name: 'Copy IP' });
}

test('a computer says how busy, full and warm it is', async () => {
  hub.answer('get', '/devices/{deviceId}/vitals', everything);
  await openComputer();
  expect(await screen.findByText('23%')).toBeOnTheScreen();
  expect(screen.getByText('9.2 of 16 GB')).toBeOnTheScreen();
  expect(screen.getByText('61 °C')).toBeOnTheScreen();
  expect(screen.getByLabelText('Receives 1.24 MB/s, sends 40 KB/s')).toBeOnTheScreen();
  expect(screen.getByText('12 days')).toBeOnTheScreen();
});

test('what a computer cannot measure is not zero', async () => {
  const { measuredAt, seconds, processor } = everything;
  hub.answer('get', '/devices/{deviceId}/vitals', {
    measuredAt,
    seconds,
    ...(processor ? { processor } : {}),
  });
  await openComputer();
  expect(await screen.findByText('23%')).toBeOnTheScreen();
  expect(screen.getAllByText('Not available')).toHaveLength(5);
  expect(screen.getByRole('button', { name: /^Processor/ })).toBeOnTheScreen();
  expect(screen.queryByRole('button', { name: /^Temperature/ })).not.toBeOnTheScreen();
});

test.each([
  {
    of: 'one card',
    graphics: [
      {
        name: 'Example 6',
        percent: 41.3,
        memory: { usedBytes: 2 * gibibyte, totalBytes: 8 * gibibyte },
      },
    ],
    shown: '41%, 2 of 8 GB',
    said: 'Example 6: 41%, 2 of 8 GB',
  },
  {
    of: 'a card that sleeps',
    graphics: [{ name: 'Example 6', asleep: true }],
    shown: 'Asleep',
    said: 'Example 6: Asleep',
  },
  {
    of: 'two cards',
    graphics: [{ name: 'Example 6', percent: 0 }, { name: 'Intel' }],
    shown: 'Example 6: 0%\nIntel: Not available',
    said: 'Example 6: 0%, Intel: Not available',
  },
])('the graphics of $of', async ({ graphics, shown, said }) => {
  hub.answer('get', '/devices/{deviceId}/vitals', { ...everything, graphics });
  await openComputer();
  expect(await screen.findByLabelText(said)).toHaveTextContent(shown, { normalizer: String });
});

test('an older computer says why it has no numbers', async () => {
  hub.fail('get', '/devices/{deviceId}/vitals', 409, { detail: 'too old' });
  await openComputer();
  expect(
    await screen.findByText('Update tsynapse on this computer to see this.'),
  ).toBeOnTheScreen();
  expect(screen.queryByText('Processor')).toBeNull();
});

test('the computer of somebody else has no such part', async () => {
  hub.fail('get', '/devices/{deviceId}/vitals', 403, { detail: 'only its owner' });
  await openComputer();
  await waitFor(() => expect(screen.queryByText(title)).not.toBeOnTheScreen());
});

test('a line opens as a chart that goes back up to 7 days', async () => {
  hub.answer('get', '/devices/{deviceId}/vitals', everything);
  await openComputer();
  hub.answer('get', '/devices/{deviceId}/vital-history', ({ query }) => ({
    from: '2026-12-19T12:00:00Z',
    until: '2026-12-26T12:00:00Z',
    items: [
      {
        minute: '2026-12-26T12:00:00Z',
        receivedPerSecond: Number(query.minutes),
        sentPerSecond: Number(query.step),
      },
    ],
  }));
  fireEvent.press(
    await screen.findByRole('button', { name: 'Network, Receives 1.24 MB/s, sends 40 KB/s' }),
  );
  const said = async (name: string) =>
    (await screen.findByRole('slider', { name })).props['aria-valuetext'] as string;
  expect(await said('Network in the last day')).toMatch(/Received 1.44 KB\/s, Sent 5 B\/s$/);
  fireEvent.press(screen.getByRole('radio', { name: '7 days' }));
  await waitFor(async () =>
    expect(await said('Network in the last 7 days')).toMatch(/Received 10.1 KB\/s, Sent 30 B\/s$/),
  );
});

test('a computer that is away shows its last 7 days', async () => {
  await openComputer(false);
  expect(await screen.findByText('The last 7 days')).toBeOnTheScreen();
  expect(screen.queryByText('Running for')).toBeNull();
  fireEvent.press(screen.getByRole('button', { name: 'Memory' }));
  expect(await screen.findByText('Nothing is known of the last 7 days.')).toBeOnTheScreen();
});

test('the line knows where the computer was off, and what is no measure is not zero', () => {
  const at = (minute: number, more: Partial<VitalMinute>): VitalMinute => ({
    minute: new Date(minute * 60_000).toISOString(),
    ...more,
  });
  const line = lineOf('network', {
    from: new Date(0).toISOString(),
    until: new Date(600_000).toISOString(),
    step: 60_000,
    items: [
      at(1, { receivedPerSecond: 5, sentPerSecond: 2 }),
      at(2, { receivedPerSecond: 5 }),
      at(9, { receivedPerSecond: 0, sentPerSecond: 0 }),
    ],
  });
  expect(line.points.map(({ value }) => value)).toEqual([7, undefined, 0]);
  expect(line.longestStep).toBeLessThan(120_000);
});
