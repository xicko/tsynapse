import { useId, useState } from 'react';
import { Input } from 'tamagui';

import { useTypedText } from '../../components/typed-texts';

export type Writing = {
  readonly example: string;
  readonly parse: (text: string) => string | undefined;
  readonly shown: (value: string) => string;
};

type TypedOptions = {
  readonly writing: Writing;
  readonly value: string | undefined;
  readonly canBeEmpty: boolean;
  readonly problemOf?: (value: string) => string | undefined;
  readonly onChange: (value: string | undefined) => void;
};

type Typed = { readonly text: string; readonly gives: string | undefined };

export function useTypedValue({
  writing,
  value,
  canBeEmpty,
  problemOf = () => undefined,
  onChange,
}: TypedOptions) {
  const [typed, setTyped] = useState<Typed>();
  const [isLeft, setIsLeft] = useState(false);
  const text = typed && typed.gives === value ? typed.text : value ? writing.shown(value) : '';
  const read = writing.parse(text);
  const isMissing = text.trim() === '' && !canBeEmpty;
  const isUnreadable = text.trim() !== '' && !read;
  const problem = read
    ? problemOf(read)
    : isLeft && (isMissing || isUnreadable)
      ? `Write it as ${writing.example}`
      : undefined;
  const type = (next: string) => {
    const wanted = writing.parse(next);
    const gives = wanted && !problemOf(wanted) ? wanted : undefined;
    setTyped({ text: next, gives });
    setIsLeft(false);
    if (gives !== value) onChange(gives);
  };
  const leave = () => {
    setIsLeft(typed !== undefined);
    if (read && !problemOf(read)) setTyped(undefined);
  };
  return { text, problem, type, leave };
}

type TypedValueProps = {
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
  const id = useId();
  useTypedText(text);
  return (
    <Input
      id={id}
      flex={1}
      minW={0}
      minH="$true"
      borderWidth={1}
      borderColor={isWrong ? '$danger' : '$borderColor'}
      aria-label={label}
      aria-invalid={isWrong}
      aria-describedby={noteId}
      placeholder={example}
      value={text}
      disabled={disabled}
      maxLength={40}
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
