import { t } from '@lingui/core/macro';
import type { UnopenedKind } from '@tsynapse/api';
import { useQuery } from '@tanstack/react-query';

import { useRemoval, useRemoved } from '@/changes/removals';
import { waitForHub } from '@/changes/waiting-change';
import { useHub, type HubSession } from '@/hub/hub-session';
import { showFailure } from '@/hub/show-failure';
import { unwrap } from '@/hub/unwrap';

import { notificationKeys } from './keys';
import { withTextIn } from './notification-text';

type Named = Pick<
  UnopenedKind,
  'platform' | 'appId' | 'appName' | 'channelId' | 'channelName' | 'withText'
>;
type Choice = keyof typeof notificationKeys.unopenedChoices;

export const nameOfKind = ({ appId, appName, channelId, channelName, withText }: Named): string =>
  withTextIn(channelName || channelId || appName || appId, withText);

export const keyOfKind = ({
  platform,
  appId,
  channelId = '',
  channelName = '',
  withText = '',
}: Named): string => JSON.stringify([platform, appId, channelId, channelName, withText]);

function partsOf(key: string) {
  const [platform, appId, channelId, channelName, withText] = JSON.parse(key) as [
    UnopenedKind['platform'],
    string,
    string,
    string,
    string,
  ];
  return { platform, appId, channelId, channelName, text: withText ? { withText } : {} };
}

export function useUnopened() {
  const { api } = useHub();
  return useQuery({
    queryKey: notificationKeys.unopened,
    queryFn: ({ signal }) => unwrap(api.GET('/unopened-notification-kinds', { signal })),
    refetchOnMount: 'always',
  });
}

export function unopenedChoice(session: HubSession, choice: Choice) {
  const { api, queryClient } = session;
  return waitForHub(session, {
    mutationKey: notificationKeys.unopenedChoices[choice],
    mutationFn: async (key: string) => {
      const { platform, appId, channelId, channelName, text } = partsOf(key);
      if (choice === 'keep') {
        const body = { platform, appId, ...(channelId ? { channelId } : {}), ...text };
        await unwrap(api.PUT('/unopened-notification-kinds/kept', { body }));
        return;
      }
      const what = channelId
        ? { kind: 'channel' as const, channelId, channelName }
        : { kind: 'app' as const };
      await unwrap(
        api.POST('/notification-rules', {
          body: {
            ...what,
            ...text,
            pattern: appId,
            ...(choice === 'collect' ? { onlyCollects: true } : {}),
          },
        }),
      );
    },
    onError: (error) =>
      showFailure(choice === 'keep' ? t`Still in the list` : t`Rule not added`, error),
    onSettled: () =>
      Promise.all([
        queryClient.invalidateQueries({ queryKey: notificationKeys.unopened }),
        queryClient.invalidateQueries({ queryKey: notificationKeys.rules }),
      ]),
  });
}

function useChoice(choice: Choice) {
  const gone = useRemoved(notificationKeys.unopenedChoices[choice]);
  return { gone, choose: useRemoval(unopenedChoice(useHub(), choice)) };
}

export function useUnopenedChoices() {
  const [block, collect, keep] = [useChoice('block'), useChoice('collect'), useChoice('keep')];
  const isGone = (kind: Named) =>
    [block, collect, keep].some(({ gone }) => gone.has(keyOfKind(kind)));
  return { isGone, block: block.choose, collect: collect.choose, keep: keep.choose };
}
