import { t } from '@lingui/core/macro';
import type { Device, DeviceFacts, FoundAdbPort } from '@tsynapse/api';

import { sinceTime } from '@/time/format-time';

const phones = new Set(['android', 'ios', 'tvos']);

const usualSpelling: Readonly<Record<string, string>> = {
  android: 'Android',
  ios: 'iOS',
  tvos: 'tvOS',
  macos: 'macOS',
  darwin: 'macOS',
  linux: 'Linux',
  windows: 'Windows',
};

type Described = Pick<Device, 'os' | 'facts'>;

export type DeviceKind = DeviceFacts['kind'];

export function systemOf({ os, facts }: Described): string {
  return facts?.system ?? usualSpelling[os.toLowerCase()] ?? os;
}

export function kindOf({ os, facts }: Described): DeviceKind {
  if (facts && facts.kind !== 'unknown') return facts.kind;
  return phones.has(os.toLowerCase()) ? 'phone' : 'unknown';
}

export function isAndroid({ os }: Pick<Device, 'os'>): boolean {
  return os.toLowerCase() === 'android';
}

export function isComputer({ os }: Pick<Device, 'os'>): boolean {
  return os !== '' && !phones.has(os.toLowerCase());
}

const carried: ReadonlySet<DeviceKind> = new Set(['phone', 'tablet', 'laptop']);

export function hasBattery(device: Pick<Device, 'battery' | 'facts' | 'os'>): boolean {
  return device.battery !== undefined || carried.has(kindOf(device));
}

export function tailnetNameOf({ name }: Pick<Device, 'name'>): string {
  return name.split('.')[0] || name;
}

export function mainAddress({ addresses }: Pick<Device, 'addresses'>): string | undefined {
  return addresses.find((address) => address.includes('.')) ?? addresses[0];
}

export function addressBeside(
  hubAddress: string,
  { addresses }: Pick<Device, 'addresses'>,
): string | undefined {
  const overIPv6 = hubAddress.includes('[');
  const sameKind = addresses.find((address) => address.includes(':') === overIPv6);
  return sameKind ?? mainAddress({ addresses });
}

type WithAdb = Pick<Device, 'config' | 'foundAdbPort'>;

export function adbPortOf({ config, foundAdbPort }: WithAdb): number | undefined {
  return config.adbPort ?? foundAdbPort?.port;
}

export function originOfFoundPort({ source, wirelessDebugging }: FoundAdbPort): string {
  if (source === 'hub') return t`The hub found it, because it answers`;
  return wirelessDebugging
    ? t`Reported by the phone, from Wireless debugging. A computer has to be paired there once`
    : t`Reported by the phone`;
}

export function adbAddress(device: WithAdb & Pick<Device, 'addresses'>): string | undefined {
  const address = mainAddress(device);
  const adbPort = adbPortOf(device);
  if (address === undefined || adbPort === undefined) return undefined;
  return address.includes(':') ? `[${address}]:${adbPort}` : `${address}:${adbPort}`;
}

export const takesControl = (
  device: WithAdb & Pick<Device, 'addresses' | 'wirelessDebuggingIsOff'>,
): boolean => adbAddress(device) !== undefined || device.wirelessDebuggingIsOff === true;

export function debuggingProblem({
  wirelessDebuggingIsOff,
  wirelessDebuggingMayBeOn,
}: Pick<Device, 'wirelessDebuggingIsOff' | 'wirelessDebuggingMayBeOn'>): string | undefined {
  if (!wirelessDebuggingIsOff) return undefined;
  return wirelessDebuggingMayBeOn
    ? t`Wireless debugging seems to be off`
    : t`Wireless debugging is off`;
}

export function adbPortDetail(
  device: WithAdb & Pick<Device, 'addresses'>,
  now: number,
): string | undefined {
  const port = adbPortOf(device);
  if (port === undefined || adbAddress(device) === undefined) return undefined;
  const { config, foundAdbPort: found } = device;
  if (config.adbPort !== undefined || !found) return t`${port}, typed by you`;
  const since = sinceTime(found.foundAt, now);
  if (found.source === 'hub') return t`${port}, found by the hub, open since ${since}`;
  return found.wirelessDebugging
    ? t`${port}, from Wireless debugging since ${since}`
    : t`${port}, reported by the phone since ${since}`;
}

export function ownerOf({ ownerLogin, tags }: Pick<Device, 'ownerLogin' | 'tags'>): string {
  return ownerLogin || tags.join(', ') || t`No owner`;
}

export const inUseNow = t`In use now`;

export function summaryOf({ displayName, online, battery, hostsHub, inUseSince }: Device): string {
  const facts = [displayName, online ? t`online` : t`offline`];
  if (inUseSince) facts.push(t`in use now`);
  if (hostsHub) facts.push(t`runs the hub`);
  if (battery) facts.push(t`battery ${{ level: battery.level }}%`);
  if (battery?.holding) facts.push(t`held, plugged in`);
  else if (battery?.charging) facts.push(t`charging`);
  return facts.join(', ');
}
