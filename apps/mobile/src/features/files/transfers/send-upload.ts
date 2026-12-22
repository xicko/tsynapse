import type { Api } from '@tsynapse/api';

import { isWorthRetrying } from '@/hub/failure';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { unwrap } from '@/hub/unwrap';

import { throwIfAborted } from '../on-device/aborted';
import { UnreadableFileError, type UploadSource } from '../on-device/types';
import { createPace } from './pace';
import type { Patience } from './patience';
import { canContinueLater, FileNeededError, offsetIn, reportedOffset } from './problems';
import type { Phase, UploadRecord } from './transfer';

const chunkType = 'application/offset+octet-stream';
const chunkLimit = 90_000;
const anyMediaType = 'application/octet-stream';
const mediaTypeShape = /^[\w!#$&^.+-]+\/[\w!#$&^.+-]+$/;

type SendUpload = {
  readonly api: Api;
  readonly source: UploadSource | undefined;
  readonly sourceIsUnknown: boolean;
  readonly onSameSource: () => void;
  readonly signal: AbortSignal;
  readonly patience: Patience;
  readonly record: () => UploadRecord;
  readonly save: (change: Partial<UploadRecord>) => void;
  readonly show: (phase: Phase) => void;
};

type Reached = { readonly uploadId: string; readonly offset: number; readonly limit: number };

export async function sendUpload(options: SendUpload): Promise<string> {
  const { api, source, sourceIsUnknown, onSameSource, signal, patience, record, save, show } =
    options;
  const { sizeBytes } = record();

  async function untilAnswered<Result>(ask: () => Promise<Result>): Promise<Result> {
    for (;;) {
      throwIfAborted(signal);
      try {
        return await ask();
      } catch (error) {
        throwIfAborted(signal);
        if (!isWorthRetrying(error) || !(await patience.canWaitAfter(error))) throw error;
      }
    }
  }

  async function hash(from: UploadSource): Promise<string> {
    const showBytes = (bytes: number) => show({ name: 'checking', bytes });
    showBytes(0);
    return from.digest({ signal, onProgress: showBytes });
  }

  async function ask(uploadId: string): Promise<Reached> {
    const upload = await untilAnswered(() =>
      unwrap(api.GET('/uploads/{uploadId}', { params: { path: { uploadId } }, signal })),
    );
    save({ doneBytes: upload.receivedBytes, discardedAt: upload.expiresAt });
    return { uploadId, offset: upload.receivedBytes, limit: upload.maxChunkBytes };
  }

  async function begin(sha256: string): Promise<Reached> {
    const { name, mediaType = '', keepSeconds } = record();
    const upload = await untilAnswered(() => {
      const expiresAt = keepSeconds && new Date(Date.now() + keepSeconds * 1_000).toISOString();
      return unwrap(
        api.POST('/uploads', {
          body: {
            name,
            sizeBytes,
            sha256,
            mediaType: mediaTypeShape.test(mediaType) ? mediaType : anyMediaType,
            ...(expiresAt ? { expiresAt } : {}),
          },
        }),
      );
    });
    save({ uploadId: upload.id, doneBytes: upload.receivedBytes, discardedAt: upload.expiresAt });
    throwIfAborted(signal);
    return { uploadId: upload.id, offset: upload.receivedBytes, limit: upload.maxChunkBytes };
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

  async function checkSameFile(from: UploadSource, sha256: string | undefined) {
    if (sha256 !== undefined && (await hash(from)) !== sha256) {
      throw new FileNeededError('That is a different file.');
    }
    onSameSource();
  }

  const { uploadId } = record();
  if (uploadId !== undefined) {
    const reached = await ask(uploadId);
    if (reached.offset >= sizeBytes) return uploadId;
    if (!source) throw new FileNeededError();
    if (sourceIsUnknown) await checkSameFile(source, record().sha256);
    show({ name: 'moving' });
    await sendFrom(source, reached);
    return uploadId;
  }
  if (!source) throw new FileNeededError();
  const sha256 = record().sha256 ?? (await hash(source));
  save({ sha256 });
  show({ name: 'moving' });
  const begun = await begin(sha256);
  await sendFrom(source, begun);
  return begun.uploadId;
}
