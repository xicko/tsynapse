import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { confirm } from '@tsynapse/ui';

import { actionNames, pictureOf, wakeWarnings, type PowerAction } from './power-words';
import { sentenceAbout, type Ends } from './what-ends';

type Question = {
  readonly device: Device;
  readonly action: PowerAction;
  readonly force: boolean;
};

const asksFirst: Readonly<Record<PowerAction, boolean>> = {
  sleep: true,
  'shut-down': true,
  restart: true,
  lock: false,
};

export function needsAYes({ action, force }: Question): boolean {
  return force || asksFirst[action];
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
  const label = force ? t`${name} anyway` : name;
  const parts = [sentenceAbout(action, ends), aboutPrograms(question), aboutWaking(question)];
  return confirm({
    title: `${label}: ${device.displayName}?`,
    message: parts.filter(Boolean).join(' '),
    confirmLabel: label,
    icon: pictureOf[action],
    destroys: true,
  });
}
