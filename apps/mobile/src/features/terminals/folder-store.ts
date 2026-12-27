import { create } from 'zustand';

import { readAgainWhenHubMoves } from '@/hub/hub-places';
import { storage, storageKeys } from '@/storage/storage';

const mostFolders = 5;

type FoldersByPlace = Readonly<Record<string, readonly string[]>>;

type FolderState = {
  readonly byPlace: FoldersByPlace;
  readonly remember: (place: string, folder: string) => void;
};

export const placeOf = (hubUrl: string, nodeId: string) => `${hubUrl} ${nodeId}`;

const withoutEnd = (folder: string) => folder.trim().replace(/([^\\/:])[\\/]+$/, '$1');

const isFolders = (value: unknown): value is readonly string[] =>
  Array.isArray(value) && value.every((folder) => typeof folder === 'string');

export function savedFolders(): FoldersByPlace {
  try {
    const saved: unknown = JSON.parse(storage.getString(storageKeys.terminalFolders) ?? '{}');
    if (typeof saved !== 'object' || saved === null) return {};
    return Object.fromEntries(
      Object.entries(saved).filter((entry): entry is [string, readonly string[]] =>
        isFolders(entry[1]),
      ),
    );
  } catch {
    return {};
  }
}

export const useFolderStore = create<FolderState>((set, get) => ({
  byPlace: savedFolders(),
  remember: (place, directory) => {
    const folder = withoutEnd(directory);
    const others = (get().byPlace[place] ?? []).filter((other) => other !== folder);
    const byPlace = { ...get().byPlace, [place]: [folder, ...others].slice(0, mostFolders) };
    storage.set(storageKeys.terminalFolders, JSON.stringify(byPlace));
    set({ byPlace });
  },
}));

readAgainWhenHubMoves(() => useFolderStore.setState({ byPlace: savedFolders() }));
