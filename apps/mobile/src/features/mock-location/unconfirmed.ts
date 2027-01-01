import type { MockLocation, MockLocationNote } from '@tsynapse/api';

export const isConfirmed = ({ phoneRevision, revision }: MockLocation): boolean =>
  phoneRevision >= revision;

export function mayGoOn(
  { state, isConfirmed: isSure, mayLastUntil }: MockLocationNote,
  now: number,
): boolean {
  return state === 'stopped' && !isSure && Date.parse(mayLastUntil) > now;
}
