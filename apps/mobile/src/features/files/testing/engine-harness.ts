import { createApi } from '@tsynapse/api';
import { Directory, Paths } from 'expo-file-system';

import { hubFetch } from '@/hub/hub-fetch';
import type { FakeHub } from '@/testing/fake-hub';

import { savedTransfers } from '../transfers/saved-transfers';
import { createTransferEngine, type TransferEngine } from '../transfers/transfer-engine';

const engines: TransferEngine[] = [];

export function startEngine(hub: FakeHub, hubUrl = hub.url) {
  const told = { uploaded: jest.fn(), downloaded: jest.fn(), tooLate: jest.fn() };
  const engine = createTransferEngine({
    api: createApi({ hubUrl, fetch: hubFetch }),
    hubUrl,
    onUploaded: told.uploaded,
    onDownloaded: told.downloaded,
    onTooLateToCancel: told.tooLate,
  });
  engine.start();
  engines.push(engine);
  return { engine, told };
}

export function resetFileSystem(): void {
  for (const entry of Paths.cache.list()) entry.delete();
}

export function stopEngines(): void {
  for (const engine of engines.splice(0)) engine.stop();
}

export async function settle(milliseconds = 1): Promise<void> {
  await jest.advanceTimersByTimeAsync(milliseconds);
}

export async function until(isDone: () => boolean, milliseconds = 120_000): Promise<void> {
  for (let waited = 0; waited < milliseconds; waited += 50) {
    if (isDone()) return;
    await settle(50);
  }
  throw new Error(`Still waiting. The saved transfers are ${JSON.stringify(savedTransfers())}`);
}

export function onlyTransfer(engine: TransferEngine) {
  const { transfers } = engine.store.getState();
  const [transfer] = transfers;
  if (!transfer || transfers.length > 1) throw new Error(`${transfers.length} transfers`);
  return transfer;
}

export function phaseOf(engine: TransferEngine): string {
  const { transfers } = engine.store.getState();
  return transfers.length === 0 ? 'none' : onlyTransfer(engine).phase.name;
}

export function problemOf(engine: TransferEngine): string {
  const { phase } = onlyTransfer(engine);
  return 'problem' in phase ? (phase.problem ?? '') : '';
}

export const localCopies = () => namesIn('uploads');
export const localDownloads = () => namesIn('downloads');

function namesIn(folder: string): readonly string[] {
  const directory = new Directory(Paths.cache, folder);
  return directory.exists ? directory.list().map(({ name }) => name) : [];
}
