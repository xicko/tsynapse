import { useId, type ComponentProps } from 'react';
import { Input, Text, YStack } from 'tamagui';

type TextFieldProps = Omit<ComponentProps<typeof Input>, 'id' | 'aria-label'> & {
  readonly label: string;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
};

export function TextField({ label, hint, error, ...input }: TextFieldProps) {
  const id = useId();
  return (
    <YStack gap="$2">
      <Text fontSize="$3" color="$color9">
        {label}
      </Text>
      <Input
        borderWidth={1}
        borderColor={error ? '$red9' : '$borderColor'}
        {...input}
        aria-label={label}
        aria-invalid={error !== undefined}
        aria-describedby={error || hint ? id : undefined}
      />
      {error ? (
        <Text id={id} role="alert" fontSize="$2" color="$red9">
          {error}
        </Text>
      ) : hint ? (
        <Text id={id} fontSize="$2" color="$color9">
          {hint}
        </Text>
      ) : null}
    </YStack>
  );
}
