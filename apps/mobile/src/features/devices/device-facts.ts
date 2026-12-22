import type { Device } from '@tsynapse/api';

const minute = 60_000;
const phones = new Set(['android', 'ios', 'tvos']);

export function formatAgo(time: string | undefined, now: number): string {
  if (time === undefined) return 'Never';
  const minutes = Math.floor((now - Date.parse(time)) / minute);
  if (Number.isNaN(minutes)) return 'Unknown';
  if (minutes < 1) return 'Just now';
  if (minutes < 60) return `${minutes}m ago`;
  const hours = Math.floor(minutes / 60);
  if (hours < 24) return `${hours}h ago`;
  return `${Math.floor(hours / 24)}d ago`;
}

export function isAndroid({ os }: Pick<Device, 'os'>): boolean {
  return os.toLowerCase() === 'android';
}

export function isComputer({ os }: Pick<Device, 'os'>): boolean {
  return os !== '' && !phones.has(os.toLowerCase());
}

export function mainAddress({ addresses }: Pick<Device, 'addresses'>): string | undefined {
  return addresses.find((address) => address.includes('.')) ?? addresses[0];
}

export function adbAddress(device: Pick<Device, 'addresses' | 'config'>): string | undefined {
  const address = mainAddress(device);
  const { adbPort } = device.config;
  if (address === undefined || adbPort === undefined) return undefined;
  return address.includes(':') ? `[${address}]:${adbPort}` : `${address}:${adbPort}`;
}

export function ownerOf({ ownerLogin, tags }: Pick<Device, 'ownerLogin' | 'tags'>): string {
  return ownerLogin || tags.join(', ') || 'No owner';
}

export function summaryOf({ displayName, online, battery }: Device): string {
  const facts = [displayName, online ? 'online' : 'offline'];
  if (battery) facts.push(`battery ${battery.level}%`);
  if (battery?.charging) facts.push('charging');
  return facts.join(', ');
}
