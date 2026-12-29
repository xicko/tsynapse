import { create } from 'zustand';

import type { Spot } from './spot';

const mostKept = 6;

export type LastFolder = {
  readonly spot: Spot;
  readonly name: string;
  readonly detail: string;
};

type LastFoldersState = {
  readonly folders: readonly LastFolder[];
  readonly visit: (folder: LastFolder) => void;
};

export const isSamePlace = (one: Spot, other: Spot): boolean =>
  one.deviceId === other.deviceId && one.placeId === other.placeId;

export const useLastFoldersStore = create<LastFoldersState>((set) => ({
  folders: [],
  visit: (folder) =>
    set(({ folders }) => ({
      folders: [folder, ...folders.filter(({ spot }) => !isSamePlace(spot, folder.spot))].slice(
        0,
        mostKept,
      ),
    })),
}));
