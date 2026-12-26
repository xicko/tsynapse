import type { RememberedComputer } from '@tsynapse/api';

import { timeAgo } from '@/time/format-time';

import { kindOf } from '../programs-words';
import type { Offer, Program } from './set-up-plan';

const programs = (count: number) => (count === 1 ? '1 program' : `${count} programs`);

export function sourceText(
  { programs: count, readAt, gone }: RememberedComputer,
  now: number,
): string {
  const read = `${programs(count)}, read ${timeAgo(readAt, now)}`;
  return gone ? `No longer on the tailnet. ${read}` : read;
}

export function explanationOf(entry: Program): string | undefined {
  const tap = entry.name.split('/').slice(0, 2).join('/');
  if (entry.name.includes('/')) return `From ${tap}, not from Homebrew. It will be trusted.`;
  return kindOf(entry);
}

export function restOf({ there, unnumbered }: Offer): string | undefined {
  const lines = [
    there > 0 ? `${programs(there)} of this list ${there === 1 ? 'is' : 'are'} there already.` : '',
    unnumbered.length > 0
      ? `Get by hand, because the number in the App Store is not known: ${unnumbered.join(', ')}.`
      : '',
  ];
  return lines.filter(Boolean).join(' ') || undefined;
}

export const installLabel = (count: number) =>
  count === 0 ? 'Nothing is chosen' : `Install ${programs(count)}`;
