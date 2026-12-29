import { findShell } from '@/desktop/shell';

import { downloadStore } from '../on-device/downloads';
import { dropUnknownSources } from '../on-device/sources';
import { openTabClaims } from '../on-device/tab-claims';
import type { ChosenFile, TabClaims } from '../on-device/types';

import {
  downloadIdOf,
  type DownloadableFile,
  type EngineOptions,
  type TransferEngine,
} from './engine';
import { forgetInShell } from './fetch-with-shell';
import { createAlarm } from './patience';
import { anotherFile } from './problems';
import { createRunner } from './run-transfer';
import { forgetTransfer, savedTransfers } from './saved-transfers';
import {
  isSent,
  mayHaveArrived,
  mayTakeTheHub,
  newId,
  type SentGroup,
  type TransferRecord,
  type UploadRecord,
} from './transfer';
import { createJobs, isCancelled, type Job } from './transfer-jobs';

export type { TransferEngine } from './engine';

const forgottenAfter = 7 * 24 * 60 * 60 * 1_000;

function forgetWhatIsOld(hubUrl: string) {
  for (const { id, hubUrl: other, startedAt } of savedTransfers()) {
    if (other !== hubUrl && Date.now() - startedAt > forgottenAfter) forgetTransfer(id);
  }
  const known = new Set(savedTransfers().map(({ id }) => id));
  dropUnknownSources(known);
  downloadStore?.dropUnknown(known);
}

export function createTransferEngine(options: EngineOptions): TransferEngine {
  const { hubUrl } = options;
  const jobs = createJobs();
  const alarm = createAlarm();
  const run = createRunner({ ...options, jobs, alarm });
  const placeOf = (id: string) => ({
    id,
    hubUrl,
    startedAt: Date.now(),
    paused: false,
    doneBytes: 0,
  });
  let claims: TabClaims | undefined;
  let isTidy = false;

  function restore(job: Job) {
    const { record } = job.transfer;
    if (isSent(job.transfer)) return;
    if (isCancelled(job.transfer)) {
      run(job);
    } else if (record.kind === 'download' && record.finished) {
      if (downloadStore?.has(record.id, record.name)) jobs.show(job, { name: 'finished' });
      else jobs.forget(job);
    } else if (record.stop) {
      jobs.show(job, { name: 'stopped', ...record.stop });
    } else if (record.paused) {
      jobs.show(job, { name: 'paused' });
    } else {
      run(job);
    }
  }

  function savedButUnknown(): readonly TransferRecord[] {
    return savedTransfers().filter((record) => record.hubUrl === hubUrl && !jobs.find(record.id));
  }

  async function adopt() {
    const current = claims;
    const asked = savedButUnknown().map(({ id }) => id);
    if (asked.length === 0) return;
    const held = current ? await current.heldElsewhere(asked) : new Set<string>();
    if (claims !== current) return;
    for (const record of savedButUnknown()) {
      if (asked.includes(record.id) && !held.has(record.id)) restore(jobs.take(record));
    }
  }

  function start() {
    jobs.open();
    if (!isTidy) forgetWhatIsOld(hubUrl);
    isTidy = true;
    claims = openTabClaims?.((transferId) => jobs.find(transferId) !== undefined);
    jobs.all().forEach(restore);
    void adopt();
  }

  function stop() {
    claims?.close();
    claims = undefined;
    jobs.close();
  }

  function fetchFile(file: DownloadableFile, group: SentGroup | undefined) {
    const { id: fileId, name, mediaType, sizeBytes, sha256, folder } = file;
    const id = downloadIdOf(fileId);
    const known = jobs.find(id);
    if (known) {
      const { phase } = known.transfer;
      if (phase.name === 'paused' || phase.name === 'stopped') run(known);
      return;
    }
    const wanted = { fileId, name, mediaType, sizeBytes, sha256, folder, finished: false };
    run(jobs.add({ kind: 'download', ...placeOf(id), ...wanted, group }));
  }

  function pause(job: Job) {
    job.run?.controller.abort();
    jobs.save(job, { paused: true });
    jobs.show(job, { name: 'paused' });
  }

  function takeTheHub(job: Job) {
    if (!mayTakeTheHub(job.transfer)) return;
    jobs.save(job, { way: 'hub', doneBytes: 0, fetchesStraight: undefined });
    run(job);
  }

  async function goOnWith(file: ChosenFile, job: Job, record: UploadRecord) {
    if (file.sizeBytes !== record.sizeBytes) {
      file.discard();
      jobs.show(job, { name: 'needs-file', problem: anotherFile });
      return;
    }
    jobs.save(job, { unchecked: true, fetchesStraight: undefined });
    await file.keep(record.id);
    run(job);
  }

  async function beginAgainWith(file: ChosenFile, job: Job, record: UploadRecord) {
    const { name, mediaType, sizeBytes } = file;
    const anew = { sha256: undefined, unchecked: undefined, doneBytes: 0 };
    await file.keep(record.id);
    jobs.save(job, { name, mediaType, sizeBytes, ...anew });
    run(job);
  }

  async function cancel(job: Job) {
    if (isSent(job.transfer)) {
      jobs.forget(job);
      return;
    }
    const { record } = job.transfer;
    const shell = findShell();
    if (record.kind === 'upload') {
      jobs.save(job, { cancelled: true });
      run(job);
      await job.run?.ended;
      return;
    }
    jobs.forget(job);
    job.run?.controller.abort();
    await job.run?.ended;
    downloadStore?.drop(record.id);
    if (shell) await forgetInShell(shell, record);
  }

  return {
    store: jobs.store,
    start,
    stop,
    wake: () => {
      alarm.ring();
      if (claims) void adopt();
    },

    upload: async (file, keepSeconds, recipient, { group, folder, key } = {}) => {
      const id = newId('upload');
      await file.keep(id);
      const { name, mediaType, sizeBytes } = file;
      const sent = { name, mediaType, sizeBytes, keepSeconds };
      const to = recipient && {
        recipientId: recipient.id,
        recipientName: recipient.name,
        way: recipient.way,
        fetchesStraight: recipient.fetchesStraight,
      };
      const inGroup = group && { group, folder };
      const known = key === undefined ? {} : { directKey: key, triedDirectly: false };
      run(jobs.add({ kind: 'upload', ...placeOf(id), ...sent, ...to, ...inGroup, ...known }));
    },

    download: (files, group) => files.forEach((file) => fetchFile(file, group)),
    pause: (...transferIds) => jobs.shownAmong(transferIds).forEach(pause),
    resume: (...transferIds) => jobs.shownAmong(transferIds).forEach(run),
    takeTheHub: (...transferIds) => jobs.shownAmong(transferIds).forEach(takeTheHub),

    choose: async (transferId, file) => {
      const job = jobs.shown(transferId);
      const record = job?.transfer.record;
      if (!job || record?.kind !== 'upload') file.discard();
      else if (mayHaveArrived(record)) await goOnWith(file, job, record);
      else await beginAgainWith(file, job, record);
    },

    cancel: async (...transferIds) => {
      await Promise.all(jobs.shownAmong(transferIds).map(cancel));
    },
  };
}
