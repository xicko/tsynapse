import { beatsOfARound, poses, round, type CharacterState, type Pose } from './poses';

export type Goofy = {
  readonly asleep: readonly Pose[];
  readonly online: Pose;
  readonly onlineAndClose: Pose;
};

const [still, asleep, crouch] = [0, 8, 12];
const [bellyUp, upsideDown, withItsToy, likeARug] = [16, 17, 18, 19];
const [sits, reaches, stretches, waves] = [20, 21, 22, 23];
const [looks, narrows, squints, closes] = [24, 25, 26, 27];
const [peeks, comes, stares, blinks] = [28, 29, 30, 31];
const [holds, pushes, flies, falls] = [32, 33, 34, 35];

const turn = (from: number, moves: readonly number[], to: number): readonly number[] => [
  from,
  ...moves,
  ...Array.from({ length: beatsOfARound - moves.length - 1 }, () => to),
];

const longStretch = [
  ...turn(still, [sits, sits, reaches, reaches, stretches, stretches], waves),
  ...turn(waves, [stretches, stretches, reaches, reaches, sits, sits], still),
];

const grumpyLook = [
  ...turn(still, [crouch, crouch], looks),
  ...turn(looks, [narrows, narrows, narrows, squints, squints, squints], closes),
  ...turn(closes, [looks, looks, looks, crouch, crouch], still),
];

const tooClose = [
  ...turn(still, [crouch, crouch, peeks, peeks, comes, comes], stares),
  ...turn(stares, [stares, stares, blinks, blinks], stares),
  ...turn(stares, [comes, comes, peeks, peeks], still),
];

const throwOfTheBalloon = turn(holds, [pushes, pushes, flies, flies, flies, falls, falls], holds);

const balloon = [
  ...turn(still, [crouch, crouch], holds),
  ...throwOfTheBalloon,
  ...throwOfTheBalloon,
  ...turn(holds, [crouch, crouch], still),
];

const roundsBetween = [51, 66, 57, 72] as const;
const calm = [...round(still), ...round(still), ...round(still)];

function standsAndDoes(moves: readonly (readonly number[])[]): Pose {
  const usual = poses.online.cells;
  const cells = moves.flatMap((move, index) => {
    const beats = (roundsBetween[index % roundsBetween.length] ?? 0) * beatsOfARound;
    return [
      ...Array.from({ length: beats }, (_, beat) => usual[beat % usual.length] ?? still),
      ...calm,
      ...move,
    ];
  });
  return { cells, phaseOf: (place) => (place % 3) * beatsOfARound };
}

const anywhere = [longStretch, grumpyLook, balloon];

export const chinchilla: Goofy = {
  asleep: [asleep, bellyUp, upsideDown, withItsToy, likeARug].map((cell) => ({
    cells: [cell],
    phaseOf: () => 0,
  })),
  online: standsAndDoes(anywhere),
  onlineAndClose: standsAndDoes([tooClose, ...anywhere]),
};

type Circumstances = {
  readonly asleepSince?: string | undefined;
  readonly plays: 'nothing' | 'far' | 'close';
};

function sleepingPose({ asleep }: Goofy, since: string | undefined): Pose {
  const seconds = Math.floor(Date.parse(since ?? '') / 1000);
  return asleep[seconds % asleep.length] ?? poses.offline;
}

export function poseOf(
  goofy: Goofy | undefined,
  state: CharacterState,
  { asleepSince, plays }: Circumstances,
): Pose {
  if (goofy && state === 'offline') return sleepingPose(goofy, asleepSince);
  if (!goofy || state !== 'online' || plays === 'nothing') return poses[state];
  return plays === 'close' ? goofy.onlineAndClose : goofy.online;
}
