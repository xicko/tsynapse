import type { ExplorerDetails, ExplorerEntry, ExplorerJob, ExplorerPlace } from '@tsynapse/api';

import type { Answer } from '@/hub/unwrap';

import type { Spot } from './spot';

export type Place = Answer<ExplorerPlace>;
export type Entry = Answer<ExplorerEntry>;
export type EntryDetails = Answer<ExplorerDetails>;
export type Job = Omit<Answer<ExplorerJob>, 'deviceId'>;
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
  readonly mark?: string;
  readonly canWrite: boolean;
};

type ItemOfHost = { readonly placeId: string; readonly path: string };

export type ChosenEntries =
  | { readonly items: readonly ItemOfHost[] }
  | {
      readonly allIn: ItemOfHost & {
        readonly hidden: boolean;
        readonly search?: string;
        readonly except: readonly string[];
        readonly mark: string;
      };
    };

export type JobWish = ChosenEntries & {
  readonly kind: 'copy' | 'move' | 'trash' | 'delete';
  readonly to?: Spot;
  readonly whenThere?: 'ask' | 'both';
};

export type NewJob = JobWish & { readonly deviceId: string };

export type JobQuestion = NonNullable<Job['question']>;
export type WhenThere = 'skip' | 'replace' | 'both';
export type JobAnswer = { readonly whenThere: WhenThere; readonly forAll: boolean };

export type Changes = {
  readonly makeFolder: (at: Spot, name: string) => Promise<Entry>;
  readonly rename: (at: Spot, name: string) => Promise<Entry>;
  readonly start: (job: NewJob) => Promise<Job>;
  readonly jobs: (deviceId: string, signal: AbortSignal) => Promise<readonly Job[]>;
  readonly answer: (deviceId: string, jobId: string, answer: JobAnswer) => Promise<unknown>;
  readonly stop: (deviceId: string, jobId: string) => Promise<unknown>;
  readonly undo: (deviceId: string, jobId: string) => Promise<Job>;
};

export type Explorer = {
  readonly places: (deviceId: string, signal: AbortSignal) => Promise<readonly Place[]>;
  readonly list: (
    wish: FolderWish,
    cursor: string | undefined,
    signal: AbortSignal,
  ) => Promise<FolderPage>;
  readonly look: (spot: Spot, signal: AbortSignal) => Promise<EntryDetails>;
  readonly changes: Changes | undefined;
  readonly thumbnail: ((spot: Spot) => Promise<string | null>) | undefined;
};

export const mostInPage = 500;

export const startsLargest = (sort: EntryOrder): boolean => sort === 'changed' || sort === 'size';
