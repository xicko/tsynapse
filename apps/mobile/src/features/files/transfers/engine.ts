import type { Api } from '@tsynapse/api';
import type { StoreApi } from 'zustand/vanilla';

import type { ChosenFile } from '../on-device/types';
import type { DownloadRecord, Recipient, Transfer, UploadRecord } from './transfer';

export type DownloadableFile = Pick<
  DownloadRecord,
  'name' | 'mediaType' | 'sizeBytes' | 'sha256'
> & { readonly id: string; readonly recipientId?: string | undefined };

export type EngineOptions = {
  readonly api: Api;
  readonly hubUrl: string;
  readonly onUploaded: (upload: Pick<UploadRecord, 'name' | 'recipientName' | 'way'>) => void;
  readonly onDownloaded: (name: string) => void;
  readonly onTooLateToCancel: (name: string) => void;
};

export type TransferEngine = {
  readonly store: StoreApi<{ readonly transfers: readonly Transfer[] }>;
  readonly start: () => void;
  readonly stop: () => void;
  readonly wake: () => void;
  readonly upload: (file: ChosenFile, keepSeconds?: number, recipient?: Recipient) => Promise<void>;
  readonly download: (file: DownloadableFile) => void;
  readonly pause: (transferId: string) => void;
  readonly resume: (transferId: string) => void;
  readonly choose: (transferId: string, file: ChosenFile) => Promise<void>;
  readonly takeTheHub: (transferId: string) => void;
  readonly allowMobileData?: (transferId: string) => void;
  readonly cancel: (transferId: string) => Promise<void>;
};

export function downloadIdOf(fileId: string): string {
  return `download-${fileId}`;
}
