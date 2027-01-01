import type { GeoPoint } from '@tsynapse/api';
import { create } from 'zustand';
import { useShallow } from 'zustand/react/shallow';

import type { Repeat } from './movement';
import { usualKmh, type Going } from './speeds';

export const mostPoints = 49;

type Drawn = {
  readonly points: readonly GeoPoint[];
  readonly past: readonly (readonly GeoPoint[])[];
  readonly chosen: number | undefined;
  readonly isSent: boolean;
};

type Wishes = {
  readonly going: Going;
  readonly kmh: number;
  readonly followsRoads: boolean;
  readonly repeat: Repeat;
  readonly minutes: number;
};

export type Draft = Drawn & Wishes & { readonly deviceId: string | undefined };

const nothing: Drawn = { points: [], past: [], chosen: undefined, isSent: false };

const usual: Wishes = {
  going: 'foot',
  kmh: usualKmh.foot,
  followsRoads: false,
  repeat: 'once',
  minutes: 60,
};

const changed =
  (change: (points: readonly GeoPoint[]) => readonly GeoPoint[]) =>
  ({ points, past }: Drawn): Drawn => ({
    points: change(points),
    past: [...past, points],
    chosen: undefined,
    isSent: false,
  });

const useDraftStore = create<Draft>(() => ({ deviceId: undefined, ...nothing, ...usual }));
const { setState: set } = useDraftStore;

export function useDraft(): Draft {
  return useDraftStore(useShallow((draft) => draft));
}

export const draw = {
  open: (deviceId: string) =>
    set((draft) => (draft.deviceId === deviceId ? draft : { deviceId, ...nothing, ...usual })),
  add: (point: GeoPoint) =>
    set((draft) =>
      draft.points.length < mostPoints ? changed((points) => [...points, point])(draft) : draft,
    ),
  move: (index: number, point: GeoPoint) =>
    set(changed((points) => points.map((other, place) => (place === index ? point : other)))),
  choose: (index: number | undefined) =>
    set(({ chosen }) => ({ chosen: chosen === index ? undefined : index })),
  remove: (index: number) => set(changed((points) => points.filter((_, place) => place !== index))),
  undo: () =>
    set(({ past }) => ({
      points: past.at(-1) ?? [],
      past: past.slice(0, -1),
      chosen: undefined,
      isSent: false,
    })),
  clear: () => set(changed(() => [])),
  begin: (point: GeoPoint) => set(changed(() => [point])),
  send: () => set({ isSent: true, chosen: undefined }),
  wish: (wishes: Partial<Wishes>) => set(wishes),
};
