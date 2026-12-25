import type { Notification } from '@tsynapse/api';

import { dayName } from '@/time/format-time';

import { firstPlaceOf } from './same-message';

type OneOrMore<Item> = readonly [Item, ...Item[]];

export type DayRow = { readonly key: string; readonly day: string };

export type EntryRow = {
  readonly key: string;
  readonly notification: Notification;
  readonly folded: readonly string[];
  readonly unfolded: readonly string[];
  readonly first: boolean;
  readonly last: boolean;
};

export type NotificationListRow = DayRow | EntryRow;

type Entry = Omit<EntryRow, 'first' | 'last'>;

function talkOf(notification: Notification): string {
  const { conversation, title } = notification;
  return JSON.stringify([firstPlaceOf(notification), conversation || title]);
}

function neighbours(
  notifications: readonly Notification[],
  sameness: (notification: Notification) => string,
): readonly OneOrMore<Notification>[] {
  const groups: [Notification, ...Notification[]][] = [];
  for (const notification of notifications) {
    const current = groups.at(-1);
    if (current && sameness(current[0]) === sameness(notification)) current.push(notification);
    else groups.push([notification]);
  }
  return groups;
}

function entriesOf(talk: OneOrMore<Notification>, opened: ReadonlySet<string>): readonly Entry[] {
  const [newest, ...older] = talk;
  if (!talk.some(({ id }) => opened.has(id))) {
    const folded = older.map(({ id }) => id);
    return [{ key: newest.id, notification: newest, folded, unfolded: [] }];
  }
  return talk.map((notification, index) => ({
    key: notification.id,
    notification,
    folded: [],
    unfolded: older.length > 0 && index === older.length ? talk.map(({ id }) => id) : [],
  }));
}

export function notificationRows(
  notifications: readonly Notification[],
  opened: ReadonlySet<string>,
  now: number,
): readonly NotificationListRow[] {
  const dayOf = ({ postedAt }: Notification) => dayName(postedAt, now);
  const days = neighbours(notifications, dayOf);
  const names = days.map(([newest]) => dayOf(newest));
  return days.flatMap((ofDay, place): NotificationListRow[] => {
    const entries = neighbours(ofDay, talkOf).flatMap((talk) => entriesOf(talk, opened));
    const day = dayOf(ofDay[0]);
    const earlier = names.slice(0, place).filter((name) => name === day).length;
    return [
      { key: `day:${day}:${earlier}`, day },
      ...entries.map((entry, index) => ({
        ...entry,
        first: index === 0,
        last: index === entries.length - 1,
      })),
    ];
  });
}
