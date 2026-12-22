import { ErrorState } from '@tsynapse/ui';
import type { ErrorBoundaryProps } from 'expo-router';

export function AppErrorBoundary({ error, retry }: ErrorBoundaryProps) {
  return (
    <ErrorState
      title="This screen stopped working"
      message={error.message}
      onRetry={() => void retry()}
    />
  );
}
