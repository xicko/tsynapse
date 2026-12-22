import type { Href } from 'expo-router';

type AgentPush = {
  readonly category?: unknown;
  readonly sessionId?: unknown;
  readonly approvalId?: unknown;
};

const uuid = /^[\da-f]{8}(?:-[\da-f]{4}){3}-[\da-f]{12}$/i;

function isId(value: unknown): value is string {
  return typeof value === 'string' && uuid.test(value);
}

export function sessionHref(sessionId: string): Href {
  return { pathname: '/agents/[sessionId]', params: { sessionId } };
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
  if (isId(push.approvalId)) return approvalHref(push.approvalId);
  if (isId(push.sessionId)) return sessionHref(push.sessionId);
  return '/agents';
}
