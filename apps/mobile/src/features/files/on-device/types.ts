import type { PickedDocument } from 'tsynapse-native';

export type DigestOptions = {
  readonly signal: AbortSignal;
  readonly onProgress: (bytes: number) => void;
};

export type UploadSource = {
  readonly read: (start: number, end: number) => Promise<Uint8Array<ArrayBuffer>>;
  readonly digest: (options: DigestOptions) => Promise<string>;
};

export type ChosenFile = {
  readonly picked?: PickedDocument;
  readonly name: string;
  readonly mediaType: string | undefined;
  readonly sizeBytes: number;
  readonly keep: (transferId: string) => Promise<void>;
  readonly discard: () => void;
};

export type FolderCopy = 'saved' | 'cancelled' | 'exists';

export type DownloadStore = {
  readonly received: (transferId: string) => number;
  readonly hasRoomFor: (bytes: number) => boolean;
  readonly append: (transferId: string, offset: number, bytes: Uint8Array) => Promise<void>;
  readonly digest: (transferId: string, options: DigestOptions) => Promise<string>;
  readonly finish: (transferId: string, name: string) => Promise<void>;
  readonly has: (transferId: string, name: string) => boolean;
  readonly share: (transferId: string, name: string, mediaType: string) => Promise<void>;
  readonly saveToFolder?: (transferId: string, name: string) => Promise<FolderCopy>;
  readonly drop: (transferId: string) => void;
  readonly dropUnknown: (knownIds: ReadonlySet<string>) => void;
};

export type TabClaims = {
  readonly heldElsewhere: (transferIds: readonly string[]) => Promise<ReadonlySet<string>>;
  readonly close: () => void;
};

export type OpenTabClaims = (holds: (transferId: string) => boolean) => TabClaims;

export class UnreadableFileError extends Error {
  constructor(cause?: unknown) {
    super('The file cannot be read any more.', { cause });
    this.name = 'UnreadableFileError';
  }
}

export class FullDeviceError extends Error {
  constructor(cause?: unknown) {
    super('This device has no room for the file.', { cause });
    this.name = 'FullDeviceError';
  }
}
