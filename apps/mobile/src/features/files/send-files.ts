import { showToast } from '@tsynapse/ui';

import { bundlesOf } from './bundles';
import { countOf } from './entry-text';
import type { KeepSeconds } from './keep-for';
import { FullDeviceError, type ChosenFile } from './on-device/types';
import type { Recipient } from './transfers/transfer';
import type { TransferEngine } from './transfers/engine';

type Delivery = { readonly keepSeconds: KeepSeconds; readonly recipient: Recipient | undefined };

type NotSent = { readonly file: ChosenFile; readonly error: unknown };

function tellNotSent(notSent: readonly NotSent[]) {
  const [first] = notSent;
  if (!first) return;
  const what = notSent.length === 1 ? 'this file' : countOf(notSent.length);
  const others = notSent.length === 1 ? '' : ` and ${notSent.length - 1} more`;
  const title =
    first.error instanceof FullDeviceError
      ? `This phone has no room for a copy of ${what}`
      : `${what === 'this file' ? 'This file' : what} could not be opened`;
  showToast({ title, message: `${first.file.name}${others}`, tone: 'error' });
}

export async function sendFiles(
  engine: TransferEngine,
  files: readonly ChosenFile[],
  { keepSeconds, recipient }: Delivery,
): Promise<void> {
  const notSent: NotSent[] = [];
  const sent = bundlesOf(files).flatMap(({ group, files: packed }) =>
    packed.map(async ({ file, folder }) => {
      try {
        await engine.upload(file, keepSeconds, recipient, group && { group, folder });
      } catch (error) {
        notSent.push({ file, error });
      }
    }),
  );
  await Promise.all(sent);
  tellNotSent(notSent);
}
