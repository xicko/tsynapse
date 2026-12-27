import { plural } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';

import { inAList } from '@/sentences/in-a-list';

type Named = Pick<Device, 'id' | 'displayName'>;

export function namesOf(ids: readonly string[], devices: readonly Named[]): readonly string[] {
  return ids.flatMap((id) => devices.find((device) => device.id === id)?.displayName ?? []);
}

export function inOneLine(names: readonly string[]): string {
  if (names.length < 3) return inAList(names);
  const [name = ''] = names;
  return plural(
    { count: names.length - 1 },
    { one: `${name} and # other computer`, other: `${name} and # other computers` },
  );
}
