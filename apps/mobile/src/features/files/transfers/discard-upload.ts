import type { Api } from '@tsynapse/api';

import { throwIfAborted } from '../on-device/aborted';
import { openUpload } from './open-upload';
import { untilAnswered, type Patience } from './patience';
import { isConflict, isRefusal } from './problems';
import { cancelDirect } from './send-direct';
import { mayBeOnHub, type UploadRecord } from './transfer';

type DiscardUpload = {
  readonly api: Api;
  readonly record: UploadRecord;
  readonly signal: AbortSignal;
  readonly patience: Patience;
};

export async function discardUpload(options: DiscardUpload): Promise<'discarded' | 'too-late'> {
  const { api, record, signal, patience } = options;
  if (record.arrived) return 'too-late';
  if (!mayBeOnHub(record)) return cancelDirect({ api, signal, record: () => record });
  const answered = <Result>(ask: () => Promise<Result>) =>
    untilAnswered(ask, { signal, patience, isWorthRepeating: (error) => !isRefusal(error) });
  try {
    const uploadId = record.uploadId ?? (await answered(() => openUpload(api, record))).id;
    await answered(() => api.DELETE('/uploads/{uploadId}', { params: { path: { uploadId } } }));
  } catch (error) {
    throwIfAborted(signal);
    return isConflict(error) ? 'too-late' : 'discarded';
  }
  return 'discarded';
}
