import { plural, t } from '@lingui/core/macro';
import type { CameraObstacle, CameraPlan } from 'tsynapse-native';

import { reasonsOfTheWay } from '../screenshots/screenshot-texts';

const reasons: Readonly<Record<CameraObstacle['reason'], (computer: string) => string>> = {
  ...reasonsOfTheWay,
  'no-access': () => t`Android does not let tsynapse read your photos any more.`,
  wifi: () => t`There is no Wi-Fi now.`,
  charger: () => t`The phone is not charging.`,
};

function saidBy({ detail }: CameraObstacle): string {
  return detail ? t`It says: ${detail}.` : '';
}

export function progressText({ sent, waiting, obstacle }: CameraPlan, computer: string): string {
  const copied = plural(sent, { 0: '', one: '# is copied.', other: '# are copied.' });
  const left = plural(waiting, { 0: '', one: '# waits.', other: '# wait.' });
  const why = obstacle ? [reasons[obstacle.reason](computer), saidBy(obstacle)] : [];
  return [copied, left, ...why].filter(Boolean).join(' ');
}
