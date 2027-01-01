import { t } from '@lingui/core/macro';
import { Minus, Plus } from '@tamagui/lucide-icons';
import { useState } from 'react';
import { Platform } from 'react-native';
import { Spinner, View } from 'tamagui';

import { BoxedInput } from '../components/boxed-input';
import { FadeIn } from '../components/fade-in';
import { FieldFrame, useFieldWords, type FieldWords } from '../components/field-frame';
import { IconButton } from '../components/icon-button';
import { useTypedText } from '../components/typed-texts';

import { keysOfNumber } from './parts/keys-of-number';
import { movedBy, problemOfNumber, rangeInWords } from './parts/number-limits';
import { readNumber, writeNumber } from './parts/number-text';
import { Text } from '../components/text';

type NumberFieldProps = FieldWords & {
  readonly value: number | undefined;
  readonly least?: number;
  readonly most?: number;
  readonly step?: number;
  readonly unit?: string;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly canBeEmpty?: boolean;
  readonly isPlain?: boolean;
  readonly autoFocus?: boolean;
  readonly onChange: (value: number | undefined) => void;
  readonly onDone?: () => void;
};

type Typed = { readonly text: string; readonly gives: number | undefined };

const longest = 20;
const notInTabOrder = Platform.OS === 'web' ? ({ tabIndex: -1 } as const) : {};

const finite = (value: number) => (Number.isFinite(value) ? value : undefined);

export function NumberField({
  label,
  hint,
  error,
  value,
  least = -Infinity,
  most = Infinity,
  step = 1,
  unit,
  busy = false,
  disabled = false,
  canBeEmpty = false,
  isPlain = false,
  autoFocus = false,
  onChange,
  onDone,
}: NumberFieldProps) {
  const limits = { least, most, step };
  const [typed, setTyped] = useState<Typed>();
  const [isLeft, setIsLeft] = useState(false);
  const written = value === undefined ? '' : isPlain ? String(value) : writeNumber(value);
  const text = typed && typed.gives === value ? typed.text : written;
  const read = readNumber(text);
  useTypedText(text);

  const found = () => {
    if (read !== undefined) return problemOfNumber(read, limits);
    if (text.trim() === '' && canBeEmpty) return undefined;
    return rangeInWords(limits) ?? t`Digits only`;
  };
  const words = { label, hint, error: (isLeft ? found() : undefined) ?? error };
  const off = disabled || busy;
  const { noteId, said } = useFieldWords(words, { disabled: off });

  const change = (next: number | undefined) => {
    if (next !== value) onChange(next);
  };
  const type = (next: string) => {
    const wanted = readNumber(next);
    const gives = wanted === undefined || problemOfNumber(wanted, limits) ? undefined : wanted;
    setTyped({ text: next, gives });
    setIsLeft(false);
    change(gives);
  };
  const goTo = (next: number) => {
    setTyped(undefined);
    setIsLeft(false);
    change(next);
  };
  const moveBy = (steps: number) => goTo(movedBy(steps, value ?? read, limits));
  const leave = () => {
    setIsLeft(typed !== undefined);
    if (value !== undefined) setTyped(undefined);
  };

  const spin =
    Platform.OS === 'web'
      ? {
          role: 'spinbutton' as const,
          'aria-valuenow': value,
          'aria-valuemin': finite(least),
          'aria-valuemax': finite(most),
          'aria-valuetext': value === undefined ? undefined : [written, unit].join(' ').trim(),
        }
      : {};

  return (
    <FieldFrame {...words} noteId={noteId} disabled={disabled}>
      <BoxedInput
        {...said}
        {...spin}
        inputMode={least < 0 ? 'text' : Number.isInteger(step) ? 'numeric' : 'decimal'}
        autoCorrect={false}
        autoComplete="off"
        maxLength={longest}
        returnKeyType="done"
        aria-busy={busy}
        wrong={words.error !== undefined}
        disabled={off}
        value={text}
        onChangeText={type}
        onBlur={leave}
        autoFocus={autoFocus}
        onSubmitEditing={() => {
          leave();
          onDone?.();
        }}
        onKeyPress={keysOfNumber({ limits, moveBy, goTo })}
        after={
          <>
            {busy ? (
              <View self="center" px="$2">
                <FadeIn>
                  <Spinner aria-hidden size="small" color="$textMuted" />
                </FadeIn>
              </View>
            ) : null}
            {unit ? (
              <Text self="center" px="$2" fontSize="$3" color="$textMuted">
                {unit}
              </Text>
            ) : null}
            {isPlain ? null : (
              <>
                <IconButton
                  {...notInTabOrder}
                  label={t`Less: ${label}`}
                  icon={Minus}
                  disabled={off || (value ?? read ?? Infinity) <= least}
                  onPress={() => moveBy(-1)}
                />
                <IconButton
                  {...notInTabOrder}
                  label={t`More: ${label}`}
                  icon={Plus}
                  disabled={off || (value ?? read ?? -Infinity) >= most}
                  onPress={() => moveBy(1)}
                />
              </>
            )}
          </>
        }
      />
    </FieldFrame>
  );
}
