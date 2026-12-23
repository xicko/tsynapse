export type Place = { readonly scale: number; readonly x: number; readonly y: number };
export type Point = { readonly x: number; readonly y: number };
export type Frame = { readonly width: number; readonly height: number };

export const largestScale = 6;

function within(value: number, size: number, scale: number): number {
  'worklet';
  const reach = (size * (scale - 1)) / 2;
  return Math.min(Math.max(value, -reach), reach);
}

export function movedBy(from: Place, by: Point, { width, height }: Frame): Place {
  'worklet';
  const { scale } = from;
  return {
    scale,
    x: within(from.x + by.x, width, scale),
    y: within(from.y + by.y, height, scale),
  };
}

type Pinched = { readonly held: Point; readonly now: Point; readonly scale: number };

export function zoomedTo(from: Place, { held, now, scale: wanted }: Pinched, frame: Frame): Place {
  'worklet';
  const scale = Math.min(Math.max(wanted, 1), largestScale);
  const grown = scale / from.scale;
  const middleX = frame.width / 2;
  const middleY = frame.height / 2;
  return {
    scale,
    x: within(now.x - middleX - grown * (held.x - middleX - from.x), frame.width, scale),
    y: within(now.y - middleY - grown * (held.y - middleY - from.y), frame.height, scale),
  };
}
