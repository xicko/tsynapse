import type { DeliveryTarget } from '@tsynapse/api';

import { deliveryText } from './delivery-text';

const startedAt = '2026-01-02T03:04:05Z';
const later = Date.parse(startedAt) + 60_000;
const names: Record<string, string> = { n1: 'Pixel', n2: 'Tablet' };
const nameOf = (deviceId: string) => names[deviceId] ?? 'Removed device';
const to = (deviceId: string, state: DeliveryTarget['state']): DeliveryTarget =>
  deviceId ? { provider: 'fcm', deviceId, state } : { provider: 'ntfy', state };
const textOf = (targets: readonly DeliveryTarget[], now = later) =>
  deliveryText({ startedAt, delivery: { targets } }, nameOf, now);

test.each([
  [[], 'No phone is set up for messages'],
  [[to('n1', 'sent')], 'Sent to 1 device'],
  [[to('', 'sent')], 'Sent to ntfy'],
  [[to('', 'sent'), to('n1', 'sent'), to('n2', 'sent')], 'Sent to 2 devices and ntfy'],
  [[to('n1', 'waiting'), to('n2', 'sent')], 'Sent to 1 device · Waits for Pixel'],
  [[to('n1', 'dropped'), to('n9', 'dropped')], 'Not sent to Pixel and Removed device'],
  [
    ['n1', 'n2', 'n3', 'n4', 'n5'].map((deviceId) => to(deviceId, 'waiting')),
    'Waits for Pixel, Tablet, Removed device and 2 more',
  ],
])('%j is told as %s', (targets, text) => {
  expect(textOf(targets)).toBe(text);
});

test('names nobody in the first seconds, and nothing for a run without a message', () => {
  const targets = [to('n1', 'waiting'), to('n2', 'sent')];
  expect(textOf(targets, Date.parse(startedAt) + 1_000)).toBe('Sending…');
  expect(deliveryText({ startedAt }, nameOf, later)).toBeUndefined();
});
