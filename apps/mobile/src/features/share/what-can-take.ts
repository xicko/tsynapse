import type { Api, Settings } from '@tsynapse/api';
import type { QueryClient } from '@tanstack/react-query';

import { recentSessionsOptions } from '@/features/agents/overview/overview-queries';
import { useLastStartStore } from '@/features/agents/start/last-start-store';
import { pageComputersOptions } from '@/features/pages/page-computers';
import { settingsOptions } from '@/features/settings/settings-queries';

const longestWait = 1_500;

type Asked = {
  readonly api: Api;
  readonly hubUrl: string;
  readonly queryClient: QueryClient;
};

async function isKnownSoon(asked: Promise<boolean>): Promise<boolean> {
  let timer: ReturnType<typeof setTimeout> | undefined;
  const longEnough = new Promise<boolean>((resolve) => {
    timer = setTimeout(() => resolve(false), longestWait);
  });
  const isKnown = await Promise.race([asked.catch(() => false), longEnough]);
  clearTimeout(timer);
  return isKnown;
}

export async function hasAgents({ api, hubUrl, queryClient }: Asked): Promise<boolean> {
  const hasStarted = useLastStartStore.getState().byHub[hubUrl] !== undefined;
  const isListed = await isKnownSoon(
    queryClient
      .infiniteQuery({ ...recentSessionsOptions(api), staleTime: 'static' })
      .then((sessions) => sessions.length > 0),
  );
  return isListed || hasStarted;
}

export function hasPageComputers({ api, queryClient }: Asked): Promise<boolean> {
  return isKnownSoon(
    queryClient
      .query({ ...pageComputersOptions(api), staleTime: 'static' })
      .then(({ items }) => items.length > 0),
  );
}

async function clipboardTakes(
  { api, queryClient }: Asked,
  takes: (settings?: Settings) => boolean,
): Promise<boolean> {
  const options = settingsOptions(api);
  const known = queryClient.getQueryData(options.queryKey);
  return takes(known) || isKnownSoon(queryClient.query(options).then(takes));
}

export const clipboardTakesTexts = (asked: Asked) =>
  clipboardTakes(asked, (settings) => settings?.clipboardShared === true);

export const clipboardTakesPictures = (asked: Asked) =>
  clipboardTakes(
    asked,
    (settings) => settings?.clipboardShared === true && settings.clipboardPictures === true,
  );
