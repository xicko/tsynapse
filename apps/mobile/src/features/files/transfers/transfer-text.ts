import { Platform } from 'react-native';

import { formatBytes, percentOf, spanBetween } from '../file-facts';
import type { Transfer, TransferRecord } from './transfer';

function progressOf({ doneBytes, sizeBytes }: TransferRecord): string {
  return `${formatBytes(doneBytes)} of ${formatBytes(sizeBytes)}`;
}

function keptUntil(record: TransferRecord, now: number): string {
  if (record.kind !== 'upload' || !record.discardedAt) return '';
  const time = Date.parse(record.discardedAt);
  return time > now ? ` The hub keeps it for ${spanBetween(now, time)}.` : '';
}

export function describeTransfer({ record, phase }: Transfer, now: number): string {
  const uploading = record.kind === 'upload';
  switch (phase.name) {
    case 'queued':
      return 'Waiting for its turn';
    case 'checking': {
      const percent = percentOf(phase.bytes, record.sizeBytes);
      return `${uploading ? 'Reading the file' : 'Checking the download'}, ${percent}%`;
    }
    case 'moving':
      return `${uploading ? 'Uploading' : 'Downloading'}, ${progressOf(record)}`;
    case 'waiting':
      return `Waiting for the hub at ${progressOf(record)}. It goes on by itself.`;
    case 'paused':
      return `Paused at ${progressOf(record)}.${keptUntil(record, now)}`;
    case 'needs-file': {
      const reason =
        phase.problem ?? (Platform.OS === 'web' ? 'A browser cannot reopen a file by itself.' : '');
      const next = `Choose the same file again to go on from ${formatBytes(record.doneBytes)}.`;
      return `${reason} ${next}${keptUntil(record, now)}`.trim();
    }
    case 'stopped':
      return phase.problem;
    case 'finished':
      return 'Downloaded to this device';
  }
}

export function shownPercent({ record, phase }: Transfer): number {
  const done = phase.name === 'checking' ? phase.bytes : record.doneBytes;
  return percentOf(done, record.sizeBytes);
}
