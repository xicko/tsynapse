import { t } from '@lingui/core/macro';

const beforeTheEnding = 4;
const longestEnding = 8;
const rightToLeft = /[\u0590-\u08FF\uFB1D-\uFDFF\uFE70-\uFEFF]/;

export const noName = t`No name`;

export const isBlank = (name: string): boolean => name.trim() === '';

export const orNoName = (name: string): string => (isBlank(name) ? noName : name);

const lineBreaks = /[\t\n\r\u2028\u2029]+/g;

export const onOneLine = (name: string): string => name.replace(lineBreaks, ' ');

const hyphenInside = /-(?=[^\s-])/g;
const placeToBreak = '\u200B';

export const breakingAtHyphens = (name: string): string =>
  name.replace(hyphenInside, `-${placeToBreak}`);

export function inTwoParts(name: string): readonly [start: string, end: string] {
  if (rightToLeft.test(name)) return [name, ''];
  const letters = Array.from(name);
  const dot = letters.lastIndexOf('.');
  const ending = letters.length - dot;
  const kept = beforeTheEnding + (dot > 0 && ending <= longestEnding ? ending : 0);
  const cut = letters.length - Math.min(kept, Math.floor(letters.length / 2));
  return [letters.slice(0, cut).join(''), letters.slice(cut).join('')];
}
