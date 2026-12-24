import type { Device } from '@tsynapse/api';

type Named = Pick<Device, 'id' | 'displayName'>;

export function namesOf(ids: readonly string[], devices: readonly Named[]): readonly string[] {
  return ids.flatMap((id) => devices.find((device) => device.id === id)?.displayName ?? []);
}

export function inOneLine(names: readonly string[]): string {
  const [first = '', second, ...rest] = names;
  if (second === undefined) return first;
  return rest.length === 0
    ? `${first} and ${second}`
    : `${first} and ${names.length - 1} other computers`;
}
