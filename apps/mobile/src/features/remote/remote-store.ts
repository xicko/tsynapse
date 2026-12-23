import { create } from 'zustand';

import { useHubStore } from '@/hub/hub-store';
import { storage, storageKeys } from '@/storage/storage';

import { readCommands, withCommand, type RecentCommand } from './recent-commands';

export const sections = [
  { value: 'actions', title: 'Actions' },
  { value: 'terminal', title: 'Terminal' },
  { value: 'tools', title: 'Tools' },
] as const;

export type Section = (typeof sections)[number]['value'];

export const sectionNamed = (name: unknown): Section | undefined =>
  sections.find(({ value }) => value === name)?.value;

type Memory = {
  readonly deviceId: string | null;
  readonly section: Section | null;
  readonly commands: readonly RecentCommand[];
};

type RemoteState = Memory & {
  readonly selectDevice: (deviceId: string) => void;
  readonly showSection: (section: Section) => void;
  readonly rememberCommand: (text: string, deviceId: string) => void;
  readonly forgetCommand: (text: string) => void;
  readonly forgetCommands: () => void;
};

const nothing: Memory = { deviceId: null, section: null, commands: [] };

function read(): unknown {
  try {
    return JSON.parse(storage.getString(storageKeys.remoteMemory) ?? 'null');
  } catch {
    return undefined;
  }
}

function recall(hubUrl: string | null): Memory {
  const saved = (read() ?? {}) as Partial<Record<string, unknown>>;
  if (hubUrl === null || saved.hubUrl !== hubUrl) return nothing;
  return {
    deviceId: typeof saved.deviceId === 'string' ? saved.deviceId : null,
    section: sectionNamed(saved.section) ?? null,
    commands: readCommands(saved.commands),
  };
}

export function createRemoteStore() {
  const store = create<RemoteState>((set, get) => {
    const keep = (change: Partial<Memory>) => {
      set(change);
      const { deviceId, section, commands } = get();
      const { hubUrl } = useHubStore.getState();
      storage.set(
        storageKeys.remoteMemory,
        JSON.stringify({ hubUrl, deviceId, section, commands }),
      );
    };
    return {
      ...recall(useHubStore.getState().hubUrl),
      selectDevice: (deviceId) => keep({ deviceId }),
      showSection: (section) => keep({ section }),
      rememberCommand: (text, deviceId) =>
        keep({ commands: withCommand(get().commands, text, deviceId) }),
      forgetCommand: (text) =>
        keep({ commands: get().commands.filter((command) => command.text !== text) }),
      forgetCommands: () => keep({ commands: [] }),
    };
  });
  useHubStore.subscribe(({ hubUrl }, before) => {
    if (hubUrl === before.hubUrl) return;
    const memory = recall(hubUrl);
    if (memory === nothing) storage.delete(storageKeys.remoteMemory);
    store.setState(memory);
  });
  return store;
}

export const useRemoteStore = createRemoteStore();
