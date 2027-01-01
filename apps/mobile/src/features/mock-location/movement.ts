import type { GeoPoint } from '@tsynapse/api';

export type Repeat = 'once' | 'loop' | 'back-and-forth';

export type Movement = {
  readonly points: readonly GeoPoint[];
  readonly metersPerSecond: number;
  readonly repeat: Repeat;
  readonly isPaused: boolean;
  readonly travelled: number;
  readonly since: string;
};

export type Position = GeoPoint & {
  readonly bearing: number;
  readonly metersPerSecond: number;
  readonly travelled: number;
  readonly isAtEnd: boolean;
};

const earthRadius = 6_371_008.8;
const halfTurn = 180;
const fullTurn = 360;
const aSecond = 1000;

const radians = (degrees: number) => (degrees * Math.PI) / halfTurn;

function wrapped(longitude: number): number {
  if (longitude > halfTurn) return longitude - fullTurn;
  return longitude < -halfTurn ? longitude + fullTurn : longitude;
}

export function metersBetween(from: GeoPoint, to: GeoPoint): number {
  const latitude = Math.sin(radians(to.latitude - from.latitude) / 2);
  const longitude = Math.sin(radians(to.longitude - from.longitude) / 2);
  const part =
    latitude ** 2 +
    Math.cos(radians(from.latitude)) * Math.cos(radians(to.latitude)) * longitude ** 2;
  return 2 * earthRadius * Math.asin(Math.min(1, Math.sqrt(part)));
}

function bearingOf(from: GeoPoint, to: GeoPoint): number {
  const begin = radians(from.latitude);
  const end = radians(to.latitude);
  const turn = radians(to.longitude - from.longitude);
  const east = Math.sin(turn) * Math.cos(end);
  const north = Math.cos(begin) * Math.sin(end) - Math.sin(begin) * Math.cos(end) * Math.cos(turn);
  return ((Math.atan2(east, north) * halfTurn) / Math.PI + fullTurn) % fullTurn;
}

function between(from: GeoPoint, to: GeoPoint, part: number): GeoPoint {
  const turn = wrapped(to.longitude - from.longitude);
  return {
    latitude: from.latitude + (to.latitude - from.latitude) * part,
    longitude: wrapped(from.longitude + turn * part),
  };
}

export function wayOf(points: readonly GeoPoint[], repeat: Repeat): readonly GeoPoint[] {
  if (repeat === 'loop') return [...points, ...points.slice(0, 1)];
  if (repeat === 'back-and-forth') return [...points, ...points.slice(0, -1).reverse()];
  return points;
}

const isSamePoint = (one: GeoPoint, other: GeoPoint | undefined) =>
  one.latitude === other?.latitude && one.longitude === other.longitude;

export function isSameMovement(one: Movement | undefined, other: Movement | undefined): boolean {
  if (!one || !other) return one === other;
  return (
    one.since === other.since &&
    one.travelled === other.travelled &&
    one.metersPerSecond === other.metersPerSecond &&
    one.repeat === other.repeat &&
    one.isPaused === other.isPaused &&
    one.points.length === other.points.length &&
    one.points.every((point, index) => isSamePoint(point, other.points[index]))
  );
}

type Leg = { readonly from: GeoPoint; readonly to: GeoPoint; readonly meters: number };

function legsOf(way: readonly GeoPoint[]): readonly Leg[] {
  return way.flatMap((to, index) => {
    const from = way[index - 1];
    const meters = from ? metersBetween(from, to) : 0;
    return from && meters > 0 ? [{ from, to, meters }] : [];
  });
}

const totalOf = (legs: readonly Leg[]) => legs.reduce((sum, { meters }) => sum + meters, 0);

export const lengthOf = (way: readonly GeoPoint[]): number => totalOf(legsOf(way));

export type Follow = (now: number) => Position | undefined;

export function followerOf(movement: Movement): Follow {
  const { points, metersPerSecond, repeat, isPaused, travelled, since } = movement;
  const [first] = points;
  const legs = legsOf(wayOf(points, repeat));
  const last = legs.at(-1);
  const length = totalOf(legs);
  const speed = isPaused ? 0 : metersPerSecond;
  const began = Date.parse(since);
  if (!first) return () => undefined;
  const still = { bearing: 0, metersPerSecond: 0, travelled: 0, isAtEnd: true };
  if (!last) return () => ({ ...first, ...still });

  return (now) => {
    const passed = travelled + speed * Math.max(0, (now - began) / aSecond);
    if (repeat === 'once' && passed >= length) {
      return { ...last.to, ...still, bearing: bearingOf(last.from, last.to), travelled: length };
    }
    const along = repeat === 'once' ? passed : passed % length;
    let begun = 0;
    const leg =
      legs.find(({ meters }) => {
        if (along < begun + meters) return true;
        begun += meters;
        return false;
      }) ?? last;
    return {
      ...between(leg.from, leg.to, Math.min(1, (along - begun) / leg.meters)),
      bearing: bearingOf(leg.from, leg.to),
      metersPerSecond: speed,
      travelled: along,
      isAtEnd: false,
    };
  };
}
