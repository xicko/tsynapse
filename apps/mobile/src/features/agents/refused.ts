import { ApiError } from '@tsynapse/api';

export function wasRefused(error: unknown): boolean {
  return error instanceof ApiError && error.status < 500;
}
