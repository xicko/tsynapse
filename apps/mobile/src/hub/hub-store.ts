import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

import { parseHubAddress } from './address';

type HubState = {
  readonly hubUrl: string | null;
  readonly saveHubUrl: (hubUrl: string) => void;
};

function savedHubUrl(): string | null {
  return parseHubAddress(storage.getString(storageKeys.hubUrl) ?? '').url ?? null;
}

export function createHubStore() {
  return create<HubState>((set) => ({
    hubUrl: savedHubUrl(),
    saveHubUrl: (hubUrl) => {
      storage.set(storageKeys.hubUrl, hubUrl);
      set({ hubUrl });
    },
  }));
}

export const useHubStore = createHubStore();
