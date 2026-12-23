import { ErrorState } from '@tsynapse/ui';
import type { ErrorBoundaryProps } from 'expo-router';
import { useEffect } from 'react';

import { forgetSavedQueries } from '@/saved/saved-queries';

export function AppErrorBoundary({ error, retry }: ErrorBoundaryProps) {
  useEffect(forgetSavedQueries, []);
  return (
    <ErrorState
      title="This screen stopped working"
      message={error.message}
      onRetry={() => void retry()}
    />
  );
}
