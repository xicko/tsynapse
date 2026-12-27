import { t } from '@lingui/core/macro';
import type { BackupState } from '@tsynapse/api';
import { Group, InfoRow, pictures } from '@tsynapse/ui';
import { ScrollView, YStack } from 'tamagui';

import { PageColumn, pageEdge, spaceBelow } from '@/components/page-column';
import { WideButton } from '@/components/wide-button';
import { QueryView } from '@/queries/query-view';
import { useNow } from '@/time/use-now';

import { lastBackup, lastCopy } from './backup-facts';
import { useBackups, useMakeBackup } from './backup-queries';
import { BackupSchedule } from './backup-schedule';
import { CopyKeepers } from './copy-keepers';

function Backups({ state }: { readonly state: BackupState }) {
  const now = useNow();
  const { mutate, isPending } = useMakeBackup();
  return (
    <ScrollView bg="$background">
      <PageColumn kind="text" pt={pageEdge} pb={spaceBelow} gap="$5">
        <YStack gap="$2">
          <Group>
            <InfoRow isLive title={t`Last backup`} icon="backup" {...lastBackup(state, now)} />
            <InfoRow
              isLive
              title={t`Last copy elsewhere`}
              icon="copyElsewhere"
              {...lastCopy(state, now)}
            />
          </Group>
          <WideButton
            icon={pictures.backup}
            busy={state.running || isPending}
            onPress={() => mutate()}
          >
            {t`Back up now`}
          </WideButton>
        </YStack>
        <BackupSchedule state={state} now={now} />
        <CopyKeepers state={state} now={now} />
      </PageColumn>
    </ScrollView>
  );
}

export function BackupsScreen() {
  return (
    <QueryView
      query={useBackups()}
      loading={t`Reading the backups…`}
      failed={t`Could not load the backups`}
    >
      {(state) => <Backups state={state} />}
    </QueryView>
  );
}
