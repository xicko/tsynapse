import { ApiError, type Api } from '@tsynapse/api';

import { isWorthRetrying } from '@/hub/failure';
import { UnreachableError } from '@/hub/hub-fetch';

import { endedWithin, throwIfAborted } from '../on-device/aborted';
import { FullDeviceError, type DownloadStore } from '../on-device/types';
import { createPace } from './pace';
import type { Patience } from './patience';
import { DamagedDownloadError, ShortPieceError } from './problems';
import type { DownloadRecord, Phase } from './transfer';

const pieceLimit = 60_000;
const largestPiece = 4 << 20;

type FetchDownload = {
  readonly api: Api;
  readonly store: DownloadStore;
  readonly signal: AbortSignal;
  readonly patience: Patience;
  readonly record: DownloadRecord;
  readonly save: (change: Partial<DownloadRecord>) => void;
  readonly show: (phase: Phase) => void;
};

export async function fetchDownload(options: FetchDownload): Promise<void> {
  const { api, store, signal, patience, record, save, show } = options;
  const { id, fileId, name, sizeBytes, sha256 } = record;

  async function readPiece(start: number, end: number): Promise<Uint8Array> {
    const ask = (within: AbortSignal) =>
      api.GET('/files/{fileId}/content', {
        params: { path: { fileId }, header: { Range: `bytes=${start}-${end - 1}` } },
        parseAs: 'arrayBuffer',
        signal: within,
      });
    try {
      const { data } = await endedWithin(signal, pieceLimit, ask);
      return new Uint8Array(data ?? new ArrayBuffer(0));
    } catch (error) {
      if (error instanceof ApiError || error instanceof UnreachableError) throw error;
      throw new UnreachableError('GET', error);
    }
  }

  async function keep(offset: number, bytes: Uint8Array): Promise<void> {
    try {
      await store.append(id, offset, bytes);
    } catch (cause) {
      throw new FullDeviceError(cause);
    }
  }

  async function receive(): Promise<void> {
    const pace = createPace(largestPiece);
    let offset = store.received(id);
    if (offset > sizeBytes) {
      store.drop(id);
      offset = 0;
    }
    save({ doneBytes: offset });
    if (!store.hasRoomFor(sizeBytes - offset)) throw new FullDeviceError();
    while (offset < sizeBytes) {
      const end = offset + pace.next(sizeBytes - offset);
      const askedAt = Date.now();
      try {
        const bytes = await readPiece(offset, end);
        throwIfAborted(signal);
        if (bytes.byteLength !== end - offset) throw new ShortPieceError();
        pace.took(bytes.byteLength, Date.now() - askedAt);
        await keep(offset, bytes);
        patience.progressed();
        offset = end;
        save({ doneBytes: offset });
        show({ name: 'moving' });
      } catch (error) {
        throwIfAborted(signal);
        const mayPass = isWorthRetrying(error) || error instanceof ShortPieceError;
        if (!mayPass || !(await patience.canWaitAfter(error))) throw error;
        pace.slowDown();
      }
    }
  }

  async function check(): Promise<void> {
    if (sizeBytes === 0) await store.append(id, 0, new Uint8Array(0));
    show({ name: 'checking', bytes: 0 });
    const arrived = await store.digest(id, {
      signal,
      onProgress: (bytes) => show({ name: 'checking', bytes }),
    });
    if (arrived === sha256) return;
    store.drop(id);
    save({ doneBytes: 0 });
    throw new DamagedDownloadError();
  }

  show({ name: 'moving' });
  await receive();
  await check();
  await store.finish(id, name);
}
