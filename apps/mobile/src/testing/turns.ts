import { patience } from '@tsynapse/ui/jest/patience';
import { act } from 'react';

const enoughTurns = 5;
const framesOfAMove = 2;

const nextTurn = () => new Promise<void>((resolve) => setTimeout(resolve, 0));
const nextFrame = () => new Promise<number>((resolve) => requestAnimationFrame(resolve));

export async function untilQuiet(isAtRest = () => true): Promise<void> {
  let quiet = 0;
  while (quiet < enoughTurns) {
    await act(nextTurn);
    quiet = isAtRest() ? quiet + 1 : 0;
  }
}

export async function untilDrawn(): Promise<void> {
  for (let frame = 0; frame < framesOfAMove; frame += 1) await act(nextFrame);
  await untilQuiet();
}

export async function until<Found>(look: () => Found | false | null, missing: string) {
  const longestWait = patience().wait;
  const began = performance.now();
  for (;;) {
    const found = look();
    if (found !== false && found !== null) return found;
    if (performance.now() - began > longestWait) throw new Error(missing);
    await untilDrawn();
  }
}
