import { router } from 'expo-router';

import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';

import { approvalHref, changesHref, sessionHref } from './agent-routes';

export function openSession(sessionId: string): void {
  if (hasDetails()) openOnTab({ pathname: '/agents', params: { show: sessionId } });
  else router.push(sessionHref(sessionId));
}

export function openChanges(sessionId: string): void {
  if (hasDetails()) openOnTab({ pathname: '/agents', params: { changes: sessionId } });
  else router.push(changesHref(sessionId));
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
