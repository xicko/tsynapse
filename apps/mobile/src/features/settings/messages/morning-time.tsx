import { t } from '@lingui/core/macro';
import { Group, Row } from '@tsynapse/ui';
import { TimeField } from '@tsynapse/ui/dates/time-field';
import { router } from 'expo-router';
import { YStack } from 'tamagui';

import { awayHref } from '@/features/agents/agent-routes';

type MorningTimeProps = {
  readonly at: string | undefined;
  readonly loading: boolean;
  readonly waits: boolean;
  readonly onChange: (at: string) => void;
};

export function MorningTime({ at, loading, waits, onChange }: MorningTimeProps) {
  const isUnknown = at === undefined;
  const missing = loading ? t`Loading…` : t`No data`;
  return (
    <YStack gap="$3">
      <TimeField
        canBeEmpty
        changes="when left"
        label={t`In the morning, tell me what agents did`}
        nothing={isUnknown ? missing : t`Never`}
        busy={isUnknown && loading}
        disabled={isUnknown}
        hint={waits ? t`Waits for the hub` : undefined}
        value={at || undefined}
        onChange={(time = '') => onChange(time)}
      />
      <Group>
        <Row title={t`While you were away`} icon="away" onPress={() => router.push(awayHref)} />
      </Group>
    </YStack>
  );
}
