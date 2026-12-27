import type { Href } from 'expo-router';

import { isUuid } from '@/components/is-uuid';

type AgentPush = {
  readonly category?: unknown;
  readonly sessionId?: unknown;
  readonly approvalId?: unknown;
  readonly deviceId?: unknown;
  readonly tmux?: unknown;
  readonly projectId?: unknown;
  readonly pullRequest?: unknown;
  readonly shows?: unknown;
};

const tmuxPlace = /^(\d+-\d+-\d+)\/(\d*)$/;

type SessionPlace = { readonly at?: string };

export function placeAt(sequence: number | undefined): SessionPlace {
  return sequence === undefined ? {} : { at: String(sequence) };
}

export function sequenceOf(at: unknown): number | undefined {
  return typeof at === 'string' && /^\d{1,15}$/.test(at) ? Number(at) : undefined;
}

export function sessionHref(sessionId: string, sequence?: number): Href {
  return { pathname: '/agents/[sessionId]', params: { sessionId, ...placeAt(sequence) } };
}

export function artifactsHref(sessionId: string): Href {
  return { pathname: '/agents/[sessionId]', params: { sessionId, view: 'artifacts' } };
}

export function changesHref(sessionId: string): Href {
  return { pathname: '/agents/changes/[sessionId]', params: { sessionId } };
}

export function helperHref(sessionId: string, helperId: string): Href {
  return { pathname: '/agents/helpers/[sessionId]/[helperId]', params: { sessionId, helperId } };
}

export const conversationKey = (nodeId: string, conversationId: string) =>
  `${nodeId} ${conversationId}`;

export function conversationHref(nodeId: string, conversationId: string, at?: number): Href {
  const params = { nodeId, conversationId, ...placeAt(at) };
  return { pathname: '/agents/conversations/[nodeId]/[conversationId]', params };
}

export function pageHref(sessionId: string, pageId: string): Href {
  return { pathname: '/agents/pages/[sessionId]/[pageId]', params: { sessionId, pageId } };
}

export function projectHref(projectId: string): Href {
  return { pathname: '/agents/projects/[projectId]', params: { projectId } };
}

export function pullsHref(projectId: string): Href {
  return { pathname: '/agents/pulls/[projectId]', params: { projectId } };
}

export function pullHref(projectId: string, number: number): Href {
  return {
    pathname: '/agents/pulls/[projectId]/[number]',
    params: { projectId, number: String(number) },
  };
}

export function approvalHref(approvalId: string): Href {
  return { pathname: '/agents/approvals/[approvalId]', params: { approvalId } };
}

export function startHref(fromSessionId?: string): Href {
  if (fromSessionId === undefined) return '/agents/start';
  return { pathname: '/agents/start', params: { from: fromSessionId } };
}

export function startInHref(nodeId: string, folder: string): Href {
  return { pathname: '/agents/start', params: { on: nodeId, in: folder } };
}

export function startOnPullHref(projectId: string, number: number): Href {
  return { pathname: '/agents/start', params: { project: projectId, pull: String(number) } };
}

export const allRequestsHref: Href = { pathname: '/agents', params: { q: '' } };
export const awayHref: Href = '/agents/away';
export const limitsHref: Href = '/agents/limits';
export const loadHref: Href = '/agents/load';
export const todosHref: Href = '/agents/left';
export const reviewPlace = { pathname: '/agents', params: { tab: 'artifacts' } } as const;
export const libraryPlace = {
  pathname: '/agents',
  params: { tab: 'artifacts', list: 'all' },
} as const;
export const unpushedPlace = { pathname: '/agents', params: { tab: 'unpushed' } } as const;

function tmuxHref({ deviceId, tmux }: AgentPush): Href | undefined {
  const [, sessionId, windowId] = tmuxPlace.exec(String(tmux)) ?? [];
  if (typeof deviceId !== 'string' || !sessionId) return undefined;
  const params = { nodeId: deviceId, sessionId, ...(windowId ? { windowId } : {}) };
  return { pathname: '/agents/in-tmux', params };
}

export function agentPushHref(push: AgentPush): Href | undefined {
  if (push.category !== 'agents') return undefined;
  if (isUuid(push.approvalId)) return approvalHref(push.approvalId);
  if (isUuid(push.sessionId)) {
    return push.shows === 'artifacts' ? artifactsHref(push.sessionId) : sessionHref(push.sessionId);
  }
  const number = sequenceOf(push.pullRequest);
  if (isUuid(push.projectId) && number) return pullHref(push.projectId, number);
  if (push.shows === 'review') return reviewPlace;
  return tmuxHref(push) ?? '/agents';
}
