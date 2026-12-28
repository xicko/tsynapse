import { t } from '@lingui/core/macro';
import type { Tag } from '@tsynapse/api';
import type { StickerResult } from 'tsynapse-native';

import { timeAgo } from '@/time/format-time';

export type ActionKind = Extract<Tag['action']['kind'], 'wake' | 'run-job' | 'start-rules'>;
export type TargetKind = Exclude<ActionKind, 'start-rules'>;

type Deed = { readonly does: (target: string) => string; readonly gone: string };

const startsRules = t`Starts its rules`;

const deeds: Readonly<Record<string, Deed>> = {
  wake: { does: (target) => t`Wakes ${target}`, gone: t`Its computer was removed` },
  'run-job': { does: (target) => t`Runs ${target}`, gone: t`Its job was deleted` },
  'start-rules': { does: () => startsRules, gone: startsRules },
};

export function deedOf({ action, targetName }: Pick<Tag, 'action' | 'targetName'>): string {
  const deed = deeds[action.kind];
  if (!deed) return t`Update this app to see what it does`;
  return targetName ? deed.does(targetName) : deed.gone;
}

export const isGone = ({ targetName }: Pick<Tag, 'targetName'>) => targetName === undefined;

export function lastTapOf({ lastTappedAt }: Pick<Tag, 'lastTappedAt'>, now: number): string {
  return lastTappedAt ? t`tapped ${{ ago: timeAgo(lastTappedAt, now) }}` : t`never tapped`;
}

export const nameForRules = t`Sticker`;

export function usualName(kind: TargetKind, targetName: string): string {
  return kind === 'wake' ? t`Wake ${{ device: targetName }}` : targetName;
}

type Trouble = Exclude<StickerResult, 'done' | 'holds-tag' | 'holds-other'>;

export const troubles: Readonly<Record<Trouble | 'failed', string>> = {
  'read-only': t`This sticker is locked, so nothing can be written on it. Take another one.`,
  'too-small': t`This sticker is too small. Take one of the kind NTAG213, NTAG215 or NTAG216.`,
  unusable: t`This tag cannot be used. Take one of the kind NTAG213, NTAG215 or NTAG216.`,
  failed: t`Android did not let the app write. Cancel and try again.`,
  moved: t`That was too short. Hold the phone still on the sticker.`,
};
