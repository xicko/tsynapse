import type { ScreenshotObstacle, ScreenshotState } from 'tsynapse-native';

import { hubTooOld } from '@/hub/needs-update';
import { clockTime } from '@/time/format-time';

export function beforeTurningOn(computer: string): string {
  return `Every new screenshot goes straight to ${computer}, also with the app closed. Android asks once for the folder: press "Use this folder", then "Allow". tsynapse can read only that folder, and none of your photos.`;
}

export const noComputer =
  'No computer of yours takes files yet. Turn on "Receive files on this computer" in the settings of tsynapse there.';

export function sentText({ sent, lastSentAt }: ScreenshotState, now: number): string {
  if (sent === 0 || lastSentAt === null) return 'None was sent yet.';
  return `${sent.toLocaleString('en')} sent, ${sent === 1 ? 'at' : 'the last one at'} ${clockTime(lastSentAt, now)}.`;
}

export function placeText(computer: string): string {
  return `Every new screenshot goes straight to ${computer}, into "Screenshots" in its folder for received files. Deleting one on this phone does not delete it there.`;
}

const reasons: Readonly<Record<ScreenshotObstacle['reason'], (computer: string) => string>> = {
  'no-access': () => 'Android does not let tsynapse read the folder any more.',
  'hub-away': () => 'The hub cannot be reached.',
  'hub-too-old': () => hubTooOld,
  'computer-away': (computer) => `${computer} cannot be reached.`,
  'computer-gone': (computer) => `${computer} does not take files any more.`,
  'computer-too-old': (computer) => `${computer} needs an update of tsynapse first.`,
  'computer-refuses': (computer) => `${computer} does not take them.`,
  wifi: () => 'More than 100 MB wait for Wi-Fi.',
};

export function obstacleText(
  { reason, waiting, detail }: ScreenshotObstacle,
  computer: string,
): string {
  const why = reasons[reason](computer);
  const said = detail ? ` It says: ${detail}.` : '';
  const held =
    waiting === 0
      ? ''
      : ` ${waiting.toLocaleString('en')} ${waiting === 1 ? 'waits' : 'wait'} on this phone and ${waiting === 1 ? 'goes' : 'go'} by ${waiting === 1 ? 'itself' : 'themselves'} later.`;
  return `${why}${said}${held}`;
}
