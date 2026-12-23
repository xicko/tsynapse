import type { ServiceState } from 'tsynapse-native';

import { formatMoment } from '@/features/notifications/sender-text';

type Queue = Pick<ServiceState, 'waitingNotifications' | 'waitingSince' | 'leftOut'>;

export function waitingText(
  { waitingNotifications, waitingSince }: Queue,
  now: number,
): string | undefined {
  if (waitingNotifications === 0) return undefined;
  if (waitingNotifications === 1) return '1 notification waits for the hub.';
  const oldest = waitingSince ? `, the oldest from ${formatMoment(waitingSince, now)}` : '';
  return `${waitingNotifications} notifications wait for the hub${oldest}.`;
}

export function leftOutText({ leftOut }: Queue, now: number): string | undefined {
  if (leftOut.length === 0) return undefined;
  const count = leftOut.reduce((total, app) => total + app.count, 0);
  const apps = leftOut.map(({ appName, count: ofApp }) => `${appName} ${ofApp}`).join(', ');
  const first = Math.min(...leftOut.map(({ firstAt }) => firstAt));
  const verb = count === 1 ? 'was' : 'were';
  return `${count} ${verb} left out, because too much waited for too long (${apps}). The first is from ${formatMoment(first, now)}.`;
}
