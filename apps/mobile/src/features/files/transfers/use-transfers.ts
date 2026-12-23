import type { Api } from '@tsynapse/api';
import type { QueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import { useStore } from 'zustand';

import { useHub } from '@/hub/hub-session';

import { fileKeys } from '../keys';
import type { Transfer, UploadRecord } from './transfer';
import { createTransferEngine, downloadIdOf, type TransferEngine } from './transfer-engine';

type HubAccess = {
  readonly api: Api;
  readonly hubUrl: string;
  readonly queryClient: QueryClient;
};

const engines = new WeakMap<Api, TransferEngine>();

function arrivalTitle({ recipientName, way }: UploadRecord): string {
  if (!recipientName) return 'File uploaded';
  return way === 'direct' ? `Sent straight to ${recipientName}` : `Uploaded for ${recipientName}`;
}

function createEngine({ api, hubUrl, queryClient }: HubAccess): TransferEngine {
  const refreshFiles = () => {
    void queryClient.invalidateQueries({ queryKey: fileKeys.lists });
    void queryClient.invalidateQueries({ queryKey: fileKeys.space });
  };
  return createTransferEngine({
    api,
    hubUrl,
    onUploaded: (upload) => {
      refreshFiles();
      showToast({ title: arrivalTitle(upload), message: upload.name });
    },
    onDownloaded: (name) => showToast({ title: 'Download finished', message: name }),
    onTooLateToCancel: (name) => {
      refreshFiles();
      showToast({ title: 'The upload had already finished', message: name });
    },
  });
}

function engineFor(access: HubAccess): TransferEngine {
  const known = engines.get(access.api);
  if (known) return known;
  const engine = createEngine(access);
  engines.set(access.api, engine);
  return engine;
}

export function useTransferEngine(): TransferEngine {
  return engineFor(useHub());
}

export function useTransfers(): readonly Transfer[] {
  const engine = useTransferEngine();
  return useStore(engine.store, ({ transfers }) => transfers);
}

export function useDownloadOf(fileId: string): Transfer | undefined {
  const id = downloadIdOf(fileId);
  return useTransfers().find(({ record }) => record.id === id);
}
