import { ChoiceGroup, Reveal, TextField } from '@tsynapse/ui';
import { useState } from 'react';
import { YStack } from 'tamagui';

import { deviceTimeZone } from '@/time/format-time';

const other = 'other';

type TimeZoneFieldProps = {
  readonly value: string;
  readonly error: string | undefined;
  readonly onChange: (timeZone: string) => void;
};

export function TimeZoneField({ value, error, onChange }: TimeZoneFieldProps) {
  const [offered] = useState(() => [...new Set([deviceTimeZone(), value, 'UTC'])].filter(Boolean));
  const [typing, setTyping] = useState(false);
  return (
    <YStack gap="$4">
      <ChoiceGroup
        label="Time zone"
        choices={[
          ...offered.map((zone) => ({ value: zone, label: zone })),
          { value: other, label: 'Another one' },
        ]}
        selected={typing ? other : value}
        error={typing ? undefined : error}
        onSelect={(zone) => {
          setTyping(zone === other);
          onChange(zone === other ? '' : zone);
        }}
      />
      <Reveal open={typing} inGap="$4">
        <TextField
          label="Name of the time zone"
          placeholder="Europe/London"
          hint="Continent and city, as in Europe/London."
          error={error}
          value={value}
          onChangeText={onChange}
          maxLength={64}
          autoCorrect={false}
          autoCapitalize="none"
        />
      </Reveal>
    </YStack>
  );
}
