import { create } from 'zustand';

import { readAgainWhenHubMoves } from '@/hub/hub-places';
import { storage, storageKeys } from '@/storage/storage';
import { isRecord } from '@/storage/is-record';

export type Answerer = {
  readonly nodeId: string;
  readonly provider: string;
  readonly model: string;
  readonly effort: string;
};

type AnswererByHub = Readonly<Record<string, Answerer>>;

type AnswererState = {
  readonly byHub: AnswererByHub;
  readonly choose: (hubUrl: string, answerer: Answerer | undefined) => void;
};

function isAnswerer(value: unknown): value is Answerer {
  return (
    isRecord(value) &&
    ['nodeId', 'provider', 'model', 'effort'].every((name) => typeof value[name] === 'string')
  );
}

export function savedAnswerers(): AnswererByHub {
  try {
    const saved: unknown = JSON.parse(storage.getString(storageKeys.agentsAnswerer) ?? '{}');
    if (!isRecord(saved)) return {};
    return Object.fromEntries(
      Object.entries(saved).filter((entry): entry is [string, Answerer] => isAnswerer(entry[1])),
    );
  } catch {
    return {};
  }
}

export const useAnswererStore = create<AnswererState>((set, get) => ({
  byHub: savedAnswerers(),
  choose: (hubUrl, answerer) => {
    const { [hubUrl]: _, ...others } = get().byHub;
    const byHub = answerer ? { ...others, [hubUrl]: answerer } : others;
    storage.set(storageKeys.agentsAnswerer, JSON.stringify(byHub));
    set({ byHub });
  },
}));

readAgainWhenHubMoves(() => useAnswererStore.setState({ byHub: savedAnswerers() }));
