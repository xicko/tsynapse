import type { ComponentProps, ReactNode } from 'react';
import { TextArea, View } from 'tamagui';

import { FieldFrame, useFieldWords, type FieldWords } from '../components/field-frame';
import { useTypedText } from '../components/typed-texts';
import { typedLook } from '../theme/typed-look';

import { keysOfField } from './parts/keys-of-field';
import { useGrowingField } from './parts/use-growing-field';

export type TextBoxProps = Omit<
  ComponentProps<typeof TextArea>,
  'id' | 'aria-label' | 'height' | 'maxH' | 'minH' | 'numberOfLines' | 'rows' | 'value'
> &
  FieldWords & {
    readonly value: string;
    readonly minH: number;
    readonly tallest?: number;
    readonly room?: number;
    readonly labelShown?: boolean;
    readonly isDraft?: boolean;
    readonly onSubmit?: () => void;
    readonly takesKey?: (key: string) => boolean;
    readonly corner?: ReactNode;
  };

export function TextBox({
  label,
  labelShown = true,
  hint,
  error,
  disabled = false,
  isDraft = false,
  onSubmit,
  takesKey,
  value,
  tallest,
  room,
  corner,
  ...input
}: TextBoxProps) {
  const words = { label, hint, error };
  const { noteId, said } = useFieldWords(words, { disabled });
  const growing = useGrowingField(value, tallest, room);
  useTypedText(isDraft ? undefined : value);
  const area = (
    <TextArea
      {...typedLook}
      height="auto"
      shrink={1}
      borderWidth="$line.hairline"
      borderColor={error ? '$danger' : '$borderColor'}
      verticalAlign="top"
      placeholderTextColor="$textMuted"
      onKeyPress={keysOfField({ onSubmit, takesKey })}
      {...input}
      {...growing}
      {...said}
      value={value}
      disabled={disabled}
    />
  );
  return (
    <FieldFrame shrinks {...words} noteId={noteId} labelShown={labelShown} disabled={disabled}>
      {corner ? (
        <View shrink={1} minH={0}>
          {area}
          {corner}
        </View>
      ) : (
        area
      )}
    </FieldFrame>
  );
}
