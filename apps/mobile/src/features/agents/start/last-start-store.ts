import { create } from 'zustand';

import { readAgainWhenHubMoves } from '@/hub/hub-places';
import { storage, storageKeys } from '@/storage/storage';
import { isRecord } from '@/storage/is-record';

import { policies, type ApprovalPolicy } from '../names';

import type { Choices, ComputerChoice } from './choices';

export type LastStart = {
  readonly policy?: ApprovalPolicy;
  readonly mark?: string;
  readonly planFirst?: boolean;
  readonly choices: Choices;
};

type StartsByHub = Readonly<Record<string, LastStart>>;

type LastStartState = {
  readonly byHub: StartsByHub;
  readonly remember: (hubUrl: string, start: LastStart) => void;
};

function isBranches(value: unknown): boolean {
  return isRecord(value) && Object.values(value).every((branch) => typeof branch === 'string');
}

function isChoice(value: unknown): value is ComputerChoice {
  return (
    isRecord(value) &&
    typeof value['provider'] === 'string' &&
    typeof value['model'] === 'string' &&
    ['undefined', 'string'].includes(typeof value['effort']) &&
    Array.isArray(value['directories']) &&
    value['directories'].every((directory) => typeof directory === 'string') &&
    (value['branches'] === undefined || isBranches(value['branches']))
  );
}

function isStart(value: unknown): value is LastStart {
  return (
    isRecord(value) &&
    [undefined, ...policies.map((policy) => policy.value)].some(
      (policy) => policy === value['policy'],
    ) &&
    ['undefined', 'string'].includes(typeof value['mark']) &&
    ['undefined', 'boolean'].includes(typeof value['planFirst']) &&
    isRecord(value['choices']) &&
    Object.values(value['choices']).every(isChoice)
  );
}

export function savedStarts(): StartsByHub {
  try {
    const saved: unknown = JSON.parse(storage.getString(storageKeys.agentsLastStart) ?? '{}');
    if (!isRecord(saved)) return {};
    return Object.fromEntries(
      Object.entries(saved).filter((entry): entry is [string, LastStart] => isStart(entry[1])),
    );
  } catch {
    return {};
  }
}

export const useLastStartStore = create<LastStartState>((set, get) => ({
  byHub: savedStarts(),
  remember: (hubUrl, start) => {
    const byHub = { ...get().byHub, [hubUrl]: start };
    storage.set(storageKeys.agentsLastStart, JSON.stringify(byHub));
    set({ byHub });
  },
}));

readAgainWhenHubMoves(() => useLastStartStore.setState({ byHub: savedStarts() }));
