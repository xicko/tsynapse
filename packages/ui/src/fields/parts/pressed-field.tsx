import { ChevronDown } from '@tamagui/lucide-icons';
import { Platform, type GestureResponderEvent } from 'react-native';
import { Spinner, styled, View, XStack } from 'tamagui';

import { FadeIn } from '../../components/fade-in';
import { FieldFrame, useFieldWords, type FieldWords } from '../../components/field-frame';
import { reachable } from '../../components/pressable';
import { pressedLook } from '../../components/pressed-look';
import { Text } from '../../components/text';
import { scale } from '../../theme/scale';

const Pressed = styled(XStack, {
  ...pressedLook,
  role: 'button',
  variants: { wrong: { true: { borderColor: '$danger' } } } as const,
});

type Opens = 'menu' | 'dialog';

export type PressedFieldProps = FieldWords & {
  readonly chosen: string | undefined;
  readonly nothing: string;
  readonly opens: Opens;
  readonly busy: boolean;
  readonly disabled: boolean;
  readonly onOpen: (pressed: object) => void;
};

const opensWithArrows = (open: (pressed: object) => void) =>
  Platform.OS === 'web'
    ? {
        onKeyDown: (event: KeyboardEvent) => {
          if (event.key !== 'ArrowDown' && event.key !== 'ArrowUp') return;
          event.preventDefault();
          open(event);
        },
      }
    : {};

export function PressedField({
  label,
  hint,
  error,
  chosen,
  nothing,
  opens,
  busy,
  disabled,
  onOpen,
}: PressedFieldProps) {
  const words = { label, hint, error };
  const off = disabled || busy;
  const { noteId, said } = useFieldWords(words, { disabled: off });
  const { 'aria-invalid': isWrong, ...heard } = said;
  const popup = { 'aria-haspopup': opens, ...(off ? {} : opensWithArrows(onOpen)) } as object;
  return (
    <FieldFrame {...words} noteId={noteId} disabled={disabled}>
      <Pressed
        {...reachable}
        {...heard}
        {...popup}
        aria-label={`${label}, ${chosen ?? nothing}`}
        aria-busy={busy}
        disabled={off}
        wrong={isWrong}
        onPress={off ? undefined : (event: GestureResponderEvent) => onOpen(event)}
      >
        <Text
          flex={1}
          minW={0}
          text="left"
          fontSize="$4"
          numberOfLines={2}
          color={chosen === undefined ? '$placeholderColor' : '$color'}
        >
          {chosen ?? nothing}
        </Text>
        <View shrink={0}>
          {busy ? (
            <FadeIn>
              <Spinner aria-hidden size="small" color="$textMuted" />
            </FadeIn>
          ) : (
            <ChevronDown size={scale.icon.standard} color="$textMuted" />
          )}
        </View>
      </Pressed>
    </FieldFrame>
  );
}
