import { showToast } from '@tsynapse/ui';
import { useEffect, useEffectEvent } from 'react';
import { create } from 'zustand';

import { openDownload } from '../transfers/download-deeds';
import { isSaved, type DownloadRecord, type Transfer } from '../transfers/transfer';
import { useDownloadOf } from '../transfers/use-transfers';

const patience = 1_500;

const useWantedCopy = create<{ readonly fileId?: string | undefined }>(() => ({}));

export const wantCopyIfLost = (fileId: string) => useWantedCopy.setState({ fileId });

export function forgetWantedCopy(fileId: string): void {
  if (useWantedCopy.getState().fileId === fileId) useWantedCopy.setState({ fileId: undefined });
}

function savedRecord(transfer: Transfer | undefined): DownloadRecord | undefined {
  if (!transfer || transfer.record.kind !== 'download') return undefined;
  return isSaved(transfer) ? transfer.record : undefined;
}

async function openCopy(record: DownloadRecord): Promise<void> {
  const outcome = await openDownload(record);
  if (outcome) showToast({ title: outcome.text, message: record.name, tone: 'error' });
}

export function useCopyOnPhone(fileId: string, isLost: boolean): (() => void) | undefined {
  const record = savedRecord(useDownloadOf(fileId));
  const isWanted = useWantedCopy((wanted) => wanted.fileId === fileId);
  const opensByItself = isLost && isWanted && record !== undefined;
  const open = useEffectEvent(() => {
    forgetWantedCopy(fileId);
    if (record) void openCopy(record);
  });

  useEffect(() => {
    if (!opensByItself) return undefined;
    const timer = setTimeout(open, patience);
    return () => clearTimeout(timer);
  }, [opensByItself]);

  useEffect(() => () => forgetWantedCopy(fileId), [fileId]);

  return isLost && record ? () => void openCopy(record) : undefined;
}
