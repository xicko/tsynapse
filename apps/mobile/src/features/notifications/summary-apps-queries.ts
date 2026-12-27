import { t } from '@lingui/core/macro';
import type { Api, ChooseSummaryAppInputBody, SummaryApp } from '@tsynapse/api';
import { queryOptions, useMutation, useQuery } from '@tanstack/react-query';

import { usePendingChanges } from '@/changes/use-pending-changes';
import { waitForHub } from '@/changes/waiting-change';
import { hubFetchWithin } from '@/hub/hub-fetch';
import { useHub, type HubSession } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';
import { withData } from '@/queries/with-data';

import { notificationKeys } from './keys';

const saveLimit = 20_000;

type SummaryChoice = Omit<ChooseSummaryAppInputBody, '$schema'>;

export type ShownSummaryApp = SummaryApp & {
  readonly key: string;
  readonly unsaved: boolean;
  readonly waits: boolean;
};

const keyOf = ({ platform, appId }: Pick<SummaryApp, 'platform' | 'appId'>) =>
  `${platform}/${appId}`;

const summaryAppsOptions = (api: Api) =>
  queryOptions({
    queryKey: notificationKeys.summaryApps,
    queryFn: ({ signal }) => unwrap(api.GET('/notification-summary-apps', { signal })),
  });

export function useSummaryApps() {
  const { api } = useHub();
  const query = useQuery(summaryAppsOptions(api));
  const changes = usePendingChanges<SummaryChoice>(notificationKeys.chooseSummaryApp);
  const chosen = new Map(changes.map(({ values, waits }) => [keyOf(values), { ...values, waits }]));
  const data: readonly ShownSummaryApp[] | undefined = query.data?.items.map((app) => {
    const key = keyOf(app);
    const change = chosen.get(key);
    return {
      ...app,
      key,
      sent: change?.sent ?? app.sent,
      unsaved: change !== undefined,
      waits: change?.waits ?? false,
    };
  });
  return withData(query, data);
}

export function summaryAppChoice(session: HubSession) {
  const { api, queryClient } = session;
  const { queryKey } = summaryAppsOptions(api);
  return waitForHub(session, {
    mutationKey: notificationKeys.chooseSummaryApp,
    scope: { id: 'summary-apps' },
    mutationFn: (choice: SummaryChoice) =>
      api.PATCH('/notification-summary-apps', { body: choice, fetch: hubFetchWithin(saveLimit) }),
    onSuccess: async (_, choice) => {
      await queryClient.cancelQueries({ queryKey });
      queryClient.setQueryData(
        queryKey,
        (before) =>
          before && {
            ...before,
            items: before.items.map((app) =>
              keyOf(app) === keyOf(choice) ? { ...app, sent: choice.sent } : app,
            ),
          },
      );
    },
    onError: (error) => showFailure(t`Not saved`, error),
    onSettled: () => void queryClient.invalidateQueries({ queryKey }),
  });
}

export function useChooseSummaryApp() {
  return useMutation(summaryAppChoice(useHub()));
}
