import { createStore } from 'zustand/vanilla';

import type { TransferEngine } from './engine';
import { createGroupSpeeds, noSpeeds } from './group-speeds';
import { forgetTransfer, saveTransfer } from './saved-transfers';
import { createSpeedometer, type Speedometer } from './speedometer';
import type { DownloadRecord, Phase, Transfer, TransferRecord, UploadRecord } from './transfer';

type Run = { readonly controller: AbortController; readonly ended: Promise<void> };

export type Job = {
  readonly speedometer: Speedometer;
  transfer: Transfer;
  run?: Run;
};

export type Jobs = ReturnType<typeof createJobs>;

export function isCancelled({ record }: Transfer): boolean {
  return record.kind === 'upload' && record.cancelled === true;
}

export function createJobs() {
  const store: TransferEngine['store'] = createStore(() => ({
    transfers: [],
    speeds: noSpeeds,
  }));
  const speedsOf = createGroupSpeeds();
  const jobs = new Map<string, Job>();
  let isClosed = false;

  const all = () => Array.from(jobs.values());
  const isKnown = (job: Job) => jobs.get(job.transfer.record.id) === job;

  function shown(transferId: string): Job | undefined {
    const job = jobs.get(transferId);
    return job && !isCancelled(job.transfer) ? job : undefined;
  }

  function publish() {
    const transfers = all()
      .map(({ transfer }) => transfer)
      .filter((transfer) => !isCancelled(transfer));
    store.setState({ transfers, speeds: speedsOf(transfers) });
  }

  function take(record: TransferRecord): Job {
    const transfer: Transfer = { record, phase: { name: 'queued' } };
    const job: Job = { speedometer: createSpeedometer(), transfer };
    jobs.set(record.id, job);
    return job;
  }

  function add(record: TransferRecord): Job {
    const job = take(record);
    saveTransfer(record);
    publish();
    return job;
  }

  function save(job: Job, change: Partial<UploadRecord> | Partial<DownloadRecord>) {
    const record = { ...job.transfer.record, ...change } as TransferRecord;
    job.transfer = { ...job.transfer, record };
    if (!isKnown(job) || isClosed) return;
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

  function forget({ transfer: { record } }: Job) {
    jobs.delete(record.id);
    forgetTransfer(record.id);
    publish();
  }

  function isGroupDone({ kind, group }: TransferRecord): boolean {
    return all()
      .map(({ transfer }) => transfer)
      .filter(({ record }) => record.kind === kind && record.group?.key === group?.key)
      .every((transfer) => transfer.phase.name === 'finished' || isCancelled(transfer));
  }

  function open() {
    isClosed = false;
  }

  function close() {
    isClosed = true;
    for (const { run } of all()) run?.controller.abort();
  }

  return {
    store,
    open,
    close,
    all,
    find: (transferId: string) => jobs.get(transferId),
    shown,
    shownAmong: (transferIds: readonly string[]) => transferIds.flatMap((id) => shown(id) ?? []),
    take,
    add,
    save,
    show,
    forget,
    isGroupDone,
  };
}
