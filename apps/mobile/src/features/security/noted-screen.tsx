import type { SecurityWatcher } from '@tsynapse/api';
import { ChoiceGroup } from '@tsynapse/ui';
import { ScrollView, Text, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { useComputers } from '@/features/agents/use-computers';
import { FactRow, FactSection } from '@/features/devices/fact-section';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';

import { useChooseSecurity, useSecurityKinds, useSecurityWatchers } from './security-queries';

const choices = [
  { value: 'off', label: 'Off' },
  { value: 'list', label: 'List' },
  { value: 'message', label: 'List and message' },
] as const;

function seenBy({ logins, failedLogins }: SecurityWatcher): string {
  if (logins) return failedLogins ? 'Logins, also failed ones' : 'Logins';
  return failedLogins ? 'Failed logins' : 'Nothing';
}

function Watchers() {
  const query = useSecurityWatchers();
  const { nameOf } = useComputers();
  useTellMissing(query, 'what each computer notices');
  const watchers = query.data?.items ?? [];
  const missesFailures = watchers.some(({ logins, failedLogins }) => logins && !failedLogins);
  return (
    <YStack gap="$2">
      {watchers.length > 0 ? (
        <FactSection title="What each computer notices">
          {watchers.map((watcher) => (
            <FactRow
              key={watcher.deviceId}
              label={nameOf(watcher.deviceId)}
              value={seenBy(watcher)}
            />
          ))}
        </FactSection>
      ) : null}
      <Text px="$1" fontSize="$2" color="$textMuted">
        A kind of login sends at most 3 messages a day for each computer. The list has all of them.
        So far only computers with Linux notice logins.
        {missesFailures
          ? ' Failed ones are in the system journal. The account of tsynapse can read it when it is in the group systemd-journal.'
          : null}
      </Text>
    </YStack>
  );
}

export function NotedScreen() {
  const { query, kinds, unsaved, waits } = useSecurityKinds();
  const choose = useChooseSecurity();
  return (
    <QueryView query={query} loading="Loading what is noted…" failed="Could not load what is noted">
      {() => (
        <ScrollView bg="$background">
          <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
            {kinds?.map(({ kind, label, choice }) => (
              <ChoiceGroup
                key={kind}
                label={label}
                hint={unsaved.has(kind) && waits ? 'Waits for the hub' : undefined}
                choices={choices}
                selected={choice}
                onSelect={(chosen) => {
                  if (chosen !== choice) choose({ kind, label, choice: chosen });
                }}
              />
            ))}
            <Watchers />
          </PageColumn>
        </ScrollView>
      )}
    </QueryView>
  );
}
