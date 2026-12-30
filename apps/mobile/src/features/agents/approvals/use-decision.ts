import { t } from '@lingui/core/macro';
import type { AgentApproval, AgentSession } from '@tsynapse/api';

import { asksPhone, useNeedsPhone, useTrustRefusal } from '@/features/approvers/use-approvers';

import { openAlways } from '../always/always-sheet';
import { whyItAsks } from '../always/always-words';
import { useSignedAllow } from '../dangers/use-signed-allow';
import { useComputers } from '../use-computers';
import { useOpenFor } from '../use-open-for';

import { useDecide } from './approval-queries';
import { doubleTap, isCut } from './request';
import { goesOutLater, useAsker, type Asker } from './use-asker';

function useAlways(approval: AgentApproval, session: AgentSession, isLater: boolean) {
  const { get } = useComputers();
  const { command } = approval;
  if (!command || isLater) return { asks: undefined, always: undefined };
  const asks = whyItAsks(command);
  const mayAlways = !asks && get(session.nodeId)?.trust?.mayAllow;
  const always = mayAlways ? () => openAlways({ approval, command, session }) : undefined;
  return { asks, always };
}

function whyNotYet({ summary, dangers }: AgentApproval, asker: Asker) {
  if (isCut(summary)) return t`It is too long to show here in full, so it can only be denied.`;
  if (asker.isLoading) return t`Looking up which computer asks…`;
  if (asker.isUnknown) return t`Without the computer it can only be denied.`;
  if (dangers?.length && asker.isAway) {
    return t`A dangerous step can only be allowed while ${{ computer: asker.name }} is connected.`;
  }
  return undefined;
}

export function useDecision(approval: AgentApproval, session: AgentSession, wasRead: boolean) {
  const from = useAsker(session);
  const asker = approval.worker ? { ...from, isAway: false } : from;
  const isOpenLongEnough = useOpenFor(doubleTap);
  const ready = isOpenLongEnough && approval.status === 'pending';
  const decide = useDecide(approval.id, asker.isAway);
  const { mutate, isPending, variables, error } = decide;
  const later = goesOutLater(asker);
  const { asks, always } = useAlways(approval, session, later !== undefined);
  const step = useSignedAllow(approval, session.nodeId, decide);
  const needsPhone = useNeedsPhone();
  const approvers = needsPhone ?? step?.elsewhere;
  const trustRefusal = useTrustRefusal();
  const refused = approval.worker && !approvers ? trustRefusal : undefined;
  const blocked = whyNotYet(approval, asker);
  const mayAllow = ready && wasRead && (refused ?? blocked) === undefined;
  return {
    asker,
    decide,
    ready,
    refused,
    blocked,
    isUnread: ready && !wasRead,
    later,
    asks,
    always,
    step,
    mayAllow,
    isPending,
    sending: isPending ? variables?.decision : undefined,
    approvers,
    wasSent: asksPhone(error),
    error: error ?? step?.error,
    askPhone: () => mutate({ decision: 'allow' }),
    allow: () => {
      if (!mayAllow) return;
      if (step) step.allow();
      else mutate({ decision: 'allow' });
    },
    allowForSession: () => {
      if (mayAllow) mutate({ decision: 'allow', forSession: true });
    },
    deny: (reason = '') => {
      if (ready) mutate({ decision: 'deny', ...(reason ? { reason } : {}) });
    },
  };
}

export type RequestDecision = ReturnType<typeof useDecision>;
