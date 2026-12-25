import type { RefObject } from 'react';

export type Turning = {
  readonly part: RefObject<unknown>;
  readonly delay: number;
  readonly isRunning: boolean;
};

export function useTurnInStep(_: Turning): void {
  return undefined;
}
