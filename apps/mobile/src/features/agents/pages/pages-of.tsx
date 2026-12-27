import { createContext, use, type ReactNode } from 'react';

import { openPageOf } from '../open-agent';

import { attachedPage, useAttachedNamesStore } from './attached-page';
import { useWantedPagesStore, wantedPage } from './wanted-page';

const SessionOfPages = createContext<string | undefined>(undefined);

type PagesOfProps = { readonly sessionId: string; readonly children: ReactNode };

export function PagesOf({ sessionId, children }: PagesOfProps) {
  return <SessionOfPages value={sessionId}>{children}</SessionOfPages>;
}

export type Pages = {
  readonly sessionId: string;
  readonly open: (pageId: string) => void;
  readonly openAt: (address: string) => void;
  readonly openAttached: (attachment: { readonly id: string; readonly name: string }) => void;
};

export function pagesOf(sessionId: string): Pages {
  return {
    sessionId,
    open: (pageId) => openPageOf(sessionId, pageId),
    openAt: (address) => {
      useWantedPagesStore.getState().want(sessionId, address);
      openPageOf(sessionId, wantedPage);
    },
    openAttached: ({ id, name }) => {
      useAttachedNamesStore.getState().remember(id, name);
      openPageOf(sessionId, attachedPage(id));
    },
  };
}

export function usePages(): Pages | undefined {
  const sessionId = use(SessionOfPages);
  return sessionId === undefined ? undefined : pagesOf(sessionId);
}
