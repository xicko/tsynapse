import type { Notification } from '@tsynapse/api';
import { ErrorState, LoadingState } from '@tsynapse/ui';
import type { ReactNode } from 'react';

import { useProblem } from '@/queries/use-problem';

import type { OneNotification } from './notifications-queries';

type NotificationViewProps = {
  readonly query: OneNotification;
  readonly children: (notification: Notification) => ReactNode;
};

export function NotificationView({ query, children }: NotificationViewProps) {
  const { notification, gone, error, refetch } = query;
  const problem = useProblem(error);
  if (notification) return children(notification);
  if (gone) {
    return <ErrorState title="This notification is gone" message="It was deleted or it expired." />;
  }
  if (problem) {
    return (
      <ErrorState
        title="Could not load this notification"
        message={problem}
        onRetry={() => void refetch()}
      />
    );
  }
  return <LoadingState message="Loading the notification…" />;
}
