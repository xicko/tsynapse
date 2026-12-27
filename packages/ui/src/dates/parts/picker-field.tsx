import { t } from '@lingui/core/macro';
import type { X } from '@tamagui/lucide-icons';
import { useDirection } from '@tamagui/use-direction';
import { useId, useState } from 'react';
import { Spinner, styled, View, XStack, YStack } from 'tamagui';

import { useShowsDialogs } from '../../components/dialog-window';
import { FieldNote } from '../../components/field-note';
import { IconButton } from '../../components/icon-button';
import { labels, reachable } from '../../components/pressable';
import { pressedLook, wrongLook } from '../../components/pressed-look';
import { Text } from '../../components/text';
import { faded } from '../../theme/faded';
import { scale } from '../../theme/scale';
import { pick, type LoadChoosing, type PickRequest } from './pick';
import { TypedValue, useTypedValue, type WhenItChanges, type Writing } from './typed-value';

export type FieldOf<Value> = {
  readonly label: string;
  readonly value: Value;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
  readonly disabled?: boolean;
  readonly busy?: boolean;
  readonly canBeEmpty?: boolean;
  readonly changes?: WhenItChanges;
  readonly onChange: (value: Value) => void;
};

export type PickerFieldProps = FieldOf<string | undefined>;

type Limits = Pick<PickRequest, 'earliest' | 'latest' | 'problemOf' | 'noteOf'>;

type KindOfField = Limits & {
  readonly isTyped?: boolean;
  readonly icon: typeof X;
  readonly nothing: string;
  readonly writing: Writing;
  readonly closesAtOnce: boolean;
  readonly inWords: (value: string) => string;
  readonly loadChoosing: LoadChoosing;
};

const PressedField = styled(XStack, {
  ...pressedLook,
  variants: { wrong: { true: wrongLook } } as const,
});

const opensADialog = { 'aria-haspopup': 'dialog' } as object;

export function PickerField({
  label,
  value,
  hint,
  error,
  disabled = false,
  busy = false,
  canBeEmpty = false,
  changes = 'while typing',
  onChange,
  icon: Icon,
  nothing,
  writing,
  closesAtOnce,
  inWords,
  loadChoosing,
  earliest,
  latest,
  isTyped: canBeTyped = true,
  problemOf,
  noteOf,
}: PickerFieldProps & KindOfField) {
  const noteId = useId();
  const fieldId = useId();
  const isMirrored = useDirection() === 'rtl';
  const isTyped = useShowsDialogs() && canBeTyped;
  const [isOpening, setIsOpening] = useState(false);
  const typed = useTypedValue({ writing, value, canBeEmpty, changes, problemOf, onChange });
  const off = disabled || busy;
  const problem = (isTyped ? typed.problem : undefined) ?? error;
  const open = async () => {
    setIsOpening(true);
    const picked = await pick(
      {
        title: label,
        value,
        writing,
        isTyped: canBeTyped,
        canBeEmpty,
        closesAtOnce,
        earliest,
        latest,
        ...(problemOf ? { problemOf } : {}),
        ...(noteOf ? { noteOf } : {}),
      },
      loadChoosing,
    ).finally(() => setIsOpening(false));
    if (!picked) return;
    typed.forget();
    if (picked.value !== value) onChange(picked.value);
  };
  const said = [label, value ? inWords(value) : nothing, problem].filter(Boolean).join(', ');
  const end = busy ? (
    <Spinner size="small" color="$textMuted" aria-hidden />
  ) : (
    <Icon size={scale.icon.standard} color="$textMuted" />
  );

  return (
    <YStack gap="$2" opacity={disabled ? faded.off : 1}>
      <Text {...labels(fieldId)} fontSize="$3" color="$textMuted" aria-hidden>
        {label}
      </Text>
      {isTyped ? (
        <XStack items="center" gap="$2">
          <TypedValue
            id={fieldId}
            label={label}
            text={typed.text}
            example={writing.example}
            isWrong={problem !== undefined}
            noteId={problem || hint ? noteId : undefined}
            disabled={off}
            onType={typed.type}
            onLeave={typed.leave}
          />
          <IconButton
            {...opensADialog}
            look="outline"
            icon={Icon}
            label={t`Choose: ${said}`}
            busy={busy}
            disabled={disabled}
            onPress={() => void open()}
          />
        </XStack>
      ) : (
        <PressedField
          {...reachable}
          {...opensADialog}
          id={fieldId}
          role="button"
          aria-label={said}
          aria-disabled={off}
          aria-busy={busy || isOpening}
          disabled={off}
          wrong={problem !== undefined}
          onPress={off ? undefined : () => void open()}
        >
          <Text
            shrink={1}
            fontSize="$4"
            color={value ? '$color' : '$placeholderColor'}
            text={isMirrored ? 'right' : 'left'}
          >
            {value ? writing.shown(value) : nothing}
          </Text>
          <View shrink={0}>{end}</View>
        </PressedField>
      )}
      <FieldNote id={noteId} hint={hint} error={problem} />
    </YStack>
  );
}
