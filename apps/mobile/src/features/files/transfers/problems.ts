import { t } from '@lingui/core/macro';
import { ApiError } from '@tsynapse/api';

import { failureMessage, isWorthRetrying } from '@/hub/failure';

import { FullDeviceError, UnreadableFileError } from '../on-device/types';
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

export class StoppedDownloadError extends Error {
  constructor(readonly stop: Stop) {
    super(stop.problem);
    this.name = 'StoppedDownloadError';
  }
}

function statusOf(error: unknown): number | undefined {
  return error instanceof ApiError ? error.status : undefined;
}

export function isGone(error: unknown): boolean {
  return statusOf(error) === 404;
}

function isGroupDeleted(error: unknown): boolean {
  return statusOf(error) === 410;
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

export const anotherFile = t`That is a different file.`;

export const appStopped = t`because you stopped the app`;

export const unknownAnswer = t`The hub sent an answer this app does not understand.`;

export const stops = {
  fileChanged: {
    problem: t`This file was changed or deleted since you chose it.`,
    remedy: 'choose',
  },
  unreadable: {
    problem: t`This file cannot be read right now. Is its drive or network folder connected?`,
    remedy: 'continue',
  },
  uploadGone: {
    problem: t`The hub no longer has this upload. It keeps an unfinished one for a week, or less when it needs the space.`,
    remedy: 'restart',
  },
  groupGone: {
    problem: t`What it was sent with was deleted on the hub, so this file is not sent either.`,
    remedy: 'none',
  },
  mismatch: {
    problem: t`What arrived is not the same as the file, so the hub deleted it.`,
    remedy: 'restart',
  },
  hubFull: {
    problem: t`The hub has no space for this file. Delete something there, then continue.`,
    remedy: 'continue',
  },
  senderGone: {
    problem: t`The device that sends it is offline. It continues by itself when that one is back.`,
    remedy: 'continue',
  },
  fileGone: { problem: t`This file is no longer on the hub.`, remedy: 'none' },
  damaged: { problem: t`What arrived is damaged, so it was deleted.`, remedy: 'restart' },
  phoneFull: {
    problem: t`This phone has no space for the file. Free some space, then continue.`,
    remedy: 'continue',
  },
  computerFull: {
    problem: t`This computer has no space for the file. Free some space, then continue.`,
    remedy: 'continue',
  },
  noDownloadFolder: {
    problem: t`The app cannot write to the folder for downloads of this computer.`,
    remedy: 'continue',
  },
  notFetched: {
    problem: t`This computer could not download the file.`,
    remedy: 'continue',
  },
} as const satisfies Record<string, Stop>;

export function uploadStop(error: unknown): Stop {
  if (error instanceof UnreadableFileError) return stops.fileChanged;
  if (isGone(error)) return stops.uploadGone;
  if (isGroupDeleted(error)) return stops.groupGone;
  if (isMismatch(error)) return stops.mismatch;
  if (statusOf(error) === 507) return stops.hubFull;
  return { problem: failureMessage(error), remedy: 'continue' };
}

export function downloadStop(error: unknown): Stop {
  if (error instanceof StoppedDownloadError) return error.stop;
  if (isGone(error)) return stops.fileGone;
  if (error instanceof DamagedDownloadError || error instanceof UnreadableFileError) {
    return stops.damaged;
  }
  if (error instanceof FullDeviceError) return stops.phoneFull;
  return { problem: failureMessage(error), remedy: 'continue' };
}
