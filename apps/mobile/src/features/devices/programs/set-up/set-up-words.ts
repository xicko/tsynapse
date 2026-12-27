import { plural, t } from '@lingui/core/macro';
import type { RememberedComputer } from '@tsynapse/api';

import { kindOf, readText } from '../programs-words';
import type { Offer, Program } from './set-up-plan';

export function sourceText({ programs, readAt, gone }: RememberedComputer, now: number): string {
  const read = readText(programs, readAt, now);
  return gone ? [t`No longer on the tailnet.`, read].join(' ') : read;
}

export function explanationOf(entry: Program): string | undefined {
  const tap = entry.name.split('/').slice(0, 2).join('/');
  if (entry.name.includes('/')) return t`From ${tap}, not from Homebrew. It will be trusted.`;
  return kindOf(entry);
}

export function restOf({ there, unnumbered }: Offer): string | undefined {
  const names = unnumbered.join(', ');
  const lines = [
    plural(there, {
      0: '',
      one: '# program of this list is there already.',
      other: '# programs of this list are there already.',
    }),
    names && t`Install by hand, because the number in the App Store is not known: ${names}.`,
  ];
  return lines.filter(Boolean).join(' ') || undefined;
}

export const installLabel = (count: number) =>
  plural(count, {
    0: 'Nothing is chosen',
    one: 'Install # program',
    other: 'Install # programs',
  });
