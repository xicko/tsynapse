import type { ScreenshotObstacle } from 'tsynapse-native';

import { hubTooOld } from '@/hub/needs-update';

export const beforeTurningOn =
  'Android asks once for the folder: press "Use this folder", then "Allow".';

export const noComputer =
  'To send screenshots, turn on "Receive files on this computer" on one of your computers.';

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
