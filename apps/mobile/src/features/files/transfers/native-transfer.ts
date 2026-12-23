import type { NativeTransfer } from 'tsynapse-native';

import { anotherFile, appStopped, stops, unknownAnswer } from './problems';
import type { Phase, Stop, Transfer, TransferRecord } from './transfer';

function stopOf({ kind, problem, detail }: NativeTransfer): Stop {
  switch (problem) {
    case 'file-changed':
      return stops.fileChanged;
    case 'gone':
      return kind === 'upload' ? stops.uploadGone : stops.fileGone;
    case 'mismatch':
      return stops.mismatch;
    case 'damaged':
      return stops.damaged;
    case 'hub-full':
      return stops.hubFull;
    case 'phone-full':
      return stops.phoneFull;
    case 'unreadable':
      return stops.unreadable;
    case 'another-file':
    case 'refused':
    case 'app-stopped':
    case null:
      return { problem: detail ?? unknownAnswer, remedy: 'continue' };
  }
}

function phaseOf(transfer: NativeTransfer): Phase {
  const { phase, phaseBytes, bytesPerSecond, problem } = transfer;
  switch (phase) {
    case 'checking':
      return { name: phase, bytes: phaseBytes };
    case 'moving':
      return { name: phase, bytesPerSecond: bytesPerSecond ?? undefined };
    case 'needs-file':
      return { name: phase, problem: problem === 'another-file' ? anotherFile : undefined };
    case 'paused':
      return { name: phase, reason: problem === 'app-stopped' ? appStopped : undefined };
    case 'stopped':
      return { name: phase, ...stopOf(transfer) };
    case 'queued':
    case 'connecting':
    case 'waiting':
    case 'waiting-for-wifi':
    case 'finished':
      return { name: phase };
  }
}

function recordOf(transfer: NativeTransfer): TransferRecord {
  const { id, hubUrl, name, sizeBytes, startedAt, phase } = transfer;
  const doneBytes = phase === 'moving' ? transfer.phaseBytes : transfer.doneBytes;
  const common = { id, hubUrl, name, sizeBytes, startedAt, doneBytes, paused: phase === 'paused' };
  if (transfer.kind === 'download') {
    return {
      ...common,
      kind: 'download',
      fileId: transfer.fileId ?? '',
      mediaType: transfer.mediaType ?? '',
      sha256: transfer.sha256 ?? '',
      finished: phase === 'finished',
      savedUri: transfer.savedUri ?? undefined,
      savedIn: transfer.savedIn ?? undefined,
    };
  }
  return {
    ...common,
    kind: 'upload',
    mediaType: transfer.mediaType ?? undefined,
    discardedAt: transfer.discardedAt ?? undefined,
    recipientId: transfer.recipientId ?? undefined,
    recipientName: transfer.recipientName ?? undefined,
    way: transfer.way ?? undefined,
    triedDirectly: transfer.triedDirectly,
  };
}

export function transferFrom(transfer: NativeTransfer): Transfer {
  return { record: recordOf(transfer), phase: phaseOf(transfer) };
}
