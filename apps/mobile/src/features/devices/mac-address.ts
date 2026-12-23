import type { Device, NetworkCard } from '@tsynapse/api';

const separators = /[\s:.-]/g;
const twelveDigits = /^[\da-f]{12}$/;

export function parseMacAddress(input: string): string | undefined {
  const digits = input.replace(separators, '').toLowerCase();
  if (!twelveDigits.test(digits)) return undefined;
  return digits.match(/../g)?.join(':');
}

type Addressed = Pick<Device, 'config' | 'networkCards'>;

export function macAddressOf({ config, networkCards }: Addressed): string | undefined {
  return config.macAddress ?? networkCards?.[0]?.macAddress;
}

function finderOf({ name, source }: NetworkCard): string {
  const card = name ? ` (${name})` : '';
  return source === 'neighbour'
    ? 'Found by another computer on its network'
    : `Reported by the computer${card}`;
}

export function originOfMacAddress({ config, networkCards }: Addressed): string | undefined {
  if (config.macAddress) return 'Typed by you';
  const [best] = networkCards ?? [];
  return best && finderOf(best);
}
