import { t } from '@lingui/core/macro';
import { Platform } from 'react-native';

import { spanUntil } from '@/time/format-time';

import { formatBytes, formatSpeed, percentOf } from '../file-facts';
import type { Transfer, TransferRecord, UploadRecord } from './transfer';

export function bytesOf({
  doneBytes,
  sizeBytes,
}: Pick<TransferRecord, 'doneBytes' | 'sizeBytes'>): string {
  const [done, size] = [formatBytes(doneBytes), formatBytes(sizeBytes)];
  return t`${done} of ${size}`;
}

function keptUntil(record: TransferRecord, now: number): string {
  if (record.kind !== 'upload' || !record.discardedAt) return '';
  if (Date.parse(record.discardedAt) <= now) return '';
  const span = spanUntil(record.discardedAt, now);
  return t`The hub keeps it for ${span}.`;
}

export function recipientOf(record: TransferRecord): string {
  return (record.kind === 'upload' && record.recipientName) || t`the other device`;
}

export function describeWaiting(record: TransferRecord, ...facts: readonly string[]): string {
  const name = recipientOf(record);
  const isDirect = record.kind === 'upload' && record.way === 'direct';
  const state = isDirect ? t`Waiting for the connection to ${name}` : t`Waiting for the hub`;
  return `${[state, ...facts].join(', ')}. ${t`It continues by itself.`}`;
}

export function describeMovement(record: TransferRecord): string {
  if (record.kind === 'download') {
    return record.way === 'direct' ? t`Downloading straight from the sender` : t`Downloading`;
  }
  const name = recipientOf(record);
  if (record.way === 'direct') return t`Sending straight to ${name}`;
  return record.recipientId ? t`Uploading to the hub for ${name}` : t`Uploading`;
}

export function describeConnecting(record: TransferRecord): string {
  const name = recipientOf(record);
  return t`Connecting to ${name}`;
}

function describeArrival(record: UploadRecord): string {
  const name = recipientOf(record);
  if (record.way === 'direct') return t`Arrived on ${name}. It went straight there.`;
  const triedDirectly = record.triedDirectly ?? record.directKey !== undefined;
  if (!triedDirectly) return t`On the hub. ${name} takes it from there.`;
  return [
    t`On the hub, because ${name} could not be reached directly.`,
    t`${name} takes it from there.`,
  ].join(' ');
}

function savedIn({ savedIn: place }: TransferRecord & { kind: 'download' }): string {
  return place ? t`Saved in ${place}` : t`Downloaded to this device`;
}

export function describeTransfer({ record, phase }: Transfer, now: number): string {
  const uploading = record.kind === 'upload';
  switch (phase.name) {
    case 'queued':
      return t`Waiting for its turn`;
    case 'checking': {
      const percent = percentOf(phase.bytes, record.sizeBytes);
      return uploading ? t`Reading the file, ${percent}%` : t`Checking the download, ${percent}%`;
    }
    case 'connecting':
      return describeConnecting(record);
    case 'moving':
      return [describeMovement(record), bytesOf(record)].join(', ');
    case 'waiting':
      return describeWaiting(record, bytesOf(record));
    case 'waiting-for-wifi':
      return [t`Waits for Wi-Fi`, bytesOf(record)].join(', ');
    case 'paused': {
      const state = [t`Paused`, bytesOf(record), phase.reason].filter(Boolean).join(', ');
      return [`${state}.`, keptUntil(record, now)].filter(Boolean).join(' ');
    }
    case 'needs-file': {
      const reason =
        phase.problem ??
        (Platform.OS === 'web' ? t`A browser cannot reopen a file by itself.` : '');
      const done = formatBytes(record.doneBytes);
      const next = t`Choose the same file again to continue from ${done}.`;
      return [reason, next, keptUntil(record, now)].filter(Boolean).join(' ');
    }
    case 'stopped':
      return phase.problem;
    case 'finished':
      if (uploading) return describeArrival(record);
      return savedIn(record);
  }
}

export function paceOf(leftBytes: number, bytesPerSecond: number | undefined, now: number): string {
  if (!bytesPerSecond) return t`Measuring the speed`;
  const ready = new Date(now + (leftBytes / bytesPerSecond) * 1_000).toISOString();
  const span = spanUntil(ready, now);
  return [formatSpeed(bytesPerSecond), t`${span} left`].join(', ');
}

export function describePace({ record, phase }: Transfer, now: number): string | undefined {
  if (phase.name !== 'moving') return undefined;
  return paceOf(record.sizeBytes - record.doneBytes, phase.bytesPerSecond, now);
}

export function shownPercent({ record, phase }: Transfer): number {
  const done = phase.name === 'checking' ? phase.bytes : record.doneBytes;
  return percentOf(done, record.sizeBytes);
}
