import type { Href } from 'expo-router';

import { isUuid } from '@/components/is-uuid';

type AgentPush = {
  readonly category?: unknown;
  readonly sessionId?: unknown;
  readonly approvalId?: unknown;
};

export function sessionHref(sessionId: string): Href {
  return { pathname: '/agents/[sessionId]', params: { sessionId } };
}

export function changesHref(sessionId: string): Href {
  return { pathname: '/agents/changes/[sessionId]', params: { sessionId } };
}

export function approvalHref(approvalId: string): Href {
  return { pathname: '/agents/approvals/[approvalId]', params: { approvalId } };
}

export function startHref(fromSessionId?: string): Href {
  if (fromSessionId === undefined) return '/agents/start';
  return { pathname: '/agents/start', params: { from: fromSessionId } };
}

export function agentPushHref(push: AgentPush): Href | undefined {
  if (push.category !== 'agents') return undefined;
  if (isUuid(push.approvalId)) return approvalHref(push.approvalId);
  if (isUuid(push.sessionId)) return sessionHref(push.sessionId);
  return '/agents';
}
