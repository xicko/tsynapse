import type { Device, FoundAdbPort } from '@tsynapse/api';

const phones = new Set(['android', 'ios', 'tvos']);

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
