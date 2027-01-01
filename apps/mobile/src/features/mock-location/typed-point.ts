import type { GeoPoint } from '@tsynapse/api';

const number = String.raw`[-+−]?\d+(?:[.,]\d+)?`;
const degrees = String.raw`([NSEW])?\s*(${number})\s*°?\s*(?:(\d+(?:[.,]\d+)?)\s*['′’]\s*)?(?:(\d+(?:[.,]\d+)?)\s*(?:["″”]|'')\s*)?([NSEW])?`;
const pair = new RegExp(String.raw`^\s*(?:geo:)?${degrees}(?:\s*[,;]\s*|\s+)${degrees}\s*$`, 'iu');
const south = /[sw]/iu;
const alongEast = /[ew]/iu;
const below = /^[-−]/u;
const parts = 60;

const read = (text = '0') => Number(text.replace(',', '.'));

type Side = { readonly value: number; readonly isEast: boolean | undefined };

function sideOf([before, whole, minutes, seconds, after]: readonly (string | undefined)[]): Side {
  const letter = before ?? after;
  const size =
    read(whole?.replace(/^[-+−]/u, '')) + read(minutes) / parts + read(seconds) / parts ** 2;
  const isBelow = below.test(whole ?? '') || (letter !== undefined && south.test(letter));
  return {
    value: isBelow ? -size : size,
    isEast: letter === undefined ? undefined : alongEast.test(letter),
  };
}

export function readPoint(text: string): GeoPoint | undefined {
  const found = pair.exec(text);
  if (!found) return undefined;
  const one = sideOf(found.slice(1, 6));
  const other = sideOf(found.slice(6, 11));
  const isTurned = one.isEast === true || other.isEast === false;
  const [latitude, longitude] = isTurned ? [other.value, one.value] : [one.value, other.value];
  if (Math.abs(latitude) > 90 || Math.abs(longitude) > 180) return undefined;
  return { latitude, longitude };
}

const shownDecimals = 5;

export const pointInWords = ({ latitude, longitude }: GeoPoint): string =>
  `${latitude.toFixed(shownDecimals)}, ${longitude.toFixed(shownDecimals)}`;
