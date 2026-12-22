import { ApiError } from '@tsynapse/api';

import { failureMessage, isWorthRetrying } from '@/hub/failure';

import { UnreadableFileError } from '../on-device/types';
import type { Stop } from './transfer';

export class FileNeededError extends Error {
  constructor(readonly problem?: string) {
    super(problem ?? 'The file has to be chosen again.');
    this.name = 'FileNeededError';
  }
}

export class DamagedDownloadError extends Error {
  constructor() {
    super('The download does not match the hash of the file.');
    this.name = 'DamagedDownloadError';
  }
}

export class ShortPieceError extends Error {
  constructor() {
    super('The hub sent less of the file than was asked for.');
    this.name = 'ShortPieceError';
  }
}

export class FullDeviceError extends Error {
  constructor(cause?: unknown) {
    super('This device has no room for the file.', { cause });
    this.name = 'FullDeviceError';
  }
}

function statusOf(error: unknown): number | undefined {
  return error instanceof ApiError ? error.status : undefined;
}

export function isGone(error: unknown): boolean {
  return statusOf(error) === 404;
}

export function isConflict(error: unknown): boolean {
  return statusOf(error) === 409;
}

export function isRefusal(error: unknown): boolean {
  const status = statusOf(error);
  return status !== undefined && (status < 500 || status === 507);
}

export function isMismatch(error: unknown): boolean {
  return error instanceof ApiError && error.status === 422 && !error.problem?.errors?.length;
}

export function offsetIn(headers: Headers): number | undefined {
  const text = headers.get('Upload-Offset') ?? '';
  return /^\d+$/.test(text) ? Number(text) : undefined;
}

export function reportedOffset(error: unknown): number | undefined {
  return error instanceof ApiError ? offsetIn(error.headers) : undefined;
}

export function canContinueLater(error: unknown): boolean {
  if (isWorthRetrying(error)) return true;
  return reportedOffset(error) !== undefined && statusOf(error) !== 507;
}

export function uploadStop(error: unknown): Stop {
  if (error instanceof UnreadableFileError) {
    return { problem: 'This file changed or is gone since you chose it.', remedy: 'choose' };
  }
  if (isGone(error)) {
    return {
      problem: 'The hub no longer has this upload. It keeps an unfinished one for a day.',
      remedy: 'restart',
    };
  }
  if (isMismatch(error)) {
    return {
      problem: 'What arrived is not the same as the file, so the hub threw it away.',
      remedy: 'restart',
    };
  }
  if (statusOf(error) === 507) {
    return {
      problem: 'The hub has no room for this file. Delete something there, then continue.',
      remedy: 'continue',
    };
  }
  return { problem: failureMessage(error), remedy: 'continue' };
}

export function downloadStop(error: unknown): Stop {
  if (isGone(error)) return { problem: 'This file is no longer on the hub.', remedy: 'none' };
  if (error instanceof DamagedDownloadError || error instanceof UnreadableFileError) {
    return { problem: 'What arrived is damaged, so it was thrown away.', remedy: 'restart' };
  }
  if (error instanceof FullDeviceError) {
    return {
      problem: 'This phone has no room for the file. Free some space, then continue.',
      remedy: 'continue',
    };
  }
  return { problem: failureMessage(error), remedy: 'continue' };
}
