import { Platform } from 'react-native';

import { spanUntil } from '@/time/format-time';

import { formatBytes, formatSpeed, percentOf } from '../file-facts';
import type { Transfer, TransferRecord, UploadRecord } from './transfer';

function progressOf({ doneBytes, sizeBytes }: TransferRecord): string {
  return `${formatBytes(doneBytes)} of ${formatBytes(sizeBytes)}`;
}

function keptUntil(record: TransferRecord, now: number): string {
  if (record.kind !== 'upload' || !record.discardedAt) return '';
  if (Date.parse(record.discardedAt) <= now) return '';
  return ` The hub keeps it for ${spanUntil(record.discardedAt, now)}.`;
}

export function recipientOf(record: TransferRecord): string {
  return (record.kind === 'upload' && record.recipientName) || 'the other device';
}

export function awaitedBy(record: TransferRecord): string {
  const isDirect = record.kind === 'upload' && record.way === 'direct';
  return isDirect ? `the connection to ${recipientOf(record)}` : 'the hub';
}

export function describeMovement(record: TransferRecord): string {
  if (record.kind === 'download') return 'Downloading';
  if (record.way === 'direct') return `Sending straight to ${recipientOf(record)}`;
  return record.recipientId ? `Uploading to the hub for ${recipientOf(record)}` : 'Uploading';
}

export function describeArrival(record: UploadRecord): string {
  const name = recipientOf(record);
  if (record.way === 'direct') return `Arrived on ${name}. It went straight there.`;
  const triedDirectly = record.triedDirectly ?? record.directKey !== undefined;
  if (!triedDirectly) return `On the hub. ${name} takes it from there.`;
  return `On the hub, because ${name} could not be reached directly. ${name} takes it from there.`;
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
    case 'connecting':
      return `Connecting to ${recipientOf(record)}`;
    case 'moving':
      return `${describeMovement(record)}, ${progressOf(record)}`;
    case 'waiting':
      return `Waiting for ${awaitedBy(record)} at ${progressOf(record)}. It goes on by itself.`;
    case 'waiting-for-wifi':
      return `Waits for Wi-Fi, ${progressOf(record)}`;
    case 'paused': {
      const reason = phase.reason ? `, ${phase.reason}` : '';
      return `Paused at ${progressOf(record)}${reason}.${keptUntil(record, now)}`;
    }
    case 'needs-file': {
      const reason =
        phase.problem ?? (Platform.OS === 'web' ? 'A browser cannot reopen a file by itself.' : '');
      const next = `Choose the same file again to go on from ${formatBytes(record.doneBytes)}.`;
      return `${reason} ${next}${keptUntil(record, now)}`.trim();
    }
    case 'stopped':
      return phase.problem;
    case 'finished':
      if (uploading) return describeArrival(record);
      return record.savedIn ? `Saved in ${record.savedIn}` : 'Downloaded to this device';
  }
}

export function paceOf(leftBytes: number, bytesPerSecond: number | undefined, now: number): string {
  if (!bytesPerSecond) return 'Measuring the speed';
  const ready = new Date(now + (leftBytes / bytesPerSecond) * 1_000).toISOString();
  return `${formatSpeed(bytesPerSecond)}, ${spanUntil(ready, now)} left`;
}

export function describePace({ record, phase }: Transfer, now: number): string | undefined {
  if (phase.name !== 'moving') return undefined;
  return paceOf(record.sizeBytes - record.doneBytes, phase.bytesPerSecond, now);
}

export function shownPercent({ record, phase }: Transfer): number {
  const done = phase.name === 'checking' ? phase.bytes : record.doneBytes;
  return percentOf(done, record.sizeBytes);
}
