import type { Device } from '@tsynapse/api';
import { renderHook } from '@testing-library/react-native';
import type { ReactNode } from 'react';

import { HubSessionProvider } from '@/hub/hub-session';
import { createDevice } from '@/testing/device-fixture';
import { installFakeHub } from '@/testing/fake-hub';

import { useDeviceMenu } from './use-device-menu';

const hub = installFakeHub();
const withPort = { batterySyncEnabled: true, alertsEnabled: true, adbPort: 5555 };
const withMac = { batterySyncEnabled: true, alertsEnabled: true, macAddress: '02:00:00:00:00:01' };

function Session({ children }: { readonly children: ReactNode }) {
  return <HubSessionProvider hubUrl={hub.url}>{children}</HubSessionProvider>;
}

function menuOf(device: Partial<Device>) {
  const { result } = renderHook(() => useDeviceMenu(createDevice(device)), { wrapper: Session });
  return Object.fromEntries(
    result.current.map(({ label, blocked }) => [label, blocked ?? 'possible']),
  );
}

const ofTheHub = {
  Details: 'possible',
  'Copy IP': 'possible',
  'Copy name': 'possible',
  Rename: 'possible',
};
const always = { ...ofTheHub, 'Make a rule': 'possible' };

test('a phone with a port has a shell, but not while it is offline', () => {
  expect(menuOf({ config: withPort })).toEqual({ ...always, 'Phone control': 'possible' });
  expect(menuOf({ config: withPort, online: false })).toMatchObject({ 'Phone control': 'Offline' });
  expect(menuOf({})).toEqual(always);
});

test('a computer that sleeps can be waked, and one that is on says so', () => {
  const computer = { os: 'windows', config: withMac };
  expect(menuOf({ ...computer, online: false })).toMatchObject({
    Wake: 'possible',
    'Wake and open screen': 'possible',
  });
  expect(menuOf(computer)).toMatchObject({ Wake: 'It is on', 'Open screen': 'possible' });
  expect(menuOf({ os: 'windows' })).not.toHaveProperty('Wake');
  const wakeHelp = { chance: 'no-node', helpers: [] } as const;
  expect(menuOf({ ...computer, online: false, wakeHelp })).toMatchObject({
    Wake: 'No other computer is on that can wake it',
    'Open screen': 'Offline',
  });
});

test('the computer of the hub can be neither waked nor turned off', () => {
  const power: Device['power'] = {
    actions: ['sleep'],
    missing: [],
    forces: false,
    wakeUp: 'likely',
  };
  const computer = { os: 'linux', config: withMac, hostsHub: true };
  expect(menuOf({ ...computer, power })).toEqual(ofTheHub);
  expect(menuOf({ ...computer, online: false })).toEqual(ofTheHub);
});

test('a computer that is on and offers it can sleep instead of being waked', () => {
  const power = {
    actions: ['sleep', 'lock'],
    missing: [],
    forces: false,
    wakeUp: 'likely',
  } as const;
  const computer = { os: 'windows', config: withMac, power };
  const menu = menuOf(computer);
  expect(menu).toMatchObject({ Sleep: 'possible', Lock: 'possible' });
  expect(menu).not.toHaveProperty('Wake');
  expect(menu).not.toHaveProperty('Shut down');
  expect(Object.keys(menu).slice(-3)).toEqual(['Rename', 'Lock', 'Sleep']);
  const powerChange = {
    action: 'restart',
    forced: false,
    startedAt: '2026-01-02T03:04:05Z',
  } as const;
  expect(
    menuOf({ ...computer, powerChange: { ...powerChange, state: 'leaving' } }),
  ).not.toHaveProperty('Sleep');
  const gone = {
    ...computer,
    online: false,
    powerChange: { ...powerChange, state: 'gone' },
  } as const;
  expect(menuOf(gone)).toMatchObject({ Wake: 'It restarts now' });
});

test('a device whose key expired starts no rule, because nobody sees it go on', () => {
  expect(menuOf({ online: false, keyExpired: true })).not.toHaveProperty('Make a rule');
});
