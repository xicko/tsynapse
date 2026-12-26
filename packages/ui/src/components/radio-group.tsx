import { useRadioGroupItem, type RadioGroupContextValue } from '@tamagui/radio-headless';
import { RovingFocusGroup } from '@tamagui/roving-focus';
import { createContext, use, useId, type ReactElement, type ReactNode } from 'react';
import { YStack } from 'tamagui';

import { FieldNote } from './field-note';
import { reachable } from './pressable';

export type ChoiceValue = string | number | undefined;

export type RadioGroupProps<Value extends ChoiceValue> = {
  readonly label: string;
  readonly selected: Value | undefined;
  readonly onSelect: (value: Value) => void;
  readonly busy?: boolean;
  readonly disabled?: boolean;
  readonly hint?: string | undefined;
  readonly error?: string | undefined;
};

const Selected = createContext<RadioGroupContextValue>({});
const Select = createContext<(value: ChoiceValue) => void>(() => undefined);

const keyOf = (value: ChoiceValue) => `${typeof value} ${String(value)}`;

export function RadioGroup<Value extends ChoiceValue>({
  label,
  selected,
  onSelect,
  busy = false,
  disabled = false,
  hint,
  error,
  children,
}: RadioGroupProps<Value> & { readonly children: ReactNode }) {
  const noteId = useId();
  return (
    <Selected value={{ value: keyOf(selected), disabled }}>
      <Select value={(value) => onSelect(value as Value)}>
        <RovingFocusGroup asChild loop>
          <YStack
            role="radiogroup"
            aria-label={label}
            aria-busy={busy}
            aria-disabled={disabled}
            aria-invalid={error !== undefined}
            aria-describedby={error || hint ? noteId : undefined}
            gap="$2"
          >
            {children}
            <FieldNote id={noteId} hint={hint} error={error} />
          </YStack>
        </RovingFocusGroup>
      </Select>
    </Selected>
  );
}

type RadioAttributes = object & { readonly role: 'radio'; readonly disabled: boolean };

type RadioItemProps = {
  readonly value: ChoiceValue;
  readonly disabled?: boolean;
  readonly children: (attributes: RadioAttributes, chosen: boolean) => ReactElement;
};

export function RadioItem({ value, disabled = false, children }: RadioItemProps) {
  const select = use(Select);
  const off = use(Selected).disabled === true || disabled;
  const { checked, frameAttrs, rovingFocusGroupAttrs } = useRadioGroupItem({
    radioGroupContext: Selected,
    value: keyOf(value),
    disabled,
    onPress: () => {
      if (!checked && !off) select(value);
    },
  });
  const attributes = {
    ...reachable,
    ...frameAttrs,
    role: 'radio',
    disabled: off,
    'aria-disabled': off,
  } as const;
  return (
    <RovingFocusGroup.Item {...rovingFocusGroupAttrs}>
      {children(attributes, checked)}
    </RovingFocusGroup.Item>
  );
}
