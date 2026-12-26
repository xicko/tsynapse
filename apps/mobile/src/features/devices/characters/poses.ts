export type CharacterState = 'online' | 'working' | 'offline';

const times = (count: number, cell: number): readonly number[] =>
  Array.from({ length: count }, () => cell);

const [still, blink, tailLeft, tailRight] = [0, 1, 2, 3];

export const poses: Readonly<Record<CharacterState, readonly number[]>> = {
  online: [
    still,
    blink,
    ...times(6, still),
    ...times(2, tailLeft),
    ...times(2, tailRight),
    ...times(18, still),
  ],
  working: [4, 5, 6, 7],
  offline: [8, 9, 10, 11].flatMap((cell) => times(5, cell)),
};
