import { Sunrise } from '@tamagui/lucide-icons';
import { ChoiceGroup, Group, Reveal, Row } from '@tsynapse/ui';
import { TimeField } from '@tsynapse/ui/dates/time-field';
import { router } from 'expo-router';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { awayHref } from '@/features/agents/agent-routes';

const never = '';
const other = 'other';
const offered = [never, '06:30', '07:30', '08:30'] as const;

type MorningTimeProps = {
  readonly at: string;
  readonly waits: boolean;
  readonly onChange: (at: string) => void;
};

export function MorningTime({ at, waits, onChange }: MorningTimeProps) {
  const isOffered = offered.some((time) => time === at);
  const [chooses, setChooses] = useState(false);
  const isOwn = chooses || !isOffered;
  return (
    <YStack gap="$3">
      <ChoiceGroup
        label="In the morning, tell me what agents did"
        hint={
          waits
            ? 'Waits for the hub'
            : 'One message with the number of agents that finished, failed or wait for you. It comes only when something ran by itself since the evening.'
        }
        choices={[
          ...offered.map((value) => ({ value, label: value || 'Never' })),
          { value: other, label: 'Another time' },
        ]}
        selected={isOwn ? other : at}
        onSelect={(chosen) => {
          setChooses(chosen === other);
          if (chosen !== other && chosen !== at) onChange(chosen);
        }}
      />
      <Reveal open={isOwn} inGap="$3">
        <TimeField
          changes="when left"
          label="Time in the morning"
          value={at || undefined}
          onChange={(time) => {
            if (time) onChange(time);
          }}
        />
      </Reveal>
      <Group>
        <Row
          title="While you were away"
          detail="What agents did by themselves since the evening"
          icon={Sunrise}
          onPress={() => router.push(awayHref)}
        />
      </Group>
    </YStack>
  );
}
