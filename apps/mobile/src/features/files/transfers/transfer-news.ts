import { percentOf } from '../file-facts';
import { countOf } from '../entry-text';
import { hasProblem, isRunning, type Transfer } from './transfer';

export type FilesTabName = 'files' | 'arrived' | 'sent' | 'folders';

export type News = {
  readonly tab: Extract<FilesTabName, 'arrived' | 'sent'>;
  readonly kind: 'problem' | 'moving' | 'paused' | 'arrived';
  readonly text: string;
};

const tabOf = ({ record }: Transfer) => (record.kind === 'upload' ? 'sent' : 'arrived');

function nameOf(transfers: readonly Transfer[]): string {
  const [first] = transfers;
  return transfers.length === 1 && first ? first.record.name : countOf(transfers.length);
}

function percentDone(transfers: readonly Transfer[]): number {
  const sum = (field: 'doneBytes' | 'sizeBytes') =>
    transfers.reduce((total, { record }) => total + record[field], 0);
  return percentOf(sum('doneBytes'), sum('sizeBytes'));
}

export const underWay = (transfers: readonly Transfer[]) =>
  transfers.filter((transfer) => hasProblem(transfer) || isRunning(transfer));

export function newsOf(transfers: readonly Transfer[], newArrivals: number): News | undefined {
  const stuck = transfers.filter(hasProblem);
  const [firstStuck] = stuck;
  if (firstStuck) {
    const verb = stuck.length === 1 ? 'needs' : 'need';
    return {
      tab: tabOf(firstStuck),
      kind: 'problem',
      text: `${countOf(stuck.length)} ${verb} your help`,
    };
  }
  const open = transfers.filter(({ phase }) => phase.name !== 'finished');
  const [first] = open;
  if (first) {
    const tab = tabOf(first);
    const alike = open.filter((transfer) => tabOf(transfer) === tab);
    const progress = `${nameOf(alike)}, ${percentDone(alike)}%`;
    if (!alike.some(isRunning)) return { tab, kind: 'paused', text: `Paused: ${progress}` };
    const verb = tab === 'sent' ? 'Sending' : 'Fetching';
    return { tab, kind: 'moving', text: `${verb} ${progress}` };
  }
  if (newArrivals === 0) return undefined;
  return { tab: 'arrived', kind: 'arrived', text: `${countOf(newArrivals)} arrived` };
}
