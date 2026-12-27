export type CharacterState = 'online' | 'inUse' | 'working' | 'glad' | 'waking' | 'offline';

export type Pose = {
  readonly cells: readonly number[];
  readonly phaseOf: (place: number) => number;
};

export const beatsOfARound = 24;
export const beatsOfMovement = 8;

const [still, blink, tailLeft, tailRight] = [0, 1, 2, 3];
const [asleep, stirs, turns, settles] = [8, 9, 10, 11];
const [crouch, leap, stretch, yawn] = [12, 13, 14, 15];

export const round = (rest: number, ...moves: readonly number[]): readonly number[] => [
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
    phaseOf: (place) => (place % 3) * beatsOfARound - (place % 4),
  },
  inUse: {
    cells: round(still, tailLeft, tailLeft, tailRight, tailRight),
    phaseOf: (place) => -(place % 4),
  },
  working: { cells: round(7, 4, 5, 6, 7, 4, 5, 6), phaseOf: () => 0 },
  glad: {
    cells: round(still, crouch, leap, leap, crouch, still, tailLeft, tailLeft),
    phaseOf: () => 0,
  },
  waking: {
    cells: [
      ...round(asleep, stirs, turns, turns, settles),
      ...round(asleep, blink, stretch, stretch, yawn, yawn, yawn, blink),
    ],
    phaseOf: () => 0,
  },
  offline: { cells: [asleep], phaseOf: () => 0 },
};

type Doing = {
  readonly online: boolean;
  readonly isWaking: boolean;
  readonly isGlad: boolean;
  readonly isAtWork: boolean;
  readonly isInUse: boolean;
};

export function stateWhile({ online, isWaking, isGlad, isAtWork, isInUse }: Doing): CharacterState {
  if (!online) return isWaking ? 'waking' : 'offline';
  if (isGlad) return 'glad';
  if (isAtWork) return 'working';
  return isInUse ? 'inUse' : 'online';
}
