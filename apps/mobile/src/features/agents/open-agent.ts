import { router } from 'expo-router';

import { opensElsewhere } from '@/navigation/elsewhere';
import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';

import {
  approvalHref,
  changesHref,
  conversationHref,
  conversationKey,
  helperHref,
  pageHref,
  placeAt,
  projectHref,
  pullHref,
  pullsHref,
  sessionHref,
} from './agent-routes';

const nothingBeside = { changes: undefined, page: undefined, terminal: undefined } as const;

export function openSession(sessionId: string, sequence?: number): void {
  if (opensElsewhere({ category: 'agents', sessionId })) return;
  if (hasDetails()) {
    openOnTab({ pathname: '/agents', params: { show: sessionId, ...placeAt(sequence) } });
  } else {
    router.push(sessionHref(sessionId, sequence));
  }
}

export function openChanges(sessionId: string): void {
  if (hasDetails()) router.setParams({ ...nothingBeside, show: sessionId, changes: sessionId });
  else router.push(changesHref(sessionId));
}

export function openTerminalBeside(sessionId: string, terminalId: string): void {
  router.setParams({ ...nothingBeside, show: sessionId, terminal: terminalId });
}

export function openHelper(sessionId: string, helperId: string): void {
  if (hasDetails()) {
    openOnTab({ pathname: '/agents', params: { show: sessionId, helper: helperId } });
  } else {
    router.push(helperHref(sessionId, helperId));
  }
}

export function openConversation(nodeId: string, conversationId: string, at?: number): void {
  if (hasDetails()) {
    const conversation = conversationKey(nodeId, conversationId);
    openOnTab({ pathname: '/agents', params: { conversation, ...placeAt(at) } });
  } else {
    router.push(conversationHref(nodeId, conversationId, at));
  }
}

export function openPageOf(sessionId: string, pageId: string): void {
  if (hasDetails()) router.setParams({ ...nothingBeside, show: sessionId, page: pageId });
  else router.push(pageHref(sessionId, pageId));
}

export function closeBeside(sessionId: string): void {
  if (hasDetails()) router.setParams({ ...nothingBeside, show: sessionId });
  else returnToSession(sessionId);
}

export function keepPageInAddress(pageId: string): void {
  router.setParams(hasDetails() ? { page: pageId } : { pageId });
}

export function openProject(projectId: string): void {
  if (hasDetails()) openOnTab({ pathname: '/agents', params: { project: projectId } });
  else router.push(projectHref(projectId));
}

export function openPulls(projectId: string): void {
  if (hasDetails()) openOnTab({ pathname: '/agents', params: { pulls: projectId } });
  else router.push(pullsHref(projectId));
}

export function openPull(projectId: string, number: number): void {
  if (hasDetails()) {
    openOnTab({ pathname: '/agents', params: { pull: `${projectId}/${number}` } });
  } else {
    router.push(pullHref(projectId, number));
  }
}

export function openApproval(approvalId: string): void {
  if (opensElsewhere({ category: 'agents', approvalId })) return;
  if (hasDetails()) openOnTab({ pathname: '/agents', params: { request: approvalId } });
  else router.push(approvalHref(approvalId));
}

export function returnToSession(sessionId: string): void {
  if (opensElsewhere({ category: 'agents', sessionId })) return;
  if (hasDetails()) openSession(sessionId);
  else router.dismissTo(sessionHref(sessionId));
}

export function goOnToApproval(approvalId: string): void {
  if (opensElsewhere({ category: 'agents', approvalId })) return;
  if (hasDetails()) openApproval(approvalId);
  else router.replace(approvalHref(approvalId));
}
