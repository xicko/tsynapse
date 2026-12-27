import { t } from '@lingui/core/macro';
import { Text } from '@tsynapse/ui';
import { RefreshControl } from 'react-native';
import { ScrollView, YStack } from 'tamagui';

import { EmptyPage } from '@/components/empty-page';
import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { QueryView } from '@/queries/query-view';
import { useManualRefresh } from '@/queries/use-manual-refresh';
import { sinceTime } from '@/time/format-time';
import { useNow } from '@/time/use-now';

import { ListedSession } from '../overview/listed-session';
import { useOpenTodos } from '../todos/todo-queries';
import { TodosLine } from '../todos/todos-line';

import { morningParts, morningWords, type MorningPart } from './morning-parts';
import { useMorning } from './morning-queries';
import { MorningShape } from './morning-shape';

const minute = 60_000;

function Part({ title, sessions }: MorningPart) {
  return (
    <YStack gap="$3">
      <Text role="heading" px="$1" fontSize="$2" fontWeight="600" color="$textMuted">
        {title}
      </Text>
      {sessions.map((session) => (
        <ListedSession key={session.id} session={session} shown={undefined} />
      ))}
    </YStack>
  );
}

export function MorningScreen() {
  const query = useMorning();
  useOpenTodos();
  const now = useNow(minute);
  const { refreshing, refresh } = useManualRefresh(query.refetch);
  return (
    <QueryView
      query={query}
      loading={t`Loading agents…`}
      shape={<MorningShape />}
      failed={t`Could not load agents`}
    >
      {(morning) => (
        <ScrollView
          bg="$background"
          contentContainerStyle={{ grow: 1 }}
          refreshControl={<RefreshControl refreshing={refreshing} onRefresh={refresh} />}
        >
          <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
            <TodosLine onlyIf="in time" />
            {morning.items.length === 0 ? (
              <EmptyPage
                title={t`Nothing ran by itself`}
                message={t`What agents do by themselves in the evening and at night appears here.`}
              />
            ) : (
              <>
                <YStack gap="$1" px="$1">
                  <Text fontSize="$4" fontWeight="600" color="$color">
                    {morningWords(morning)}
                  </Text>
                  <Text fontSize="$2" color="$textMuted">
                    {t`Since ${sinceTime(morning.since, now)}`}
                  </Text>
                </YStack>
                {morningParts(morning).map((part) => (
                  <Part key={part.title} {...part} />
                ))}
              </>
            )}
            <TodosLine onlyIf="late" />
          </PageColumn>
        </ScrollView>
      )}
    </QueryView>
  );
}
