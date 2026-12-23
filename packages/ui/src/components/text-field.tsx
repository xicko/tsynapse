import { useId, type ComponentProps } from 'react';
import { Input, Text, YStack } from 'tamagui';

import { useTypedText } from './typed-texts';

type TextFieldProps = Omit<ComponentProps<typeof Input>, 'id' | 'aria-label'> & {
  readonly label: string;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
};

export function TextField({ label, hint, error, ...input }: TextFieldProps) {
  const id = useId();
  useTypedText(input.value);
  return (
    <YStack gap="$2">
      <Text fontSize="$3" color="$textMuted">
        {label}
      </Text>
      <Input
        borderWidth={1}
        borderColor={error ? '$danger' : '$borderColor'}
        {...input}
        aria-label={label}
        aria-invalid={error !== undefined}
        aria-describedby={error || hint ? id : undefined}
      />
      {error ? (
        <Text id={id} role="alert" fontSize="$2" color="$dangerText">
          {error}
        </Text>
      ) : hint ? (
        <Text id={id} fontSize="$2" color="$textMuted">
          {hint}
        </Text>
      ) : null}
    </YStack>
  );
}
