import { Sunrise } from '@tamagui/lucide-icons';
import { ChoiceGroup, Group, Reveal, Row, TextField } from '@tsynapse/ui';
import { router } from 'expo-router';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { awayHref } from '@/features/agents/agent-routes';
import { formatClock, parseClock } from '@/features/jobs/schedule/clock-time';

const never = '';
const other = 'other';
const offered = [never, '06:30', '07:30', '08:30'] as const;

type MorningTimeProps = {
  readonly at: string;
  readonly waits: boolean;
  readonly onChange: (at: string) => void;
};

function OwnTime({ at, onChange }: Pick<MorningTimeProps, 'at' | 'onChange'>) {
  const [typed, setTyped] = useState(at);
  const [wrong, setWrong] = useState(false);
  const save = () => {
    const time = parseClock(typed);
    setWrong(!time);
    if (!time) return;
    const wanted = formatClock(time);
    setTyped(wanted);
    if (wanted !== at) onChange(wanted);
  };
  return (
    <TextField
      label="Time in the morning"
      placeholder="07:30"
      hint="24 hours, such as 06:45 or 0915."
      error={wrong ? 'Enter a time such as 07:30' : undefined}
      value={typed}
      onChangeText={(text) => {
        setTyped(text);
        setWrong(false);
      }}
      onBlur={save}
      onSubmitEditing={save}
      maxLength={8}
      autoCorrect={false}
      autoCapitalize="none"
    />
  );
}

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
        <OwnTime at={at} onChange={onChange} />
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
