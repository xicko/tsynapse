import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

import type { Transfer } from '../transfers/transfer';

type SeenArrivals = {
  readonly ids: ReadonlySet<string>;
  readonly see: (ids: readonly string[]) => void;
};

function savedIds(): ReadonlySet<string> {
  try {
    const saved: unknown = JSON.parse(storage.getString(storageKeys.seenArrivals) ?? '[]');
    return new Set(Array.isArray(saved) ? saved.filter((id) => typeof id === 'string') : []);
  } catch {
    return new Set();
  }
}

export const useSeenArrivalsStore = create<SeenArrivals>((set) => ({
  ids: savedIds(),
  see: (ids) => {
    storage.set(storageKeys.seenArrivals, JSON.stringify(ids));
    set({ ids: new Set(ids) });
  },
}));

export const hasArrived = ({ record, phase }: Transfer) =>
  record.kind === 'download' && phase.name === 'finished';

export function useNewArrivals(transfers: readonly Transfer[]): number {
  const seen = useSeenArrivalsStore(({ ids }) => ids);
  return transfers.filter((transfer) => hasArrived(transfer) && !seen.has(transfer.record.id))
    .length;
}
