import { tsynapseNative, type HubAddressStore } from 'tsynapse-native';
import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

import { parseHubAddress } from './address';
import { bringWorkAlong } from './hub-places';

type HubState = {
  readonly hubUrl: string | null;
  readonly saveHubUrl: (hubUrl: string, before?: string) => void;
};

const appStorage: HubAddressStore = {
  get: () => storage.getString(storageKeys.hubUrl) ?? null,
  set: (hubUrl) => storage.set(storageKeys.hubUrl, hubUrl),
};

const hubAddress = tsynapseNative.hubAddress ?? appStorage;

function savedHubUrl(): string | null {
  return parseHubAddress(hubAddress.get() ?? '').url ?? null;
}

export function createHubStore() {
  return create<HubState>((set) => ({
    hubUrl: savedHubUrl(),
    saveHubUrl: (hubUrl, before) => {
      if (before !== undefined) bringWorkAlong(before, hubUrl);
      hubAddress.set(hubUrl, before);
      set({ hubUrl });
    },
  }));
}

export const useHubStore = createHubStore();
