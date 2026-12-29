import { tsynapseNative } from 'tsynapse-native';
import { create } from 'zustand';

import { storage, storageKeys } from '@/storage/storage';

const minute = 60_000;
const usualDelay = 5;

export const lockDelays = [0, 1, 5, 30] as const;

export type LockDelay = (typeof lockDelays)[number];

type LockState = {
  readonly lockEnabled: boolean;
  readonly lockAfter: LockDelay;
  readonly unlocked: boolean;
  readonly covered: boolean;
  readonly awaySince: number | undefined;
  readonly asking: boolean;
  readonly setLockEnabled: (enabled: boolean) => void;
  readonly lockWhenAsked: () => void;
  readonly setLockAfter: (delay: LockDelay) => void;
  readonly unlock: () => void;
  readonly cover: () => void;
  readonly leave: (now: number) => void;
  readonly comeBack: (now: number) => void;
  readonly ask: () => void;
  readonly answered: (recognised: boolean) => void;
};

const savedDelay = (): LockDelay =>
  lockDelays.find((delay) => delay === storage.getNumber(storageKeys.lockAfter)) ?? usualDelay;

function turnOnWhenAsked(): boolean {
  const isAsked = tsynapseNative.bubbles?.takeLockRequest() ?? false;
  if (isAsked) storage.set(storageKeys.biometricLock, 'on');
  return isAsked;
}

const opened = { unlocked: true, awaySince: undefined } as const;

export const useLockStore = create<LockState>((set) => ({
  lockEnabled: turnOnWhenAsked() || storage.getString(storageKeys.biometricLock) === 'on',
  lockAfter: savedDelay(),
  unlocked: false,
  covered: false,
  awaySince: undefined,
  asking: false,
  setLockEnabled: (lockEnabled) => {
    storage.set(storageKeys.biometricLock, lockEnabled ? 'on' : 'off');
    set({ lockEnabled, ...opened });
  },
  lockWhenAsked: () => {
    if (turnOnWhenAsked()) set({ lockEnabled: true, unlocked: false });
  },
  setLockAfter: (lockAfter) => {
    storage.set(storageKeys.lockAfter, lockAfter);
    set({ lockAfter });
  },
  unlock: () => set(opened),
  cover: () => set({ covered: true }),
  leave: (now) => set(({ awaySince }) => ({ covered: true, awaySince: awaySince ?? now })),
  comeBack: (now) =>
    set(({ awaySince, lockAfter, unlocked }) => {
      const away = awaySince === undefined ? undefined : now - awaySince;
      const inTime = away === undefined || (away >= 0 && away < lockAfter * minute);
      return { covered: false, awaySince: undefined, unlocked: unlocked && inTime };
    }),
  ask: () => set({ asking: true }),
  answered: (recognised) => set({ asking: false, ...(recognised ? opened : {}) }),
}));

tsynapseNative.bubbles?.onLockAsked(() => useLockStore.getState().lockWhenAsked());

export const isLocked = ({ lockEnabled, unlocked }: LockState): boolean => lockEnabled && !unlocked;
