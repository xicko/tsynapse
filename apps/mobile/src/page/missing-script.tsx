import { t } from '@lingui/core/macro';
import { Button, ErrorState, LoadingState, OfflineState } from '@tsynapse/ui';
import { useEffect, useState } from 'react';

import { hasUnfinishedWork } from '@/desktop/unfinished-work';
import { findHubProblem } from '@/hub/check-hub';
import { onlyWhenStopped } from '@/hub/let-pass';

import { loadPage, loadPageOnce } from './load-page';
import { bringNewPage } from './new-page-files';

type Finding = 'looking' | 'updated' | { readonly problem: string };

export function isMissingScript(error: Error): boolean {
  return error.name === 'AsyncRequireError';
}

async function look(hubUrl: string, signal: AbortSignal): Promise<Finding> {
  const problem = await findHubProblem(hubUrl, signal);
  if (problem !== undefined) return { problem };
  const isHere = await bringNewPage().then(
    () => true,
    () => false,
  );
  if (signal.aborted) return 'looking';
  return isHere && !hasUnfinishedWork() && loadPageOnce() ? 'looking' : 'updated';
}

export function MissingScript({ hubUrl }: { readonly hubUrl: string }) {
  const [attempt, setAttempt] = useState(1);
  const [finding, setFinding] = useState<Finding>('looking');

  useEffect(() => {
    const controller = new AbortController();
    const { signal } = controller;
    look(hubUrl, signal).then((found) => {
      if (!signal.aborted) setFinding(found);
    }, onlyWhenStopped);
    return () => controller.abort();
  }, [attempt, hubUrl]);

  if (finding === 'looking') return <LoadingState message={t`Loading the page again…`} />;
  if (finding === 'updated') {
    return (
      <OfflineState
        title={t`The hub was updated`}
        message={t`This page is older than the hub. Load the page again to continue.`}
      >
        <Button look="primary" onPress={() => loadPage()}>
          {t`Load again`}
        </Button>
      </OfflineState>
    );
  }
  return (
    <ErrorState
      title={t`Could not load this screen`}
      message={finding.problem}
      onRetry={() => {
        setFinding('looking');
        setAttempt(attempt + 1);
      }}
    />
  );
}
