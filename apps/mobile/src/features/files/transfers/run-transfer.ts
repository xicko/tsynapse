import { findShell } from '@/desktop/shell';

import { downloadStore } from '../on-device/downloads';
import { dropSource, findSource } from '../on-device/sources';
import { UnreadableFileError } from '../on-device/types';

import { discardUpload } from './discard-upload';
import type { EngineOptions } from './engine';
import { fetchDownload } from './fetch-download';
import { fetchWithShell } from './fetch-with-shell';
import { createPatience, type Alarm } from './patience';
import { downloadStop, FileNeededError, isGone, isMismatch, uploadStop } from './problems';
import { forgetTransfer } from './saved-transfers';
import { sendFile } from './send-file';
import {
  mayHaveArrived,
  newId,
  type DownloadRecord,
  type Phase,
  type UploadRecord,
} from './transfer';
import { isCancelled, type Job, type Jobs } from './transfer-jobs';
import { createTurns } from './turns';

const limits = { atOnce: 3, largeAtOnce: 2 };
const fromTheStart = {
  uploadId: undefined,
  idempotencyKey: undefined,
  directKey: undefined,
  way: undefined,
  doneBytes: 0,
} as const;

type RunnerOptions = EngineOptions & { readonly jobs: Jobs; readonly alarm: Alarm };

export function createRunner(options: RunnerOptions) {
  const { api, jobs, alarm, onUploaded, onDownloaded, onTooLateToCancel } = options;
  const turns = createTurns(limits);

  function tellUploaded(sent: UploadRecord) {
    const { group } = sent;
    if (!group) onUploaded(sent);
    else if (jobs.isGroupDone(sent)) onUploaded({ ...sent, name: group.name, count: group.count });
  }

  const partsFor = (job: Job, signal: AbortSignal) => ({
    api,
    signal,
    patience: createPatience({
      alarm,
      signal,
      onWaiting: () => jobs.show(job, { name: 'waiting' }),
    }),
    show: (phase: Phase) => {
      if (!signal.aborted) jobs.show(job, phase);
    },
  });

  async function runDiscard(job: Job, record: UploadRecord, signal: AbortSignal) {
    dropSource(record.id);
    const patience = createPatience({ alarm, signal, onWaiting: () => undefined });
    const outcome = await discardUpload({ api, record, signal, patience });
    jobs.forget(job);
    if (outcome === 'too-late') onTooLateToCancel(record.name);
  }

  async function runUpload(job: Job, record: UploadRecord, signal: AbortSignal) {
    const { id, recipientId } = record;
    await sendFile({
      ...partsFor(job, signal),
      alarm,
      source: findSource(id),
      record: () => job.transfer.record as UploadRecord,
      save: (change) => jobs.save(job, change),
    });
    if (isCancelled(job.transfer)) return;
    const sent = job.transfer.record as UploadRecord;
    if (recipientId === undefined) {
      jobs.forget(job);
    } else {
      jobs.show(job, { name: 'finished' });
      forgetTransfer(id);
    }
    dropSource(id);
    tellUploaded(sent);
  }

  async function runDownload(job: Job, record: DownloadRecord, signal: AbortSignal) {
    const shell = findShell();
    const save = (change: Partial<DownloadRecord>) => jobs.save(job, change);
    if (downloadStore) {
      await fetchDownload({ ...partsFor(job, signal), record, store: downloadStore, save });
      save({ finished: true });
      jobs.show(job, { name: 'finished' });
    } else if (shell) {
      await fetchWithShell({ ...partsFor(job, signal), record, shell, save });
      jobs.forget(job);
      if (record.group && jobs.isGroupDone(record)) void shell.tellDownload(record.group.name);
    } else return;
    if (!record.group) onDownloaded(record.name);
    else if (jobs.isGroupDone(record)) onDownloaded(record.group.name);
  }

  function forgetFailedUpload(job: Job, record: UploadRecord, error: unknown) {
    if (isGone(error)) jobs.save(job, { ...fromTheStart, directKey: record.directKey });
    if (isMismatch(error)) jobs.save(job, { ...fromTheStart, sha256: undefined });
    if (error instanceof UnreadableFileError) {
      dropSource(record.id);
      jobs.save(job, { ...fromTheStart, sha256: undefined });
      if (mayHaveArrived(record))
        run(jobs.add({ ...record, id: newId('upload'), cancelled: true }));
    }
  }

  function stopAfter(job: Job, error: unknown) {
    const { record } = job.transfer;
    if (error instanceof FileNeededError) {
      dropSource(record.id);
      jobs.show(job, { name: 'needs-file', problem: error.problem });
      return;
    }
    if (record.kind === 'upload') forgetFailedUpload(job, record, error);
    if (record.kind === 'download' && isGone(error)) {
      downloadStore?.drop(record.id);
      jobs.save(job, { doneBytes: 0 });
    }
    const stop = record.kind === 'upload' ? uploadStop(error) : downloadStop(error);
    jobs.save(job, { stop });
    jobs.show(job, { name: 'stopped', ...stop });
  }

  async function runInTurn(job: Job, signal: AbortSignal): Promise<void> {
    const { record } = job.transfer;
    const giveBack = await turns.take(record.sizeBytes, signal);
    try {
      if (record.kind === 'upload') await runUpload(job, record, signal);
      else await runDownload(job, record, signal);
    } finally {
      giveBack();
    }
  }

  async function work(job: Job, signal: AbortSignal): Promise<void> {
    const { record } = job.transfer;
    try {
      if (record.kind === 'upload' && record.cancelled) await runDiscard(job, record, signal);
      else await runInTurn(job, signal);
    } catch (error) {
      if (!signal.aborted) stopAfter(job, error);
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
    jobs.save(job, { paused: false, stop: undefined });
    jobs.show(job, { name: 'queued' });
  }

  return run;
}
