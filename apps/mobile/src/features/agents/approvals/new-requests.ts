import type { AgentApproval } from '@tsynapse/api';
import { usePathname } from 'expo-router';
import { useEffect } from 'react';

import { useSession } from '../sessions/session-queries';

import { useWaitingApprovals } from './approval-queries';
import { useLookedAtStore } from './looked-at-store';

const overview = '/agents';
const requestPages = '/agents/approvals/';
const projectPages = '/agents/projects/';
const sessionPage = /^\/agents\/([^/]+)$/;

export const isOfWorkerIn =
  (project: string | undefined) =>
  ({ projectId, role }: AgentApproval): boolean =>
    role === 'worker' && projectId !== undefined && projectId === project;

function useIsShown(): (approval: AgentApproval) => boolean {
  const pathname = usePathname();
  const sessionId = sessionPage.exec(pathname)?.[1];
  const { data: session } = useSession(sessionId ?? '', sessionId !== undefined);
  const led = session?.role === 'manager' ? session.projectId : undefined;
  return (approval) =>
    sessionId === approval.sessionId ||
    isOfWorkerIn(led)(approval) ||
    [
      overview,
      `${requestPages}${approval.id}`,
      `${projectPages}${approval.projectId ?? ''}`,
    ].includes(pathname);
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
  const pathname = usePathname();
  const isShown = useIsShown();
  const { data: waiting = [] } = useWaitingApprovals();
  const lookedAt = useLookedAtStore((state) => state.ids);
  if (pathname === overview || pathname.startsWith(requestPages)) return [];
  return waiting.filter((approval) => !lookedAt.has(approval.id) && !isShown(approval));
}
