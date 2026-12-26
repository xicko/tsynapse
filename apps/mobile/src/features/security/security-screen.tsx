import type { SecurityEvent } from '@tsynapse/api';
import { ListChecks } from '@tamagui/lucide-icons';
import { EmptyState, Group, Row } from '@tsynapse/ui';
import { router } from 'expo-router';
import { View } from 'tamagui';

import { isMissing } from '@/hub/is-missing';
import { GroupedList } from '@/queries/grouped-list';
import { useNow } from '@/time/use-now';

import { daysOf, iconOf, whenText } from './event-facts';
import { useSecurityEvents } from './security-queries';

function EventRow({ event }: { readonly event: SecurityEvent }) {
  const { deviceId, kind, title, detail } = event;
  return (
    <Row
      title={title}
      detail={`${whenText(event)} · ${detail}`}
      icon={iconOf(kind)}
      onPress={() => router.push({ pathname: '/devices/[deviceId]', params: { deviceId } })}
    />
  );
}

export function SecurityScreen() {
  const query = useSecurityEvents();
  const now = useNow();
  if (isMissing(query.error)) {
    return (
      <EmptyState
        title="The hub needs an update"
        message="It runs an older version of tsynapse, which keeps no list of security events."
      />
    );
  }
  return (
    <View flex={1} bg="$background">
      <GroupedList
        query={query}
        header={
          <View pb="$5">
            <Group>
              <Row
                title="What is noted"
                detail="What gets into this list, and what sends a message"
                icon={ListChecks}
                onPress={() => router.push('/settings/noted')}
              />
            </Group>
          </View>
        }
        loading="Loading what happened…"
        failed="Could not load what happened"
        empty={{
          title: 'Nothing happened yet',
          message:
            'New devices, logins on your computers, and who used a terminal, a phone or an agent.',
        }}
        keyOf={(event) => event.id}
        groupsOf={(events) => daysOf(events, now)}
        renderItem={(event) => <EventRow event={event} />}
      />
    </View>
  );
}
