import { plural } from '@lingui/core/macro';
import { useWaitingApprovals } from '@/features/agents/approvals/approval-queries';
import { isFailing } from '@/features/jobs/job-text';
import { useJobs } from '@/features/jobs/jobs-queries';
import { useProblems } from '@/features/problems/problems-queries';

import type { Notice } from './notice-mark';
import type { TabName } from './tabs';

function waitingRequests(count: number): Notice | undefined {
  if (count === 0) return undefined;
  return { count, text: plural(count, { one: '# request waits', other: '# requests wait' }) };
}

function failingSchedules(count: number): Notice | undefined {
  if (count === 0) return undefined;
  return { text: plural(count, { one: '# schedule fails', other: '# schedules fail' }) };
}

function problemsOfTheHub(count: number): Notice | undefined {
  if (count === 0) return undefined;
  return {
    text: plural(count, { one: '# thing needs attention', other: '# things need attention' }),
  };
}

type Noticed = TabName | 'settings';

export function useProblemNotice(): Notice | undefined {
  return problemsOfTheHub(useProblems().problems.filter(({ muted }) => !muted).length);
}

export function useNotices(): Readonly<Partial<Record<Noticed, Notice | undefined>>> {
  const waiting = useWaitingApprovals().data?.length ?? 0;
  const failing = useJobs().data?.filter(isFailing).length ?? 0;
  return {
    agents: waitingRequests(waiting),
    crons: failingSchedules(failing),
    settings: useProblemNotice(),
  };
}
