import { showToast } from '@tsynapse/ui';

import type { KeepSeconds } from './keep-for';
import { FullDeviceError, type ChosenFile } from './on-device/types';
import type { TransferEngine } from './transfers/engine';
import type { Recipient } from './transfers/transfer';

type Delivery = { readonly keepSeconds: KeepSeconds; readonly recipient: Recipient | undefined };

function tellNotSent({ name }: ChosenFile, error: unknown) {
  const title =
    error instanceof FullDeviceError
      ? 'This phone has no room for a copy of this file'
      : 'This file could not be opened';
  showToast({ title, message: name, tone: 'error' });
}

export function sendFiles(
  engine: TransferEngine,
  files: readonly ChosenFile[],
  { keepSeconds, recipient }: Delivery,
): void {
  for (const file of files) {
    engine.upload(file, keepSeconds, recipient).catch((error: unknown) => tellNotSent(file, error));
  }
}
