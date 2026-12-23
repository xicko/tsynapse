import { ApiError } from '@tsynapse/api';

export function isMissing(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404;
}
