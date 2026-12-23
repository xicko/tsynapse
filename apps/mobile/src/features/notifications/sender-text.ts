import type { NotificationSender } from '@tsynapse/api';

import { formatAgo } from '@/features/devices/device-facts';

const hour = 3_600_000;
const day = 24 * hour;
const quietFor = 26 * hour;

export function formatMoment(time: string | number, now: number): string {
  const at = new Date(time);
  const clock = at.toLocaleTimeString(undefined, { hour: '2-digit', minute: '2-digit' });
  if (at.toDateString() === new Date(now).toDateString()) return clock;
  const recent = now - at.getTime() < 6 * day;
  const date = recent
    ? at.toLocaleDateString(undefined, { weekday: 'short' })
    : at.toLocaleDateString(undefined, { day: 'numeric', month: 'short' });
  return `${date} ${clock}`;
}

const problems = {
  off: 'Switched off on this device',
  'no-access': 'Notification access is off',
  'reader-failed': 'The system hands over no notifications',
} as const;

function stateOf(sender: NotificationSender, online: boolean, now: number): string {
  if (sender.state === 'off') return problems.off;
  if (sender.state !== 'ok') {
    return `${problems[sender.state]} since ${formatMoment(sender.stateSince, now)}`;
  }
  if (online && now - Date.parse(sender.lastHeardAt) > quietFor) {
    return `Nothing heard since ${formatMoment(sender.lastHeardAt, now)}`;
  }
  if (sender.lastShownAt === undefined) return 'Sent to the hub';
  return `Sent to the hub, last one ${formatAgo(sender.lastShownAt, now).toLowerCase()}`;
}

function waitingOf({ waiting, waitingSince }: NotificationSender, now: number): string | undefined {
  if (waiting === 0) return undefined;
  const oldest = waitingSince ? `, the oldest from ${formatMoment(waitingSince, now)}` : '';
  return `${waiting} ${waiting === 1 ? 'waits' : 'wait'} on the device${oldest}`;
}

function leftOutOf({ leftOut, leftOutSince }: NotificationSender, now: number): string | undefined {
  if (leftOut === 0) return undefined;
  const since = leftOutSince ? ` since ${formatMoment(leftOutSince, now)}` : '';
  return `${leftOut} ${leftOut === 1 ? 'was' : 'were'} left out${since}`;
}

export function senderFacts(sender: NotificationSender, online: boolean, now: number) {
  return {
    state: stateOf(sender, online, now),
    waiting: waitingOf(sender, now),
    leftOut: leftOutOf(sender, now),
  };
}

export function senderProblem(
  sender: NotificationSender,
  online: boolean,
  now: number,
): string | undefined {
  const { state, leftOut } = senderFacts(sender, online, now);
  const isSilent = online && now - Date.parse(sender.lastHeardAt) > quietFor;
  const hasStopped = sender.state === 'no-access' || sender.state === 'reader-failed';
  return hasStopped || (sender.state === 'ok' && isSilent) ? state : leftOut;
}
