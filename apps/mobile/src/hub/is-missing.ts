import { ApiError } from '@tsynapse/api';

const wrongIds = [404, 422];

export function isMissing(error: unknown): boolean {
  return error instanceof ApiError && error.status === 404;
}

export function isGone(error: unknown): boolean {
  return error instanceof ApiError && wrongIds.includes(error.status);
}
