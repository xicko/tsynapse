import type {
  ExplorerDetails,
  ExplorerEntry,
  ExplorerJob,
  ExplorerNotShown,
  ExplorerPlace,
  ExplorerServer,
  ExplorerServerCheck,
} from '@tsynapse/api';

import type { Answer } from '@/hub/unwrap';

import type { Spot } from './spot';

export type Place = Answer<ExplorerPlace>;
export type Entry = Answer<ExplorerEntry>;
export type EntryDetails = Answer<ExplorerDetails>;
export type JobKind = ExplorerJob['kind'] | 'restore';
export type Job = Omit<Answer<ExplorerJob>, 'deviceId' | 'kind'> & { readonly kind: JobKind };
export type EntryOrder = 'name' | 'changed' | 'size' | 'kind';

export type FolderWish = {
  readonly spot: Spot;
  readonly sort: EntryOrder;
  readonly hidden: boolean;
  readonly search: string;
};

export type NotShown = Answer<ExplorerNotShown>;

export type FolderPage = {
  readonly items: readonly Entry[];
  readonly total: number;
  readonly nextCursor?: string;
  readonly mark?: string;
  readonly canWrite: boolean;
  readonly archive?: string;
  readonly notShown?: NotShown;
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
  readonly kind: Exclude<JobKind, 'measure'>;
  readonly to?: Spot;
  readonly name?: string;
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
  readonly retry: ((deviceId: string, jobId: string) => Promise<Job>) | undefined;
};

export type ServerWish = ExplorerServer;
export type ServerCheck = Answer<ExplorerServerCheck>;

export type Servers = {
  readonly check: (
    deviceId: string,
    placeId: string | undefined,
    wish: ServerWish,
  ) => Promise<ServerCheck>;
  readonly add: (deviceId: string, wish: ServerWish) => Promise<Place>;
  readonly change: (deviceId: string, placeId: string, wish: ServerWish) => Promise<Place>;
  readonly remove: (deviceId: string, placeId: string) => Promise<unknown>;
};

export type Part = { readonly begin: number; readonly end: number };

export type Content = {
  readonly address: (spot: Spot) => Promise<string>;
  readonly download: ((spot: Spot) => string) | undefined;
  readonly readPart: (
    spot: Spot,
    part: Part,
    signal: AbortSignal,
  ) => Promise<ArrayBuffer | undefined>;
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
  readonly expectFiles: ((to: Spot, keys: readonly string[]) => Promise<unknown>) | undefined;
  readonly servers: Servers | undefined;
  readonly content: Content;
  readonly thumbnail: (spot: Spot, changedAt: string | undefined) => Promise<string | null>;
};

export const mostInPage = 500;

export const startsLargest = (sort: EntryOrder): boolean => sort === 'changed' || sort === 'size';
