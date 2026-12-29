import { plural } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

import { firstInAList } from '@/sentences/in-a-list';

import { bundlesOf, type Bundle } from './bundles';
import type { KeepSeconds } from './keep-for';
import { FullDeviceError, type ChosenFile } from './on-device/types';
import type { Recipient } from './transfers/transfer';
import type { TransferEngine } from './transfers/engine';

type Delivery = { readonly keepSeconds: KeepSeconds; readonly recipient: Recipient | undefined };

type NotSent = { readonly file: ChosenFile; readonly error: unknown };

function tellNotSent(notSent: readonly NotSent[]) {
  const [first] = notSent;
  if (!first) return;
  const title =
    first.error instanceof FullDeviceError
      ? plural(
          { count: notSent.length },
          {
            1: 'This phone has no space for a copy of this file',
            one: 'This phone has no space for a copy of # file',
            other: 'This phone has no space for a copy of # files',
          },
        )
      : plural(
          { count: notSent.length },
          {
            1: 'Could not open this file',
            one: 'Could not open # file',
            other: 'Could not open # files',
          },
        );
  const names = notSent.map(({ file }) => file.name);
  showToast({ title, message: firstInAList(names, 1), tone: 'error' });
}

export async function sendBundles(
  engine: TransferEngine,
  bundles: readonly Bundle[],
  { keepSeconds, recipient }: Delivery,
): Promise<void> {
  const notSent: NotSent[] = [];
  const sent = bundles.flatMap(({ group, files: packed }) =>
    packed.map(async ({ file, folder, key }) => {
      try {
        await engine.upload(file, keepSeconds, recipient, { group, folder, key });
      } catch (error) {
        notSent.push({ file, error });
      }
    }),
  );
  await Promise.all(sent);
  tellNotSent(notSent);
}

export const sendFiles = (
  engine: TransferEngine,
  files: readonly ChosenFile[],
  delivery: Delivery,
): Promise<void> => sendBundles(engine, bundlesOf(files), delivery);
