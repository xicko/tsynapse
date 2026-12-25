import { useState } from 'react';

import { notificationRows, type EntryRow, type NotificationListRow } from './notification-days';
import type { FilterQuery } from './notification-filter';
import { useNotifications } from './notifications-queries';
import { idsOfMessage, oncePerMessage } from './same-message';

const nothingOpened: ReadonlySet<string> = new Set();

export const idsOf = ({ notification, folded }: EntryRow) => [notification.id, ...folded];

export const entriesIn = (rows: readonly NotificationListRow[]) =>
  rows.flatMap((row) => ('day' in row ? [] : [idsOf(row)]));

export function useNotificationRows(query: FilterQuery, away: ReadonlySet<string>, now: number) {
  const [opened, setOpened] = useState(nothingOpened);
  const feed = useNotifications(query);
  const items = feed.items ?? [];
  const there = oncePerMessage(items.filter(({ id }) => !away.has(id)));
  return {
    feed,
    rows: notificationRows(there, opened, now),
    withCopies: (ids: readonly string[]) => [
      ...new Set([...ids, ...items.filter(({ id }) => ids.includes(id)).flatMap(idsOfMessage)]),
    ],
    unfold: (id: string) => setOpened((before) => new Set([...before, id])),
    fold: (ids: readonly string[]) =>
      setOpened((before) => new Set([...before].filter((id) => !ids.includes(id)))),
  };
}

export type NotificationRows = ReturnType<typeof useNotificationRows>;
