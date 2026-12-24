import type { Device, WakeHelp } from '@tsynapse/api';

import { inOneLine, namesOf } from './names';

type Asleep = Pick<Device, 'wakeHelp'>;
type Named = Pick<Device, 'id' | 'displayName'>;

const whyNobodyCan: Readonly<Partial<Record<WakeHelp['chance'], string>>> = {
  'no-card': 'No network card of it is known',
  'no-node': 'No other computer is on that can wake it',
  'turned-off': 'Waking is turned off in the settings',
};

export function whyNobodyWakes({ wakeHelp }: Asleep): string | undefined {
  return wakeHelp && whyNobodyCan[wakeHelp.chance];
}

export function whoWakes({ wakeHelp }: Asleep, devices: readonly Named[]): string | undefined {
  if (!wakeHelp) return undefined;
  const nobody = whyNobodyCan[wakeHelp.chance];
  if (nobody) return nobody;
  const helpers = inOneLine(namesOf(wakeHelp.helpers, devices));
  if (wakeHelp.chance === 'likely') {
    return helpers ? `${helpers} will wake it` : 'A computer on its network will wake it';
  }
  return `No computer on its network is on. ${helpers || 'Another computer'} will try`;
}
