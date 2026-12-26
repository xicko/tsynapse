import { useRadioGroupItem, type RadioGroupContextValue } from '@tamagui/radio-headless';
import { RovingFocusGroup } from '@tamagui/roving-focus';
import { createContext, use, useId, useRef, type ReactElement, type ReactNode } from 'react';
import { Platform, type KeyDownEvent } from 'react-native';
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
const TakeArrow = createContext<() => boolean>(() => false);

const onWeb = Platform.OS === 'web';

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
  const lastKey = useRef('');
  const noteKey = ({ nativeEvent }: KeyDownEvent) => {
    lastKey.current = nativeEvent.key;
  };
  const takeArrow = () => {
    const isArrow = lastKey.current.startsWith('Arrow');
    lastKey.current = '';
    return isArrow;
  };
  return (
    <Selected value={{ value: keyOf(selected), disabled }}>
      <Select value={(value) => onSelect(value as Value)}>
        <TakeArrow value={takeArrow}>
          <RovingFocusGroup asChild loop>
            <YStack
              role="radiogroup"
              aria-label={label}
              aria-busy={busy}
              aria-disabled={disabled}
              aria-invalid={error !== undefined}
              aria-describedby={error || hint ? noteId : undefined}
              gap="$2"
              {...(onWeb ? { onKeyDown: noteKey } : {})}
            >
              {children}
              <FieldNote id={noteId} hint={hint} error={error} />
            </YStack>
          </RovingFocusGroup>
        </TakeArrow>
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
  const takeArrow = use(TakeArrow);
  const off = use(Selected).disabled === true || disabled;
  const { checked, frameAttrs, rovingFocusGroupAttrs } = useRadioGroupItem({
    radioGroupContext: Selected,
    value: keyOf(value),
    disabled,
    onPress: () => choose(),
  });
  const choose = () => {
    if (!checked && !off) select(value);
  };
  const chooseByArrow = () => {
    if (takeArrow()) choose();
  };
  const attributes = {
    ...reachable,
    ...frameAttrs,
    ...(onWeb ? { onFocus: chooseByArrow } : {}),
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
