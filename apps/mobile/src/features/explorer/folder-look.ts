import { create } from 'zustand';

import { isRecord } from '@/storage/is-record';
import { storage, storageKeys } from '@/storage/storage';

import type { EntryOrder } from './provider';

export type FolderView = 'list' | 'grid';

type Look = {
  readonly sort: EntryOrder;
  readonly view: FolderView;
  readonly hidden: boolean;
};

type LookState = Look & { readonly change: (change: Partial<Look>) => void };

const isOrder = (value: unknown): value is EntryOrder =>
  value === 'name' || value === 'changed' || value === 'size' || value === 'kind';

function saved(): Look {
  let look: unknown;
  try {
    look = JSON.parse(storage.getString(storageKeys.explorerLook) ?? '{}');
  } catch {
    look = {};
  }
  const { sort, view, hidden } = isRecord(look) ? look : {};
  return {
    sort: isOrder(sort) ? sort : 'name',
    view: view === 'grid' ? 'grid' : 'list',
    hidden: hidden === true,
  };
}

export const useFolderLookStore = create<LookState>((set, get) => ({
  ...saved(),
  change: (change) => {
    set(change);
    const { sort, view, hidden } = get();
    storage.set(storageKeys.explorerLook, JSON.stringify({ sort, view, hidden }));
  },
}));
