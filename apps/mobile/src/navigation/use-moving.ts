import { useEffect, useState } from 'react';

const twoFrames = 60;

export function useMoving(open: boolean, duration: number): boolean {
  const [settled, setSettled] = useState(open);
  const moves = settled !== open;
  useEffect(() => {
    if (!moves) return undefined;
    const timer = setTimeout(() => setSettled(open), duration + twoFrames);
    return () => clearTimeout(timer);
  }, [moves, open, duration]);
  return moves;
}
