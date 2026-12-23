import { isUnreachable, isWorthRetrying } from '@/hub/failure';

import { isGone, isRefusal } from './problems';

const much = 2 ** 30;
const mostAttemptsWithoutProgress = 3;
const longestAbsence = 10 * 60_000;

export type DirectHope = {
  readonly isLeftAfter: (error: unknown, doneBytes: number) => boolean;
};

export function createDirectHope(sizeBytes: number, doneBytes: number): DirectHope {
  let furthest = doneBytes;
  let attemptsWithoutProgress = 0;
  let awaySince: number | undefined;

  return {
    isLeftAfter: (error, reached) => {
      if (reached > furthest) {
        furthest = reached;
        attemptsWithoutProgress = 0;
        awaySince = undefined;
      }
      if (furthest === 0) return false;
      if (isWorthRetrying(error) && !isUnreachable(error)) {
        awaySince ??= Date.now();
        const hasMuch = furthest >= much || furthest >= sizeBytes / 10;
        return hasMuch && Date.now() - awaySince < longestAbsence;
      }
      attemptsWithoutProgress += 1;
      const mayWork = !isRefusal(error) || isGone(error);
      return mayWork && attemptsWithoutProgress <= mostAttemptsWithoutProgress;
    },
  };
}
