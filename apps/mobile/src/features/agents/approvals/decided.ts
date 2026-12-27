import type { AgentApproval } from '@tsynapse/api';
import type { RingState } from '@tsynapse/ui';

import { kindOf } from './asked-kind';

const expiredTexts = {
  permission: 'Nobody answered in time, which is a no',
  question: 'Nobody answered in time',
  plan: 'Nobody answered in time, so nothing was changed',
} as const;

function decisionOf(approval: AgentApproval): string {
  const { status, reason, forSession, ruleId } = approval;
  const isYes = status === 'allowed';
  switch (kindOf(approval)) {
    case 'question':
      return isYes ? 'Answered' : 'Left to the agent';
    case 'plan':
      if (isYes) return 'Approved';
      return reason ? 'A change was asked for' : 'Rejected';
    case 'permission':
      if (!isYes) return 'Denied';
      if (ruleId) return 'Always allowed';
      return forSession ? 'Allowed for this session' : 'Allowed';
  }
}

const withoutAsking = 'Allowed without asking you';

const isByRule = ({ status, decidedBy, ruleId }: AgentApproval) =>
  status === 'allowed' && !decidedBy && ruleId !== undefined;

export function keptAnswerName(approval: AgentApproval): string {
  const { decision, reason } = approval.keptAnswer ?? {};
  const kind = kindOf(approval);
  if (kind === 'plan' && decision === 'deny' && reason) return 'Your change';
  if (decision === 'deny') return 'Your no';
  return kind === 'question' ? 'Your answer' : 'Your yes';
}

export function outcomeOf(approval: AgentApproval, device: string): string {
  if (approval.keptAnswer) {
    const why = approval.status === 'expired' ? 'came too late' : 'was not needed any more';
    return `${keptAnswerName(approval)} ${why}`;
  }
  if (approval.status === 'expired') return expiredTexts[kindOf(approval)];
  if (isByRule(approval)) return withoutAsking;
  if (!approval.decidedBy) return 'Closed without an answer';
  return `${decisionOf(approval)} from ${device}`;
}

export function outcomeInShort(approval: AgentApproval): string | undefined {
  if (approval.status === 'pending') return undefined;
  if (approval.status === 'expired')
    return approval.keptAnswer ? 'Too late' : 'Not answered in time';
  if (isByRule(approval)) return withoutAsking;
  return approval.decidedBy ? decisionOf(approval) : 'Closed';
}

type OutcomeSign = { readonly state: RingState; readonly tone?: 'textMuted' };

export function signOfOutcome({ status, decidedBy }: AgentApproval): OutcomeSign {
  if (status === 'allowed') return { state: 'done' };
  if (status === 'denied' && decidedBy) return { state: 'failed', tone: 'textMuted' };
  return { state: 'stopped' };
}
