import { t } from '@lingui/core/macro';
import type { Device } from '@tsynapse/api';
import { useQueryClient } from '@tanstack/react-query';
import { useEffect, useEffectEvent, useState, useSyncExternalStore } from 'react';

import { useEventsStatus } from '@/events/use-events-status';
import { agentKeys } from '@/features/agents/keys';
import { useAppVisible } from '@/features/agents/sessions/use-app-visible';
import { nodeKeys } from '@/features/nodes/keys';
import { failureMessage } from '@/hub/failure';
import { timePassed } from '@/time/format-time';
import { useNow } from '@/time/use-now';
import { useItemsOf } from '@/queries/items-of';

import { useDevices } from '../devices-queries';
import { deviceKeys } from '../keys';
import { useQuietWaker } from '../use-wake';
import { wakeResultOf } from '../wake-result';
import { lateText, makeWish, nameThem, progressOf } from './wish';
import { WishKeeper, type WishState } from './wish-keeper';

const second = 1_000;
const lookAgainAfter = 5 * second;
const looksWhileIdle = 60 * second;
const usuallyMissing = t`tsynapse does not answer there. Open it on that computer.`;

export type Errand = {
  readonly computers: readonly string[];
  readonly isReady: (deviceId: string) => boolean;
  readonly about: string;
  readonly here: boolean;
  readonly then?: string;
  readonly missing?: string;
  readonly hindrance?: string | undefined;
  readonly go?: () => void;
};

export type WakingNote = {
  readonly text: string;
  readonly tone: 'calm' | 'hint' | 'problem';
  readonly passed?: string;
};

const nobody: readonly string[] = [];

function useFreshWhile(waiting: boolean) {
  const queryClient = useQueryClient();
  const isBlind = useEventsStatus() !== 'open';
  useEffect(() => {
    if (!waiting || !isBlind) return undefined;
    const timer = setInterval(() => {
      for (const queryKey of [deviceKeys.list, nodeKeys.list, agentKeys.providers]) {
        void queryClient.invalidateQueries({ queryKey });
      }
    }, lookAgainAfter);
    return () => clearInterval(timer);
  }, [waiting, isBlind, queryClient]);
}

type Around = Pick<Errand, 'computers' | 'isReady' | 'then' | 'go'> & {
  readonly devices: readonly Device[];
  readonly open: boolean;
  readonly now: number;
};

function noteOf({ wish, ending }: WishState, around: Around): WakingNote | undefined {
  const { computers, isReady, open, then, go, now } = around;
  if (wish) {
    const passed = timePassed(wish.since, now);
    return {
      tone: 'calm',
      text: [progressOf(wish, around), then].filter(Boolean).join(' '),
      passed,
    };
  }
  if (ending?.tone === 'late' && !go) return undefined;
  if (ending?.tone === 'late') return { tone: 'hint', text: lateText(ending.ids, around) };
  if (ending && (ending.tone === 'hint' || !ending.ids.every(isReady))) return ending;
  return open ? { tone: 'calm', text: progressOf({ ids: computers }, around) } : undefined;
}

export function useWakeThen(errand: Errand) {
  const { computers, isReady, about, here, then, missing = usuallyMissing } = errand;
  const { hindrance, go } = errand;
  const query = useDevices();
  const { refetch } = query;
  const devices = useItemsOf(query, t`devices`);
  const [keeper] = useState(() => new WishKeeper());
  const { wish, ending } = useSyncExternalStore(keeper.subscribe, keeper.read, keeper.read);
  const sendWake = useQuietWaker();
  const visible = useAppVisible();
  const now = useNow(wish ? second : looksWhileIdle);
  useFreshWhile(wish !== undefined && visible);

  const doubt = async (deviceId: string, since: number, failure: Error) => {
    const { data: fresh = [] } = await refetch();
    const device = fresh.find(({ id }) => id === deviceId);
    if (device && (device.online || wakeResultOf(device)?.open)) return;
    keeper.giveUp(since, failureMessage(failure));
  };

  const begin = () => {
    if (keeper.read().wish) return;
    const away = computers.filter((id) => !isReady(id));
    if (away.length === 0) {
      keeper.forget();
      go?.();
      return;
    }
    const next = makeWish(away, { now: Date.now(), about, devices });
    keeper.keep(next);
    for (const device of devices) {
      const isAsked = away.includes(device.id) && !device.online && !wakeResultOf(device)?.open;
      if (isAsked) sendWake(device.id, (failure) => void doubt(device.id, next.since, failure));
    }
  };

  const look = useEffectEvent(() => {
    if (keeper.look({ now: Date.now(), about, here, devices, isReady, missing, hindrance })) go?.();
  });
  useEffect(() => {
    if (visible) look();
  });

  const open = computers.some((id) => {
    const device = devices.find((known) => known.id === id);
    return device !== undefined && !device.online && wakeResultOf(device)?.open === true;
  });
  const ids = wish?.ids ?? nobody;

  return {
    ids,
    names: nameThem(wish ? wish.ids : computers, devices),
    waiting: wish !== undefined,
    open,
    note: noteOf({ wish, ending }, { computers, devices, isReady, open, then, go, now }),
    begin,
    cancel: keeper.forget,
  };
}

export type Waking = ReturnType<typeof useWakeThen>;
