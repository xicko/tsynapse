import { router } from 'expo-router';

import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';

import {
  approvalHref,
  changesHref,
  helperHref,
  pageHref,
  placeAt,
  projectHref,
  sessionHref,
} from './agent-routes';

export function openSession(sessionId: string, sequence?: number): void {
  if (hasDetails()) {
    openOnTab({ pathname: '/agents', params: { show: sessionId, ...placeAt(sequence) } });
  } else {
    router.push(sessionHref(sessionId, sequence));
  }
}

export function openChanges(sessionId: string): void {
  if (hasDetails()) openOnTab({ pathname: '/agents', params: { changes: sessionId } });
  else router.push(changesHref(sessionId));
}

export function openHelper(sessionId: string, helperId: string): void {
  if (hasDetails()) {
    openOnTab({ pathname: '/agents', params: { show: sessionId, helper: helperId } });
  } else {
    router.push(helperHref(sessionId, helperId));
  }
}

export function openPageOf(sessionId: string, pageId: string): void {
  if (hasDetails()) router.setParams({ page: pageId });
  else router.push(pageHref(sessionId, pageId));
}

export function closePageOf(sessionId: string): void {
  if (hasDetails()) router.setParams({ page: undefined });
  else returnToSession(sessionId);
}

export function keepPageInAddress(pageId: string): void {
  router.setParams(hasDetails() ? { page: pageId } : { pageId });
}

export function openProject(projectId: string): void {
  if (hasDetails()) openOnTab({ pathname: '/agents', params: { project: projectId } });
  else router.push(projectHref(projectId));
}

export function openApproval(approvalId: string): void {
  if (hasDetails()) openOnTab({ pathname: '/agents', params: { request: approvalId } });
  else router.push(approvalHref(approvalId));
}

export function returnToSession(sessionId: string): void {
  if (hasDetails()) openSession(sessionId);
  else router.dismissTo(sessionHref(sessionId));
}

export function goOnToApproval(approvalId: string): void {
  if (hasDetails()) openApproval(approvalId);
  else router.replace(approvalHref(approvalId));
}
