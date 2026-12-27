import { router } from 'expo-router';

import { opensElsewhere } from '@/navigation/elsewhere';
import { fitsTwo } from '@/navigation/details/use-list-width';
import { hasDetails } from '@/navigation/layout-store';
import { openOnTab } from '@/navigation/places';
import { canDivide } from '@/navigation/split/can-divide';
import { heldKeys } from '@/selection/held-keys';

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
import { changeSides, openBeside, shownSides } from './sides/shown-sides';
import { addressOf, besideSession, opened, type SideAddress } from './sides/sides';

function show(next: SideAddress): void {
  openOnTab({ pathname: '/agents', params: addressOf(opened(shownSides(), next)) });
}

function showBeside(sessionId: string, panel: SideAddress): void {
  changeSides((sides) => besideSession(sides, sessionId, panel));
}

export function openSession(sessionId: string, sequence?: number): void {
  if (opensElsewhere({ category: 'agents', sessionId })) return;
  if (hasDetails()) show({ show: sessionId, ...placeAt(sequence) });
  else router.push(sessionHref(sessionId, sequence));
}

export function openPressed(event: unknown, sessionId: string, sequence?: number): void {
  if (heldKeys(event).adds && canDivide && fitsTwo()) openBeside(sessionId);
  else openSession(sessionId, sequence);
}

export function openChanges(sessionId: string): void {
  if (hasDetails()) showBeside(sessionId, { changes: sessionId });
  else router.push(changesHref(sessionId));
}

export function openTerminalBeside(sessionId: string, terminalId: string): void {
  showBeside(sessionId, { terminal: terminalId });
}

export function openHelper(sessionId: string, helperId: string): void {
  if (hasDetails()) show({ show: sessionId, helper: helperId });
  else router.push(helperHref(sessionId, helperId));
}

export function openConversation(nodeId: string, conversationId: string, at?: number): void {
  if (hasDetails()) {
    show({ conversation: conversationKey(nodeId, conversationId), ...placeAt(at) });
  } else {
    router.push(conversationHref(nodeId, conversationId, at));
  }
}

export function openPageOf(sessionId: string, pageId: string): void {
  if (hasDetails()) showBeside(sessionId, { page: pageId });
  else router.push(pageHref(sessionId, pageId));
}

export function closeBeside(sessionId: string): void {
  if (hasDetails()) showBeside(sessionId, {});
  else returnToSession(sessionId);
}

export function keepPageInAddress(sessionId: string, pageId: string): void {
  if (hasDetails()) showBeside(sessionId, { page: pageId });
  else router.setParams({ pageId });
}

export function openProject(projectId: string): void {
  if (hasDetails()) show({ project: projectId });
  else router.push(projectHref(projectId));
}

export function openPulls(projectId: string): void {
  if (hasDetails()) show({ pulls: projectId });
  else router.push(pullsHref(projectId));
}

export function openPull(projectId: string, number: number): void {
  if (hasDetails()) show({ pull: `${projectId}/${number}` });
  else router.push(pullHref(projectId, number));
}

export function openApproval(approvalId: string): void {
  if (opensElsewhere({ category: 'agents', approvalId })) return;
  if (hasDetails()) show({ request: approvalId });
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
