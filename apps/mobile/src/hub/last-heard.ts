import { storage, storageKeys } from '@/storage/storage';

export function rememberHeard(hubUrl: string): void {
  storage.set(storageKeys.hubHeard, `${Date.now()} ${hubUrl}`);
}

export function lastHeard(hubUrl: string): number | undefined {
  const [at, from] = storage.getString(storageKeys.hubHeard)?.split(' ') ?? [];
  const heard = Number(at);
  return from === hubUrl && heard > 0 ? heard : undefined;
}
