import { t } from '@lingui/core/macro';
import type { MenuItem } from '@tsynapse/ui';
import { useEffect, useEffectEvent } from 'react';

import { useTellMissing } from '@/queries/missing-parts';

import { usePlaces } from './explorer-queries';
import { isSamePlace, useLastFoldersStore } from './last-folders';
import { factsOfPlace, nameOfPlace, placeIcons } from './place-words';
import { keyOf, partsOf, type Spot } from './spot';

export function useOtherPlaces(
  spot: Spot,
  hostName: string | undefined,
  onGo: (spot: Spot) => void,
): readonly MenuItem[] {
  const query = usePlaces(spot.deviceId);
  useTellMissing(query, t`places`);
  const places = query.data ?? [];
  const last = useLastFoldersStore((state) => state.folders);
  const visit = useLastFoldersStore((state) => state.visit);
  const place = places.find(({ id }) => id === spot.placeId);
  const placeName = place && nameOfPlace(place);
  const folderName = partsOf(spot.path).at(-1);
  const key = keyOf(spot);

  const remember = useEffectEvent(() => {
    if (placeName === undefined) return;
    const detail = [hostName, folderName === undefined ? undefined : placeName];
    visit({ spot, name: folderName ?? placeName, detail: detail.filter(Boolean).join(' · ') });
  });
  useEffect(() => remember(), [key, placeName, hostName]);

  const lastElsewhere = last.filter((folder) => !isSamePlace(folder.spot, spot));
  const besides = places
    .filter(({ state }) => state === 'ready')
    .map((other) => ({ other, target: { ...spot, placeId: other.id, path: '' } }))
    .filter(({ target }) => !isSamePlace(target, spot))
    .filter(({ target }) => !lastElsewhere.some((folder) => isSamePlace(folder.spot, target)));
  return [
    ...lastElsewhere.map((folder) => ({
      name: keyOf(folder.spot),
      label: folder.name,
      detail: folder.detail,
      part: t`Last opened`,
      run: () => onGo(folder.spot),
    })),
    ...besides.map(({ other, target }) => ({
      name: keyOf(target),
      label: nameOfPlace(other),
      detail: other.kind === 'server' ? factsOfPlace(other) : undefined,
      icon: placeIcons[other.kind],
      part: hostName,
      run: () => onGo(target),
    })),
  ];
}
