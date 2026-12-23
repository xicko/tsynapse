import type { Api } from '@tsynapse/api';

import { throwIfAborted } from '../on-device/aborted';
import { UnreadableFileError, type UploadSource } from '../on-device/types';
import { createPace } from './pace';
import type { Patience } from './patience';
import { canContinueLater, offsetIn, reportedOffset } from './problems';

const chunkType = 'application/offset+octet-stream';

export type Reached = {
  readonly uploadId: string;
  readonly offset: number;
  readonly limit: number;
};

type SendChunks = {
  readonly api: Api;
  readonly source: UploadSource;
  readonly sizeBytes: number;
  readonly signal: AbortSignal;
  readonly patience: Patience;
  readonly fetch: (request: Request) => Promise<Response>;
  readonly ask: (uploadId: string) => Promise<Reached>;
  readonly onReached: (offset: number) => void;
};

export async function sendChunks(options: SendChunks, from: Reached): Promise<void> {
  const { api, source, sizeBytes, signal, patience, fetch, ask, onReached } = options;
  const { uploadId, limit } = from;

  async function append(offset: number, bytes: Uint8Array): Promise<number> {
    const { response } = await api.PATCH('/uploads/{uploadId}', {
      params: { path: { uploadId }, header: { 'Upload-Offset': offset } },
      headers: { 'Content-Type': chunkType },
      body: '',
      bodySerializer: () => bytes,
      signal,
      fetch,
    });
    const reached = offset + bytes.byteLength;
    if (offsetIn(response.headers) !== reached) {
      throw new Error('The answer does not say that the whole chunk arrived.');
    }
    return reached;
  }

  const pace = createPace(limit);
  let { offset } = from;
  let furthest = offset;
  while (offset < sizeBytes) {
    const end = offset + pace.next(sizeBytes - offset);
    const bytes = await source.read(offset, end);
    throwIfAborted(signal);
    if (bytes.byteLength !== end - offset) throw new UnreadableFileError();
    const sentAt = Date.now();
    let reached: number | undefined;
    try {
      reached = await append(offset, bytes);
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
    if (reached > furthest) {
      patience.progressed();
      furthest = reached;
    }
    offset = reached;
    onReached(offset);
  }
}
