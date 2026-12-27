import { useIsFocused } from 'expo-router';
import { useEffect } from 'react';

import { useHub } from '@/hub/hub-session';
import { storage } from '@/storage/storage';

import { readMarkOf } from './read-mark';
import { useSomebodyHere } from './use-somebody-here';

const usefulFor = 24 * 60 * 60 * 1_000;
const mostAtOnce = 100;

type Item = { readonly id: string; readonly deviceId: string; readonly createdAt: string };

export function useToldAsRead(
  kind: 'note',
  items: readonly Item[] | undefined,
  ownId: string | undefined,
  within?: string,
) {
  const { api, hubUrl } = useHub();
  const isLooking = [useIsFocused(), useSomebodyHere()].every(Boolean);
  const newest = items?.reduce((latest, { id }) => (id > latest ? id : latest), '');

  useEffect(() => {
    if (!isLooking || !items || !newest || !ownId) return;
    const place = readMarkOf(hubUrl, kind, within);
    const through = storage.getString(place) ?? '';
    if (newest <= through) return;
    const fresh = items.filter(
      ({ id, deviceId, createdAt }) =>
        id > through && deviceId !== ownId && Date.now() - Date.parse(createdAt) < usefulFor,
    );
    storage.set(place, newest);
    if (fresh.length === 0) return;
    const body = {
      items: fresh.slice(0, mostAtOnce).map(({ id }) => ({ key: `${kind}:${id}`, id: '' })),
    };
    const params = { path: { deviceId: ownId } };
    api.POST('/devices/{deviceId}/read-messages', { params, body }).catch(() => {
      if (storage.getString(place) === newest) storage.set(place, through);
    });
  }, [api, hubUrl, kind, within, isLooking, items, newest, ownId]);
}
