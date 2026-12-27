import { plural, t } from '@lingui/core/macro';
import type { NotificationSender } from '@tsynapse/api';

import { clockTime, timeAgo } from '@/time/format-time';

const hour = 3_600_000;
const quietFor = 26 * hour;

function stateOf(sender: NotificationSender, online: boolean, now: number): string {
  if (sender.state === 'off') return t`Switched off on this device`;
  if (sender.state !== 'ok') {
    const time = clockTime(sender.stateSince, now);
    return sender.state === 'no-access'
      ? t`Notification access is off since ${time}`
      : t`The system hands over no notifications since ${time}`;
  }
  if (online && now - Date.parse(sender.lastHeardAt) > quietFor) {
    const time = clockTime(sender.lastHeardAt, now);
    return t`Nothing received since ${time}`;
  }
  if (sender.lastShownAt === undefined) return t`Sent to the hub`;
  const time = timeAgo(sender.lastShownAt, now);
  return t`Sent, last one ${time}`;
}

function waitingOf({ waiting, waitingSince }: NotificationSender, now: number): string | undefined {
  if (waiting === 0) return undefined;
  if (!waitingSince) {
    return plural(waiting, { one: '# waits on the device', other: '# wait on the device' });
  }
  const time = clockTime(waitingSince, now);
  return plural(waiting, {
    one: `# waits on the device, the oldest from ${time}`,
    other: `# wait on the device, the oldest from ${time}`,
  });
}

function leftOutOf({ leftOut, leftOutSince }: NotificationSender, now: number): string | undefined {
  if (leftOut === 0) return undefined;
  if (!leftOutSince) {
    return plural(leftOut, { one: '# was left out', other: '# were left out' });
  }
  const time = clockTime(leftOutSince, now);
  return plural(leftOut, {
    one: `# was left out since ${time}`,
    other: `# were left out since ${time}`,
  });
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
