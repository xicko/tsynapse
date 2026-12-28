import { hasUnfinishedWork } from '@/desktop/unfinished-work';
import { findHubProblem } from '@/hub/check-hub';

import { loadPageOnce } from './load-page';
import { bringNewPage } from './new-page-files';

export type Finding = 'looking' | 'updated' | { readonly problem: string };

export async function lookForPage(hubUrl: string, signal: AbortSignal): Promise<Finding> {
  const problem = await findHubProblem(hubUrl, signal);
  if (problem !== undefined) return { problem };
  const isHere = await bringNewPage().then(
    () => true,
    () => false,
  );
  if (signal.aborted) return 'looking';
  return isHere && !hasUnfinishedWork() && loadPageOnce() ? 'looking' : 'updated';
}
