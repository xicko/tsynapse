import { t } from '@lingui/core/macro';
import type { Clip, ClipPicture } from '@tsynapse/api';

import { formatBytes } from '@/features/files/file-facts';
import { spanUntil, timeInDay } from '@/time/format-time';

const shownCharacters = 400;
export const hiddenText = '••••••••';

export function previewOf(text: string): string {
  const shown = text.trim().slice(0, shownCharacters);
  return shown.replace(/\n\s*\n/g, '\n');
}

export const pictureLine = ({ sizeBytes }: ClipPicture) =>
  t`Picture, ${{ bytes: formatBytes(sizeBytes) }}`;

export function factsOf(clip: Clip, device: string, now: number): string {
  const { copiedAt, expiresAt, sensitive, picture } = clip;
  const end =
    sensitive || picture ? t`deleted in ${{ span: spanUntil(expiresAt, now) }}` : undefined;
  return [device, timeInDay(copiedAt, now), end].filter(Boolean).join(' · ');
}

export function isKept({ expiresAt }: Clip, now: number): boolean {
  return Date.parse(expiresAt) > now;
}
