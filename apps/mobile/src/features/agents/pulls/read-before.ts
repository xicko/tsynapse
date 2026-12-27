import { useState } from 'react';

import { clockTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

export const stillNew = 30_000;

export function useTimeOfOld(updatedAt: number): string | undefined {
  const now = useNow();
  const [openedAt] = useState(() => Date.now());
  return updatedAt < openedAt - stillNew ? `as of ${clockTime(updatedAt, now)}` : undefined;
}
