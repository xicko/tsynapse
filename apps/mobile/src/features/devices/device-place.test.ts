import type { Connection } from '@tsynapse/api';

import { createDevice } from '@/testing/device-fixture';

import { besideOf, homeChoiceOf, placeName, wayTo } from './device-place';

const at = (id: string, place?: string) =>
  createDevice({
    id,
    ...(place
      ? { place: { id: place, address: '192.168.7.2', seenAt: '2026-01-02T03:04:05Z' } }
      : {}),
  });

test('only devices at the same place are beside a device', () => {
  const devices = [at('desk', 'home'), at('phone', 'home'), at('server', 'office'), at('tablet')];
  expect(besideOf(at('desk', 'home'), devices)).toEqual(['phone']);
  expect(besideOf(at('server', 'office'), devices)).toEqual([]);
  expect(besideOf(at('tablet'), devices)).toEqual([]);
});

test.each<[Connection | undefined, string | undefined]>([
  [{ way: 'direct', relay: 'nyc' }, 'Direct'],
  [{ way: 'relay', relay: 'nyc' }, 'Through the relay nyc'],
  [{ way: 'relay' }, 'Through a relay'],
  [{ way: 'peer-relay', relay: 'nyc' }, 'Through another of your devices'],
  [{ way: 'idle', relay: 'nyc' }, 'Idle, nearest relay nyc'],
  [{ way: 'idle' }, 'Idle'],
  [undefined, undefined],
])('%j reads as %s', (connection, text) => {
  expect(wayTo(connection ? { connection } : {})).toBe(text);
});

test.each([
  [{ isHome: true }, 'Home', 'automatic'],
  [{ isHome: true, homeChosen: true, name: 'The flat' }, 'The flat (home)', 'yes'],
  [{ isHome: false, homeChosen: true }, 'Not home', 'no'],
  [{ isHome: false, name: 'Office' }, 'Office', 'automatic'],
  [{}, undefined, 'automatic'],
])('the place %j is called %s', (place, name, choice) => {
  expect(placeName(place)).toBe(name);
  expect(homeChoiceOf(place)).toBe(choice);
});
