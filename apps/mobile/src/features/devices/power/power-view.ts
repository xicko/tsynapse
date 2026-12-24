import type { Device, Node, Power } from '@tsynapse/api';

import { sentence } from '@/features/nodes/capabilities';
import { clockOf } from '@/time/format-time';

import { macAddressOf } from '../mac-address';
import { whyNobodyWakes } from '../wake-help';
import { actionNames, failures, leavingNames, wakeHints, type LeavingAction } from './power-words';

type Shown = {
  readonly title: string;
  readonly detail?: string | undefined;
  readonly busy?: boolean;
  readonly disabled?: boolean;
};

export type FirstRow = Shown & { readonly does: 'sleep' | 'wake' };
export type RestRow = Shown & { readonly does: 'menu' | 'help' };
export type Notice = { readonly text: string; readonly anyway?: LeavingAction | undefined };

const waitsThere = 'A program there may be waiting for an answer, for example with unsaved work.';

const isLeaving = ({ powerChange }: Device) => powerChange?.state === 'leaving';

export function offersPower(device: Device, node: Node | undefined): boolean {
  return device.power !== undefined || node?.capabilities.includes('power') === true;
}

export function reasonAgainst(power: Power, action: Power['actions'][number]): string | undefined {
  if (power.actions.includes(action)) return undefined;
  return power.missing.find((missing) => missing.action === action)?.reason ?? 'Not possible here';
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
  return action === 'sleep' ? `Asleep since ${time}` : `Off since ${time}`;
}

function sleepRow(device: Device, allowed: boolean): FirstRow {
  const { power, powerChange } = device;
  const row = { does: 'sleep', title: actionNames.sleep } as const;
  if (isLeaving(device)) {
    if (powerChange?.action !== 'sleep') return { ...row, detail: 'It is leaving', disabled: true };
    return { ...row, title: leavingNames.sleep, detail: 'Waiting until it is gone', busy: true };
  }
  if (!allowed) return { ...row, detail: 'Not turned on there yet', disabled: true };
  if (!power) return { ...row, detail: 'Asking what it can do', disabled: true };
  if (!power.actions.includes('sleep')) {
    return { ...row, detail: 'Not possible on this computer', disabled: true };
  }
  return { ...row, detail: wakeHints[power.wakeUp] };
}

function wakeRow(device: Device, waking: boolean, helper: string | undefined): FirstRow {
  const row = { does: 'wake', title: 'Wake on LAN' } as const;
  if (waking)
    return { ...row, title: 'Waking…', detail: 'It can take up to 3 minutes', busy: true };
  if (!macAddressOf(device)) {
    return { ...row, detail: 'No network card of it is known', disabled: true };
  }
  if (isRestarting(device)) return { ...row, detail: 'It restarts now', disabled: true };
  const detail = [powerStateOf(device) ?? 'It is off', helper].filter(Boolean).join('. ');
  return { ...row, detail, disabled: whyNobodyWakes(device) !== undefined };
}

type Situation = {
  readonly allowed: boolean;
  readonly waking: boolean;
  readonly helper: string | undefined;
};

export function firstRowOf(device: Device, { allowed, waking, helper }: Situation): FirstRow {
  return device.online || device.current
    ? sleepRow(device, allowed)
    : wakeRow(device, waking, helper);
}

export function restRowOf(device: Device, allowed: boolean): RestRow {
  const { powerChange, online, power } = device;
  if (online && !allowed) return { does: 'help', title: 'Turn on sleep and shutdown' };
  const change = powerChange?.action === 'sleep' ? undefined : powerChange;
  if (change && (change.state === 'leaving' || isRestarting(device))) {
    return { does: 'menu', title: leavingNames[change.action], busy: true };
  }
  const disabled = !online || !power || isLeaving(device);
  return { does: 'menu', title: 'Shut down, restart or lock', disabled };
}

export function noticeOf(device: Device): Notice | undefined {
  const { displayName, power, powerChange } = device;
  const { action, state, reason, blocked, forced } = powerChange ?? {};
  const mayForce = power?.forces === true && action !== 'sleep' && forced !== true;
  const anyway = mayForce ? action : undefined;
  if (action && state === 'failed') {
    return {
      text: `${displayName} ${failures[action]}. ${sentence(reason ?? 'it gave no reason')}`,
      anyway: blocked ? anyway : undefined,
    };
  }
  if (action && state === 'stayed') {
    const why = action === 'sleep' ? 'Something there may keep it awake.' : waitsThere;
    return { text: `${displayName} is still on. ${why}`, anyway };
  }
  const against = device.online && power ? reasonAgainst(power, 'sleep') : undefined;
  return against ? { text: sentence(against) } : undefined;
}
