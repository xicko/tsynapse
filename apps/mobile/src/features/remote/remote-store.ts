import { t } from '@lingui/core/macro';
import { create } from 'zustand';

import { useHubStore } from '@/hub/hub-store';
import { storage, storageKeys } from '@/storage/storage';

import { readCommands, withCommand, withForgotten, type RecentCommand } from './recent-commands';
import { choiceNamed, type QualityChoice } from './screen/quality';

export const sections = [
  { value: 'screen', title: t`Screen` },
  { value: 'actions', title: t`Actions` },
  { value: 'terminal', title: t`Terminal` },
  { value: 'tools', title: t`Tools` },
] as const;

export type Section = (typeof sections)[number]['value'];

export const sectionNamed = (name: unknown): Section | undefined =>
  sections.find(({ value }) => value === name)?.value;

type Memory = {
  readonly deviceId: string | null;
  readonly section: Section | null;
  readonly commands: readonly RecentCommand[];
  readonly quality: QualityChoice;
};

type BringBack = () => void;
type ScreenRequest = { readonly deviceId: string };

type RemoteState = Memory & {
  readonly screenRequest: ScreenRequest | null;
  readonly unsentCommand: string;
  readonly askForScreen: (deviceId: string) => void;
  readonly leaveScreen: () => void;
  readonly chooseQuality: (quality: QualityChoice) => void;
  readonly selectDevice: (deviceId: string) => void;
  readonly showSection: (section: Section) => void;
  readonly typeCommand: (text: string) => void;
  readonly rememberCommand: (text: string, deviceId: string) => void;
  readonly forgetCommand: (text: string) => BringBack;
  readonly forgetCommands: () => BringBack;
};

const nothing: Memory = { deviceId: null, section: null, commands: [], quality: 'automatic' };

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
    quality: choiceNamed(saved.quality),
  };
}

export function createRemoteStore() {
  const store = create<RemoteState>((set, get) => {
    const keep = (change: Partial<Memory>) => {
      set(change);
      const { deviceId, section, commands, quality } = get();
      const { hubUrl } = useHubStore.getState();
      storage.set(
        storageKeys.remoteMemory,
        JSON.stringify({ hubUrl, deviceId, section, commands, quality }),
      );
    };
    const keepOnly = (kept: readonly RecentCommand[]): BringBack => {
      const { commands: before } = get();
      const { hubUrl } = useHubStore.getState();
      keep({ commands: kept });
      return () => {
        if (useHubStore.getState().hubUrl !== hubUrl) return;
        keep({ commands: withForgotten(get().commands, before) });
      };
    };
    return {
      ...recall(useHubStore.getState().hubUrl),
      screenRequest: null,
      unsentCommand: '',
      askForScreen: (deviceId) => set({ screenRequest: { deviceId } }),
      leaveScreen: () => set({ screenRequest: null }),
      chooseQuality: (quality) => keep({ quality }),
      selectDevice: (deviceId) => keep({ deviceId }),
      showSection: (section) => keep({ section }),
      typeCommand: (unsentCommand) => set({ unsentCommand }),
      rememberCommand: (text, deviceId) =>
        keep({ commands: withCommand(get().commands, text, deviceId) }),
      forgetCommand: (text) => keepOnly(get().commands.filter((command) => command.text !== text)),
      forgetCommands: () => keepOnly([]),
    };
  });
  useHubStore.subscribe(({ hubUrl }, before) => {
    if (hubUrl === before.hubUrl) return;
    const memory = recall(hubUrl);
    if (memory === nothing) storage.delete(storageKeys.remoteMemory);
    store.setState({ ...memory, screenRequest: null, unsentCommand: '' });
  });
  return store;
}

export const useRemoteStore = createRemoteStore();
