import type { Device } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { actionNames, hubWarning, wakeWarnings, type PowerAction } from './power-words';
import { sentenceAbout, type Ends } from './what-ends';

type Question = {
  readonly device: Device;
  readonly action: PowerAction;
  readonly force: boolean;
};

export function needsAYes({ device, action, force }: Question): boolean {
  if (action === 'lock') return false;
  return force || action !== 'sleep' || device.hostsHub === true;
}

function aboutPrograms({ action, force }: Question): string | undefined {
  if (action === 'sleep') return undefined;
  return force
    ? 'Every program there is closed at once. Unsaved work in them is lost.'
    : 'A program with unsaved work may stop it.';
}

function aboutWaking({ device, action }: Question): string | undefined {
  if (action === 'restart' || !device.power) return undefined;
  return wakeWarnings[device.power.wakeUp];
}

export function agrees(question: Question, ends: Ends | undefined): Promise<boolean> {
  const { device, action, force } = question;
  const name = actionNames[action];
  const label = force ? `${name} anyway` : name;
  const parts = [
    device.hostsHub ? hubWarning : undefined,
    action === 'sleep' ? undefined : sentenceAbout(ends),
    aboutPrograms(question),
    aboutWaking(question),
  ];
  return confirm({
    title: `${label}: ${device.displayName}?`,
    message: parts.filter(Boolean).join(' '),
    confirmLabel: device.hostsHub ? `${label} with the hub` : label,
    destroys: force || device.hostsHub === true,
  });
}
