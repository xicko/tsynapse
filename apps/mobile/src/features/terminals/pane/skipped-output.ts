import { t } from '@lingui/core/macro';
import { showToast } from '@tsynapse/ui';

import type { Replay } from '../connection/notices';

const kilobyte = 1024;
const megabyte = kilobyte * kilobyte;

function amountOf(bytes: number): string {
  return bytes < megabyte
    ? `${Math.ceil(bytes / kilobyte)} KB`
    : `${(bytes / megabyte).toFixed(1)} MB`;
}

export function tellOfSkippedOutput({ skipped = 0 }: Replay) {
  if (skipped === 0) return;
  const amount = amountOf(skipped);
  showToast({
    title: t`Only the newest output is here`,
    message: t`${amount} that came before it while nobody looked are not kept.`,
  });
}
