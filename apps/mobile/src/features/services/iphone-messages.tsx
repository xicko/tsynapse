import { EmptyState, ErrorState, LoadingState } from '@tsynapse/ui';

import { useHubStatus } from '@/features/hub-status/hub-status-queries';
import { failureMessage } from '@/hub/failure';

export function IphoneMessages() {
  const { data, error, refetch } = useHubStatus();
  if (data) {
    return data.push.some(({ name }) => name === 'ntfy') ? (
      <EmptyState
        title="Messages come through ntfy"
        message="Install the app of ntfy on this iPhone and subscribe to the topic of the hub. It is TSYN_NTFY_TOPIC in hub.env."
      />
    ) : (
      <EmptyState
        title="This iPhone gets no messages yet"
        message="They come through the app of ntfy. Set TSYN_NTFY_URL and TSYN_NTFY_TOPIC in hub.env, then subscribe to that topic in the app."
      />
    );
  }
  if (error) {
    return (
      <ErrorState
        title="Could not ask the hub"
        message={failureMessage(error)}
        onRetry={() => void refetch()}
      />
    );
  }
  return <LoadingState message="Asking the hub…" />;
}
