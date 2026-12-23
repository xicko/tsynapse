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
  showToast({
    title: 'Only the newest output is here',
    message: `${amountOf(skipped)} that came before it while nobody looked are not kept.`,
  });
}
