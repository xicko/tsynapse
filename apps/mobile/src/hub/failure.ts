import { t } from '@lingui/core/macro';
import { ApiError } from '@tsynapse/api';

import { UnreachableError } from './hub-fetch';
import { hubTooOld } from './needs-update';
import { isUnknownToHub } from './older-hub';

export function isUnreachable(error: unknown): boolean {
  return error instanceof UnreachableError;
}

export function isRefused(error: unknown): boolean {
  return error instanceof ApiError && error.status === 403;
}

const loginRefused = 'urn:tsynapse:login-refused';

export function refusedLogin(error: unknown): string | undefined {
  if (!(error instanceof ApiError) || error.problem?.type !== loginRefused) return undefined;
  const { message } = error;
  return t`${message} Switch the account in Tailscale here, or ask the owner of the hub to allow it.`;
}

export function failureMessage(error: unknown): string {
  if (isUnknownToHub(error)) return hubTooOld;
  if (error instanceof ApiError || error instanceof UnreachableError) return error.message;
  return t`The hub sent an answer this app does not understand.`;
}

export const problemOf = (error: unknown): string | undefined =>
  error ? failureMessage(error) : undefined;

export function fieldErrors(error: unknown): Readonly<Record<string, string>> {
  if (!(error instanceof ApiError) || isUnknownToHub(error)) return {};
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
