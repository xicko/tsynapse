import type { Api } from '@tsynapse/api';
import type { StoreApi } from 'zustand/vanilla';

import type { ChosenFile } from '../on-device/types';
import type { GroupSpeeds } from './group-speeds';
import type { DownloadRecord, Recipient, SentGroup, Transfer, UploadRecord } from './transfer';

export type DownloadableFile = Pick<
  DownloadRecord,
  'name' | 'mediaType' | 'sizeBytes' | 'sha256'
> & {
  readonly id: string;
  readonly recipientId?: string | undefined;
  readonly folder?: string | undefined;
};

type SentAs = {
  readonly group?: SentGroup | undefined;
  readonly folder?: string | undefined;
  readonly key?: string | undefined;
};

export type Uploaded = Pick<UploadRecord, 'name' | 'recipientName' | 'way'> & {
  readonly count?: number | undefined;
};

type TransfersState = {
  readonly transfers: readonly Transfer[];
  readonly speeds: GroupSpeeds;
};

export type EngineOptions = {
  readonly api: Api;
  readonly hubUrl: string;
  readonly onUploaded: (upload: Uploaded) => void;
  readonly onDownloaded: (name: string) => void;
  readonly onTooLateToCancel: (name: string) => void;
};

export type TransferEngine = {
  readonly store: StoreApi<TransfersState>;
  readonly start: () => void;
  readonly stop: () => void;
  readonly wake: () => void;
  readonly upload: (
    file: ChosenFile,
    keepSeconds?: number,
    recipient?: Recipient,
    sentAs?: SentAs,
  ) => Promise<void>;
  readonly download: (files: readonly DownloadableFile[], group?: SentGroup) => void;
  readonly pause: (...transferIds: readonly string[]) => void;
  readonly resume: (...transferIds: readonly string[]) => void;
  readonly choose: (transferId: string, file: ChosenFile) => Promise<void>;
  readonly takeTheHub: (...transferIds: readonly string[]) => void;
  readonly allowMobileData?: (...transferIds: readonly string[]) => void;
  readonly cancel: (...transferIds: readonly string[]) => Promise<void>;
};

export function downloadIdOf(fileId: string): string {
  return `download-${fileId}`;
}
