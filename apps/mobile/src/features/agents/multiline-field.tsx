import { useId, type ComponentProps } from 'react';
import { Platform } from 'react-native';
import { Text, TextArea, YStack } from 'tamagui';

const growing = Platform.OS === 'web' ? { style: { fieldSizing: 'content' } as object } : {};

type MultilineFieldProps = Omit<ComponentProps<typeof TextArea>, 'id' | 'aria-label'> & {
  readonly label: string;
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
  ...input
}: MultilineFieldProps) {
  const id = useId();
  const submitOnShortcut = (event: KeyEvent) => {
    const { key, metaKey, ctrlKey } = event.nativeEvent;
    if (key !== 'Enter' || !(metaKey || ctrlKey)) return;
    event.preventDefault();
    onSubmit?.();
  };
  return (
    <YStack gap="$2">
      {labelShown ? (
        <Text fontSize="$3" color="$color9">
          {label}
        </Text>
      ) : null}
      <TextArea
        borderWidth={1}
        borderColor={error ? '$red9' : '$borderColor'}
        verticalAlign="top"
        placeholderTextColor="$color9"
        onKeyPress={submitOnShortcut}
        {...growing}
        {...input}
        aria-label={label}
        aria-invalid={error !== undefined}
        aria-describedby={error || hint ? id : undefined}
      />
      {error || hint ? (
        <Text
          id={id}
          role={error ? 'alert' : undefined}
          fontSize="$2"
          color={error ? '$red9' : '$color9'}
        >
          {error ?? hint}
        </Text>
      ) : null}
    </YStack>
  );
}
