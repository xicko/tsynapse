import { useEffect, useEffectEvent } from 'react';
import { create } from 'zustand';

import { openKept, type Arrived } from '../arrived/open-kept';
import { hasArrived } from '../arrived/seen-arrivals';
import type { DownloadRecord, Transfer } from '../transfers/transfer';
import { useDownloadOf } from '../transfers/use-transfers';

import { openFilePage } from './open-file-page';

const patience = 1_500;
const mostBytes = 16 << 20;
const pageEnding = /\.html?$/i;

const useWantedCopyStore = create<{ readonly fileId?: string | undefined }>(() => ({}));

export const wantCopyIfLost = (fileId: string) => useWantedCopyStore.setState({ fileId });

export function forgetWantedCopy(fileId: string): void {
  if (useWantedCopyStore.getState().fileId === fileId)
    useWantedCopyStore.setState({ fileId: undefined });
}

export const mayBePage = ({ name, sizeBytes }: Pick<DownloadRecord, 'name' | 'sizeBytes'>) =>
  pageEnding.test(name) && sizeBytes > 0 && sizeBytes <= mostBytes;

export function openReceivedPage(fileId: string): Promise<void> {
  wantCopyIfLost(fileId);
  return openFilePage(fileId);
}

const isArrived = (transfer: Transfer | undefined): transfer is Arrived =>
  transfer !== undefined && hasArrived(transfer);

export function useCopyOnPhone(fileId: string, isLost: boolean): (() => void) | undefined {
  const transfer = useDownloadOf(fileId);
  const copy = isArrived(transfer) ? transfer : undefined;
  const isWanted = useWantedCopyStore((wanted) => wanted.fileId === fileId);
  const opensByItself = isLost && isWanted && copy !== undefined;
  const open = useEffectEvent(() => {
    forgetWantedCopy(fileId);
    if (copy) void openKept(copy);
  });

  useEffect(() => {
    if (!opensByItself) return undefined;
    const timer = setTimeout(open, patience);
    return () => clearTimeout(timer);
  }, [opensByItself]);

  useEffect(() => () => forgetWantedCopy(fileId), [fileId]);

  return isLost && copy ? () => void openKept(copy) : undefined;
}
