export type PhonePlace = {
  readonly id: string;
  readonly kind:
    | 'storage'
    | 'documents'
    | 'downloads'
    | 'pictures'
    | 'music'
    | 'videos'
    | 'card'
    | 'disk'
    | 'trash';
  readonly name?: string;
  readonly state: 'ready' | 'needs_right';
  readonly can: readonly ('write' | 'trash' | 'thumbnails')[];
  readonly freeBytes?: number;
  readonly totalBytes?: number;
};

export type PhoneEntry = {
  readonly name: string;
  readonly kind: 'folder' | 'file' | 'link' | 'other';
  readonly leadsTo?: 'folder' | 'file' | 'nothing';
  readonly sizeBytes?: number;
  readonly changedAt?: string;
  readonly isHidden?: boolean;
  readonly isReadOnly?: boolean;
  readonly hasThumbnail?: boolean;
  readonly isArchive?: boolean;
};

export type PhoneEntryDetails = PhoneEntry & {
  readonly folder: string;
  readonly target?: string;
  readonly canWrite: boolean;
};

export type PhoneFolder = {
  readonly items: readonly PhoneEntry[];
  readonly total: number;
  readonly nextCursor?: string;
  readonly canWrite: boolean;
  readonly archive?: string;
  readonly notShown?: {
    readonly count: number;
    readonly why: 'leads_out' | 'twice' | 'too_long' | 'several';
  };
};

export type PhoneFolderRequest = {
  readonly placeId: string;
  readonly path: string;
  readonly sort?: 'name' | 'size' | 'changed' | 'kind';
  readonly descending?: boolean;
  readonly hidden?: boolean;
  readonly search?: string;
  readonly limit?: number;
  readonly cursor?: string;
};

export type PhoneSpot = { readonly placeId: string; readonly path: string };

export type PhoneFailure =
  | 'missing'
  | 'exists'
  | 'stale'
  | 'denied'
  | 'full'
  | 'bad-name'
  | 'too-large'
  | 'gone'
  | 'no-origin'
  | 'unsupported'
  | 'locked'
  | 'damaged'
  | 'failed';

export type WhenThere = 'skip' | 'replace' | 'both';

export type NewPhoneJob = {
  readonly kind: 'copy' | 'move' | 'trash' | 'restore' | 'delete' | 'unzip' | 'measure';
  readonly items?: readonly PhoneSpot[];
  readonly allIn?: PhoneSpot & {
    readonly hidden?: boolean;
    readonly search?: string;
    readonly except?: readonly string[];
    readonly seenAt: string;
  };
  readonly to?: PhoneSpot;
  readonly whenThere?: 'ask' | WhenThere;
};

export type PhoneJob = {
  readonly id: string;
  readonly kind: NewPhoneJob['kind'];
  readonly state: 'waiting' | 'running' | 'asks' | 'done' | 'failed' | 'stopped';
  readonly names: readonly string[];
  readonly itemCount: number;
  readonly doneFiles: number;
  readonly doneBytes: number;
  readonly files?: number;
  readonly bytes?: number;
  readonly current?: string;
  readonly question?: {
    readonly name: string;
    readonly here: PhoneEntry;
    readonly there: PhoneEntry;
  };
  readonly problems: readonly {
    readonly path: string;
    readonly code: PhoneFailure;
    readonly reason: string;
  }[];
  readonly problemCount: number;
  readonly canUndo: boolean;
  readonly startedAt: string;
  readonly endedAt?: string;
};

export type PhoneExplorer = {
  readonly places: () => Promise<readonly PhonePlace[]>;
  readonly list: (request: PhoneFolderRequest) => Promise<PhoneFolder>;
  readonly look: (placeId: string, path: string) => Promise<PhoneEntryDetails>;
  readonly addressOf: (placeId: string, path: string) => Promise<string>;
  readonly thumbnail: (placeId: string, path: string) => Promise<string | null>;
  readonly makeFolder: (placeId: string, path: string, name: string) => Promise<PhoneEntry>;
  readonly rename: (placeId: string, path: string, name: string) => Promise<PhoneEntry>;
  readonly start: (job: NewPhoneJob) => Promise<PhoneJob>;
  readonly jobs: () => Promise<readonly PhoneJob[]>;
  readonly answer: (jobId: string, whenThere: WhenThere, forAll: boolean) => Promise<void>;
  readonly undo: (jobId: string) => Promise<PhoneJob>;
  readonly stop: (jobId: string) => Promise<void>;
  readonly onJobChanged: (listener: (jobId: string) => void) => () => void;
  readonly openAllFilesAccess: () => boolean;
};
