import { plural, t } from '@lingui/core/macro';
import type { ServiceState } from 'tsynapse-native';

import { clockTime } from '@/time/format-time';

type Queue = Pick<ServiceState, 'waitingNotifications' | 'waitingSince' | 'leftOut'>;

export function waitingText(
  { waitingNotifications, waitingSince }: Queue,
  now: number,
): string | undefined {
  if (waitingNotifications === 0) return undefined;
  if (!waitingSince || waitingNotifications === 1) {
    return plural(waitingNotifications, {
      one: '# notification waits for the hub.',
      other: '# notifications wait for the hub.',
    });
  }
  const time = clockTime(waitingSince, now);
  return plural(waitingNotifications, {
    one: `# notification waits for the hub, the oldest from ${time}.`,
    other: `# notifications wait for the hub, the oldest from ${time}.`,
  });
}

export function leftOutText({ leftOut }: Queue, now: number): string | undefined {
  if (leftOut.length === 0) return undefined;
  const count = leftOut.reduce((total, app) => total + app.count, 0);
  const apps = leftOut.map(({ appName, count: ofApp }) => `${appName} ${ofApp}`).join(', ');
  const time = clockTime(Math.min(...leftOut.map(({ firstAt }) => firstAt)), now);
  const lost = plural(count, {
    one: `# was left out, because too much waited for too long (${apps}).`,
    other: `# were left out, because too much waited for too long (${apps}).`,
  });
  return [lost, t`The first is from ${time}.`].join(' ');
}
