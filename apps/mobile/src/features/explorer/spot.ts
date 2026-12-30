import type { ExplorerEntry, ExplorerSpot } from '@tsynapse/api';
import type { Href } from 'expo-router';

import { textIn, type ShownAddress } from '@/components/keep-in-address';

export type Spot = Readonly<ExplorerSpot>;

export const here = 'here';

export const partsOf = (path: string): readonly string[] => path.split('/').filter(Boolean);

export const joined = (path: string, name: string): string => (path ? `${path}/${name}` : name);

export const opensAsFolder = ({ kind, leadsTo }: Pick<ExplorerEntry, 'kind' | 'leadsTo'>) =>
  kind === 'folder' || leadsTo === 'folder';

export const opensInPlace = (entry: Pick<ExplorerEntry, 'kind' | 'leadsTo' | 'isArchive'>) =>
  opensAsFolder(entry) || entry.isArchive === true;

const archiveOfComputer = /.\.(zip|tar|tar\.gz|tgz)$/i;
const archiveOfPhone = /.\.zip$/i;

export const opensOutside = ({ deviceId, path }: Spot): boolean =>
  (deviceId === here ? archiveOfPhone : archiveOfComputer).test(path);

export const above = (path: string): string => partsOf(path).slice(0, -1).join('/');

export const addressOf = ({ deviceId, placeId, path }: Spot) => ({
  on: deviceId,
  place: placeId,
  path: path || undefined,
});

export function spotIn(shown: ShownAddress): Spot | undefined {
  const deviceId = textIn(shown, 'on');
  const placeId = textIn(shown, 'place');
  if (!deviceId || !placeId) return undefined;
  return { deviceId, placeId, path: textIn(shown, 'path') ?? '' };
}

export const keyOf = ({ deviceId, placeId, path }: Spot): string =>
  new URLSearchParams({ on: deviceId, place: placeId, path }).toString();

export const spotOfKey = (key: string): Spot | undefined =>
  spotIn(Object.fromEntries(new URLSearchParams(key)));

export const folderPage = (spot: Spot): Href => ({
  pathname: '/storage/browse',
  params: addressOf(spot),
});

export const allPlaces = (spot?: Spot): Href => ({
  pathname: '/storage',
  params: { tab: 'browse', ...(spot ? addressOf(spot) : {}) },
});

export function folderIdOf(_page: string, params: ShownAddress): string {
  const spot = spotIn(params);
  return spot ? keyOf(spot) : '';
}
