import { createStore } from 'zustand/vanilla';

import { downloadStore } from '../on-device/downloads';
import { dropSource, dropUnknownSources, findSource } from '../on-device/sources';
import { openTabClaims } from '../on-device/tab-claims';
import { UnreadableFileError, type TabClaims } from '../on-device/types';
import { discardUpload } from './discard-upload';
import {
  downloadIdOf,
  type DownloadableFile,
  type EngineOptions,
  type TransferEngine,
} from './engine';
import { fetchDownload } from './fetch-download';
import { createGroupSpeeds, noSpeeds } from './group-speeds';
import { createAlarm, createPatience } from './patience';
import {
  anotherFile,
  downloadStop,
  FileNeededError,
  isGone,
  isMismatch,
  uploadStop,
} from './problems';
import { forgetTransfer, savedTransfers, saveTransfer } from './saved-transfers';
import { sendFile } from './send-file';
import {
  isSent,
  mayHaveArrived,
  mayTakeTheHub,
  newId,
  type DownloadRecord,
  type Phase,
  type SentGroup,
  type Transfer,
  type TransferRecord,
  type UploadRecord,
} from './transfer';
import { createSpeedometer, type Speedometer } from './speedometer';
import { createTurns } from './turns';

export type { TransferEngine } from './engine';

const limits = { atOnce: 3, largeAtOnce: 2 };
const forgottenAfter = 7 * 24 * 60 * 60 * 1_000;
const fromTheStart = {
  uploadId: undefined,
  idempotencyKey: undefined,
  directKey: undefined,
  way: undefined,
  doneBytes: 0,
} as const;

type Run = { readonly controller: AbortController; readonly ended: Promise<void> };

type Job = {
  readonly speedometer: Speedometer;
  transfer: Transfer;
  run?: Run;
};

function jobOf(record: TransferRecord): Job {
  return { speedometer: createSpeedometer(), transfer: { record, phase: { name: 'queued' } } };
}

function isCancelled({ record }: Transfer): boolean {
  return record.kind === 'upload' && record.cancelled === true;
}

