import { ApiError } from '@tsynapse/api';

import { UnreachableError } from './hub-fetch';

const interrupted = new Set(['AbortError', 'TimeoutError']);

export function isUnreachable(error: unknown): boolean {
  if (error instanceof UnreachableError) return true;
  return error instanceof Error && interrupted.has(error.name);
}

export function failureMessage(error: unknown): string {
  if (error instanceof ApiError) return error.message;
  if (isUnreachable(error)) return 'The hub did not answer.';
  return 'The hub sent an answer this app does not understand.';
}

export function fieldErrors(error: unknown): Readonly<Record<string, string>> {
  if (!(error instanceof ApiError)) return {};
  const found: Record<string, string> = {};
  for (const { location, message } of error.problem?.errors ?? []) {
    const field = location?.replace(/^body\.?/, '');
    if (field && message) found[field] ??= message;
  }
  return found;
}

export function isWorthRetrying(error: unknown): boolean {
  if (error instanceof ApiError) return [502, 503, 504].includes(error.status);
  return isUnreachable(error);
}
