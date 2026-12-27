import type { AgentSession } from '@tsynapse/api';
import { useInView } from '@tsynapse/ui';
import { createContext, use, useEffect, useMemo, type ReactNode } from 'react';

import { useArtifacts, useReview } from './artifact-queries';

const longEnoughToSee = 1_000;
const nothing: ReadonlySet<string> = new Set();
const ToReview = createContext(nothing);

type ToReviewInProps = {
  readonly session: AgentSession;
  readonly isShown: boolean;
  readonly children: ReactNode;
};

export function ToReviewIn({ session, isShown, children }: ToReviewInProps) {
  const isAny = Boolean(session.artifacts?.toReview);
  const { data } = useArtifacts(session.id, isAny);
  const waiting = useMemo(
    () => new Set(data?.flatMap(({ reviewed, contentId }) => (reviewed ? [] : (contentId ?? [])))),
    [data],
  );
  return <ToReview value={isShown && isAny ? waiting : nothing}>{children}</ToReview>;
}

export function useSeenInChat(
  part: Parameters<typeof useInView>[0],
  contentId: string | undefined,
): void {
  const isWaiting = use(ToReview).has(contentId ?? '');
  const isInView = useInView(part, isWaiting);
  const { mutate: review } = useReview();
  useEffect(() => {
    if (!isWaiting || !isInView || contentId === undefined) return undefined;
    const timer = setTimeout(() => review({ contentIds: [contentId] }), longEnoughToSee);
    return () => clearTimeout(timer);
  }, [isWaiting, isInView, contentId, review]);
}
