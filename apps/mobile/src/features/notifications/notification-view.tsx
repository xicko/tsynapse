import type { Notification } from '@tsynapse/api';
import type { ReactNode } from 'react';

import { QueryView, type QueryState } from '@/queries/query-view';

type NotificationViewProps = {
  readonly query: QueryState<Notification>;
  readonly fits: 'page' | 'content';
  readonly children: (notification: Notification) => ReactNode;
};

export function NotificationView(props: NotificationViewProps) {
  return (
    <QueryView
      {...props}
      loading="Loading the notification…"
      failed="Could not load this notification"
      gone={{ title: 'This notification is gone', message: 'It was deleted or it expired.' }}
    />
  );
}
