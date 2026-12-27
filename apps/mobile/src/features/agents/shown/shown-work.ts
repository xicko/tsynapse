import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

export const workChoices = [
  { value: 'answers', label: 'Answers' },
  { value: 'steps', label: 'Steps' },
  { value: 'everything', label: 'Everything' },
] as const;

export type ShownWork = (typeof workChoices)[number]['value'];

type ShownWorkState = {
  readonly shown: ShownWork;
  readonly show: (shown: ShownWork) => void;
};

const saved = (): ShownWork =>
  workChoices.find(({ value }) => value === storage.getString(storageKeys.agentsShownWork))
    ?.value ?? 'steps';

export const useShownWorkStore = create<ShownWorkState>((set) => ({
  shown: saved(),
  show: (shown) => {
    storage.set(storageKeys.agentsShownWork, shown);
    set({ shown });
  },
}));

export const useOpensAll = () => useShownWorkStore(({ shown }) => shown === 'everything');

export function afterShown(): (typeof workChoices)[number] {
  const { shown } = useShownWorkStore.getState();
  const at = workChoices.findIndex(({ value }) => value === shown);
  return workChoices[(at + 1) % workChoices.length] ?? workChoices[0];
}
