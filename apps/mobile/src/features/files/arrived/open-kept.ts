import { showToast } from '@tsynapse/ui';

import { openDownload, shareDownload, type Action } from '../transfers/download-deeds';
import { isSaved, type DownloadRecord, type Transfer } from '../transfers/transfer';

export type Arrived = Transfer & { readonly record: DownloadRecord };

export async function run(action: Action, { record }: Arrived): Promise<void> {
  const outcome = await action(record);
  if (!outcome) return;
  showToast({
    title: outcome.text,
    message: record.name,
    ...(outcome.failed ? { tone: 'error' } : {}),
  });
}

export const openKept = (arrived: Arrived) =>
  run(isSaved(arrived) ? openDownload : shareDownload, arrived);
