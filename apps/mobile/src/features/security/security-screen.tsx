import { t } from '@lingui/core/macro';
import type { SecurityEvent } from '@tsynapse/api';
import { Group, Row } from '@tsynapse/ui';
import { SkeletonGroup } from '@tsynapse/ui/show/skeleton-rows';
import { router } from 'expo-router';
import { View } from 'tamagui';

import { NeedsUpdate } from '@/components/needs-update';
import { useComputers } from '@/features/agents/use-computers';
import { isMissing } from '@/hub/is-missing';
import { GroupedList } from '@/queries/grouped-list';
import { useTellMissing } from '@/queries/missing-parts';
import { useNow } from '@/time/use-now';

import { daysOf, iconOf, whenText } from './event-facts';
import { WhoApproves } from './who-approves';
import { missesLogins, useSecurityEvents, useSecurityWatchers } from './security-queries';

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

function MoreRows() {
  const query = useSecurityWatchers();
  const { get } = useComputers();
  const missesSome = query.data?.items.some((watcher) => missesLogins(watcher, get));
  useTellMissing(query, t`what each computer notices`);
  return (
    <View pb="$5" gap="$4">
      <WhoApproves />
      <Group>
        <Row
          title={t`What is noted`}
          detail={missesSome ? t`Not every login is seen` : undefined}
          icon="noted"
          onPress={() => router.push('/settings/noted')}
        />
        <Row
          title={t`Audit log`}
          detail={t`Who did what`}
          icon="history"
          onPress={() => router.push('/settings/audit-log')}
        />
      </Group>
    </View>
  );
}

export function SecurityScreen() {
  const query = useSecurityEvents();
  const now = useNow();
  if (isMissing(query.error)) {
    return <NeedsUpdate />;
  }
  return (
    <View flex={1} bg="$background">
      <GroupedList
        query={query}
        header={<MoreRows />}
        loading={t`Loading what happened…`}
        shape={<SkeletonGroup heading icon />}
        failed={t`Could not load what happened`}
        empty={{
          title: t`Nothing happened yet`,
          message: t`New devices, logins and the use of terminals, phones and agents appear here.`,
          isPlain: true,
        }}
        keyOf={(event) => event.id}
        groupsOf={(events) => daysOf(events, ({ lastAt }) => lastAt, now)}
        renderItem={(event) => <EventRow event={event} />}
      />
    </View>
  );
}
