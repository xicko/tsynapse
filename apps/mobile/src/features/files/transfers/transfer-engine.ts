import { ApiError, type Api } from '@tsynapse/api';
import { createStore, type StoreApi } from 'zustand/vanilla';

import { downloadStore } from '../on-device/downloads';
import { dropSource, dropUnknownSources, findSource } from '../on-device/sources';
import { UnreadableFileError, type ChosenFile } from '../on-device/types';
import { fetchDownload } from './fetch-download';
import { createAlarm, createPatience } from './patience';
import { downloadStop, FileNeededError, isGone, isMismatch, uploadStop } from './problems';
import { forgetTransfer, savedTransfers, saveTransfer } from './saved-transfers';
import { sendUpload } from './send-upload';
import type { DownloadRecord, Phase, Transfer, TransferRecord, UploadRecord } from './transfer';
import { createTurns } from './turns';

const atTheSameTime = 2;
const forgottenAfter = 7 * 24 * 60 * 60 * 1_000;

export type DownloadableFile = Pick<
  DownloadRecord,
  'name' | 'mediaType' | 'sizeBytes' | 'sha256'
> & { readonly id: string };

type EngineOptions = {
  readonly api: Api;
  readonly hubUrl: string;
  readonly onUploaded: (name: string) => void;
  readonly onDownloaded: (name: string) => void;
  readonly onTooLateToCancel: (name: string) => void;
};

export type TransferEngine = {
  readonly store: StoreApi<{ readonly transfers: readonly Transfer[] }>;
  readonly start: () => void;
  readonly stop: () => void;
  readonly wake: () => void;
  readonly upload: (file: ChosenFile, keepSeconds?: number) => Promise<void>;
  readonly download: (file: DownloadableFile) => void;
  readonly pause: (transferId: string) => void;
  readonly resume: (transferId: string) => void;
  readonly choose: (transferId: string, file: ChosenFile) => Promise<void>;
  readonly cancel: (transferId: string) => Promise<void>;
};

type Run = { readonly controller: AbortController; readonly ended: Promise<void> };

type Job = {
  transfer: Transfer;
  sourceIsUnknown: boolean;
  run?: Run;
};

export function downloadIdOf(fileId: string): string {
  return `download-${fileId}`;
}

function newUploadId(): string {
  const random = Math.random().toString(36).slice(2, 10);
  return `upload-${Date.now().toString(36)}-${random}`;
}

