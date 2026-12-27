import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

import type { PhoneTroubleKind } from './phone-troubles';

type HiddenTroubles = {
  readonly hidden: readonly string[];
  readonly hide: (kind: PhoneTroubleKind) => void;
  readonly keepOnly: (present: readonly PhoneTroubleKind[]) => void;
};

const separator = ' ';

function read(): readonly string[] {
  return (storage.getString(storageKeys.hiddenTroubles) ?? '').split(separator).filter(Boolean);
}

export const useHiddenTroublesStore = create<HiddenTroubles>((set, get) => {
  const save = (hidden: readonly string[]) => {
    storage.set(storageKeys.hiddenTroubles, hidden.join(separator));
    set({ hidden });
  };
  return {
    hidden: read(),
    hide: (kind) => save([...get().hidden.filter((other) => other !== kind), kind]),
    keepOnly: (present) => {
      const { hidden } = get();
      const left = hidden.filter((kind) => present.some((other) => other === kind));
      if (left.length < hidden.length) save(left);
    },
  };
});
