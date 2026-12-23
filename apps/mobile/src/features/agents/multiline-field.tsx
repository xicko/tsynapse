import { useId, type ComponentProps } from 'react';
import { Text, TextArea, YStack } from 'tamagui';

import { useGrowingField } from '@/components/use-growing-field';

type MultilineFieldProps = Omit<
  ComponentProps<typeof TextArea>,
  'id' | 'aria-label' | 'maxH' | 'value'
> & {
  readonly label: string;
  readonly value: string;
  readonly tallest?: number;
  readonly labelShown?: boolean;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
  readonly onSubmit?: () => void;
};

type KeyEvent = {
  readonly nativeEvent: {
    readonly key: string;
    readonly metaKey?: boolean;
    readonly ctrlKey?: boolean;
  };
  readonly preventDefault: () => void;
};

export function MultilineField({
  label,
  labelShown = true,
  hint,
  error,
  onSubmit,
  value,
  tallest,
  ...input
}: MultilineFieldProps) {
  const id = useId();
  const growing = useGrowingField(value, tallest);
  const submitOnShortcut = (event: KeyEvent) => {
    const { key, metaKey, ctrlKey } = event.nativeEvent;
    if (key !== 'Enter' || !(metaKey || ctrlKey)) return;
    event.preventDefault();
    onSubmit?.();
  };
  return (
    <YStack gap="$2">
      {labelShown ? (
        <Text fontSize="$3" color="$textMuted">
          {label}
        </Text>
      ) : null}
      <TextArea
        borderWidth={1}
        borderColor={error ? '$danger' : '$borderColor'}
        verticalAlign="top"
        placeholderTextColor="$textMuted"
        onKeyPress={submitOnShortcut}
        {...input}
        {...growing}
        value={value}
        aria-label={label}
        aria-invalid={error !== undefined}
        aria-describedby={error || hint ? id : undefined}
      />
      {error || hint ? (
        <Text
          id={id}
          role={error ? 'alert' : undefined}
          fontSize="$2"
          color={error ? '$dangerText' : '$textMuted'}
        >
          {error ?? hint}
        </Text>
      ) : null}
    </YStack>
  );
}
