import type { Device, WakeHelp } from '@tsynapse/api';

import { timeAgo } from '@/time/format-time';

import { inOneLine, namesOf } from './names';

type Asleep = Pick<Device, 'displayName' | 'wakeHelp'>;
type Named = Pick<Device, 'id' | 'displayName'>;

const whyNobodyCan: Readonly<Partial<Record<WakeHelp['chance'], string>>> = {
  'no-card': 'No network card of it is known',
  'no-node': 'No other computer is on that can wake it',
  'turned-off': 'Waking is turned off in the settings',
};

export function whyNobodyWakes({ wakeHelp }: Pick<Asleep, 'wakeHelp'>): string | undefined {
  return wakeHelp && whyNobodyCan[wakeHelp.chance];
}

export function whoIsMissing(
  { displayName, wakeHelp }: Asleep,
  devices: readonly Named[],
  now: number,
): string | undefined {
  const last = wakeHelp?.lastBeside;
  const [name] = last ? namesOf([last.deviceId], devices) : [];
  if (!last || !name) return undefined;
  if (last.stillThere) {
    return `${name} is on in the network of ${displayName}, but tsyn node does not answer there`;
  }
  const seen = `Last seen there: ${name}, ${timeAgo(last.seenAt, now)}`;
  return `No computer in the network of ${displayName} is on. ${seen}`;
}

export function whoWakes(
  device: Asleep,
  devices: readonly Named[],
  now: number,
): string | undefined {
  const { wakeHelp, displayName } = device;
  if (!wakeHelp) return undefined;
  const missing = whoIsMissing(device, devices, now);
  const nobody = whyNobodyCan[wakeHelp.chance];
  if (nobody) return missing ?? nobody;
  const helpers = inOneLine(namesOf(wakeHelp.helpers, devices));
  if (wakeHelp.chance === 'likely') {
    return helpers ? `${helpers} will wake it` : 'A computer on its network will wake it';
  }
  const empty = missing ?? `No computer in the network of ${displayName} is on`;
  return `${empty}. ${helpers || 'Another computer'} will try`;
}
