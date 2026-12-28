import { t } from '@lingui/core/macro';
import { useId, useState } from 'react';
import { Input } from 'tamagui';

import { useTypedText } from '../../components/typed-texts';
import { fieldEdge, typedLook } from '../../theme/typed-look';

export type Writing = {
  readonly example: string;
  readonly parse: (text: string) => string | undefined;
  readonly shown: (value: string) => string;
};

export type WhenItChanges = 'while typing' | 'when left';

type TypedOptions = {
  readonly writing: Writing;
  readonly value: string | undefined;
  readonly canBeEmpty: boolean;
  readonly changes?: WhenItChanges;
  readonly problemOf?: ((value: string) => string | undefined) | undefined;
  readonly onChange: (value: string | undefined) => void;
};

type Typed = {
  readonly text: string;
  readonly over: string | undefined;
  readonly gives: string | undefined;
  readonly isLeft: boolean;
};

export function useTypedValue({
  writing,
  value,
  canBeEmpty,
  changes = 'while typing',
  problemOf = () => undefined,
  onChange,
}: TypedOptions) {
  const [last, setTyped] = useState<Typed>();
  const typed = last && [last.over, last.gives].includes(value) ? last : undefined;
  const text = typed?.text ?? (value ? writing.shown(value) : '');

  const problemIn = ({ text: written, isLeft }: Typed): string | undefined => {
    const read = writing.parse(written);
    if (read) return problemOf(read);
    const isAllowed = !isLeft || (canBeEmpty && written.trim() === '');
    return isAllowed ? undefined : t`Write it as ${{ example: writing.example }}`;
  };
  const tell = (gives: string | undefined) => {
    if (gives !== value) onChange(gives);
  };
  const type = (written: string) => {
    const read = writing.parse(written);
    const gives = read && !problemOf(read) ? read : undefined;
    setTyped({ text: written, over: value, gives, isLeft: false });
    if (changes === 'while typing') tell(gives);
  };
  const leave = () => {
    if (!typed) return;
    const left = { ...typed, isLeft: true };
    const isWrong = problemIn(left) !== undefined;
    setTyped(isWrong ? left : undefined);
    if (changes === 'when left' && !isWrong) tell(typed.gives);
  };
  return {
    text,
    problem: typed && problemIn(typed),
    type,
    leave,
    forget: () => setTyped(undefined),
  };
}

type TypedValueProps = {
  readonly id?: string;
  readonly label: string;
  readonly text: string;
  readonly example: string;
  readonly isWrong: boolean;
  readonly noteId?: string | undefined;
  readonly disabled?: boolean;
  readonly onType: (text: string) => void;
  readonly onLeave: () => void;
  readonly onSubmit?: () => void;
};

export function TypedValue({
  id,
  label,
  text,
  example,
  isWrong,
  noteId,
  disabled = false,
  onType,
  onLeave,
  onSubmit,
}: TypedValueProps) {
  const ownId = useId();
  const held = useTypedText(text);
  return (
    <Input
      {...typedLook}
      {...held}
      id={id ?? ownId}
      flex={1}
      minW={0}
      height="auto"
      minH="$true"
      {...fieldEdge(isWrong)}
      aria-label={label}
      aria-invalid={isWrong}
      aria-describedby={noteId}
      placeholder={example}
      value={text}
      disabled={disabled}
      maxLength={80}
      selectTextOnFocus
      autoCorrect={false}
      autoCapitalize="none"
      returnKeyType="done"
      onChangeText={onType}
      onBlur={onLeave}
      onSubmitEditing={() => {
        onLeave();
        onSubmit?.();
      }}
    />
  );
}
