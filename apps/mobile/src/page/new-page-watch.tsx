import { useEffect } from 'react';

import { hasUnfinishedWork } from '@/desktop/unfinished-work';
import { useHub } from '@/hub/hub-session';

import { loadPage } from './load-page';
import { useNewPageStore } from './new-page-store';
import { isPageOfHub } from './page-of-hub';

export function NewPageWatch() {
  const { hubUrl, listen, queryClient, route } = useHub();

  useEffect(() => {
    if (!isPageOfHub(hubUrl)) return undefined;
    return listen({
      onEvent: () => undefined,
      onReady: ({ release }) => {
        if (!release || route.address() !== hubUrl) return;
        useNewPageStore.getState().hear(release);
        if (!useNewPageStore.getState().isOld) return;
        if (queryClient.isMutating() === 0 && !hasUnfinishedWork()) loadPage();
      },
    });
  }, [hubUrl, listen, queryClient, route]);

  return null;
}
