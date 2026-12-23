import { ErrorState } from '@tsynapse/ui';
import type { ErrorBoundaryProps } from 'expo-router';
import { useEffect } from 'react';

import { useHubStore } from '@/hub/hub-store';
import { isMissingScript, MissingScript } from '@/page/missing-script';
import { isPageOfHub } from '@/page/page-of-hub';
import { forgetSavedQueries } from '@/saved/saved-queries';

function StoppedScreen({ error, retry }: ErrorBoundaryProps) {
  useEffect(forgetSavedQueries, []);
  return (
    <ErrorState
      title="This screen stopped working"
      message={error.message}
      onRetry={() => void retry()}
    />
  );
}

export function AppErrorBoundary({ error, retry }: ErrorBoundaryProps) {
  const hubUrl = useHubStore((state) => state.hubUrl);
  if (hubUrl !== null && isMissingScript(error) && isPageOfHub(hubUrl)) {
    return <MissingScript hubUrl={hubUrl} />;
  }
  return <StoppedScreen error={error} retry={retry} />;
}
