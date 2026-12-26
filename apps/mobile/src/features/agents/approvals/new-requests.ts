import type { AgentApproval } from '@tsynapse/api';
import { useEffect } from 'react';

import { isUuid } from '@/components/is-uuid';

import { overviewPage, usePageOnScreen } from '../overview/part-on-screen';
import { useSession } from '../sessions/session-queries';

import { useWaitingApprovals } from './approval-queries';
import { useLookedAtStore } from './looked-at-store';

const requestPages = '/agents/approvals/';
const projectPages = '/agents/projects/';
const sessionPage = /^\/agents\/([^/]+)$/;

export const isOfWorkerIn =
  (project: string | undefined) =>
  ({ projectId, role }: AgentApproval): boolean =>
    role === 'worker' && projectId !== undefined && projectId === project;

function useIsShown(): (approval: AgentApproval) => boolean {
  const page = usePageOnScreen();
  const [, sessionId = ''] = sessionPage.exec(page) ?? [];
  const { data: session } = useSession(sessionId, isUuid(sessionId));
  const led = session?.role === 'manager' ? session.projectId : undefined;
  return (approval) =>
    sessionId === approval.sessionId ||
    isOfWorkerIn(led)(approval) ||
    [
      overviewPage,
      `${requestPages}${approval.id}`,
      `${projectPages}${approval.projectId ?? ''}`,
    ].includes(page);
}

export function NewRequestWatch() {
  const isShown = useIsShown();
  const { data: waiting } = useWaitingApprovals();
  const look = useLookedAtStore((state) => state.look);

  useEffect(() => {
    if (!waiting) return;
    look(waiting.filter(isShown).map(({ id }) => id));
  }, [isShown, look, waiting]);

  return null;
}

export function useNewRequests(): readonly AgentApproval[] {
  const page = usePageOnScreen();
  const isShown = useIsShown();
  const { data: waiting = [] } = useWaitingApprovals();
  const lookedAt = useLookedAtStore((state) => state.ids);
  if (page === overviewPage || page.startsWith(requestPages)) return [];
  return waiting.filter((approval) => !lookedAt.has(approval.id) && !isShown(approval));
}
