import type { FileArrival } from '@tsynapse/api';

import { dayName } from '@/time/format-time';

export type ArrivalDay = {
  readonly name: string;
  readonly arrivals: readonly FileArrival[];
};

export function arrivalsByDay(arrivals: readonly FileArrival[], now: number): ArrivalDay[] {
  const days = new Map<string, FileArrival[]>();
  const newestFirst = [...arrivals].sort(
    (one, other) => Date.parse(other.arrivedAt) - Date.parse(one.arrivedAt),
  );
  const seen = new Set<string>();
  for (const arrival of newestFirst) {
    const { group, senderId, recipientId } = arrival;
    if (group) {
      const key = [senderId, recipientId, group.key].join('/');
      if (seen.has(key)) continue;
      seen.add(key);
    }
    const name = dayName(arrival.arrivedAt, now);
    days.set(name, [...(days.get(name) ?? []), arrival]);
  }
  return [...days].map(([name, ofDay]) => ({ name, arrivals: ofDay }));
}
