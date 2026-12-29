import { downloadStore } from '../on-device/downloads';
import type { SentGroup, Transfer } from './transfer';

export type TransferEntry = {
  readonly key: string;
  readonly group?: SentGroup | undefined;
  readonly transfers: readonly Transfer[];
};

export type GroupProgress = {
  readonly files: number;
  readonly doneBytes: number;
};

const keyOf = ({ record: { id, kind, group } }: Transfer) => (group ? `${kind}/${group.key}` : id);

export function groupsOf(transfers: readonly Transfer[]): readonly TransferEntry[] {
  const entries = new Map<string, Transfer[]>();
  for (const transfer of transfers) {
    const key = keyOf(transfer);
    const known = entries.get(key);
    if (known) known.push(transfer);
    else entries.set(key, [transfer]);
  }
  return [...entries].map(([key, inside]) => ({
    key,
    group: inside[0]?.record.group,
    transfers: inside,
  }));
}

export function progressOf(group: SentGroup, transfers: readonly Transfer[]): GroupProgress {
  let left = 0;
  let leftBytes = 0;
  for (const { record, phase } of transfers) {
    if (phase.name === 'finished') continue;
    left += 1;
    leftBytes += record.sizeBytes - record.doneBytes;
  }
  const finished = transfers.length - left;
  if (downloadStore && transfers[0]?.record.kind === 'download') {
    return { files: finished, doneBytes: Math.max(0, group.sizeBytes - leftBytes) };
  }
  return {
    files: Math.max(0, group.count - left),
    doneBytes: Math.max(0, group.sizeBytes - leftBytes),
  };
}
