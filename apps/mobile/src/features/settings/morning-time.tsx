import { Sunrise } from '@tamagui/lucide-icons';
import { Group, Row } from '@tsynapse/ui';
import { TimeField } from '@tsynapse/ui/dates/time-field';
import { router } from 'expo-router';
import { YStack } from 'tamagui';

import { awayHref } from '@/features/agents/agent-routes';

type MorningTimeProps = {
  readonly at: string;
  readonly waits: boolean;
  readonly onChange: (at: string) => void;
};

export function MorningTime({ at, waits, onChange }: MorningTimeProps) {
  return (
    <YStack gap="$3">
      <TimeField
        canBeEmpty
        changes="when left"
        label="In the morning, tell me what agents did"
        nothing="Never"
        hint={waits ? 'Waits for the hub' : undefined}
        value={at || undefined}
        onChange={(time = '') => onChange(time)}
      />
      <Group>
        <Row title="While you were away" icon={Sunrise} onPress={() => router.push(awayHref)} />
      </Group>
    </YStack>
  );
}
