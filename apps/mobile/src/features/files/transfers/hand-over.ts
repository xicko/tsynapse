import type { DeliveryProgress, FileWish } from '@/desktop/desktop-shell';

import { throwIfAborted } from '../on-device/aborted';
import { addThumbnail } from './add-thumbnail';
import type { SendUpload } from './send-upload';
import { newId, type UploadRecord } from './transfer';

function wishOf(record: UploadRecord, recipientId: string): FileWish {
  const { id, name, keepSeconds, group, folder } = record;
  const { key, name: title, count } = group ?? {};
  const together = key !== undefined && title !== undefined && count !== undefined;
  return {
    id: newId('request'),
    request: id,
    name,
    recipientId,
    keepSeconds,
    ...(together ? { group: { key, name: title, count }, folder } : {}),
  };
}

export async function isHandedOver(options: SendUpload): Promise<boolean> {
  const { api, source, signal, record, save, show } = options;
  const { recipientId, fetchesStraight, sizeBytes } = record();
  if (!recipientId || !fetchesStraight || !source?.handOver) return false;

  const onProgress = ({ step, doneBytes, uploadId }: DeliveryProgress) => {
    if (signal.aborted) return;
    if (step === 'reading') {
      show({ name: 'checking', bytes: doneBytes });
      return;
    }
    if (uploadId !== null && uploadId !== record().uploadId) {
      void addThumbnail(api, uploadId, source, signal);
    }
    save({ way: step, doneBytes, ...(uploadId === null ? {} : { uploadId }) });
    show({ name: step === 'direct' && doneBytes === 0 ? 'connecting' : 'moving' });
  };

  try {
    show({ name: 'checking', bytes: 0 });
    const way = await source.handOver(wishOf(record(), recipientId), { signal, onProgress });
    save({ arrived: true, doneBytes: sizeBytes, ...(way === 'earlier' ? {} : { way }) });
    save({ triedDirectly: record().way === 'hub' });
    return true;
  } catch {
    throwIfAborted(signal);
    save({ way: 'hub', doneBytes: 0, fetchesStraight: undefined });
    return false;
  }
}
