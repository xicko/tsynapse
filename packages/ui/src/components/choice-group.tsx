import { useId, type ReactElement, type ReactNode } from 'react';
import { Spinner, View, XStack, YStack } from 'tamagui';
import { Button, upToTwoLines, type ButtonProps } from './button';
import { FadeIn } from './fade-in';
import { FieldNote } from './field-note';
import { orNoName } from './name-parts';
import { shortWait } from './pressable';
import { RadioGroup, RadioItem, type ChoiceValue, type RadioGroupProps } from './radio-group';
import { Text } from './text';

export type Choice<Value> = {
  readonly value: Value;
  readonly label: string;
  readonly icon?: ReactElement;
  readonly disabled?: boolean;
};

type ChoiceGroupProps<Value extends ChoiceValue> = RadioGroupProps<Value> & {
  readonly labelShown?: boolean;
  readonly choices: readonly Choice<Value>[];
};

export type MultiChoiceGroupProps<Value extends string | number> = Omit<
  ChoiceGroupProps<Value>,
  'selected' | 'onSelect'
> & {
  readonly selected: readonly Value[];
  readonly onChange: (values: readonly Value[]) => void;
};

type LabelProps = { readonly busy: boolean; readonly children: string };

function GroupLabel({ busy, children }: LabelProps) {
  return (
    <XStack items="center" gap="$2">
      <Text shrink={1} fontSize="$3" color="$textMuted">
        {children}
      </Text>
      {busy ? (
        <View aria-hidden>
          <FadeIn after={shortWait}>
            <Spinner size="small" color="$textMuted" />
          </FadeIn>
        </View>
      ) : null}
    </XStack>
  );
}

function Buttons({ children }: { readonly children: ReactNode }) {
  return (
    <XStack flexWrap="wrap" gap="$2">
      {children}
    </XStack>
  );
}

type FaceProps = Omit<ButtonProps, 'children' | 'icon'> &
  Pick<Choice<unknown>, 'label' | 'icon'> & { readonly chosen: boolean };

function Face({ label, icon, chosen, ...attributes }: FaceProps) {
  return (
    <Button
      {...attributes}
      aria-checked={chosen}
      aria-label={orNoName(label)}
      look={chosen ? 'selected' : 'secondary'}
      height="auto"
      minH="$8"
      minW="$8"
      maxW="100%"
      px="$3"
      icon={icon}
      textProps={upToTwoLines}
    >
      {orNoName(label)}
    </Button>
  );
}

export function ChoiceGroup<Value extends ChoiceValue>({
  labelShown = true,
  choices,
  ...group
}: ChoiceGroupProps<Value>) {
  return (
    <RadioGroup {...group}>
      {labelShown ? <GroupLabel busy={group.busy === true}>{group.label}</GroupLabel> : null}
      <Buttons>
        {choices.map(({ value, disabled = false, ...face }) => (
          <RadioItem key={String(value)} value={value} disabled={disabled}>
            {(attributes, chosen) => <Face {...attributes} {...face} chosen={chosen} />}
          </RadioItem>
        ))}
      </Buttons>
    </RadioGroup>
  );
}

export function MultiChoiceGroup<Value extends string | number>({
  label,
  labelShown = true,
  choices,
  selected,
  onChange,
  busy = false,
  disabled = false,
  hint,
  error,
}: MultiChoiceGroupProps<Value>) {
  const noteId = useId();
  const toggle = (value: Value) =>
    onChange(
      selected.includes(value) ? selected.filter((other) => other !== value) : [...selected, value],
    );
  return (
    <YStack
      role="group"
      aria-label={label}
      aria-busy={busy}
      aria-describedby={error || hint ? noteId : undefined}
      gap="$2"
    >
      {labelShown ? <GroupLabel busy={busy}>{label}</GroupLabel> : null}
      <Buttons>
        {choices.map(({ value, disabled: isOff = false, ...face }) => (
          <Face
            key={value}
            {...face}
            role="checkbox"
            aria-invalid={error !== undefined}
            chosen={selected.includes(value)}
            disabled={disabled || isOff}
            onPress={() => toggle(value)}
          />
        ))}
      </Buttons>
      <FieldNote id={noteId} hint={hint} error={error} />
    </YStack>
  );
}
