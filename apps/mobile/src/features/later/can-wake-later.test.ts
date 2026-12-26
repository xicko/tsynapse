import type { Device } from '@tsynapse/api';

import { createDevice, wiredCard } from '@/testing/device-fixture';

import { canWakeLater } from './can-wake-later';

const networkCards = [wiredCard];
const phone = createDevice({ id: 'phone', current: true, ownerLogin: 'me@example.com' });
const may = (part: Partial<Device>, me: Partial<Device> = {}) => {
  const desk = createDevice({ id: 'desk', ownerLogin: 'me@example.com', networkCards, ...part });
  return canWakeLater([{ ...phone, ...me }, desk], 'desk');
};

test('a computer can be woken later whether it is on now or not', () => {
  expect(may({ online: true })).toBe(true);
  expect(may({ online: false, wakeHelp: { chance: 'no-node', helpers: [] } })).toBe(true);
  expect(may({ ownerLogin: 'Me@Example.com' })).toBe(true);
  expect(may({ ownerLogin: undefined, tags: ['tag:server'] })).toBe(true);
});

test('nothing is offered for a computer that would not be woken', () => {
  expect(may({ networkCards: [] })).toBe(false);
  expect(may({ hostsHub: true })).toBe(false);
  expect(may({ belongsToOther: true })).toBe(false);
  expect(may({ ownerLogin: 'you@example.com' })).toBe(false);
  expect(may({ wakeHelp: { chance: 'turned-off', helpers: [] } })).toBe(false);
  expect(canWakeLater([phone], 'desk')).toBe(false);
  expect(canWakeLater([phone], undefined)).toBe(false);
});
