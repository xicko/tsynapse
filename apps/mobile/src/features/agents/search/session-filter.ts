import { momentSpanText, type MomentSpan } from '@tsynapse/ui/dates/moment-span-field';

import { textIn, type AddressPart, type ShownAddress } from '@/components/keep-in-address';
import { boundsOf, rangeIn } from '@/features/notifications/time-range';

export type SessionFilter = {
  readonly projectId?: string | undefined;
  readonly provider?: string | undefined;
  readonly nodeId?: string | undefined;
  readonly time: MomentSpan;
};

export const everySession: SessionFilter = { time: {} };

export const hasTime = ({ time }: SessionFilter): boolean => momentSpanText(time) !== '';

export function isNarrowed(filter: SessionFilter): boolean {
  return Boolean(filter.projectId ?? filter.provider ?? filter.nodeId) || hasTime(filter);
}

export function sessionFilterIn(shown: ShownAddress, now: number): SessionFilter {
  const chosen = (name: string) => textIn(shown, name) || undefined;
  return {
    projectId: chosen('inProject'),
    provider: chosen('agent'),
    nodeId: chosen('computer'),
    time: rangeIn(chosen('time') ?? '', now),
  };
}

export function addressOfSessionFilter(filter: SessionFilter): AddressPart {
  return {
    inProject: filter.projectId,
    agent: filter.provider,
    computer: filter.nodeId,
    time: momentSpanText(filter.time) || undefined,
  };
}

export function sessionFilterQuery({ projectId, provider, nodeId, time }: SessionFilter) {
  return {
    ...(projectId ? { projectId } : {}),
    ...(provider ? { provider } : {}),
    ...(nodeId ? { nodeId } : {}),
    ...boundsOf(time),
  };
}
