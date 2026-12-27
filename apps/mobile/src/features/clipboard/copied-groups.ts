import { t } from '@lingui/core/macro';
import type { Clip, PinnedClip } from '@tsynapse/api';

import type { ItemGroup } from '@/queries/grouped-list';
import { dayName } from '@/time/format-time';

import { isKept } from './clip-text';

export type CopiedEntry =
  | { readonly id: string; readonly pin: PinnedClip; readonly clip?: undefined }
  | { readonly id: string; readonly clip: Clip; readonly pin?: undefined };

export const entryOfPin = (pin: PinnedClip): CopiedEntry => ({ id: pin.id, pin });

export function entriesOf(
  pins: readonly PinnedClip[],
  clips: readonly Clip[],
  search: string,
  now: number,
): readonly CopiedEntry[] {
  const searched = search.toLowerCase();
  const pinned = new Set(pins.map(({ text }) => text));
  return [
    ...pins.filter(({ text }) => text.toLowerCase().includes(searched)).map(entryOfPin),
    ...clips
      .filter((clip) => isKept(clip, now) && !pinned.has(clip.text))
      .map((clip) => ({ id: clip.id, clip })),
  ];
}

export function groupsOf(entries: readonly CopiedEntry[], now: number): ItemGroup<CopiedEntry>[] {
  const groups = new Map<string, CopiedEntry[]>();
  for (const entry of entries) {
    const label = entry.clip ? dayName(entry.clip.copiedAt, now) : t`Pinned`;
    groups.set(label, [...(groups.get(label) ?? []), entry]);
  }
  return [...groups].map(([label, items]) => ({ label, items }));
}
