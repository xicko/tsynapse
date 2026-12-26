import { FieldNote } from '@tsynapse/ui';
import { useId, type ComponentProps, type ReactNode } from 'react';
import { Text, TextArea, View, YStack } from 'tamagui';

import { useGrowingField } from '@/components/use-growing-field';

import { useRoomForField } from './room-for-field';

type MultilineFieldProps = Omit<
  ComponentProps<typeof TextArea>,
  'id' | 'aria-label' | 'height' | 'maxH' | 'minH' | 'numberOfLines' | 'rows' | 'value'
> & {
  readonly label: string;
  readonly value: string;
  readonly minH: number;
  readonly tallest?: number;
  readonly labelShown?: boolean;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
  readonly onSubmit?: () => void;
  readonly takesKey?: (key: string) => boolean;
  readonly corner?: ReactNode;
};

type KeyEvent = {
  readonly nativeEvent: {
    readonly key: string;
    readonly metaKey?: boolean;
    readonly ctrlKey?: boolean;
    readonly altKey?: boolean;
    readonly shiftKey?: boolean;
    readonly isComposing?: boolean;
    readonly keyCode?: number;
  };
  readonly preventDefault: () => void;
};

const stillComposing = 229;

function isPlain({ nativeEvent }: KeyEvent): boolean {
  const { metaKey, ctrlKey, altKey, shiftKey, isComposing, keyCode } = nativeEvent;
  return !(metaKey || ctrlKey || altKey || shiftKey || isComposing || keyCode === stillComposing);
}

export function MultilineField({
  label,
  labelShown = true,
  hint,
  error,
  onSubmit,
  takesKey,
  value,
  tallest,
  corner,
  ...input
}: MultilineFieldProps) {
  const id = useId();
  const growing = useGrowingField(value, tallest, useRoomForField());
  const onKeyPress = (event: KeyEvent) => {
    const { key, metaKey, ctrlKey } = event.nativeEvent;
    if (isPlain(event) && takesKey?.(key)) {
      event.preventDefault();
      return;
    }
    if (key !== 'Enter' || !(metaKey || ctrlKey)) return;
    event.preventDefault();
    onSubmit?.();
  };
  const area = (
    <TextArea
      height="auto"
      shrink={1}
      borderWidth={1}
      borderColor={error ? '$danger' : '$borderColor'}
      verticalAlign="top"
      placeholderTextColor="$textMuted"
      onKeyPress={onKeyPress}
      {...input}
      {...growing}
      value={value}
      aria-label={label}
      aria-invalid={error !== undefined}
      aria-describedby={error || hint ? id : undefined}
    />
  );
  return (
    <YStack gap="$2" shrink={1} minH={0}>
      {labelShown ? (
        <Text fontSize="$3" color="$textMuted">
          {label}
        </Text>
      ) : null}
      {corner ? (
        <View shrink={1} minH={0}>
          {area}
          {corner}
        </View>
      ) : (
        area
      )}
      <FieldNote id={id} hint={hint} error={error} />
    </YStack>
  );
}
