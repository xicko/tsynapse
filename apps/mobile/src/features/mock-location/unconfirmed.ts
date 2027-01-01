import type { MockLocation, MockLocationNote } from '@tsynapse/api';

export const isConfirmed = ({ phoneRevision, revision }: MockLocation): boolean =>
  phoneRevision >= revision;

export function mayGoOn(
  { state, isConfirmed: isSure, mayLastUntil }: MockLocationNote,
  now: number,
): boolean {
  const isOver = state === 'stopped' || state === 'failed';
  return isOver && !isSure && Date.parse(mayLastUntil) > now;
}

export function isUnanswered(location: MockLocation, now: number): boolean {
  const { state, mayLastUntil } = location;
  return state === 'failed' && !isConfirmed(location) && Date.parse(mayLastUntil) > now;
}
