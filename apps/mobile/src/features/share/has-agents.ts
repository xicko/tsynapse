import type { Api } from '@tsynapse/api';
import type { QueryClient } from '@tanstack/react-query';

import { recentSessionsOptions } from '@/features/agents/overview/overview-queries';
import { useLastStartStore } from '@/features/agents/start/last-start-store';

const longestWait = 1_500;

type Asked = {
  readonly api: Api;
  readonly hubUrl: string;
  readonly queryClient: QueryClient;
};

export async function hasAgents({ api, hubUrl, queryClient }: Asked): Promise<boolean> {
  const hasStarted = useLastStartStore.getState().byHub[hubUrl] !== undefined;
  const hasListed = queryClient
    .infiniteQuery({ ...recentSessionsOptions(api), staleTime: 'static' })
    .then((sessions) => sessions.length > 0)
    .catch(() => false);
  let timer: ReturnType<typeof setTimeout> | undefined;
  const longEnough = new Promise<boolean>((resolve) => {
    timer = setTimeout(() => resolve(false), longestWait);
  });
  const isListed = await Promise.race([hasListed, longEnough]);
  clearTimeout(timer);
  return isListed || hasStarted;
}
