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
  readonly can: readonly 'thumbnails'[];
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

export type PhoneExplorer = {
  readonly places: () => Promise<readonly PhonePlace[]>;
  readonly list: (request: PhoneFolderRequest) => Promise<PhoneFolder>;
  readonly look: (placeId: string, path: string) => Promise<PhoneEntryDetails>;
  readonly addressOf: (placeId: string, path: string) => Promise<string>;
  readonly thumbnail: (placeId: string, path: string) => Promise<string | null>;
  readonly openAllFilesAccess: () => boolean;
};
