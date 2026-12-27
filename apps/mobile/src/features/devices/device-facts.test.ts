import { createDevice } from '@/testing/device-fixture';

import {
  adbAddress,
  originOfFoundPort,
  isAndroid,
  isComputer,
  kindOf,
  mainAddress,
  ownerOf,
  summaryOf,
  systemOf,
} from './device-facts';

test.each([
  ['android', true, false],
  ['Android', true, false],
  ['iOS', false, false],
  ['tvOS', false, false],
  ['windows', false, true],
  ['macOS', false, true],
  ['linux', false, true],
  ['', false, false],
])('%s is a phone or a computer', (os, android, computer) => {
  expect(isAndroid({ os })).toBe(android);
  expect(isComputer({ os })).toBe(computer);
});

test.each([
  ['android', undefined, 'phone', 'Android'],
  ['iOS', undefined, 'phone', 'iOS'],
  ['darwin', undefined, 'unknown', 'macOS'],
  ['freebsd', undefined, 'unknown', 'freebsd'],
  ['android', { kind: 'tablet', system: 'Android 16' }, 'tablet', 'Android 16'],
  ['linux', { kind: 'unknown' }, 'unknown', 'Linux'],
  ['macOS', { kind: 'laptop', system: 'macOS 12.7.6' }, 'laptop', 'macOS 12.7.6'],
] as const)('%s that says %j is a %s with %s', (os, facts, kind, system) => {
  const device = createDevice({ os, ...(facts ? { facts } : {}) });
  expect(kindOf(device)).toBe(kind);
  expect(systemOf(device)).toBe(system);
});

test('the main address is the IPv4 one when there is one', () => {
  expect(mainAddress({ addresses: ['2001:db8::1', '192.0.2.1'] })).toBe('192.0.2.1');
  expect(mainAddress({ addresses: ['2001:db8::1'] })).toBe('2001:db8::1');
  expect(mainAddress({ addresses: [] })).toBeUndefined();
});

test('a typed ADB port wins over the one that was found', () => {
  const foundAdbPort = {
    port: 40_123,
    source: 'device' as const,
    wirelessDebugging: true,
    foundAt: '2026-01-02T03:04:05Z',
  };
  expect(adbAddress(createDevice({ foundAdbPort }))).toBe('192.0.2.10:40123');
  expect(adbAddress(createDevice({ foundAdbPort, config: { adbPort: 5555 } }))).toBe(
    '192.0.2.10:5555',
  );
  expect(originOfFoundPort(foundAdbPort)).toContain('has to be paired');
  expect(originOfFoundPort({ ...foundAdbPort, wirelessDebugging: false })).toBe(
    'Reported by the phone',
  );
  expect(originOfFoundPort({ ...foundAdbPort, source: 'hub' })).toContain('it answers');
});

test('the ADB address needs both an address and a port', () => {
  const config = { adbPort: 5555 };
  expect(adbAddress(createDevice({ config }))).toBe('192.0.2.10:5555');
  expect(adbAddress(createDevice({ config, addresses: ['2001:db8::1'] }))).toBe(
    '[2001:db8::1]:5555',
  );
  expect(adbAddress(createDevice({ config, addresses: [] }))).toBeUndefined();
  expect(adbAddress(createDevice())).toBeUndefined();
});

test('a tagged device shows its tags instead of an owner', () => {
  expect(ownerOf({ ownerLogin: 'someone@example.com', tags: [] })).toBe('someone@example.com');
  expect(ownerOf({ tags: ['tag:server', 'tag:home'] })).toBe('tag:server, tag:home');
  expect(ownerOf({ tags: [] })).toBe('No owner');
});

test('the summary for a screen reader says what the colours show', () => {
  const battery = { level: 12, charging: true, measuredAt: '2026-01-10T12:00:00Z' };
  expect(summaryOf(createDevice({ battery }))).toBe('phone, online, battery 12%, charging');
  expect(summaryOf(createDevice({ battery: { ...battery, holding: true } }))).toBe(
    'phone, online, battery 12%, held, plugged in',
  );
  expect(summaryOf(createDevice({ online: false }))).toBe('phone, offline');
  expect(summaryOf(createDevice({ inUseSince: '2026-01-10T12:00:00Z' }))).toBe(
    'phone, online, in use now',
  );
});
