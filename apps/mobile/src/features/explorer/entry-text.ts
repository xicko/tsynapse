import { t } from '@lingui/core/macro';

import { clockOrDay } from '@/time/format-time';
import { useClock } from '@/time/use-now';

import { formatBytes } from '../files/file-facts';

import type { Entry } from './provider';

export function sizeOf({ kind, leadsTo, sizeBytes }: Entry): string | undefined {
  if (kind === 'link' && leadsTo === 'nothing') return t`Leads nowhere`;
  return sizeBytes === undefined ? undefined : formatBytes(sizeBytes);
}

export function useFactsOf(entry: Entry): string {
  const { changedAt } = entry;
  const changed = useClock((now) => changedAt && clockOrDay(changedAt, now));
  return [sizeOf(entry), changed].filter(Boolean).join(' · ');
}
