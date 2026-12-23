import { groupsOf, progressOf } from './grouped-transfers';
import { createSpeedometer, type Speedometer } from './speedometer';
import type { Transfer } from './transfer';

export type GroupSpeeds = ReadonlyMap<string, number>;

export const noSpeeds: GroupSpeeds = new Map();

export function createGroupSpeeds(): (transfers: readonly Transfer[]) => GroupSpeeds {
  let speedometers: ReadonlyMap<string, Speedometer> = new Map();
  return (transfers) => {
    const known = speedometers;
    const kept = new Map<string, Speedometer>();
    const speeds = new Map<string, number>();
    for (const { key, group, transfers: inside } of groupsOf(transfers)) {
      if (!group || !inside.some(({ phase }) => phase.name === 'moving')) continue;
      const speedometer = known.get(key) ?? createSpeedometer();
      kept.set(key, speedometer);
      const speed = speedometer.reached(progressOf(group, inside).doneBytes);
      if (speed !== undefined) speeds.set(key, speed);
    }
    speedometers = kept;
    return speeds.size === 0 ? noSpeeds : speeds;
  };
}
