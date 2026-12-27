import { plural, t } from '@lingui/core/macro';
import type { ScreenshotObstacle } from 'tsynapse-native';

import { hubTooOld } from '@/hub/needs-update';

export const noComputer = t`To send screenshots, turn on "Receive files" on one of your computers.`;

const reasons: Readonly<Record<ScreenshotObstacle['reason'], (computer: string) => string>> = {
  'no-access': () => t`Android does not let tsynapse read the folder any more.`,
  'hub-away': () => t`The hub cannot be reached.`,
  'hub-too-old': () => hubTooOld,
  'computer-away': (computer) => t`${computer} cannot be reached.`,
  'computer-gone': (computer) => t`${computer} does not take files any more.`,
  'computer-too-old': (computer) => t`${computer} needs an update of tsynapse first.`,
  'computer-refuses': (computer) => t`${computer} does not take them.`,
  wifi: () => t`More than 100 MB wait for Wi-Fi.`,
};

export function obstacleText(
  { reason, waiting, detail }: ScreenshotObstacle,
  computer: string,
): string {
  const why = reasons[reason](computer);
  const said = detail ? t`It says: ${detail}.` : '';
  const held = plural(waiting, {
    0: '',
    one: '# screenshot waits on this phone and goes by itself later.',
    other: '# screenshots wait on this phone and go by themselves later.',
  });
  return [why, said, held].filter(Boolean).join(' ');
}
