import { t } from '@lingui/core/macro';
import type { Device, Node, Power } from '@tsynapse/api';

import { sentence } from '@/features/nodes/capabilities';
import { clockOf } from '@/time/format-time';

import { macAddressOf } from '../mac-address';
import { whyNobodyWakes } from '../wake-help';
import { failures, leavingNames, wakeHints, type LeavingAction } from './power-words';

export type PowerRow = {
  readonly title: string;
  readonly detail?: string | undefined;
  readonly busy?: boolean;
  readonly disabled?: boolean;
};

export type Notice = { readonly text: string; readonly anyway?: LeavingAction | undefined };

const waitsThere = t`A program there may be waiting for an answer, for example with unsaved work.`;

const isLeaving = ({ powerChange }: Device) => powerChange?.state === 'leaving';

export function offersPower(device: Device, node: Node | undefined): boolean {
  return device.power !== undefined || node?.capabilities.includes('power') === true;
}

export function reasonAgainst(power: Power, action: Power['actions'][number]): string | undefined {
  if (power.actions.includes(action)) return undefined;
  return power.missing.find((missing) => missing.action === action)?.reason ?? t`Not possible here`;
}

export function isRestarting({ powerChange }: Device): boolean {
  return powerChange?.state === 'gone' && powerChange.action === 'restart';
}

export function powerStateOf(device: Device): string | undefined {
  const { powerChange } = device;
  if (!powerChange) return undefined;
  const { action, state, startedAt } = powerChange;
  if (state === 'leaving' || isRestarting(device)) return leavingNames[action];
  if (state !== 'gone') return undefined;
  const time = clockOf(new Date(startedAt));
  return action === 'sleep' ? t`Asleep since ${time}` : t`Off since ${time}`;
}

export function wakeRowOf(device: Device, waking: boolean, helper: string | undefined): PowerRow {
  const row = { title: t`Wake on LAN` };
  if (device.online || device.current) {
    const hint = device.power && wakeHints[device.power.wakeUp];
    return {
      ...row,
      detail: [t`The computer is on`, hint].filter(Boolean).join('. '),
      disabled: true,
    };
  }
  if (waking)
    return { ...row, title: t`Waking…`, detail: t`It can take up to 3 minutes`, busy: true };
  if (!macAddressOf(device)) {
    return { ...row, detail: t`No network card of it is known`, disabled: true };
  }
  if (isRestarting(device)) return { ...row, detail: t`It restarts now`, disabled: true };
  const detail = [powerStateOf(device) ?? t`It is off`, helper].filter(Boolean).join('. ');
  return { ...row, detail, disabled: whyNobodyWakes(device) !== undefined };
}

export function powerRowOf(device: Device): PowerRow {
  const { powerChange, online, power } = device;
  if (powerChange && (isLeaving(device) || isRestarting(device))) {
    return { title: leavingNames[powerChange.action], busy: true };
  }
  const detail = online && !power ? t`Asking what it can do` : t`Or restart or lock it`;
  const disabled = !online || !power;
  return { title: t`Sleep or shut down`, detail, disabled };
}

export function noticeOf(device: Device): Notice | undefined {
  const { displayName, power, powerChange } = device;
  const { action, state, reason, blocked, forced } = powerChange ?? {};
  const mayForce = power?.forces === true && action !== 'sleep' && forced !== true;
  const anyway = mayForce ? action : undefined;
  if (action && state === 'failed') {
    return {
      text: `${failures[action](displayName)}. ${sentence(reason ?? t`it gave no reason`)}`,
      anyway: blocked ? anyway : undefined,
    };
  }
  if (action && state === 'stayed') {
    const why = action === 'sleep' ? t`Something there may keep it awake.` : waitsThere;
    return { text: t`${displayName} is still on. ${why}`, anyway };
  }
  return undefined;
}
