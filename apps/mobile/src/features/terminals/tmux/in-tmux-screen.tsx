import { t } from '@lingui/core/macro';
import { EmptyState } from '@tsynapse/ui';
import { useQuery } from '@tanstack/react-query';
import { useLocalSearchParams, useRouter } from 'expo-router';
import { useEffect, useEffectEvent, useRef } from 'react';
import { View } from 'tamagui';

import { useHub } from '@/hub/hub-session';
import { unwrap } from '@/hub/unwrap';
import { openOnTab } from '@/navigation/places';
import { QueryView } from '@/queries/query-view';

import { tmuxListOptions } from '../terminal-lists';

import { useOpenTmux, type TmuxPlace } from './use-open-tmux';

function OpenAtOnce({ session, windowId }: TmuxPlace) {
  const router = useRouter();
  const { open } = useOpenTmux();
  const hasBegun = useRef(false);
  const begin = useEffectEvent(async () => {
    if (hasBegun.current) return;
    hasBegun.current = true;
    const id = await open({ session, ...(windowId ? { windowId } : {}) });
    router.back();
    if (id !== undefined) openOnTab({ pathname: '/terminal', params: { id } });
  });
  useEffect(() => void begin(), []);
  return <EmptyState title={t`Opening its terminal…`} />;
}

type Params = { nodeId: string; sessionId: string; windowId?: string };

export function InTmuxScreen() {
  const { nodeId, sessionId, windowId } = useLocalSearchParams<Params>();
  const { api } = useHub();
  const query = useQuery({
    ...tmuxListOptions,
    queryFn: ({ signal }) => unwrap(api.GET('/tmux-sessions', { signal })),
    refetchOnMount: 'always',
  });
  return (
    <View flex={1} bg="$background">
      <QueryView
        query={query}
        loading={t`Looking for its terminal…`}
        failed={t`Could not find its terminal`}
      >
        {({ items }) => {
          const session = items.find(({ id, nodeId: at }) => id === sessionId && at === nodeId);
          if (session) return <OpenAtOnce session={session} windowId={windowId} />;
          return (
            <EmptyState
              title={t`This tmux session no longer exists`}
              message={t`It has ended, or its computer does not answer.`}
            />
          );
        }}
      </QueryView>
    </View>
  );
}
