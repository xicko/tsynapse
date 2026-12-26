const nearly = 80;
const all = 100;

export type Fullness = 'calm' | 'close' | 'full';

export function fullnessOf(percent: number): Fullness {
  if (percent >= all) return 'full';
  return percent >= nearly ? 'close' : 'calm';
}