export function createTransferEngine(options: EngineOptions): TransferEngine {
  const { api, hubUrl, onUploaded, onDownloaded, onTooLateToCancel } = options;
  const store = createStore<{ readonly transfers: readonly Transfer[] }>(() => ({
    transfers: [],
  }));
  const jobs = new Map<string, Job>();
  const alarm = createAlarm();
  const turns = createTurns(atTheSameTime);
  let loaded = false;

  const isKnown = (job: Job) => jobs.get(job.transfer.record.id) === job;

  function publish() {
    store.setState({ transfers: Array.from(jobs.values(), ({ transfer }) => transfer) });
  }

  function save(job: Job, change: Partial<UploadRecord> | Partial<DownloadRecord>) {
    const record = { ...job.transfer.record, ...change } as TransferRecord;
    job.transfer = { ...job.transfer, record };
    if (!isKnown(job)) return;
    saveTransfer(record);
    publish();
  }

  function show(job: Job, phase: Phase) {
    job.transfer = { ...job.transfer, phase };
    if (isKnown(job)) publish();
  }

  function add(record: TransferRecord): Job {
    const job: Job = { transfer: { record, phase: { name: 'queued' } }, sourceIsUnknown: false };
    jobs.set(record.id, job);
    saveTransfer(record);
    publish();
    return job;
  }

  function forget({ transfer: { record } }: Job) {
    jobs.delete(record.id);
    forgetTransfer(record.id);
    publish();
  }

  async function discardUpload(uploadId: string): Promise<'discarded' | 'too-late'> {
    try {
      await api.DELETE('/uploads/{uploadId}', { params: { path: { uploadId } } });
    } catch (error) {
      if (error instanceof ApiError && error.status === 409) return 'too-late';
    }
    return 'discarded';
  }

  async function runUpload(job: Job, record: UploadRecord, signal: AbortSignal) {
    const { id, name } = record;
    await sendUpload({
      api,
      signal,
      source: findSource(id),
      sourceIsUnknown: job.sourceIsUnknown,
      onSameSource: () => {
        job.sourceIsUnknown = false;
      },
      patience: createPatience({ alarm, signal, onWaiting: () => show(job, { name: 'waiting' }) }),
      record: () => job.transfer.record as UploadRecord,
      save: (change) => save(job, change),
      show: (phase) => {
        if (!signal.aborted) show(job, phase);
      },
    });
    if (!isKnown(job)) return;
    forget(job);
    dropSource(id);
    onUploaded(name);
  }

  async function runDownload(job: Job, record: DownloadRecord, signal: AbortSignal) {
    if (!downloadStore) return;
    await fetchDownload({
      api,
      signal,
      record,
      store: downloadStore,
      patience: createPatience({ alarm, signal, onWaiting: () => show(job, { name: 'waiting' }) }),
      save: (change) => save(job, change),
      show: (phase) => {
        if (!signal.aborted) show(job, phase);
      },
    });
    save(job, { finished: true });
    show(job, { name: 'finished' });
    onDownloaded(record.name);
  }

  function forgetFailedUpload(job: Job, record: UploadRecord, error: unknown) {
    if (isGone(error)) save(job, { uploadId: undefined, doneBytes: 0 });
    if (isMismatch(error)) save(job, { uploadId: undefined, sha256: undefined, doneBytes: 0 });
    if (error instanceof UnreadableFileError) {
      if (record.uploadId !== undefined) void discardUpload(record.uploadId);
      dropSource(record.id);
      save(job, { uploadId: undefined, sha256: undefined, doneBytes: 0 });
    }
  }

  function stopAfter(job: Job, error: unknown) {
    const { record } = job.transfer;
    if (error instanceof FileNeededError) {
      dropSource(record.id);
      show(job, { name: 'needs-file', problem: error.problem });
      return;
    }
    if (record.kind === 'upload') forgetFailedUpload(job, record, error);
    if (record.kind === 'download' && isGone(error)) downloadStore?.drop(record.id);
    const stop = record.kind === 'upload' ? uploadStop(error) : downloadStop(error);
    save(job, { stop });
    show(job, { name: 'stopped', ...stop });
  }

  async function work(job: Job, signal: AbortSignal): Promise<void> {
    const { record } = job.transfer;
    let giveBack: (() => void) | undefined;
    try {
      giveBack = await turns.take(signal);
      if (record.kind === 'upload') await runUpload(job, record, signal);
      else await runDownload(job, record, signal);
    } catch (error) {
      if (!signal.aborted) stopAfter(job, error);
    } finally {
      giveBack?.();
    }
  }

  function run(job: Job) {
    const before = job.run;
    before?.controller.abort();
    const controller = new AbortController();
    const ended = (async () => {
      await before?.ended;
      await work(job, controller.signal);
    })();
    job.run = { controller, ended };
    save(job, { paused: false, stop: undefined });
    show(job, { name: 'queued' });
  }

  function restore(job: Job) {
    const { record } = job.transfer;
    if (record.kind === 'download' && record.finished) {
      if (downloadStore?.has(record.id, record.name)) show(job, { name: 'finished' });
      else forget(job);
    } else if (record.stop) {
      show(job, { name: 'stopped', ...record.stop });
    } else if (record.paused) {
      show(job, { name: 'paused' });
    } else {
      run(job);
    }
  }

  function load() {
    const saved = savedTransfers();
    const known = new Set<string>();
    for (const record of saved) {
      if (record.hubUrl === hubUrl) {
        const phase = { name: 'queued' } as const;
        jobs.set(record.id, { transfer: { record, phase }, sourceIsUnknown: false });
      } else if (Date.now() - record.startedAt > forgottenAfter) {
        forgetTransfer(record.id);
        continue;
      }
      known.add(record.id);
    }
    dropUnknownSources(known);
    downloadStore?.dropUnknown(known);
    loaded = true;
  }

  return {
    store,
    start: () => {
      if (!loaded) load();
      for (const job of [...jobs.values()]) restore(job);
    },
    stop: () => {
      for (const { run: current } of jobs.values()) current?.controller.abort();
    },
    wake: alarm.ring,

    upload: async (file, keepSeconds) => {
      const id = newUploadId();
      await file.keep(id);
      const { name, mediaType, sizeBytes } = file;
      const place = { id, hubUrl, startedAt: Date.now(), paused: false, doneBytes: 0 };
      run(add({ kind: 'upload', ...place, name, mediaType, sizeBytes, keepSeconds }));
    },

    download: ({ id: fileId, name, mediaType, sizeBytes, sha256 }) => {
      const id = downloadIdOf(fileId);
      const known = jobs.get(id);
      if (known) {
        const { phase } = known.transfer;
        if (phase.name === 'paused' || phase.name === 'stopped') run(known);
        return;
      }
      const place = { id, hubUrl, startedAt: Date.now(), paused: false, doneBytes: 0 };
      const file = { fileId, name, mediaType, sizeBytes, sha256, finished: false };
      run(add({ kind: 'download', ...place, ...file }));
    },

    pause: (transferId) => {
      const job = jobs.get(transferId);
      if (!job) return;
      job.run?.controller.abort();
      save(job, { paused: true });
      show(job, { name: 'paused' });
    },

    resume: (transferId) => {
      const job = jobs.get(transferId);
      if (job) run(job);
    },

    choose: async (transferId, file) => {
      const job = jobs.get(transferId);
      const record = job?.transfer.record;
      if (!job || record?.kind !== 'upload') {
        file.discard();
        return;
      }
      const continues = record.uploadId !== undefined;
      if (continues && file.sizeBytes !== record.sizeBytes) {
        file.discard();
        show(job, { name: 'needs-file', problem: 'That is a different file.' });
        return;
      }
      await file.keep(transferId);
      if (!continues) {
        const { name, mediaType, sizeBytes } = file;
        save(job, { name, mediaType, sizeBytes, sha256: undefined, doneBytes: 0 });
      }
      job.sourceIsUnknown = continues;
      run(job);
    },

    cancel: async (transferId) => {
      const job = jobs.get(transferId);
      if (!job) return;
      forget(job);
      job.run?.controller.abort();
      await job.run?.ended;
      const { record } = job.transfer;
      if (record.kind === 'download') {
        downloadStore?.drop(record.id);
        return;
      }
      dropSource(record.id);
      if (record.uploadId === undefined) return;
      const outcome = await discardUpload(record.uploadId);
      if (outcome === 'too-late') onTooLateToCancel(record.name);
    },
  };
}
