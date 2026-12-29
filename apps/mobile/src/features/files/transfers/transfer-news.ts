import { plural, t } from '@lingui/core/macro';
import { percentOf } from '../file-facts';
import { needsHelp } from './group-text';
import { hasProblem, isRunning, type Transfer } from './transfer';

export type FilesTabName = 'files' | 'browse' | 'arrived' | 'sent' | 'folders';

export type News = {
  readonly tab: Extract<FilesTabName, 'arrived' | 'sent'>;
  readonly kind: 'problem' | 'moving' | 'paused' | 'arrived';
  readonly text: string;
};

const tabOf = ({ record }: Transfer) => (record.kind === 'upload' ? 'sent' : 'arrived');

function percentDone(transfers: readonly Transfer[]): number {
  const sum = (field: 'doneBytes' | 'sizeBytes') =>
    transfers.reduce((total, { record }) => total + record[field], 0);
  return percentOf(sum('doneBytes'), sum('sizeBytes'));
}

function pausedText(name: string, count: number, percent: number): string {
  return count === 1
    ? t`Paused: ${name}, ${percent}%`
    : plural(count, {
        one: `Paused: # file, ${percent}%`,
        other: `Paused: # files, ${percent}%`,
      });
}

function sendingText(name: string, count: number, percent: number): string {
  return count === 1
    ? t`Sending ${name}, ${percent}%`
    : plural(count, {
        one: `Sending # file, ${percent}%`,
        other: `Sending # files, ${percent}%`,
      });
}

function fetchingText(name: string, count: number, percent: number): string {
  return count === 1
    ? t`Fetching ${name}, ${percent}%`
    : plural(count, {
        one: `Fetching # file, ${percent}%`,
        other: `Fetching # files, ${percent}%`,
      });
}

export const underWay = (transfers: readonly Transfer[]) =>
  transfers.filter((transfer) => hasProblem(transfer) || isRunning(transfer));

export function newsOf(transfers: readonly Transfer[], newArrivals: number): News | undefined {
  const stuck = transfers.filter(hasProblem);
  const [firstStuck] = stuck;
  if (firstStuck) {
    return { tab: tabOf(firstStuck), kind: 'problem', text: needsHelp(stuck.length) };
  }
  const open = transfers.filter(({ phase }) => phase.name !== 'finished');
  const [first] = open;
  if (first) {
    const tab = tabOf(first);
    const alike = open.filter((transfer) => tabOf(transfer) === tab);
    const progress = [first.record.name, alike.length, percentDone(alike)] as const;
    if (!alike.some(isRunning)) return { tab, kind: 'paused', text: pausedText(...progress) };
    const text = tab === 'sent' ? sendingText(...progress) : fetchingText(...progress);
    return { tab, kind: 'moving', text };
  }
  if (newArrivals === 0) return undefined;
  return {
    tab: 'arrived',
    kind: 'arrived',
    text: plural(newArrivals, { one: '# file arrived', other: '# files arrived' }),
  };
}
