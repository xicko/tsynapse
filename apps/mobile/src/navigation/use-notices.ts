import { useWaitingApprovals } from '@/features/agents/approvals/approval-queries';
import { isFailing } from '@/features/jobs/job-text';
import { useJobs } from '@/features/jobs/jobs-queries';

import type { Notice } from './notice-mark';
import type { TabName } from './tabs';

function waitingRequests(count: number): Notice | undefined {
  if (count === 0) return undefined;
  return { count, text: count === 1 ? '1 request waits' : `${count} requests wait` };
}

function failingSchedules(count: number): Notice | undefined {
  if (count === 0) return undefined;
  return { text: count === 1 ? '1 schedule fails' : `${count} schedules fail` };
}

export function useNotices(): Readonly<Partial<Record<TabName, Notice | undefined>>> {
  const waiting = useWaitingApprovals().data?.length ?? 0;
  const failing = useJobs().data?.filter(isFailing).length ?? 0;
  return { agents: waitingRequests(waiting), crons: failingSchedules(failing) };
}
