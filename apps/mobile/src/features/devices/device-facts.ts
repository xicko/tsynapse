import type { Device, FoundAdbPort } from '@tsynapse/api';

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

type WithAdb = Pick<Device, 'config' | 'foundAdbPort'>;

export function adbPortOf({ config, foundAdbPort }: WithAdb): number | undefined {
  return config.adbPort ?? foundAdbPort?.port;
}

export function originOfFoundPort({ source, wirelessDebugging }: FoundAdbPort): string {
  if (source === 'hub') return 'The hub found it, because it answers';
  return wirelessDebugging
    ? 'Reported by the phone, from Wireless debugging. A computer has to be paired there once'
    : 'Reported by the phone';
}

export function adbAddress(device: WithAdb & Pick<Device, 'addresses'>): string | undefined {
  const address = mainAddress(device);
  const adbPort = adbPortOf(device);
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
