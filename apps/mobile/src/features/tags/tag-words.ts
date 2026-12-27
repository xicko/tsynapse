import type { Tag } from '@tsynapse/api';
import type { StickerResult } from 'tsynapse-native';

import { timeAgo } from '@/time/format-time';

export type ActionKind = Extract<Tag['action']['kind'], 'wake' | 'run-job' | 'start-rules'>;
export type TargetKind = Exclude<ActionKind, 'start-rules'>;

const deeds: Readonly<Record<string, { readonly does: string; readonly gone: string }>> = {
  wake: { does: 'Wakes', gone: 'Its computer is gone' },
  'run-job': { does: 'Runs', gone: 'Its job is gone' },
  'start-rules': { does: 'Starts', gone: 'Starts its rules' },
};

export function deedOf({ action, targetName }: Pick<Tag, 'action' | 'targetName'>): string {
  const deed = deeds[action.kind];
  if (!deed) return 'Update this app to see what it does';
  return targetName ? `${deed.does} ${targetName}` : deed.gone;
}

export const isGone = ({ targetName }: Pick<Tag, 'targetName'>) => targetName === undefined;

export function lastTapOf({ lastTappedAt }: Pick<Tag, 'lastTappedAt'>, now: number): string {
  return lastTappedAt ? `tapped ${timeAgo(lastTappedAt, now)}` : 'never tapped';
}

export function usualName(kind: TargetKind, targetName: string): string {
  return kind === 'wake' ? `Wake ${targetName}` : targetName;
}

type Trouble = Exclude<StickerResult, 'done' | 'holds-tag' | 'holds-other'>;

export const troubles: Readonly<Record<Trouble | 'failed', string>> = {
  'read-only': 'This sticker is locked, so nothing can be written on it. Take another one.',
  'too-small': 'This sticker is too small. Take one of the kind NTAG213, NTAG215 or NTAG216.',
  unusable: 'This tag cannot be used. Take one of the kind NTAG213, NTAG215 or NTAG216.',
  failed: 'Android did not let the app write. Cancel and try again.',
  moved: 'That was too short. Hold the phone still on the sticker.',
};