export function createTransferEngine(options: EngineOptions): TransferEngine {
  const { api, hubUrl, onUploaded, onDownloaded, onTooLateToCancel } = options;
  const store: TransferEngine['store'] = createStore(() => ({
    transfers: [],
    speeds: noSpeeds,
  }));
  const speedsOf = createGroupSpeeds();
  const jobs = new Map<string, Job>();
  const alarm = createAlarm();
  const turns = createTurns(limits);
  let claims: TabClaims | undefined;
  let tidied = false;
  let isStopped = false;

  const isKnown = (job: Job) => jobs.get(job.transfer.record.id) === job;

  function shownJob(transferId: string): Job | undefined {
    const job = jobs.get(transferId);
    return job && !isCancelled(job.transfer) ? job : undefined;
  }

  const shownJobs = (transferIds: readonly string[]) =>
    transferIds.flatMap((id) => shownJob(id) ?? []);

  function publish() {
    const transfers = Array.from(jobs.values(), ({ transfer }) => transfer).filter(
      (transfer) => !isCancelled(transfer),
    );
    store.setState({ transfers, speeds: speedsOf(transfers) });
  }

  function save(job: Job, change: Partial<UploadRecord> | Partial<DownloadRecord>) {
    const record = { ...job.transfer.record, ...change } as TransferRecord;
    job.transfer = { ...job.transfer, record };
    if (!isKnown(job) || isStopped) return;
    saveTransfer(record);
    publish();
  }

  function withSpeed(job: Job, phase: Phase): Phase {
    if (phase.name !== 'moving') return phase;
    return { ...phase, bytesPerSecond: job.speedometer.reached(job.transfer.record.doneBytes) };
  }

  function show(job: Job, phase: Phase) {
    job.transfer = { ...job.transfer, phase: withSpeed(job, phase) };
    if (isKnown(job)) publish();
  }

  function add(record: TransferRecord): Job {
    const job = jobOf(record);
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

  function isGroupDone({ kind, group }: TransferRecord): boolean {
    return Array.from(jobs.values(), ({ transfer }) => transfer)
      .filter(({ record }) => record.kind === kind && record.group?.key === group?.key)
      .every((transfer) => transfer.phase.name === 'finished' || isCancelled(transfer));
  }

  function tellUploaded(sent: UploadRecord) {
    const { group } = sent;
    if (!group) onUploaded(sent);
    else if (isGroupDone(sent)) onUploaded({ ...sent, name: group.name, count: group.count });
  }

  async function runDiscard(job: Job, record: UploadRecord, signal: AbortSignal) {
    dropSource(record.id);
    const patience = createPatience({ alarm, signal, onWaiting: () => undefined });
    const outcome = await discardUpload({ api, record, signal, patience });
    forget(job);
    if (outcome === 'too-late') onTooLateToCancel(record.name);
  }

  async function runUpload(job: Job, record: UploadRecord, signal: AbortSignal) {
    const { id, recipientId } = record;
    await sendFile({
      api,
      signal,
      alarm,
      source: findSource(id),
      patience: createPatience({ alarm, signal, onWaiting: () => show(job, { name: 'waiting' }) }),
      record: () => job.transfer.record as UploadRecord,
      save: (change) => save(job, change),
      show: (phase) => {
        if (!signal.aborted) show(job, phase);
      },
    });
    if (isCancelled(job.transfer)) return;
    const sent = job.transfer.record as UploadRecord;
    if (recipientId === undefined) {
      forget(job);
    } else {
      show(job, { name: 'finished' });
      forgetTransfer(id);
    }
    dropSource(id);
    tellUploaded(sent);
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
    if (!record.group) onDownloaded(record.name);
    else if (isGroupDone(record)) onDownloaded(record.group.name);
  }

  function forgetFailedUpload(job: Job, record: UploadRecord, error: unknown) {
    if (isGone(error)) save(job, { ...fromTheStart, directKey: record.directKey });
    if (isMismatch(error)) save(job, { ...fromTheStart, sha256: undefined });
    if (error instanceof UnreadableFileError) {
      dropSource(record.id);
      save(job, { ...fromTheStart, sha256: undefined });
      if (mayHaveArrived(record)) run(add({ ...record, id: newId('upload'), cancelled: true }));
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
    if (record.kind === 'download' && isGone(error)) {
      downloadStore?.drop(record.id);
      save(job, { doneBytes: 0 });
    }
    const stop = record.kind === 'upload' ? uploadStop(error) : downloadStop(error);
    save(job, { stop });
    show(job, { name: 'stopped', ...stop });
  }

  async function work(job: Job, signal: AbortSignal): Promise<void> {
    const { record } = job.transfer;
    let giveBack: (() => void) | undefined;
    try {
      if (record.kind === 'upload' && record.cancelled) {
        await runDiscard(job, record, signal);
        return;
      }
      giveBack = await turns.take(record.sizeBytes, signal);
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
    if (isSent(job.transfer)) return;
    if (isCancelled(job.transfer)) {
      run(job);
    } else if (record.kind === 'download' && record.finished) {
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

  function tidy() {
    if (tidied) return;
    tidied = true;
    for (const { id, hubUrl: other, startedAt } of savedTransfers()) {
      if (other !== hubUrl && Date.now() - startedAt > forgottenAfter) forgetTransfer(id);
    }
    const known = new Set(savedTransfers().map(({ id }) => id));
    dropUnknownSources(known);
    downloadStore?.dropUnknown(known);
  }

  function savedButUnknown(): readonly TransferRecord[] {
    return savedTransfers().filter((record) => record.hubUrl === hubUrl && !jobs.has(record.id));
  }

  async function adopt() {
    const current = claims;
    const asked = savedButUnknown().map(({ id }) => id);
    if (asked.length === 0) return;
    const held = current ? await current.heldElsewhere(asked) : new Set<string>();
    if (claims !== current) return;
    for (const record of savedButUnknown()) {
      if (!asked.includes(record.id) || held.has(record.id)) continue;
      const job = jobOf(record);
      jobs.set(record.id, job);
      restore(job);
    }
  }

  function fetchFile(file: DownloadableFile, group: SentGroup | undefined) {
    const { id: fileId, name, mediaType, sizeBytes, sha256, folder } = file;
    const id = downloadIdOf(fileId);
    const known = jobs.get(id);
    if (known) {
      const { phase } = known.transfer;
      if (phase.name === 'paused' || phase.name === 'stopped') run(known);
      return;
    }
    const place = { id, hubUrl, startedAt: Date.now(), paused: false, doneBytes: 0 };
    const wanted = { fileId, name, mediaType, sizeBytes, sha256, folder, finished: false };
    run(add({ kind: 'download', ...place, ...wanted, group }));
  }

  async function cancelJob(job: Job) {
    if (isSent(job.transfer)) {
      forget(job);
      return;
    }
    if (job.transfer.record.kind === 'upload') {
      save(job, { cancelled: true });
      run(job);
      await job.run?.ended;
      return;
    }
    forget(job);
    job.run?.controller.abort();
    await job.run?.ended;
    downloadStore?.drop(job.transfer.record.id);
  }

  return {
    store,
    start: () => {
      isStopped = false;
      tidy();
      claims = openTabClaims?.((transferId) => jobs.has(transferId));
      for (const job of [...jobs.values()]) restore(job);
      void adopt();
    },
    stop: () => {
      isStopped = true;
      claims?.close();
      claims = undefined;
      for (const { run: current } of jobs.values()) current?.controller.abort();
    },
    wake: () => {
      alarm.ring();
      if (claims) void adopt();
    },

    upload: async (file, keepSeconds, recipient, inGroup) => {
      const id = newId('upload');
      await file.keep(id);
      const { name, mediaType, sizeBytes } = file;
      const place = { id, hubUrl, startedAt: Date.now(), paused: false, doneBytes: 0 };
      const sent = { name, mediaType, sizeBytes, keepSeconds };
      const to = recipient && {
        recipientId: recipient.id,
        recipientName: recipient.name,
        way: recipient.way,
        fetchesStraight: recipient.fetchesStraight,
      };
      run(add({ kind: 'upload', ...place, ...sent, ...to, ...inGroup }));
    },

    download: (files, group) => {
      for (const file of files) fetchFile(file, group);
    },

    pause: (...transferIds) => {
      for (const job of shownJobs(transferIds)) {
        job.run?.controller.abort();
        save(job, { paused: true });
        show(job, { name: 'paused' });
      }
    },

    resume: (...transferIds) => {
      for (const job of shownJobs(transferIds)) run(job);
    },

    takeTheHub: (...transferIds) => {
      for (const job of shownJobs(transferIds)) {
        if (!mayTakeTheHub(job.transfer)) continue;
        save(job, { way: 'hub', doneBytes: 0, fetchesStraight: undefined });
        run(job);
      }
    },

    choose: async (transferId, file) => {
      const job = shownJob(transferId);
      const record = job?.transfer.record;
      if (!job || record?.kind !== 'upload') {
        file.discard();
        return;
      }
      const continues = mayHaveArrived(record);
      if (continues && file.sizeBytes !== record.sizeBytes) {
        file.discard();
        show(job, { name: 'needs-file', problem: anotherFile });
        return;
      }
      if (continues) save(job, { unchecked: true, fetchesStraight: undefined });
      await file.keep(transferId);
      if (!continues) {
        const { name, mediaType, sizeBytes } = file;
        const anew = { sha256: undefined, unchecked: undefined, doneBytes: 0 };
        save(job, { name, mediaType, sizeBytes, ...anew });
      }
      run(job);
    },

    cancel: async (...transferIds) => {
      await Promise.all(shownJobs(transferIds).map(cancelJob));
    },
  };
}
