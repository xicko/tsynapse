import type { ExplorerDetails, ExplorerEntry, ExplorerPlace } from '@tsynapse/api';

import type { Answer } from '@/hub/unwrap';

import type { Spot } from './spot';

export type Place = Answer<ExplorerPlace>;
export type Entry = Answer<ExplorerEntry>;
export type EntryDetails = Answer<ExplorerDetails>;
export type EntryOrder = 'name' | 'changed' | 'size' | 'kind';

export type FolderWish = {
  readonly spot: Spot;
  readonly sort: EntryOrder;
  readonly hidden: boolean;
  readonly search: string;
};

export type FolderPage = {
  readonly items: readonly Entry[];
  readonly total: number;
  readonly nextCursor?: string;
  readonly canWrite: boolean;
};

export type Explorer = {
  readonly places: (deviceId: string, signal: AbortSignal) => Promise<readonly Place[]>;
  readonly list: (
    wish: FolderWish,
    cursor: string | undefined,
    signal: AbortSignal,
  ) => Promise<FolderPage>;
  readonly look: (spot: Spot, signal: AbortSignal) => Promise<EntryDetails>;
  readonly thumbnail: ((spot: Spot) => Promise<string | null>) | undefined;
};

export const mostInPage = 500;

export const startsLargest = (sort: EntryOrder): boolean => sort === 'changed' || sort === 'size';
