import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

import { completeOrder, countOpening, moveTab, rankTabs, type TabUse, type Use } from './rank-tabs';
import { tabNamed, type TabName } from './tabs';

type SavedOrder = { readonly order: readonly TabName[]; readonly byUse: boolean };

type TabOrderState = SavedOrder & {
  readonly count: (name: TabName, now: number) => void;
  readonly rankAgain: (now: number) => void;
  readonly move: (name: TabName, by: -1 | 1) => void;
  readonly setByUse: (byUse: boolean, now: number) => void;
};

function isRecord(value: unknown): value is Readonly<Record<string, unknown>> {
  return typeof value === 'object' && value !== null;
}

function isUse(value: unknown): value is Use {
  return isRecord(value) && Number.isFinite(value['score']) && Number.isFinite(value['at']);
}

function savedAt(key: string): Readonly<Record<string, unknown>> {
  try {
    const saved: unknown = JSON.parse(storage.getString(key) ?? '{}');
    return isRecord(saved) ? saved : {};
  } catch {
    return {};
  }
}

export function savedUse(): TabUse {
  const uses = Object.entries(savedAt(storageKeys.tabUse));
  return Object.fromEntries(uses.filter(([name, use]) => tabNamed(name) && isUse(use)));
}

export function savedOrder(): SavedOrder {
  const { order, byUse } = savedAt(storageKeys.tabOrder);
  const names = Array.isArray(order) ? order.flatMap((name) => tabNamed(name)?.name ?? []) : [];
  return { order: completeOrder(names), byUse: byUse !== false };
}

export function rankedAtStart(now: number): SavedOrder {
  const { order, byUse } = savedOrder();
  return { order: byUse ? rankTabs(order, savedUse(), now) : order, byUse };
}

export const useTabOrder = create<TabOrderState>((set, get) => {
  let lastCounted: TabName | undefined;
  const save = (order: readonly TabName[], byUse: boolean) => {
    storage.set(storageKeys.tabOrder, JSON.stringify({ order, byUse }));
    set({ order, byUse });
  };
  const atStart = rankedAtStart(Date.now());
  storage.set(storageKeys.tabOrder, JSON.stringify(atStart));
  return {
    ...atStart,
    count: (name, now) => {
      if (name === lastCounted) return;
      lastCounted = name;
      storage.set(storageKeys.tabUse, JSON.stringify(countOpening(savedUse(), name, now)));
    },
    rankAgain: (now) => {
      const { order, byUse } = get();
      if (byUse) save(rankTabs(order, savedUse(), now), byUse);
    },
    move: (name, by) => save(moveTab(get().order, name, by), false),
    setByUse: (byUse, now) => {
      const { order } = get();
      save(byUse ? rankTabs(order, savedUse(), now) : order, byUse);
    },
  };
});
