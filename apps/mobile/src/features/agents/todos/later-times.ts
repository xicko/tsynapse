import { t } from '@lingui/core/macro';
import { atClock, dateText, momentWords } from '@/features/later/moments';
import { clockOf } from '@/time/format-time';

const smallHours = 5;
const evening = 18;

export type LaterTime = { readonly name: string; readonly label: string; readonly at: Date };

export const momentText = (time: Date): string => `${dateText(time)}T${clockOf(time)}`;

export function laterTimes(now: number): readonly LaterTime[] {
  const hour = new Date(now).getHours();
  const isEarly = hour < smallHours;
  const tonight = atClock(now, 0, 20, 0);
  const morning = atClock(now, isEarly ? 0 : 1, 8, 0);
  return [
    ...(hour < evening ? [{ name: 'tonight', label: momentWords(tonight, now), at: tonight }] : []),
    { name: 'morning', label: momentWords(morning, now), at: morning },
    { name: 'week', label: t`In a week`, at: atClock(now, 7, 8, 0) },
  ];
}
