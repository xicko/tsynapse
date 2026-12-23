import type { EarlierTransfer } from 'tsynapse-native';

import { copyOf } from '../on-device/kept-copies';
import { documentOf, forgetDocument } from '../on-device/kept-documents';
import { safeFileName } from '../on-device/safe-file-name';
import { forgetTransfer, savedTransfers } from './saved-transfers';
import type { DownloadRecord, TransferRecord, UploadRecord } from './transfer';

function sourceOf(transferId: string): Partial<EarlierTransfer> {
  const document = documentOf(transferId);
  if (document) {
    const { uri, sizeBytes, modifiedAt } = document;
    return { sourceUri: uri, sourceSizeBytes: sizeBytes, sourceModifiedAt: modifiedAt };
  }
  const copy = copyOf(transferId);
  return copy.exists ? { sourceUri: copy.uri, sourceSizeBytes: copy.size } : {};
}

function stateOfUpload({ cancelled, paused, stop }: UploadRecord, hasSource: boolean) {
  if (cancelled) return 'cancelled';
  if (!hasSource) return 'needs-file';
  return paused || stop ? 'paused' : 'runnable';
}

function stateOfDownload({ finished, paused, stop }: DownloadRecord) {
  if (finished) return 'finished';
  return paused || stop ? 'paused' : 'runnable';
}

function handedOver(record: TransferRecord): EarlierTransfer {
  const { id, kind, hubUrl, name, sizeBytes, doneBytes, startedAt, mediaType, sha256 } = record;
  const common = { id, kind, hubUrl, name, sizeBytes, doneBytes, startedAt, mediaType, sha256 };
  if (record.kind === 'download') {
    const { fileId } = record;
    return { ...common, fileId, fileName: safeFileName(name), state: stateOfDownload(record) };
  }
  const { keepSeconds, uploadId, idempotencyKey, directKey, way, discardedAt } = record;
  const { recipientId, recipientName, unchecked } = record;
  const source = sourceOf(id);
  return {
    ...common,
    ...source,
    ...{ keepSeconds, uploadId, idempotencyKey, directKey, way, discardedAt },
    ...{ recipientId, recipientName, unchecked: unchecked ?? false },
    state: stateOfUpload(record, source.sourceUri !== undefined),
  };
}

export function earlierTransfers(): readonly EarlierTransfer[] {
  return savedTransfers().map(handedOver);
}

export function forgetEarlierTransfer(transferId: string): void {
  forgetTransfer(transferId);
  forgetDocument(transferId);
}
