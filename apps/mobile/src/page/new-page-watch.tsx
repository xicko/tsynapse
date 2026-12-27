import { useQuery } from '@tanstack/react-query';
import { useEffect } from 'react';

import { hasUnfinishedWork } from '@/desktop/unfinished-work';
import { useHub } from '@/hub/hub-session';

import { newPageKeys } from './keys';
import { loadPage } from './load-page';
import { bringNewPage } from './new-page-files';
import { useNewPageStore } from './new-page-store';
import { isPageOfHub } from './page-of-hub';

export function NewPageWatch() {
  const { hubUrl, listen, queryClient, route } = useHub();
  const release = useNewPageStore((state) => state.release);
  const isOld = useNewPageStore((state) => state.release !== state.own);
  const {
    data: isHere = false,
    isError,
    dataUpdatedAt,
  } = useQuery({
    queryKey: newPageKeys.files(release),
    queryFn: bringNewPage,
    enabled: isOld,
    staleTime: Infinity,
    retry: 2,
  });

  useEffect(() => {
    if (!isPageOfHub(hubUrl)) return undefined;
    return listen({
      onEvent: () => undefined,
      onReady: (ready) => {
        if (!ready.release || route.address() !== hubUrl) return;
        useNewPageStore.getState().hear(ready.release);
      },
    });
  }, [hubUrl, listen, route]);

  useEffect(() => {
    if (!isOld || !(isHere || isError)) return undefined;
    if (isHere && queryClient.isMutating() === 0 && !hasUnfinishedWork()) {
      loadPage();
      return undefined;
    }
    useNewPageStore.setState({ isOffered: true });
    return () => useNewPageStore.setState({ isOffered: false });
  }, [isOld, isHere, isError, dataUpdatedAt, queryClient]);

  return null;
}
