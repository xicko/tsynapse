import { t } from '@lingui/core/macro';
import type { Api } from '@tsynapse/api';
import type { QueryClient } from '@tanstack/react-query';
import { showToast } from '@tsynapse/ui';
import { useStore } from 'zustand';

import { useHub } from '@/hub/hub-session';

import { fileKeys } from '../keys';
import { createEngine } from './create-engine';
import { downloadIdOf, type TransferEngine, type Uploaded } from './engine';
import type { GroupSpeeds } from './group-speeds';
import type { Transfer } from './transfer';

type HubAccess = {
  readonly api: Api;
  readonly hubUrl: string;
  readonly queryClient: QueryClient;
};

const engines = new WeakMap<Api, TransferEngine>();

function arrivalTitle({ recipientName, way, count }: Uploaded): string {
  if (!recipientName) return count === undefined ? t`File uploaded` : t`Files uploaded`;
  return way === 'direct' ? t`Sent straight to ${recipientName}` : t`Uploaded for ${recipientName}`;
}

function openEngine({ api, hubUrl, queryClient }: HubAccess): TransferEngine {
  const refreshFiles = () => {
    void queryClient.invalidateQueries({ queryKey: fileKeys.lists });
    void queryClient.invalidateQueries({ queryKey: fileKeys.space });
  };
  return createEngine({
    api,
    hubUrl,
    onUploaded: (upload) => {
      refreshFiles();
      showToast({ title: arrivalTitle(upload), message: upload.name });
    },
    onDownloaded: (name) => showToast({ title: t`Download finished`, message: name }),
    onTooLateToCancel: (name) => {
      refreshFiles();
      showToast({ title: t`The upload had already finished`, message: name });
    },
  });
}

function engineFor(access: HubAccess): TransferEngine {
  const known = engines.get(access.api);
  if (known) return known;
  const engine = openEngine(access);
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

export function useGroupSpeeds(): GroupSpeeds {
  const engine = useTransferEngine();
  return useStore(engine.store, ({ speeds }) => speeds);
}

export function useDownloadOf(fileId: string): Transfer | undefined {
  const id = downloadIdOf(fileId);
  return useTransfers().find(({ record }) => record.id === id);
}
