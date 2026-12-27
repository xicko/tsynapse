import { tsynapseNative, type HubAddressStore } from 'tsynapse-native';
import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

import { parseHubAddress } from './address';
import { moveHubTo } from './hub-places';

export type SaveHubUrl = (hubUrl: string, hubId?: string) => void;

type HubState = {
  readonly hubUrl: string | null;
  readonly saveHubUrl: SaveHubUrl;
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
    saveHubUrl: (hubUrl, hubId) => {
      if (hubId !== undefined) moveHubTo(hubUrl, hubId);
      hubAddress.set(hubUrl);
      set({ hubUrl });
    },
  }));
}

export const useHubStore = createHubStore();
