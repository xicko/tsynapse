import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';
import { useEffect, useEffectEvent } from 'react';

import { openSheet } from '@/sheets/open-sheet';

import type { ChosenFile } from './on-device/types';

type AddFiles = (files: readonly ChosenFile[]) => void;

let addToOpenSheet: AddFiles | undefined;

export function openUploadSheet(files: readonly ChosenFile[] = [], targetId?: string): void {
  void openSheet('upload-sheet', { files, targetId });
}

export function useOfferedFiles(add: AddFiles, takes: boolean): void {
  const take = useEffectEvent(add);
  useEffect(() => {
    if (!takes) return undefined;
    const mine: AddFiles = (files) => take(files);
    addToOpenSheet = mine;
    return () => {
      if (addToOpenSheet === mine) addToOpenSheet = undefined;
    };
  }, [takes]);
}

export function offerFiles(
  files: readonly ChosenFile[],
  problem?: string,
  targetId?: string,
): void {
  if (problem) showToast({ title: t`Not everything can be sent`, message: problem, tone: 'error' });
  if (files.length === 0) return;
  if (addToOpenSheet) addToOpenSheet(files);
  else openUploadSheet(files, targetId);
}
