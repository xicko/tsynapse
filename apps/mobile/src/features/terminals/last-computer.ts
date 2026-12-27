import { storage, storageKeys } from '@/storage/storage';

export const lastComputer = () => storage.getString(storageKeys.terminalComputer);

export const rememberComputer = (nodeId: string) =>
  storage.set(storageKeys.terminalComputer, nodeId);
