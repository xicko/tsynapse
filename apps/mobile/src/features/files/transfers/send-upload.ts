import type { Api } from '@tsynapse/api';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { unwrap } from '@/hub/unwrap';

import { throwIfAborted } from '../on-device/aborted';
import type { UploadSource } from '../on-device/types';
import { addThumbnail } from './add-thumbnail';
import { knownHash, type CheckSource } from './check-source';
import { openUpload } from './open-upload';
import { untilAnswered, type Patience } from './patience';
import { FileNeededError, isRefusal } from './problems';
import { sendChunks, type Reached } from './send-chunks';
import { newId } from './transfer';

const fetch = hubFetchWithin(90_000);

export type SendUpload = CheckSource & {
  readonly api: Api;
  readonly source: UploadSource | undefined;
  readonly patience: Patience;
};

export async function sendUpload(options: SendUpload): Promise<void> {
  const { api, source, signal, patience, record, save, show } = options;
  const { sizeBytes } = record();

  async function ask(uploadId: string): Promise<Reached> {
    const upload = await untilAnswered(
      () => unwrap(api.GET('/uploads/{uploadId}', { params: { path: { uploadId } }, signal })),
      { signal, patience },
    );
    save({ doneBytes: upload.receivedBytes, discardedAt: upload.expiresAt });
    return { uploadId, offset: upload.receivedBytes, limit: upload.maxChunkBytes };
  }

  async function begin(): Promise<Reached> {
    const { idempotencyKey, directKey } = record();
    save({ idempotencyKey: idempotencyKey ?? directKey ?? newId('request') });
    try {
      const upload = await untilAnswered(() => openUpload(api, record()), { signal, patience });
      save({ uploadId: upload.id, doneBytes: upload.receivedBytes, discardedAt: upload.expiresAt });
      throwIfAborted(signal);
      return { uploadId: upload.id, offset: upload.receivedBytes, limit: upload.maxChunkBytes };
    } catch (error) {
      if (isRefusal(error)) save({ idempotencyKey: undefined });
      throw error;
    }
  }

  function sendFrom(from: UploadSource, reached: Reached): Promise<void> {
    const onReached = (doneBytes: number) => {
      save({ doneBytes });
      show({ name: 'moving' });
    };
    const chunks = { api, source: from, sizeBytes, signal, patience, fetch, ask, onReached };
    return sendChunks(chunks, reached);
  }

  const { uploadId } = record();
  if (uploadId !== undefined) {
    const reached = await ask(uploadId);
    if (reached.offset >= sizeBytes) return;
    if (!source) throw new FileNeededError();
    show({ name: 'moving' });
    await sendFrom(source, reached);
    return;
  }
  if (!source) throw new FileNeededError();
  await knownHash(options, source);
  show({ name: 'moving' });
  const reached = await begin();
  if (reached.offset === 0) await addThumbnail(api, reached.uploadId, source, signal);
  throwIfAborted(signal);
  await sendFrom(source, reached);
}
