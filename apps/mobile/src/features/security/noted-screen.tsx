import type { SecurityWatcher } from '@tsynapse/api';
import { ChoiceGroup, Text } from '@tsynapse/ui';
import { ScrollView } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { explains } from '@/explained/explained-sheet';
import { useComputers } from '@/features/agents/use-computers';
import { FactRow, FactSection } from '@/features/devices/fact-section';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';

import { NotedShape } from './noted-shape';
import { useChooseSecurity, useSecurityKinds, useSecurityWatchers } from './security-queries';

const choices = [
  { value: 'off', label: 'Off' },
  { value: 'list', label: 'List' },
  { value: 'message', label: 'List and message' },
] as const;

function seenBy({ logins, failedLogins }: SecurityWatcher): string {
  if (logins) return failedLogins ? 'Logins, also failed ones' : 'Logins, but not failed ones';
  return failedLogins ? 'Failed logins' : 'Nothing';
}

function Watchers() {
  const query = useSecurityWatchers();
  const { nameOf } = useComputers();
  useTellMissing(query, 'what each computer notices');
  if (!query.data) return null;
  const { items: watchers } = query.data;
  return (
    <FactSection title="What each computer notices" onInfo={explains('security')}>
      {watchers.length === 0 ? (
        <Text fontSize="$3">Only computers with Linux notice logins so far.</Text>
      ) : null}
      {watchers.map((watcher) => (
        <FactRow
          key={watcher.deviceId}
          label={nameOf(watcher.deviceId)}
          icon="computer"
          value={seenBy(watcher)}
        />
      ))}
    </FactSection>
  );
}

export function NotedScreen() {
  const { query, kinds, unsaved, waits } = useSecurityKinds();
  const choose = useChooseSecurity();
  return (
    <QueryView
      query={query}
      loading="Loading what is noted…"
      shape={<NotedShape />}
      failed="Could not load what is noted"
    >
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
