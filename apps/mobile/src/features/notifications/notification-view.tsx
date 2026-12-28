import { t } from '@lingui/core/macro';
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
      loading={t`Loading the notification…`}
      failed={t`Could not load this notification`}
      gone={{
        title: t`This notification no longer exists`,
        message: t`It was deleted or it expired.`,
      }}
    />
  );
}
