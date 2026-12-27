import type { Device } from '@tsynapse/api';
import { Lock, Moon, Power, RotateCw } from '@tamagui/lucide-icons';
import type { MenuItem } from '@tsynapse/ui';

import { reasonAgainst } from './power-view';
import { actionNames, type PowerAction } from './power-words';
import type { ChangePower } from './use-power';

const order = ['lock', 'sleep', 'restart', 'shut-down'] as const satisfies readonly PowerAction[];
const pictures = { sleep: Moon, 'shut-down': Power, restart: RotateCw, lock: Lock } as const;

function powerItem(device: Device, action: PowerAction, change: ChangePower): MenuItem {
  return {
    name: action,
    label: actionNames[action],
    icon: pictures[action],
    part: 'Power',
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
