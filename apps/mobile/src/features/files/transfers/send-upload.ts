import type { Api } from '@tsynapse/api';

import { hubFetchWithin } from '@/hub/hub-fetch';
import { unwrap } from '@/hub/unwrap';

import { throwIfAborted } from '../on-device/aborted';
import { UnreadableFileError, type UploadSource } from '../on-device/types';
import { createPace } from './pace';
import { openUpload } from './open-upload';
import { untilAnswered, type Patience } from './patience';
import { canContinueLater, FileNeededError, isRefusal, offsetIn, reportedOffset } from './problems';
import { newId, type Phase, type UploadRecord } from './transfer';

const chunkType = 'application/offset+octet-stream';
const chunkLimit = 90_000;

type SendUpload = {
  readonly api: Api;
  readonly source: UploadSource | undefined;
  readonly signal: AbortSignal;
  readonly patience: Patience;
  readonly record: () => UploadRecord;
  readonly save: (change: Partial<UploadRecord>) => void;
  readonly show: (phase: Phase) => void;
};

type Reached = { readonly uploadId: string; readonly offset: number; readonly limit: number };

export async function sendUpload(options: SendUpload): Promise<string> {
  const { api, source, signal, patience, record, save, show } = options;
  const { sizeBytes } = record();

  async function hash(from: UploadSource): Promise<string> {
    const showBytes = (bytes: number) => show({ name: 'checking', bytes });
    showBytes(0);
    return from.digest({ signal, onProgress: showBytes });
  }

  async function ask(uploadId: string): Promise<Reached> {
    const upload = await untilAnswered(
      () => unwrap(api.GET('/uploads/{uploadId}', { params: { path: { uploadId } }, signal })),
      { signal, patience },
    );
    save({ doneBytes: upload.receivedBytes, discardedAt: upload.expiresAt });
    return { uploadId, offset: upload.receivedBytes, limit: upload.maxChunkBytes };
  }

  async function begin(): Promise<Reached> {
    save({ idempotencyKey: record().idempotencyKey ?? newId('request') });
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

  async function append(uploadId: string, offset: number, bytes: Uint8Array): Promise<number> {
    const { response } = await api.PATCH('/uploads/{uploadId}', {
      params: { path: { uploadId }, header: { 'Upload-Offset': offset } },
      headers: { 'Content-Type': chunkType },
      body: '',
      bodySerializer: () => bytes,
      signal,
      fetch: hubFetchWithin(chunkLimit),
    });
    const reached = offsetIn(response.headers);
    if (reached === undefined) throw new Error('The hub did not say how far the upload got.');
    return reached;
  }

  async function sendFrom(from: UploadSource, { uploadId, offset: start, limit }: Reached) {
    const pace = createPace(limit);
    let offset = start;
    while (offset < sizeBytes) {
      const end = offset + pace.next(sizeBytes - offset);
      const bytes = await from.read(offset, end);
      throwIfAborted(signal);
      if (bytes.byteLength !== end - offset) throw new UnreadableFileError();
      const sentAt = Date.now();
      let reached: number | undefined;
      try {
        reached = await append(uploadId, offset, bytes);
        pace.took(bytes.byteLength, Date.now() - sentAt);
      } catch (error) {
        throwIfAborted(signal);
        if (!canContinueLater(error)) throw error;
        pace.slowDown();
        reached = reportedOffset(error);
        const moved = reached !== undefined && reached > offset;
        if (!moved && !(await patience.canWaitAfter(error))) throw error;
      }
      reached ??= (await ask(uploadId)).offset;
      if (reached > offset) patience.progressed();
      offset = reached;
      save({ doneBytes: offset });
      show({ name: 'moving' });
    }
  }

  async function checkSameFile(from: UploadSource) {
    const { sha256 } = record();
    if (sha256 !== undefined && (await hash(from)) !== sha256) {
      throw new FileNeededError('That is a different file.');
    }
    save({ unchecked: undefined });
  }

  if (source && record().unchecked) await checkSameFile(source);
  const { uploadId } = record();
  if (uploadId !== undefined) {
    const reached = await ask(uploadId);
    if (reached.offset >= sizeBytes) return uploadId;
    if (!source) throw new FileNeededError();
    show({ name: 'moving' });
    await sendFrom(source, reached);
    return uploadId;
  }
  if (!source) throw new FileNeededError();
  const sha256 = record().sha256 ?? (await hash(source));
  save({ sha256 });
  show({ name: 'moving' });
  const begun = await begin();
  await sendFrom(source, begun);
  return begun.uploadId;
}
