import type { GeoPoint } from '@tsynapse/api';
import { create } from 'zustand';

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

export type Draft = Drawn & Wishes;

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

type Drafts = Readonly<Record<string, Draft>>;

const fresh: Draft = { ...nothing, ...usual };
const useDraftStore = create<Drafts>(() => ({}));
const { setState: set } = useDraftStore;

export function useDraft(deviceId: string): Draft {
  return useDraftStore((drafts) => drafts[deviceId] ?? fresh);
}

export function drawOn(deviceId: string) {
  const alter = (change: (draft: Draft) => Partial<Draft>) =>
    set((drafts) => {
      const draft = drafts[deviceId] ?? fresh;
      return { [deviceId]: { ...draft, ...change(draft) } };
    });
  return {
    add: (point: GeoPoint) =>
      alter((draft) =>
        draft.points.length < mostPoints ? changed((points) => [...points, point])(draft) : draft,
      ),
    move: (index: number, point: GeoPoint) =>
      alter(changed((points) => points.map((other, place) => (place === index ? point : other)))),
    choose: (index: number | undefined) =>
      alter(({ chosen }) => ({ chosen: chosen === index ? undefined : index })),
    remove: (index: number) =>
      alter(changed((points) => points.filter((_, place) => place !== index))),
    undo: () =>
      alter(({ past }) => ({
        points: past.at(-1) ?? [],
        past: past.slice(0, -1),
        chosen: undefined,
        isSent: false,
      })),
    clear: () => alter(changed(() => [])),
    begin: (point: GeoPoint) => alter(changed(() => [point])),
    hasSent: (sent: readonly GeoPoint[]) =>
      alter(({ points }) => (points === sent ? { isSent: true, chosen: undefined } : {})),
    wish: (wishes: Partial<Wishes>) => alter(() => wishes),
  };
}
