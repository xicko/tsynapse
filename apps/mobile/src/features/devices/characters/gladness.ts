import type { AgentSession } from '@tsynapse/api';
import { create } from 'zustand';

import { beatsOfARound, beatsOfMovement } from './poses';
import { beat } from './sprite-sheet';

const untilItHopped = (beatsOfARound + beatsOfMovement) * beat;

type Gladness = { readonly glad: ReadonlySet<string> };

const useGladnessStore = create<Gladness>()(() => ({ glad: new Set() }));
const endings = new Map<string, ReturnType<typeof setTimeout>>();

function change(deviceId: string, isGlad: boolean) {
  useGladnessStore.setState(({ glad }) => {
    const others = [...glad].filter((id) => id !== deviceId);
    return { glad: new Set(isGlad ? [...others, deviceId] : others) };
  });
}

export function hopOn(deviceId: string): void {
  clearTimeout(endings.get(deviceId));
  change(deviceId, true);
  const end = () => {
    endings.delete(deviceId);
    change(deviceId, false);
  };
  endings.set(deviceId, setTimeout(end, untilItHopped));
}

export function useIsGlad(deviceId: string): boolean {
  return useGladnessStore(({ glad }) => glad.has(deviceId));
}

type Told = Pick<AgentSession, 'state' | 'unanswered' | 'continues' | 'background'>;

export function hasFinished(now: Told, before: readonly Pick<Told, 'state'>[]): boolean {
  const isDone = now.state === 'idle' && !now.unanswered && !now.continues && !now.background;
  return isDone && before.some(({ state }) => state === 'working');
}
