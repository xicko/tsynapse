import { YStack } from 'tamagui';

import { ChoiceGrid } from './choice-grid';
import { clockText, partsOfClock, twoDigits } from './clock-text';
import { Text } from '../../components/text';

const hours = Array.from({ length: 24 }, (_, hour) => hour);
const minutes = Array.from({ length: 12 }, (_, step) => step * 5);

export type ClockProps = {
  readonly label: string;
  readonly value: string | undefined;
  readonly disabled?: boolean;
  readonly wholeHours?: boolean;
  readonly onChange: (time: string) => void;
};

type PartProps = {
  readonly name: string;
  readonly label: string;
  readonly values: readonly number[];
  readonly chosen: number | undefined;
  readonly disabled: boolean;
  readonly said: (value: number) => string;
  readonly onChoose: (value: number) => void;
};

function Part({ name, label, values, chosen, disabled, said, onChoose }: PartProps) {
  return (
    <YStack gap="$1">
      <Text fontSize="$2" color="$textMuted" aria-hidden>
        {name}
      </Text>
      <ChoiceGrid
        label={`${label}, ${name.toLowerCase()}`}
        columns={6}
        chosen={chosen}
        choices={values.map((value) => ({
          value,
          text: twoDigits(value),
          said: said(value),
          disabled,
        }))}
        onChoose={onChoose}
      />
    </YStack>
  );
}

export function HoursAndMinutes({
  label,
  value,
  disabled = false,
  wholeHours = false,
  onChange,
}: ClockProps) {
  const { hour, minute } = partsOfClock(value);
  return (
    <YStack gap="$3">
      <Part
        name="Hour"
        label={label}
        values={hours}
        chosen={hour}
        disabled={disabled}
        said={(one) => clockText({ hour: one, minute: minute ?? 0 })}
        onChoose={(one) => onChange(clockText({ hour: one, minute: minute ?? 0 }))}
      />
      {wholeHours ? null : (
        <Part
          name="Minute"
          label={label}
          values={minutes}
          chosen={minute}
          disabled={disabled}
          said={(one) => `${one} minutes past`}
          onChoose={(one) => onChange(clockText({ hour: hour ?? 0, minute: one }))}
        />
      )}
    </YStack>
  );
}
