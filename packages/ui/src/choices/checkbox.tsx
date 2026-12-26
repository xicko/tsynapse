import { useId, type ReactNode } from 'react';
import { View, XStack, YStack } from 'tamagui';

import { ChoiceLine, type ChoiceWords } from '../components/choice-line';
import { BoxMark, markSize, type Checked } from '../components/choice-mark';
import { reachable } from '../components/pressable';
import { Problem } from '../components/problem';
import { Reveal } from '../components/reveal';

type CheckboxProps = ChoiceWords & {
  readonly value: Checked;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly error?: string | undefined;
  readonly onChange: (value: boolean) => void;
  readonly children?: ReactNode;
};

export function Checkbox({
  value,
  busy = false,
  disabled = false,
  error,
  onChange,
  ...line
}: CheckboxProps) {
  const errorId = useId();
  return (
    <YStack>
      <ChoiceLine
        {...reachable}
        {...line}
        role="checkbox"
        aria-checked={value === 'some' ? 'mixed' : value}
        aria-disabled={disabled}
        aria-busy={busy}
        aria-invalid={error !== undefined}
        aria-describedby={error ? errorId : undefined}
        disabled={disabled}
        onPress={disabled ? undefined : () => onChange(value !== true)}
        mark={<BoxMark value={value} busy={busy} />}
      />
      <Reveal open={Boolean(error)} follows>
        <XStack gap="$3" px="$2" pb="$2">
          <View width={markSize} />
          <Problem id={errorId} flex={1}>
            {error}
          </Problem>
        </XStack>
      </Reveal>
    </YStack>
  );
}
