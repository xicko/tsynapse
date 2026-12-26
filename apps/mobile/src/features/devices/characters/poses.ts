export type CharacterState = 'online' | 'working' | 'offline';

type Pose = {
  readonly cells: readonly number[];
  readonly startOf: (place: number) => number;
};

export const beatsOfARound = 24;
export const beatsOfMovement = 8;

const [still, blink, tailLeft, tailRight] = [0, 1, 2, 3];

const round = (rest: number, ...moves: readonly number[]): readonly number[] => [
  rest,
  ...moves,
  ...Array.from({ length: beatsOfARound - moves.length - 1 }, () => rest),
];

export const poses: Readonly<Record<CharacterState, Pose>> = {
  online: {
    cells: [
      ...round(still, still, blink),
      ...round(still, tailLeft, tailLeft, tailRight, tailRight),
      ...round(still, still, blink),
    ],
    startOf: (place) => (place % 3) * beatsOfARound - (place % 4),
  },
  working: { cells: round(7, 4, 5, 6, 7, 4, 5, 6), startOf: () => 0 },
  offline: { cells: [8], startOf: () => 0 },
};
