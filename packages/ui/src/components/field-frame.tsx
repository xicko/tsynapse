import { useId, type ReactNode } from 'react';
import { Platform } from 'react-native';
import { Text, YStack } from 'tamagui';

import { FieldNote } from './field-note';
import { unavailable } from './pressable';

export type FieldWords = {
  readonly label: string;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
};

type StateOfField = { readonly wrong?: boolean; readonly disabled: boolean };

export function useFieldWords(
  { label, hint, error }: FieldWords,
  { wrong = error !== undefined, disabled }: StateOfField,
) {
  const noteId = useId();
  const note = error ?? hint;
  const said = {
    'aria-label': label,
    'aria-disabled': disabled,
    'aria-invalid': wrong,
    'aria-describedby': note ? noteId : undefined,
    ...(Platform.OS === 'web' ? {} : { accessibilityHint: note }),
  };
  return { noteId, said };
}

type FieldFrameProps = FieldWords & {
  readonly noteId: string;
  readonly labelShown?: boolean;
  readonly shrinks?: boolean;
  readonly disabled?: boolean;
  readonly children: ReactNode;
};

export function FieldFrame({
  label,
  hint,
  error,
  noteId,
  labelShown = true,
  shrinks = false,
  disabled = false,
  children,
}: FieldFrameProps) {
  return (
    <YStack
      gap="$2"
      opacity={disabled ? unavailable : 1}
      {...(shrinks ? { shrink: 1, minH: 0 } : {})}
    >
      {labelShown ? (
        <Text fontSize="$3" color="$textMuted">
          {label}
        </Text>
      ) : null}
      {children}
      <FieldNote id={noteId} hint={hint} error={error} />
    </YStack>
  );
}
