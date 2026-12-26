import { useId, type ReactNode } from 'react';
import { YStack } from 'tamagui';

import { ChoiceLine, type ChoiceWords } from '../components/choice-line';
import { BoxMark, type Checked } from '../components/choice-mark';
import { FieldNote } from '../components/field-note';
import { reachable } from '../components/pressable';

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
    <YStack gap="$2">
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
      <FieldNote id={errorId} error={error} />
    </YStack>
  );
}
