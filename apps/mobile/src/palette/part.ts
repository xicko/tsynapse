import type { Entry } from './entry';

export type Part = {
  readonly entries: readonly Entry[];
  readonly isPending: boolean;
  readonly isError: boolean;
};
