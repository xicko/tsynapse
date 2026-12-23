import type { AgentApproval } from '@tsynapse/api';
import { usePathname } from 'expo-router';
import { useEffect } from 'react';

import { useWaitingApprovals } from './approval-queries';
import { useLookedAtStore } from './looked-at-store';

const overview = '/agents';
const requestPages = '/agents/approvals/';

function isShownAt(pathname: string, { id, sessionId }: AgentApproval): boolean {
  return [overview, `${requestPages}${id}`, `/agents/${sessionId}`].includes(pathname);
}

export function NewRequestWatch() {
  const pathname = usePathname();
  const { data: waiting } = useWaitingApprovals();
  const look = useLookedAtStore((state) => state.look);

  useEffect(() => {
    if (!waiting) return;
    look(waiting.filter((approval) => isShownAt(pathname, approval)).map(({ id }) => id));
  }, [look, pathname, waiting]);

  return null;
}

export function useNewRequests(): readonly AgentApproval[] {
  const pathname = usePathname();
  const { data: waiting = [] } = useWaitingApprovals();
  const lookedAt = useLookedAtStore((state) => state.ids);
  if (pathname === overview || pathname.startsWith(requestPages)) return [];
  return waiting.filter((approval) => !lookedAt.has(approval.id) && !isShownAt(pathname, approval));
}
