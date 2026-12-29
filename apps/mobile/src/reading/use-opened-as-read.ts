import { use, useEffect } from 'react';

import { PageIsShown } from '@/events/shown-age';
import { useDevices } from '@/features/devices/devices-queries';
import { useHub } from '@/hub/hub-session';

import { useSomebodyHere } from './use-somebody-here';

const usefulFor = 7 * 24 * 60 * 60 * 1_000;
const between = '\n';
const told = new Set<string>();

type Opened = {
  readonly keys: readonly string[];
  readonly at: string | undefined;
  readonly from?: string;
  readonly withEarlier?: boolean;
};

export function useOpenedAsRead({ keys, at, from, withEarlier = false }: Opened): void {
  const { api, hubUrl } = useHub();
  const ownId = useDevices().data?.find(({ current }) => current)?.id;
  const isLooking = [useSomebodyHere(), use(PageIsShown)].every(Boolean);
  const joined = keys.join(between);

  useEffect(() => {
    if (!isLooking || !ownId || ownId === from || !joined || !at) return;
    if (Date.now() - Date.parse(at) > usefulFor) return;
    const opening = [hubUrl, at, joined].join(between);
    if (told.has(opening)) return;
    told.add(opening);
    const items = joined
      .split(between)
      .map((key) => ({ key, id: '', ...(withEarlier ? { withEarlier } : {}) }));
    api
      .POST('/devices/{deviceId}/read-messages', {
        params: { path: { deviceId: ownId } },
        body: { items },
      })
      .catch(() => told.delete(opening));
  }, [api, hubUrl, ownId, from, isLooking, joined, at, withEarlier]);
}
