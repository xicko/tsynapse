import type { ReactElement } from 'react';
import { Text, XStack, YStack } from 'tamagui';
import { Button } from './button';

export type Choice<Value> = {
  readonly value: Value;
  readonly label: string;
  readonly icon?: ReactElement;
};

type GroupProps<Value> = {
  readonly label: string;
  readonly choices: readonly Choice<Value>[];
  readonly disabled?: boolean;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
};

type ChoiceGroupProps<Value> = GroupProps<Value> & {
  readonly selected: Value | undefined;
  readonly onSelect: (value: Value) => void;
};

type MultiChoiceGroupProps<Value> = GroupProps<Value> & {
  readonly selected: readonly Value[];
  readonly onChange: (values: readonly Value[]) => void;
};

type ButtonsProps<Value> = GroupProps<Value> & {
  readonly role: 'radio' | 'checkbox';
  readonly isSelected: (value: Value) => boolean;
  readonly onChoose: (value: Value) => void;
};

function ChoiceButtons<Value extends string | number>({
  label,
  choices,
  disabled = false,
  hint,
  error,
  role,
  isSelected,
  onChoose,
}: ButtonsProps<Value>) {
  const note = error ?? hint;
  return (
    <YStack role={role === 'radio' ? 'radiogroup' : 'group'} aria-label={label} gap="$2">
      <Text fontSize="$3" color="$textMuted">
        {label}
      </Text>
      <XStack flexWrap="wrap" gap="$2">
        {choices.map(({ value, label: name, icon }) => {
          const selected = isSelected(value);
          return (
            <Button
              key={value}
              role={role}
              aria-checked={selected}
              aria-label={name}

              disabled={disabled}
              look={selected ? 'selected' : 'secondary'}
              height="auto"
              minH={44}
              maxW="100%"
              px="$3"
              icon={icon}
              onPress={disabled ? undefined : () => onChoose(value)}
            >
              <Button.Text shrink={1} numberOfLines={2}>
                {name}
              </Button.Text>
            </Button>
          );
        })}
      </XStack>
      {note ? (
        <Text
          fontSize="$2"
          role={error ? 'alert' : undefined}
          color={error ? '$dangerText' : '$textMuted'}
        >
          {note}
        </Text>
      ) : null}
    </YStack>
  );
}

export function ChoiceGroup<Value extends string | number>({
  selected,
  onSelect,
  ...group
}: ChoiceGroupProps<Value>) {
  return (
    <ChoiceButtons
      {...group}
      role="radio"
      isSelected={(value) => value === selected}
      onChoose={onSelect}
    />
  );
}

export function MultiChoiceGroup<Value extends string | number>({
  selected,
  onChange,
  ...group
}: MultiChoiceGroupProps<Value>) {
  const toggle = (value: Value) =>
    onChange(
      selected.includes(value) ? selected.filter((other) => other !== value) : [...selected, value],
    );
  return (
    <ChoiceButtons
      {...group}
      role="checkbox"
      isSelected={(value) => selected.includes(value)}
      onChoose={toggle}
    />
  );
}
