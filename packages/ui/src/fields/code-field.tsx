import { useState } from 'react';
import { Platform } from 'react-native';
import { Input, styled, View, XStack } from 'tamagui';

import { FieldFrame, useFieldWords, type FieldWords } from '../components/field-frame';
import { Text } from '../components/text';
import { useTypedText } from '../components/typed-texts';
import { focusRing } from '../theme/focus-ring';
import { oneOff } from '../theme/one-off';

const Place = styled(View, {
  flex: 1,
  maxW: '$8',
  minH: '$8',
  items: 'center',
  justify: 'center',
  borderWidth: '$line.hairline',
  borderColor: '$borderStrong',
  rounded: '$4',
  bg: '$field',
  variants: {
    wrong: { true: { borderColor: '$danger' } },
    next: { true: { ...focusRing, borderColor: '$borderColorFocus' } },
  } as const,
});

type CodeFieldProps = FieldWords & {
  readonly value: string;
  readonly digits?: number;
  readonly fromMessage?: boolean;
  readonly autoFocus?: boolean;
  readonly disabled?: boolean;
  readonly onChange: (code: string) => void;
  readonly onFull?: (code: string) => void;
};

const beyondDigits = /\D/g;
const leftToRight = { direction: 'ltr' } as const;
const over = { position: 'absolute', t: 0, b: 0, l: 0, r: 0 } as const;
const almostGone = oneOff(0.02, 'a phone ignores a field that is fully gone');
const unseen = Platform.OS === 'web' ? 0 : almostGone;

const fromAMessage = { autoComplete: 'one-time-code', textContentType: 'oneTimeCode' } as const;
const fromAnotherScreen = { autoComplete: 'off', importantForAutofill: 'no' } as const;

export function CodeField({
  label,
  hint,
  error,
  value,
  digits = 6,
  fromMessage = false,
  autoFocus = false,
  disabled = false,
  onChange,
  onFull,
}: CodeFieldProps) {
  const words = { label, hint, error };
  const { noteId, said } = useFieldWords(words, { disabled });
  const [focused, setFocused] = useState(false);
  const [caret, setCaret] = useState(value.length);
  const held = useTypedText(value);
  const type = (text: string) => {
    const code = text.replace(beyondDigits, '').slice(0, digits);
    if (code === value) return;
    onChange(code);
    if (code.length === digits) onFull?.(code);
  };
  const next = Math.min(caret, value.length, digits - 1);
  return (
    <FieldFrame {...words} noteId={noteId} disabled={disabled}>
      <View style={leftToRight}>
        <XStack aria-hidden gap="$2">
          {Array.from({ length: digits }, (_, place) => (
            <Place
              key={place}
              wrong={error !== undefined}
              next={focused && !disabled && place === next}
            >
              <Text fontSize="$6" fontVariant={['tabular-nums']} color="$color">
                {value[place] ?? ''}
              </Text>
            </Place>
          ))}
        </XStack>
        <Input
          {...said}
          {...held}
          {...(fromMessage ? fromAMessage : fromAnotherScreen)}
          {...over}
          height="100%"
          opacity={unseen}
          caretHidden
          inputMode="numeric"
          autoCorrect={false}
          autoFocus={autoFocus}
          disabled={disabled}
          value={value}
          onChangeText={type}
          onSelectionChange={({ nativeEvent }) => setCaret(nativeEvent.selection.start)}
          onFocus={() => setFocused(true)}
          onBlur={() => setFocused(false)}
        />
      </View>
    </FieldFrame>
  );
}
