import { useEffect, useState } from 'react';

import type { PanelOpening } from '@/desktop/desktop-shell';
import { useWaitingApprovals } from '@/features/agents/approvals/approval-queries';
import { useLookedAtStore } from '@/features/agents/approvals/looked-at-store';

const comesByItselfFor = 2_000;

export function useRequestInPanel({ part, times }: PanelOpening) {
  const { data: waiting } = useWaitingApprovals();
  const lookedAt = useLookedAtStore((state) => state.ids);
  const look = useLookedAtStore((state) => state.look);
  const [shown, setShown] = useState<string>();
  const [opening, setOpening] = useState({ times, isNew: part === 'now' });
  const isWaiting = (requestId: string) => waiting?.some(({ id }) => id === requestId) ?? true;

  if (opening.times !== times) {
    setOpening({ times, isNew: part === 'now' });
    if (shown && !isWaiting(shown)) setShown(undefined);
  }
  const next =
    opening.isNew && shown === undefined
      ? waiting?.find(({ id }) => !lookedAt.has(id))?.id
      : undefined;
  if (next) setShown(next);

  useEffect(() => {
    if (!opening.isNew) return undefined;
    const timer = setTimeout(
      () => setOpening((before) => ({ ...before, isNew: false })),
      comesByItselfFor,
    );
    return () => clearTimeout(timer);
  }, [opening]);

  useEffect(() => {
    if (shown) look([shown]);
  }, [look, shown]);

  return {
    shown,
    show: setShown,
    leave: () => {
      setShown(undefined);
      setOpening({ times, isNew: false });
    },
  };
}
