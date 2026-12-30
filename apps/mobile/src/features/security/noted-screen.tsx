import { t } from '@lingui/core/macro';
import type { SecurityWatcher } from '@tsynapse/api';
import { ChoiceGroup, Text } from '@tsynapse/ui';
import { ScrollView, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { explains } from '@/explained/explained-sheet';
import { useComputers } from '@/features/agents/use-computers';
import { FactRow, FactSection } from '@/features/devices/fact-section';
import { useTellMissing } from '@/queries/missing-parts';
import { QueryView } from '@/queries/query-view';

import { NotedShape } from './noted-shape';
import {
  missesLogins,
  useChooseSecurity,
  useSecurityKinds,
  useSecurityWatchers,
} from './security-queries';

const choices = [
  { value: 'off', label: t`Off` },
  { value: 'list', label: t`List` },
  { value: 'message', label: t`List and message` },
] as const;

function seenBy({ logins, failedLogins }: SecurityWatcher): string {
  if (logins) return failedLogins ? t`Logins, also failed ones` : t`Logins, but not failed ones`;
  return failedLogins ? t`Failed logins` : t`Nothing`;
}

function Watchers() {
  const query = useSecurityWatchers();
  const { get, nameOf } = useComputers();
  useTellMissing(query, t`what each computer notices`);
  if (!query.data) return null;
  const { items: watchers } = query.data;
  return (
    <FactSection title={t`What each computer notices`} onInfo={explains('security')}>
      {watchers.length === 0 ? (
        <Text fontSize="$3">{t`Only computers with Linux or macOS notice logins.`}</Text>
      ) : null}
      {watchers.map((watcher) => (
        <YStack key={watcher.deviceId}>
          <FactRow label={nameOf(watcher.deviceId)} icon="computer" value={seenBy(watcher)} />
          {missesLogins(watcher, get) ? (
            <Text fontSize="$2" color="$textMuted">
              {t`Its account may not read the system journal`}
            </Text>
          ) : null}
          {watcher.screens === false ? (
            <Text fontSize="$2" color="$textMuted">
              {t`It cannot tell who sees its screen`}
            </Text>
          ) : null}
        </YStack>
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
      loading={t`Loading what is noted…`}
      shape={<NotedShape />}
      failed={t`Could not load what is noted`}
    >
      {() => (
        <ScrollView bg="$background">
          <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
            {kinds?.map(({ kind, label, choice }) => (
              <ChoiceGroup
                key={kind}
                label={label}
                hint={unsaved.has(kind) && waits ? t`Waits for the hub` : undefined}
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
