import { between, type SliderScale } from '../../components/slider-scale';

export type Span = readonly [from: number, to: number];
export type SpanEnd = 0 | 1;

export function endNear(wanted: number, [from, to]: Span): SpanEnd | undefined {
  'worklet';
  if (from === to && wanted === from) return undefined;
  if (wanted <= from) return 0;
  if (wanted >= to) return 1;
  return wanted - from <= to - wanted ? 0 : 1;
}

export function moved([from, to]: Span, end: SpanEnd, wanted: number, scale: SliderScale): Span {
  'worklet';
  return end === 0
    ? [between(wanted, scale.least, to), to]
    : [from, between(wanted, from, scale.most)];
}

export function wantedByKey(
  key: string,
  now: number,
  { least, most, step }: SliderScale,
  isRightToLeft: boolean,
): number | undefined {
  const sideways = isRightToLeft ? -step : step;
  switch (key) {
    case 'ArrowUp':
      return now + step;
    case 'ArrowDown':
      return now - step;
    case 'ArrowRight':
      return now + sideways;
    case 'ArrowLeft':
      return now - sideways;
    case 'PageUp':
      return now + 10 * step;
    case 'PageDown':
      return now - 10 * step;
    case 'Home':
      return least;
    case 'End':
      return most;
    default:
      return undefined;
  }
}
