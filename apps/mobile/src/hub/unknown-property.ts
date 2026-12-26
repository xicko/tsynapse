import { ApiError } from '@tsynapse/api';

export function hasUnknownProperty(error: unknown): boolean {
  if (!(error instanceof ApiError) || error.status !== 422) return false;
  const reasons = error.problem?.errors ?? [];
  return reasons.some(({ message }) => message?.includes('unexpected property') === true);
}
