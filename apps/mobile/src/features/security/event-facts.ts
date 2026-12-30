import { plural } from '@lingui/core/macro';
import type { SecurityEvent } from '@tsynapse/api';
import {
  BellOff,
  Bot,
  DoorOpen,
  EyeOff,
  KeyRound,
  ScanEye,
  ShieldAlert,
  ShieldQuestion,
  Smartphone,
  SquareTerminal,
  Tag,
  Waypoints,
  type X,
} from '@tamagui/lucide-icons';

import type { ItemGroup } from '@/queries/grouped-list';
import { clockOf, dayName } from '@/time/format-time';

const icons: Readonly<Record<string, typeof X>> = {
  'new-device': ShieldQuestion,
  'moved-name': Tag,
  'unknown-login': ShieldAlert,
  'tunnel-login': Waypoints,
  'failed-logins': ShieldAlert,
  'failed-logins-nearby': KeyRound,
  'failed-logins-outside': KeyRound,
  'known-login': DoorOpen,
  'terminal-opened': SquareTerminal,
  'phone-controlled': Smartphone,
  'agent-used': Bot,
  'screen-watched': ScanEye,
  'kind-turned-off': EyeOff,
  'kind-muted': BellOff,
};

export const iconOf = (kind: string) => icons[kind] ?? ShieldQuestion;

export function whenText({ count, lastAt }: Pick<SecurityEvent, 'count' | 'lastAt'>): string {
  const last = clockOf(new Date(lastAt));
  if (count === 1) return last;
  return plural(count, {
    one: `# time, the last at ${last}`,
    other: `# times, the last at ${last}`,
  });
}

export function daysOf<Item>(
  listed: readonly Item[],
  atOf: (item: Item) => string,
  now: number,
): ItemGroup<Item>[] {
  const days = new Map<string, Item[]>();
  for (const item of listed) {
    const day = dayName(atOf(item), now);
    days.set(day, [...(days.get(day) ?? []), item]);
  }
  return [...days].map(([label, items]) => ({ label, items }));
}
