import { createContext, use, type ReactNode } from 'react';

import { openPageOf } from '../open-agent';

import { useWantedPages, wantedPage } from './wanted-page';

const SessionOfPages = createContext<string | undefined>(undefined);

type PagesOfProps = { readonly sessionId: string; readonly children: ReactNode };

export function PagesOf({ sessionId, children }: PagesOfProps) {
  return <SessionOfPages value={sessionId}>{children}</SessionOfPages>;
}

export type Pages = {
  readonly sessionId: string;
  readonly open: (pageId: string) => void;
  readonly openAt: (address: string) => void;
};

export function usePages(): Pages | undefined {
  const sessionId = use(SessionOfPages);
  if (sessionId === undefined) return undefined;
  return {
    sessionId,
    open: (pageId) => openPageOf(sessionId, pageId),
    openAt: (address) => {
      useWantedPages.getState().want(sessionId, address);
      openPageOf(sessionId, wantedPage);
    },
  };
}
