import { Platform } from 'react-native';

import { inside } from '../shown-pages';

type Way = { readonly width: number; readonly count: number; readonly isMirrored: boolean };

const countsFromTheEnd = Platform.OS === 'web';

export function placeOf(page: number, { width, count, isMirrored }: Way): number {
  if (!isMirrored) return (page - 1) * width;
  return countsFromTheEnd ? -(page - 1) * width : (count - page) * width;
}

export function pageAt(place: number, { width, count, isMirrored }: Way): number {
  const passed = width > 0 ? Math.round(Math.abs(place) / width) : 0;
  return inside(isMirrored && !countsFromTheEnd ? count - passed : passed + 1, count);
}
