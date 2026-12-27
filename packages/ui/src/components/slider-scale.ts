import { scale } from '../theme/scale';

export const thumbSize = scale.size[5];
export const target = scale.size.true;

export type SliderScale = {
  readonly least: number;
  readonly most: number;
  readonly step: number;
};

type Place = {
  readonly x: number;
  readonly width: number;
  readonly isRightToLeft: boolean;
};

export function between(wanted: number, least: number, most: number): number {
  'worklet';
  return Math.min(most, Math.max(least, wanted));
}

export function shareOf(value: number, { least, most }: SliderScale): number {
  'worklet';
  return most === least ? 0 : (value - least) / (most - least);
}

export function shareAt({ x, width, isRightToLeft }: Place): number {
  'worklet';
  const fromTheStart = isRightToLeft ? width - x : x;
  return between((fromTheStart - thumbSize / 2) / Math.max(1, width - thumbSize), 0, 1);
}

export function valueAt(share: number, { least, most, step }: SliderScale): number {
  'worklet';
  return between(least + Math.round((share * (most - least)) / step) * step, least, most);
}
