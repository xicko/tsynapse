import { useId, type ReactNode } from 'react';
import { XStack, YStack } from 'tamagui';

import { faded } from '../theme/faded';
import { FieldNote } from './field-note';
import { describedBy, labels } from './pressable';
import { Text } from './text';

export type FieldWords = {
  readonly label: string;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
};

const fieldOf = (noteId: string) => `${noteId}-field`;

type StateOfField = { readonly wrong?: boolean; readonly disabled: boolean };

export function useFieldWords(
  { label, hint, error }: FieldWords,
  { wrong, disabled }: StateOfField,
) {
  const noteId = useId();
  const said = {
    id: fieldOf(noteId),
    'aria-label': label,
    'aria-disabled': disabled,
    'aria-invalid': wrong ?? error !== undefined,
    ...describedBy(noteId, error ?? hint),
  };
  return { noteId, said };
}

type FieldFrameProps = FieldWords & {
  readonly noteId: string;
  readonly labelShown?: boolean;
  readonly shown?: string;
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
  shown,
  shrinks = false,
  disabled = false,
  children,
}: FieldFrameProps) {
  return (
    <YStack
      gap="$2"
      opacity={disabled ? faded.off : 1}
      {...(shrinks ? { shrink: 1, minH: 0 } : {})}
    >
      {labelShown ? (
        <XStack justify="space-between" items="baseline" gap="$3">
          <Text {...labels(fieldOf(noteId))} shrink={1} fontSize="$3" color="$textMuted">
            {label}
          </Text>
          {shown ? (
            <Text aria-hidden shrink={0} maxW="50%" fontSize="$3" fontVariant={['tabular-nums']}>
              {shown}
            </Text>
          ) : null}
        </XStack>
      ) : null}
      {children}
      <FieldNote id={noteId} hint={hint} error={error} />
    </YStack>
  );
}
