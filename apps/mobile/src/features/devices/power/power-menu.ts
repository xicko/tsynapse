import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { pictures, type MenuItem } from '@tsynapse/ui';

import { reasonAgainst } from './power-view';
import { actionNames, pictureOf, type PowerAction } from './power-words';
import type { ChangePower } from './use-power';

const order = ['lock', 'sleep', 'restart', 'shut-down'] as const satisfies readonly PowerAction[];

function powerItem(device: Device, action: PowerAction, change: ChangePower): MenuItem {
  return {
    name: action,
    label: actionNames[action],
    icon: pictures[pictureOf[action]],
    part: t`Power`,
    blocked: device.power && reasonAgainst(device.power, action),
    run: () => change(device, action),
  };
}

export function powerMenu(device: Device, change: ChangePower): readonly MenuItem[] {
  return order.map((action) => powerItem(device, action, change));
}

export function possiblePower(device: Device, change: ChangePower): readonly MenuItem[] {
  const { power, powerChange } = device;
  const actions = powerChange?.state === 'leaving' ? [] : (power?.actions ?? []);
  return order
    .filter((action) => actions.includes(action))
    .map((action) => powerItem(device, action, change));
}
