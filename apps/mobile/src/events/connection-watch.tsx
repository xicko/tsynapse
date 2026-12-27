import { createContext, use, useEffect, useState, type ReactNode } from 'react';

import { useEventsStatus } from './use-events-status';
import { forgetNews } from './use-news';

const patience = 4_000;

const HubMissing = createContext(false);

export function ConnectionWatch({ children }: { readonly children: ReactNode }) {
  const status = useEventsStatus();
  const trying = status === 'connecting' || status === 'waiting';
  const [late, setLate] = useState(false);

  useEffect(() => {
    if (!trying) forgetNews('connection');
    if (!trying) return undefined;
    const timer = setTimeout(() => setLate(true), patience);
    return () => {
      clearTimeout(timer);
      setLate(false);
    };
  }, [trying]);

  return <HubMissing value={trying && late}>{children}</HubMissing>;
}

export function useHubMissing(): boolean {
  return use(HubMissing);
}
